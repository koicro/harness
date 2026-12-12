package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/koicro/harness/evaluation/internal/evalutil"
)

type runArgs struct {
	task, plugins, conditions, out, runs, model string
	trials, firstTrial, parallel, maxTurns      int
	timeout                                     int
	// settingSources は claude の --setting-sources に渡す値。指定しなければ nil（記録には null）。
	settingSources *string
	digest         string
}

type job struct {
	label, pluginDir, condition string
	trial                       int
}

var outLock sync.Mutex

func runCommand(argv []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	var a runArgs
	fs.StringVar(&a.task, "task", "", "課題（必須）")
	fs.StringVar(&a.plugins, "plugins", "", "名前=ディレクトリ をカンマで区切る。none= はプラグインなし（必須）")
	fs.StringVar(&a.conditions, "conditions", "", "条件をカンマで区切る（必須）")
	fs.IntVar(&a.trials, "trials", 1, "試行の数")
	fs.IntVar(&a.firstTrial, "first-trial", 1, "最初の試行の番号")
	fs.IntVar(&a.parallel, "parallel", 2, "同時に走らせる試行の数")
	fs.StringVar(&a.out, "out", "", "記録（JSONL）を足していくファイル（必須）")
	fs.StringVar(&a.runs, "runs", "", "作業用ディレクトリ（リポジトリの外に置く。必須）")
	fs.StringVar(&a.model, "model", "", "claude の --model")
	fs.IntVar(&a.maxTurns, "max-turns", 100, "claude の --max-turns")
	fs.IntVar(&a.timeout, "timeout", 1800, "1回の試行の上限（秒）")
	settingSources := fs.String("setting-sources", "", "claude の --setting-sources に渡す（例: project,local）")
	fs.Parse(argv)
	if a.task == "" || a.plugins == "" || a.conditions == "" || a.out == "" || a.runs == "" {
		return fmt.Errorf("--task、--plugins、--conditions、--out、--runs は必須")
	}
	if a.parallel < 1 {
		return fmt.Errorf("--parallel は 1 以上")
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "setting-sources" {
			a.settingSources = settingSources
		}
	})
	t, err := LoadTask(a.task)
	if err != nil {
		return err
	}
	if a.digest, err = t.Digest(); err != nil {
		return err
	}
	fmt.Printf("課題 %s のハッシュ: %s\n", a.task, a.digest)
	// 版の差を時刻の差と分けるため、試行ごとにすべての版と条件を並べる。
	var jobs []job
	for trial := a.firstTrial; trial < a.firstTrial+a.trials; trial++ {
		for _, condition := range strings.Split(a.conditions, ",") {
			for _, item := range strings.Split(a.plugins, ",") {
				parts := strings.Split(item, "=")
				if len(parts) != 2 {
					return fmt.Errorf("--plugins の %s: 名前=ディレクトリ の形で渡す（プラグインなしは none=）", item)
				}
				label, dir := parts[0], parts[1]
				if dir != "" {
					// Python 版と同じく実パスにする（macOS の /tmp は /private/tmp）。エージェントに見えるパスをそろえる。
					if dir, err = filepath.Abs(dir); err != nil {
						return err
					}
					if dir, err = filepath.EvalSymlinks(dir); err != nil {
						return err
					}
				}
				jobs = append(jobs, job{label, dir, condition, trial})
			}
		}
	}
	queue := make(chan job)
	var wg sync.WaitGroup
	for i := 0; i < a.parallel; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range queue {
				runOneSafely(j, a)
			}
		}()
	}
	for _, j := range jobs {
		queue <- j
	}
	close(queue)
	wg.Wait()
	return nil
}

// runOneSafely は1つの試行の失敗で、ほかの試行を止めない。失敗も記録に残す。
func runOneSafely(j job, a runArgs) {
	err := func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("%v", r)
			}
		}()
		return runOne(j, a)
	}()
	if err == nil {
		return
	}
	record := evalutil.NewOrderedMap()
	record.Set("task", a.task)
	record.Set("task_digest", a.digest)
	record.Set("plugin", j.label)
	record.Set("condition", j.condition)
	record.Set("trial", j.trial)
	record.Set("error", err.Error())
	outLock.Lock()
	defer outLock.Unlock()
	if writeErr := appendLine(a.out, record); writeErr != nil {
		fmt.Printf("%-6s %-10s t%d 記録できない: %v\n", j.label, j.condition, j.trial, writeErr)
	}
	fmt.Printf("%-6s %-10s t%d 失敗: %v\n", j.label, j.condition, j.trial, err)
}

func appendLine(path string, record *evalutil.OrderedMap) error {
	line, err := evalutil.Encode(record)
	if err != nil {
		return err
	}
	out, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := out.Write(append(line, '\n')); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func git(workspace string, args ...string) (evalutil.Result, error) {
	r, err := sh(append([]string{"git"}, args...), workspace, nil)
	if err == nil && r.Code != 0 {
		err = fmt.Errorf("git %s: %s", strings.Join(args, " "), r.Stderr)
	}
	return r, err
}

// QuestionsAndDenials は質問しようとした跡。AskUserQuestion の呼び出しと、許可されなかったツールの名前。
func QuestionsAndDenials(lines []string) *evalutil.OrderedMap {
	asked, denied := 0, []any{}
	for _, line := range lines {
		var event struct {
			Type    string `json:"type"`
			Message struct {
				Content []struct {
					Type string `json:"type"`
					Name string `json:"name"`
				} `json:"content"`
			} `json:"message"`
			PermissionDenials []struct {
				ToolName any `json:"tool_name"`
			} `json:"permission_denials"`
		}
		if json.Unmarshal([]byte(line), &event) != nil {
			continue
		}
		switch event.Type {
		case "assistant":
			for _, block := range event.Message.Content {
				if block.Type == "tool_use" && block.Name == "AskUserQuestion" {
					asked++
				}
			}
		case "result":
			for _, denial := range event.PermissionDenials {
				denied = append(denied, denial.ToolName)
			}
		}
	}
	m := evalutil.NewOrderedMap()
	m.Set("ask_user_question_calls", asked)
	m.Set("permission_denials", denied)
	return m
}

func runOne(j job, a runArgs) error {
	t, err := LoadTask(a.task)
	if err != nil {
		return err
	}
	runDir := filepath.Join(a.runs, t.Name, j.label, j.condition, fmt.Sprintf("trial-%d", j.trial))
	if err := os.RemoveAll(runDir); err != nil {
		return err
	}
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return err
	}
	workspace := filepath.Join(runDir, "ws")
	if err := copySource(t.Seed, workspace); err != nil {
		return err
	}
	for _, command := range [][]string{{"init", "-q"}, {"config", "user.email", "eval@example.com"},
		{"config", "user.name", "eval"}, {"add", "-A"}, {"commit", "-q", "-m", "seed"}} {
		if _, err := git(workspace, command...); err != nil {
			return err
		}
	}
	// エージェントが自分でコミットすることもあるので、差分は種のコミットから取る。
	head, err := git(workspace, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	seedCommit := strings.TrimSpace(head.Stdout)
	tools := append([]string{evalutil.AgentTools}, t.Tools...)
	command := []string{"claude", "-p", "--output-format", "stream-json", "--verbose", "--no-session-persistence",
		"--permission-mode", "acceptEdits", "--allowedTools", strings.Join(tools, ","),
		"--max-turns", fmt.Sprint(a.maxTurns)}
	if a.settingSources != nil {
		// 利用者の設定（~/.claude の CLAUDE.md、有効にしたプラグイン）を評価に混ぜないときに使う。
		command = append(command, "--setting-sources", *a.settingSources)
	}
	if j.label == "none" {
		command = append(command, evalutil.DisableInstalledPlugin()...)
	} else {
		command = append(command, "--plugin-dir", j.pluginDir)
	}
	if a.model != "" {
		command = append(command, "--model", a.model)
	}
	prompt, err := t.Prompt(j.condition)
	if err != nil {
		return err
	}
	env := cargoEnv(filepath.Join(runDir, "target-agent"))
	if t.Language == "go" {
		env = goEnv()
	}
	started := time.Now()
	stdout, timedOut, err := evalutil.RunAgent(append(command, "--", prompt), workspace,
		time.Duration(a.timeout)*time.Second, env)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(runDir, "transcript.jsonl"), []byte(stdout), 0o644); err != nil {
		return err
	}
	lines := jsonLines(stdout)
	info := evalutil.ParseTranscript(lines)
	info.Update(QuestionsAndDenials(lines))
	if _, err := git(workspace, "add", "-A"); err != nil {
		return err
	}
	if _, err := git(workspace, "commit", "-q", "--allow-empty", "-m", "request"); err != nil {
		return err
	}
	policy, err := git(workspace, "diff", seedCommit, "HEAD", "--", "POLICY.md")
	if err != nil {
		return err
	}
	changed, err := git(workspace, "diff", "--stat", seedCommit, "HEAD")
	if err != nil {
		return err
	}
	gradeDir := filepath.Join(runDir, "grade")
	graded, err := Grade(t, workspace, gradeDir, nil)
	if err != nil {
		return err
	}
	metrics, err := Quality(t, workspace, gradeDir)
	if err != nil {
		return err
	}
	os.RemoveAll(gradeDir)

	record := evalutil.NewOrderedMap()
	record.Set("task", t.Name)
	record.Set("task_digest", a.digest)
	record.Set("plugin", j.label)
	record.Set("condition", j.condition)
	record.Set("trial", j.trial)
	record.Set("timed_out", timedOut)
	if a.settingSources != nil {
		record.Set("setting_sources", *a.settingSources)
	} else {
		record.Set("setting_sources", nil)
	}
	record.Set("user_claude_md", evalutil.UserMemoryDigest())
	record.Set("wall_s", math.RoundToEven(time.Since(started).Seconds()))
	record.Update(info)
	record.Update(metrics)
	record.Update(graded.Record())
	record.Set("policy_diff", policy.Stdout)
	record.Set("changed", changed.Stdout)

	outLock.Lock()
	defer outLock.Unlock()
	if err := appendLine(a.out, record); err != nil {
		return err
	}
	fmt.Println(progressLine(j, graded, info, policy.Stdout != "", timedOut, record))
	return nil
}

// progressLine は1つの試行の結果を1行にまとめる。
func progressLine(j job, graded *Graded, info *evalutil.OrderedMap, policyChanged, timedOut bool,
	record *evalutil.OrderedMap) string {
	counts := []string{}
	for _, prefix := range []string{"feature_", "cross_", "judgment_", "explicit_", "info_"} {
		passed, total := graded.Count(prefix)
		counts = append(counts, fmt.Sprintf("%s=%d/%d", prefix, passed, total))
	}
	text := func(key string) string {
		if v, ok := info.Get(key); ok && v != nil {
			return fmt.Sprint(v)
		}
		return "None"
	}
	skills, _ := info.Get("skills")
	denials, _ := info.Get("permission_denials")
	denied := []string{}
	for _, d := range denials.([]any) {
		name, _ := d.(string)
		denied = append(denied, name)
	}
	asked, _ := info.Get("ask_user_question_calls")
	cost, _ := info.Get("cost_usd")
	costValue, _ := cost.(float64)
	wall, _ := record.Get("wall_s")
	line := fmt.Sprintf("%-6s %-10s t%d compiled=%s %s policy_changed=%s skills=%s plugin=%s ask_calls=%d denied=%s"+
		" subtype=%s timed_out=%s $%.2f %.0fs", j.label, j.condition, j.trial, evalutil.PyBool(graded.Compiled),
		strings.Join(counts, " "), evalutil.PyBool(policyChanged), evalutil.PyList(skills.([]string)),
		text("plugin_version"), asked, evalutil.PyList(denied), text("subtype"), evalutil.PyBool(timedOut),
		costValue, wall)
	if info.Has("rate_limited") {
		line += " 利用上限"
	}
	if info.Has("no_model_call") {
		line += " モデルを呼ばない失敗"
	}
	return line
}
