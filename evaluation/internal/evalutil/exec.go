package evalutil

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"
)

// Result はコマンドの実行結果。
type Result struct {
	Stdout, Stderr string
	Code           int
	TimedOut       bool
}

// Sh はコマンドを実行する。標準入力は空にし、env は現在の環境変数に上書きで足す。
// 終了コードが 0 以外でも、時間切れでもエラーにはしない（Code と TimedOut で分かる）。
// 時間切れのときも、それまでの出力を返す。
func Sh(args []string, dir string, timeout time.Duration, env ...string) (Result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = dir
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	r := Result{Stdout: stdout.String(), Stderr: stderr.String()}
	if ctx.Err() == context.DeadlineExceeded {
		r.TimedOut = true
		return r, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		r.Code = exit.ExitCode()
		return r, nil
	}
	return r, err
}

// MustSh はコマンドを実行し、失敗したら panic する。標準出力を返す。
func MustSh(args []string, dir string) string {
	r, err := Sh(args, dir, 5*time.Minute)
	if err == nil && r.Code != 0 {
		err = fmt.Errorf("%v: exit %d: %s", args, r.Code, r.Stderr)
	}
	if err != nil {
		panic(err)
	}
	return r.Stdout
}
