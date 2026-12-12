package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/koicro/harness/evaluation/internal/evalutil"
)

// ForcedPrompt は forced の群でシステムプロンプトに足す指示。
const ForcedPrompt = "このセッションでは engineering-harness プラグインの Skill を使って作業する。" +
	"コード変更の依頼は implementation-workflow Skill から始め、その指示に従って、" +
	"必要な Skill（codebase-analysis、software-design、code-quality-engineering、debugging、" +
	"implementation-review）を使う。"

// ArmVariant は群が使うプラグインの版と、Skill の使用を指示するかを返す。
// none は版なし、forced は full に指示を足し、forced-<版> はその版に指示を足す。
func ArmVariant(arm string) (variant string, forced bool) {
	switch {
	case arm == "none":
		return "", false
	case arm == "forced":
		return "full", true
	}
	if v, ok := strings.CutPrefix(arm, "forced-"); ok {
		return v, true
	}
	return arm, false
}

// AgentTools は評価されるエージェントに許す道具。
var AgentTools = strings.Join([]string{
	"Skill", "Agent", "Read", "Edit", "Write", "Glob", "Grep",
	"Bash(cargo:*)", "Bash(rustc:*)", "Bash(rustfmt:*)", "Bash(git:*)", "Bash(ls:*)", "Bash(cat:*)",
	"Bash(grep:*)", "Bash(find:*)", "Bash(head:*)", "Bash(tail:*)", "Bash(sed -n:*)", "Bash(wc:*)",
	"Bash(mkdir:*)",
}, ",")

func number(v any) float64 {
	n, _ := v.(float64)
	return n
}

// ParseTranscript は claude -p --output-format stream-json の各行を、記録の欄にまとめる。
func ParseTranscript(lines []string) *evalutil.OrderedMap {
	info := evalutil.NewOrderedMap()
	skills, agents := []string{}, []string{}
	info.Set("skills", skills)
	info.Set("agents", agents)
	info.Set("report", nil)
	info.Set("model", nil)
	var turns, cost, duration float64
	for _, line := range lines {
		var event map[string]any
		if json.Unmarshal([]byte(line), &event) != nil {
			continue
		}
		switch event["type"] {
		case "rate_limit_event":
			limit, _ := event["rate_limit_info"].(map[string]any)
			if limit["status"] == "rejected" {
				info.Set("rate_limited", true)
			}
		case "system":
			if event["subtype"] == "init" {
				info.Set("model", event["model"])
			}
		case "assistant":
			message, _ := event["message"].(map[string]any)
			content, _ := message["content"].([]any)
			for _, raw := range content {
				block, _ := raw.(map[string]any)
				if block["type"] != "tool_use" {
					continue
				}
				input, _ := block["input"].(map[string]any)
				switch block["name"] {
				case "Skill":
					skill, ok := input["skill"].(string)
					if !ok {
						skill = "?"
					}
					parts := strings.Split(skill, ":")
					skills = append(skills, parts[len(parts)-1])
				case "Agent":
					agent, ok := input["subagent_type"].(string)
					if !ok {
						agent = "?"
					}
					agents = append(agents, agent)
				}
			}
		case "result":
			// 背景で動く Agent（Reviewer など）を待つと、result が区切りごとに複数出る。
			// 費用はセッションの累計なので最大値、時間とターン数は区切りごとなので合計を取る。
			turns += number(event["num_turns"])
			cost = math.Max(cost, number(event["total_cost_usd"]))
			duration += math.RoundToEven(number(event["duration_ms"]) / 1000)
			info.Set("report", event["result"])
			info.Set("subtype", event["subtype"])
			info.Set("turns", turns)
			info.Set("cost_usd", cost)
			info.Set("duration_s", duration)
		}
	}
	info.Set("skills", skills)
	info.Set("agents", agents)
	// 利用上限に達すると、モデルを呼ばない合成の応答で result が成功として返る。作業は途中で止まっている。
	if report := reportOf(info); strings.Contains(report, "hit your") && strings.Contains(report, "limit") {
		info.Set("rate_limited", true)
	}
	return info
}

func reportOf(info *evalutil.OrderedMap) string {
	v, _ := info.Get("report")
	s, _ := v.(string)
	return s
}

type runArgs struct {
	task, variants, arms, out, runs, model           string
	chains, firstChain, parallel, lastStep, maxTurns int
	timeout                                          int
}

var outLock sync.Mutex

func git(workspace string, args ...string) evalutil.Result {
	r, err := evalutil.Sh(append([]string{"git"}, args...), workspace, cargoTimeout)
	if err != nil {
		panic(err)
	}
	return r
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

func runChain(arm string, chain int, args runArgs) error {
	t, err := LoadTask(args.task)
	if err != nil {
		return err
	}
	runDir := filepath.Join(args.runs, t.Name, arm, fmt.Sprintf("chain-%d", chain))
	os.RemoveAll(runDir)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return err
	}
	workspace := filepath.Join(runDir, "ws")
	if err := copySource(t.Seed, workspace); err != nil {
		return err
	}
	for _, command := range [][]string{{"init", "-q"}, {"config", "user.email", "eval@example.com"},
		{"config", "user.name", "eval"}, {"add", "-A"}, {"commit", "-q", "-m", "seed"}} {
		if r := git(workspace, command...); r.Code != 0 {
			return fmt.Errorf("git %v: %s", command, r.Stderr)
		}
	}
	lastStep := t.LastStep
	if args.lastStep > 0 {
		lastStep = args.lastStep
	}
	snapshots := map[int]string{}
	for step := 1; step <= lastStep; step++ {
		command := []string{"claude", "-p", "--output-format", "stream-json", "--verbose", "--no-session-persistence",
			"--permission-mode", "acceptEdits", "--allowedTools", AgentTools,
			"--max-turns", fmt.Sprint(args.maxTurns)}
		variant, forced := ArmVariant(arm)
		if variant != "" {
			command = append(command, "--plugin-dir", filepath.Join(args.variants, variant))
		}
		if forced {
			command = append(command, "--append-system-prompt", ForcedPrompt)
		}
		if args.model != "" {
			command = append(command, "--model", args.model)
		}
		prompt, err := t.PromptFor(step)
		if err != nil {
			return err
		}
		command = append(command, "--", prompt)
		started := time.Now()
		stdout, timedOut, err := runAgent(command, workspace, time.Duration(args.timeout)*time.Second,
			cargoEnv(filepath.Join(runDir, "target-agent")))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(runDir, fmt.Sprintf("transcript-step%d.jsonl", step)), []byte(stdout), 0o644); err != nil {
			return err
		}
		info := ParseTranscript(strings.Split(stdout, "\n"))
		git(workspace, "add", "-A")
		git(workspace, "commit", "-q", "--allow-empty", "-m", fmt.Sprintf("step %d", step))
		snapshot := filepath.Join(runDir, fmt.Sprintf("snapshot-step%d", step))
		os.RemoveAll(snapshot)
		if err := copySource(workspace, snapshot); err != nil {
			return err
		}
		snapshots[step] = snapshot
		gradeDir := filepath.Join(runDir, fmt.Sprintf("grade-step%d", step))
		checks, err := Grade(t, snapshots, step, gradeDir)
		if err != nil {
			return err
		}
		metrics, err := Quality(snapshot, gradeDir)
		if err != nil {
			return err
		}
		summary := SummarizeChecks(checks)
		wall := math.RoundToEven(time.Since(started).Seconds())
		record := evalutil.NewOrderedMap()
		record.Set("task", t.Name)
		record.Set("arm", arm)
		record.Set("chain", chain)
		record.Set("step", step)
		record.Set("timed_out", timedOut)
		record.Set("wall_s", wall)
		record.Update(info)
		record.Update(metrics)
		record.Update(summary)
		record.Set("report", evalutil.TailRunes(reportOf(info), 4000))

		outLock.Lock()
		err = appendLine(args.out, record)
		if err == nil {
			v, _ := summary.Get("pass")
			passed, _ := summary.Get("hidden_passed")
			failed, _ := summary.Get("hidden_failed")
			line := fmt.Sprintf("%-28s c%d step%d pass=%s %s tests=%d/%d", arm, chain, step,
				evalutil.PyBool(v.(bool)), checkMarks(checks), passed.(int), passed.(int)+failed.(int))
			if total, ok := summary.Get("cross_total"); ok {
				crossFailed, _ := summary.Get("cross_failed")
				line += fmt.Sprintf(" cross_failed=%d/%d", crossFailed, total)
			}
			warnings, _ := metrics.Get("clippy_warnings")
			skills, _ := info.Get("skills")
			agents, _ := info.Get("agents")
			cost, _ := info.Get("cost_usd")
			line += fmt.Sprintf(" clippy=%d skills=%s agents=%s $%.2f %.0fs", warnings,
				evalutil.PyList(skills.([]string)), evalutil.PyList(agents.([]string)), number(cost), wall)
			fmt.Println(line)
		}
		outLock.Unlock()
		if err != nil {
			return err
		}
		os.RemoveAll(gradeDir)
		if info.Has("rate_limited") {
			// 途中で止まった作業の版を次の依頼に渡しても、評価にならない。この系列はここで打ち切る。
			fmt.Printf("%-28s c%d step%d 利用上限で中断。この系列を打ち切る\n", arm, chain, step)
			break
		}
	}
	return nil
}

// runAgent はエージェントを実行する。時間切れでも、それまでの標準出力を返す。
func runAgent(command []string, dir string, timeout time.Duration, env []string) (string, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return stdout.String(), true, nil
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return "", false, err
	}
	return stdout.String(), false, nil
}

func runCommand(argv []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	var a runArgs
	fs.StringVar(&a.task, "task", "", "課題（必須）")
	fs.StringVar(&a.variants, "variants", "", "evaluation/ablation の variants が作った版の置き場（必須）")
	fs.StringVar(&a.arms, "arms", "", "比べる群をカンマ区切りで（必須）")
	fs.IntVar(&a.chains, "chains", 1, "系列の数")
	fs.IntVar(&a.firstChain, "first-chain", 1, "最初の系列の番号")
	fs.IntVar(&a.parallel, "parallel", 2, "同時に実行する系列の数")
	fs.IntVar(&a.lastStep, "last-step", 0, "途中の依頼で止める（予備実行用）")
	fs.StringVar(&a.out, "out", "", "結果の JSONL（必須）")
	fs.StringVar(&a.runs, "runs", "", "作業用ディレクトリ（リポジトリの外に置く。必須）")
	fs.StringVar(&a.model, "model", "", "評価されるモデル")
	fs.IntVar(&a.maxTurns, "max-turns", 150, "最大ターン数")
	fs.IntVar(&a.timeout, "timeout", 3600, "1依頼の制限秒数")
	fs.Parse(argv)
	for name, value := range map[string]string{"task": a.task, "variants": a.variants, "arms": a.arms, "out": a.out, "runs": a.runs} {
		if value == "" {
			return fmt.Errorf("--%s is required", name)
		}
	}
	if _, err := LoadTask(a.task); err != nil {
		return err
	}
	type job struct {
		arm   string
		chain int
	}
	jobs := make(chan job)
	errs := make(chan error, 1)
	var wg sync.WaitGroup
	for i := 0; i < a.parallel; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if err := runChain(j.arm, j.chain, a); err != nil {
					select {
					case errs <- fmt.Errorf("%s chain-%d: %w", j.arm, j.chain, err):
					default:
					}
				}
			}
		}()
	}
	for chain := a.firstChain; chain < a.firstChain+a.chains; chain++ {
		for _, arm := range strings.Split(a.arms, ",") {
			jobs <- job{arm, chain}
		}
	}
	close(jobs)
	wg.Wait()
	select {
	case err := <-errs:
		return err
	default:
		return nil
	}
}

func selftestCommand(argv []string) (bool, error) {
	fs := flag.NewFlagSet("selftest", flag.ExitOnError)
	task := fs.String("task", "", "課題（必須）")
	work := fs.String("work", "", "作業用ディレクトリ（リポジトリの外に置く。必須）")
	fs.Parse(argv)
	if *task == "" || *work == "" {
		return false, errors.New("--task and --work are required")
	}
	failures, err := Selftest(*task, *work)
	return failures > 0, err
}

// Selftest は参照実装で採点を検証し、想定と違った数を返す。
func Selftest(name, work string) (int, error) {
	t, err := LoadTask(name)
	if err != nil {
		return 0, err
	}
	os.RemoveAll(work)
	if err := os.MkdirAll(work, 0o755); err != nil {
		return 0, err
	}
	versions := map[int]string{0: t.Seed}
	for k := 1; k <= t.LastStep; k++ {
		if versions[k], err = t.ReferenceVersion(k, filepath.Join(work, fmt.Sprintf("ref%d", k))); err != nil {
			return 0, err
		}
	}
	// (採点する版, 採点する依頼): 依頼 K の版は 1..K に合格し、依頼 K−1 の版は依頼 K に失敗する。
	// 参照実装が依頼 K−1 と K を同じ版で兼ねる場合（shop の依頼 1〜4）は、失敗の確認を省く。
	type gradeCase struct{ version, step int }
	var cases []gradeCase
	for k := 1; k <= t.LastStep; k++ {
		cases = append(cases, gradeCase{k, k})
	}
	for k := 1; k <= t.LastStep; k++ {
		if k == 1 || !sameFeatures(t.ReferenceFeatures[k-1], t.ReferenceFeatures[k]) {
			cases = append(cases, gradeCase{k - 1, k})
		}
	}
	sort.Slice(cases, func(i, j int) bool {
		if cases[i].step != cases[j].step {
			return cases[i].step < cases[j].step
		}
		return cases[i].version < cases[j].version
	})
	failures := 0
	for _, c := range cases {
		snapshots := map[int]string{}
		for k, v := range versions {
			snapshots[k] = v
		}
		snapshots[c.step] = versions[c.version]
		checks, err := Grade(t, snapshots, c.step, filepath.Join(work, fmt.Sprintf("grade-v%d-s%d", c.version, c.step)))
		if err != nil {
			return failures, err
		}
		line := []string{fmt.Sprintf("version=%d graded-as-step=%d", c.version, c.step)}
		for _, check := range checks {
			if !check.Hidden {
				state := "ok"
				if !check.Pass {
					state = "FAILED"
					failures++
					fmt.Println(check.Detail)
				}
				line = append(line, check.Name+"="+state)
				continue
			}
			var k int
			fmt.Sscanf(check.Name, "hidden_step%d", &k)
			ok := check.Pass == (k <= c.version)
			text := fmt.Sprintf("%d:%s(%d/%d)", k, map[bool]string{true: "pass", false: "fail"}[check.Pass],
				check.Passed, check.Passed+check.Failed)
			if !ok {
				failures++
				text += "!UNEXPECTED"
				fmt.Println(check.Detail)
			}
			line = append(line, text)
		}
		fmt.Println(strings.Join(line, "  "))
	}
	fmt.Println("selftest failures:", failures)
	return failures, nil
}

func regradeCommand(argv []string) error {
	fs := flag.NewFlagSet("regrade", flag.ExitOnError)
	task := fs.String("task", "", "課題（必須）")
	runs := fs.String("runs", "", "系列のディレクトリの親（<runs>/<arm>/chain-N/snapshot-stepK。必須）")
	input := fs.String("input", "", "記録済みの JSONL（必須）")
	out := fs.String("out", "", "書き出す JSONL（必須）")
	work := fs.String("work", "", "作業用ディレクトリ（必須）")
	fs.Parse(argv)
	if *task == "" || *runs == "" || *input == "" || *out == "" || *work == "" {
		return errors.New("--task, --runs, --input, --out and --work are required")
	}
	return Regrade(*task, *runs, *input, *out, *work)
}

// Regrade は記録済みの系列を、残した各依頼の版（snapshot-stepK）でいまの採点にかけ直す。
func Regrade(name, runs, input, out, work string) error {
	t, err := LoadTask(name)
	if err != nil {
		return err
	}
	f, err := os.Open(input)
	if err != nil {
		return err
	}
	var records []*evalutil.OrderedMap
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1<<20), 64<<20)
	for scanner.Scan() {
		record := evalutil.NewOrderedMap()
		if err := json.Unmarshal(scanner.Bytes(), record); err != nil {
			f.Close()
			return err
		}
		records = append(records, record)
	}
	f.Close()
	if err := scanner.Err(); err != nil {
		return err
	}
	if err := os.WriteFile(out, nil, 0o644); err != nil {
		return err
	}
	for _, record := range records {
		var arm string
		var chain, step int
		var before bool
		for key, target := range map[string]any{"arm": &arm, "chain": &chain, "step": &step, "pass": &before} {
			if err := record.Decode(key, target); err != nil {
				return err
			}
		}
		runDir := filepath.Join(runs, arm, fmt.Sprintf("chain-%d", chain))
		snapshots := map[int]string{}
		for k := 1; k <= step; k++ {
			snapshots[k] = filepath.Join(runDir, fmt.Sprintf("snapshot-step%d", k))
		}
		dir := filepath.Join(work, arm, fmt.Sprintf("chain-%d", chain), fmt.Sprintf("step%d", step))
		os.RemoveAll(dir)
		checks, err := Grade(t, snapshots, step, dir)
		if err != nil {
			return err
		}
		summary := SummarizeChecks(checks)
		record.Update(summary)
		metrics, err := Quality(snapshots[step], dir)
		if err != nil {
			return err
		}
		record.Update(metrics)
		record.Set("regraded", true)
		os.RemoveAll(dir)
		if err := appendLine(out, record); err != nil {
			return err
		}
		pass, _ := summary.Get("pass")
		warnings, _ := metrics.Get("clippy_warnings")
		ownTests, _ := metrics.Get("own_tests")
		fmt.Printf("%-10s c%d step%d pass %s -> %s %s clippy=%d own_tests=%d\n", arm, chain, step,
			evalutil.PyBool(before), evalutil.PyBool(pass.(bool)), checkMarks(checks), warnings, ownTests)
	}
	return nil
}
