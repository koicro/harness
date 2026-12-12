package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// 仕様復元に渡す差分の採り方を、参照解の変更で比べる。

var extractScript = filepath.Join(Root, "plugin/skills/spec-reconstruction/scripts/extract_diff.go")

type diffCase struct{ task, source string }

var diffCases = []diffCase{
	{"billing-total", "shop/orders.py"},
	{"paging-bug", "paging.py"},
	{"search-limit", "catalog/store.py"},
}

func compareDiff(task, source string, split bool) error {
	ws, done := tempWorkspace()
	defer done()
	Prepare(task, ws)
	if err := CopyTree(filepath.Join(taskDir(task), "reference"), ws); err != nil {
		return err
	}
	var extra []string
	if split {
		// 公開の import は残し、新しい関数を未追跡のモジュールに移す。
		orders := filepath.Join(ws, source)
		base, err := os.ReadFile(filepath.Join(taskDir(task), "workspace", source))
		if err != nil {
			return err
		}
		current, err := os.ReadFile(orders)
		if err != nil {
			return err
		}
		function := strings.SplitN(string(current), "def billing_total", 2)[1]
		if err := os.WriteFile(filepath.Join(ws, "shop/billing.py"),
			[]byte("from decimal import Decimal, ROUND_DOWN\n\n\ndef billing_total"+function), 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(orders, append(base, []byte("\n\nfrom .billing import billing_total\n")...), 0o644); err != nil {
			return err
		}
		extra = append(extra, "shop/billing.py")
	}

	t := mustLoad(task)
	for _, c := range ChecksFor(t) {
		if result := Checks[c.Type](task, t, c, ws, "")[0]; !result.Pass {
			return fmt.Errorf("%s: reference fails %s: %s", task, result.Name, result.Detail)
		}
	}

	read := func(args ...string) []byte {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = ws
		out, err := cmd.Output()
		if err != nil {
			panic(fmt.Errorf("%v: %w", args, err))
		}
		return out
	}
	tracked := strings.Fields(string(read("git", "diff", "--name-only", "HEAD")))
	var paths []string
	for _, path := range append(tracked, extra...) {
		paths = append(paths, "--path", path)
	}
	sources := append([]string{source}, extra...)
	outputs := []struct {
		method string
		patch  []byte
	}{
		{"all", read("git", "diff", "HEAD")},
		{"source", read(append([]string{"git", "diff", "HEAD", "--"}, sources...)...)},
		{"extract", read(append([]string{"go", "run", extractScript, "HEAD"}, paths...)...)},
	}
	// すべて採取した後で、Git のインデックスを独立した期待値として使う。
	read(append([]string{"git", "add", "--"}, sources...)...)
	var expected [][]byte
	for _, p := range sources {
		patch := read("git", "diff", "--cached", "HEAD", "--", p)
		if len(patch) == 0 {
			return fmt.Errorf("empty expected patch")
		}
		expected = append(expected, patch)
	}
	name := task
	if split {
		name += "-split"
	}
	for _, o := range outputs {
		complete := true
		for _, part := range expected {
			complete = complete && bytes.Contains(o.patch, part)
		}
		tests := bytes.Contains(o.patch, []byte("diff --git a/tests/"))
		fmt.Println(name, o.method, "complete="+pyBool(complete), "tests="+pyBool(tests))
	}
	return nil
}

func compareDiffCommand() error {
	for _, c := range diffCases {
		if err := compareDiff(c.task, c.source, false); err != nil {
			return err
		}
	}
	return compareDiff("billing-total", "shop/orders.py", true)
}
