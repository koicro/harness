package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/koicro/harness/evaluation/internal/evalutil"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var commonTools = []string{
	"Skill", "Agent", "Read", "Edit", "Write", "Glob", "Grep",
}
var readTools = []string{
	"Bash(git:*)", "Bash(ls:*)", "Bash(cat:*)",
	"Bash(grep:*)", "Bash(find:*)", "Bash(head:*)", "Bash(tail:*)", "Bash(sed -n:*)",
}

// AgentTools は評価されるエージェントに許す道具。Go の課題では python を許さず、go と gofmt を許す。
func AgentTools(language string) string {
	tools := append([]string(nil), commonTools...)
	if language == "go" {
		tools = append(tools, "Bash(go:*)", "Bash(gofmt:*)")
	} else {
		tools = append(tools, "Bash(python3:*)", "Bash(python:*)")
	}
	return strings.Join(append(tools, readTools...), ",")
}

// Transcript は stream-json の記録から取り出した情報。
type Transcript struct {
	Skills    []string
	Agents    []string
	Report    *string
	Model     *string
	HasResult bool
	Subtype   any
	Turns     any
	CostUSD   any
	DurationS float64
}

// ParseTranscript は claude -p --output-format stream-json の各行を読む。
func ParseTranscript(lines []string) Transcript {
	info := Transcript{Skills: []string{}, Agents: []string{}}
	for _, line := range lines {
		var event map[string]any
		if json.Unmarshal([]byte(line), &event) != nil {
			continue
		}
		switch event["type"] {
		case "system":
			if event["subtype"] == "init" {
				if model, ok := event["model"].(string); ok {
					info.Model = &model
				} else {
					info.Model = nil
				}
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
					info.Skills = append(info.Skills, parts[len(parts)-1])
				case "Agent":
					agent, ok := input["subagent_type"].(string)
					if !ok {
						agent = "?"
					}
					info.Agents = append(info.Agents, agent)
				}
			}
		case "result":
			info.HasResult = true
			if report, ok := event["result"].(string); ok {
				info.Report = &report
			} else {
				info.Report = nil
			}
			info.Subtype, info.Turns, info.CostUSD = event["subtype"], event["num_turns"], event["total_cost_usd"]
			ms, _ := event["duration_ms"].(float64)
			info.DurationS = math.RoundToEven(ms / 1000)
		}
	}
	return info
}

type runArgs struct {
	variants, arms, tasks, out, runs, model, judgeModel string
	trials, firstTrial, parallel, maxTurns, timeout     int
}

var outLock sync.Mutex

// TargetPrompt は target-<版> の群でシステムプロンプトに足す指示。課題が主に測る Skill を起動させ、
// その詳細設計を読ませる。forced は Implementation Workflow から始めさせるため、ほかの Skill の
// 詳細設計が読まれないことがある。
func TargetPrompt(skill string) string {
	return fmt.Sprintf("このセッションでは engineering-harness プラグインの %s Skill を使って作業する。"+
		"最初にこの Skill を起動し、そこからリンクされた共通ルールと詳細設計を読んでから、その指示に従う。", skill)
}

// armSetup は群が使うプラグインの版と、システムプロンプトに足す指示（なければ空）を返す。
// target-<版> はその版に、課題の Skill を使う指示を足す。ほかの群の解釈は evalutil.ArmVariant と同じ。
func armSetup(arm, skill string) (variant, prompt string) {
	if v, ok := strings.CutPrefix(arm, "target-"); ok {
		return v, TargetPrompt(skill)
	}
	variant, forced := evalutil.ArmVariant(arm)
	if forced {
		prompt = evalutil.ForcedPrompt
	}
	return variant, prompt
}

func runJob(task, arm string, trial int, args runArgs) {
	t := mustLoad(task)
	runDir := filepath.Join(args.runs, task, arm, fmt.Sprintf("trial-%d", trial))
	os.RemoveAll(runDir)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		panic(err)
	}
	workspace := filepath.Join(runDir, "ws")
	Prepare(task, workspace)
	command := []string{"claude", "-p", "--output-format", "stream-json", "--verbose", "--no-session-persistence",
		"--permission-mode", "acceptEdits", "--allowedTools", AgentTools(t.Language),
		"--max-turns", fmt.Sprint(args.maxTurns)}
	variant, prompt := armSetup(arm, t.Skill)
	if variant != "" {
		command = append(command, "--plugin-dir", filepath.Join(args.variants, variant))
	} else {
		command = append(command, evalutil.DisableInstalledPlugin()...)
	}
	if prompt != "" {
		command = append(command, "--append-system-prompt", prompt)
	}
	if args.model != "" {
		command = append(command, "--model", args.model)
	}
	command = append(command, "--", t.Prompt)
	started := time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(args.timeout)*time.Second)
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.Dir = workspace
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	err := cmd.Run()
	timedOut := ctx.Err() == context.DeadlineExceeded
	cancel()
	var exit *exec.ExitError
	if err != nil && !timedOut && !errors.As(err, &exit) {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(runDir, "transcript.jsonl"), stdout.Bytes(), 0o644); err != nil {
		panic(err)
	}
	info := ParseTranscript(strings.Split(stdout.String(), "\n"))
	report := "None"
	if info.Report != nil {
		report = *info.Report
	}
	checks := Grade(task, workspace, report, args.judgeModel)
	pass := true
	for _, c := range checks {
		pass = pass && c.Pass
	}
	reportTail := ""
	if info.Report != nil {
		reportTail = tailRunes(*info.Report, 4000)
	}
	record := evalutil.NewOrderedMap()
	record.Set("task", task)
	record.Set("skill", t.Skill)
	record.Set("language", t.Language)
	record.Set("arm", arm)
	record.Set("trial", trial)
	record.Set("timed_out", timedOut)
	record.Set("wall_s", math.RoundToEven(time.Since(started).Seconds()))
	record.Set("skills", info.Skills)
	record.Set("agents", info.Agents)
	record.Set("report", reportTail)
	record.Set("model", info.Model)
	if info.HasResult {
		record.Set("subtype", info.Subtype)
		record.Set("turns", info.Turns)
		record.Set("cost_usd", info.CostUSD)
		record.Set("duration_s", info.DurationS)
	}
	record.Set("checks", checks)
	record.Set("pass", pass)
	line, err := evalutil.Encode(record)
	if err != nil {
		panic(err)
	}

	outLock.Lock()
	defer outLock.Unlock()
	out, err := os.OpenFile(args.out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		panic(err)
	}
	out.Write(append(line, '\n'))
	out.Close()
	marks := make([]string, len(checks))
	for i, c := range checks {
		mark := "x"
		if c.Pass {
			mark = "o"
		}
		marks[i] = c.Name + "=" + mark
	}
	fmt.Printf("%-16s %-32s t%d pass=%s %s skills=%s %ds\n", task, arm, trial, pyBool(pass),
		strings.Join(marks, " "), pyList(info.Skills), int(math.RoundToEven(time.Since(started).Seconds())))
}

func runCommand(argv []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	var a runArgs
	fs.StringVar(&a.variants, "variants", "", "variants.go が作った版の置き場（必須）")
	fs.StringVar(&a.arms, "arms", "", "比べる版をカンマ区切りで（必須）")
	fs.StringVar(&a.tasks, "tasks", "all", "課題をカンマ区切りで")
	fs.IntVar(&a.trials, "trials", 1, "試行回数")
	fs.IntVar(&a.firstTrial, "first-trial", 1, "最初の試行番号")
	fs.IntVar(&a.parallel, "parallel", 4, "同時に実行する数")
	fs.StringVar(&a.out, "out", "", "結果の JSONL（必須）")
	fs.StringVar(&a.runs, "runs", "", "作業用ディレクトリ（リポジトリの外に置く。必須）")
	fs.StringVar(&a.model, "model", "", "評価されるモデル")
	fs.StringVar(&a.judgeModel, "judge-model", "", "判定役のモデル")
	fs.IntVar(&a.maxTurns, "max-turns", 60, "最大ターン数")
	fs.IntVar(&a.timeout, "timeout", 1500, "1試行の制限秒数")
	fs.Parse(argv)
	for name, value := range map[string]string{"variants": a.variants, "arms": a.arms, "out": a.out, "runs": a.runs} {
		if value == "" {
			return fmt.Errorf("--%s is required", name)
		}
	}
	var tasks []string
	if a.tasks == "all" {
		var err error
		if tasks, err = ListTasks(); err != nil {
			return err
		}
	} else {
		tasks = strings.Split(a.tasks, ",")
	}
	for _, task := range tasks {
		if err := Validate(task); err != nil {
			return fmt.Errorf("%s: %w", task, err)
		}
	}
	type job struct {
		task, arm string
		trial     int
	}
	jobs := make(chan job)
	var wg sync.WaitGroup
	for i := 0; i < a.parallel; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				runJob(j.task, j.arm, j.trial, a)
			}
		}()
	}
	for trial := a.firstTrial; trial < a.firstTrial+a.trials; trial++ {
		for _, arm := range strings.Split(a.arms, ",") {
			for _, task := range tasks {
				jobs <- job{task, arm, trial}
			}
		}
	}
	close(jobs)
	wg.Wait()
	return nil
}
