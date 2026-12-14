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

// baseTools は作業者に許す道具。画面を撮る道具は群によって足す。
var baseTools = []string{
	"Read", "Edit", "Write", "Glob", "Grep",
	"Bash(ls:*)", "Bash(cat:*)", "Bash(grep:*)", "Bash(find:*)", "Bash(head:*)", "Bash(tail:*)",
	"Bash(sed -n:*)", "Bash(wc:*)", "Bash(mkdir:*)",
}

// imageDeny は画像を開かせない群に渡す --disallowedTools。撮影のみの群は画像の場所を知らされないが、
// 念のため Read でも開けなくし、開いたかは記録の images_read でも確かめる。
const imageDeny = "Read(**/*.png)"

type runArgs struct {
	arms                                []string
	out, runs, model, evaluatorModel    string
	plugin                              string
	trials, firstTrial, parallel, turns int
	timeout                             time.Duration
	settingSources                      *string
	task, digest                        string
	bin                                 string
	slots                               chan struct{}
}

var outLock sync.Mutex

func runCommand(argv []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	var a runArgs
	arms := fs.String("arms", strings.Join(Arms, ","), "群をカンマで区切る")
	fs.IntVar(&a.trials, "trials", 1, "試行の数")
	fs.IntVar(&a.firstTrial, "first-trial", 1, "最初の試行の番号")
	fs.IntVar(&a.parallel, "parallel", 4, "同時に走らせるセッションの数")
	fs.StringVar(&a.out, "out", "", "記録（JSONL）を足していくファイル（必須）")
	fs.StringVar(&a.runs, "runs", "", "作業用ディレクトリ（リポジトリの外に置く。必須）")
	fs.StringVar(&a.model, "model", "", "作業者の claude --model")
	fs.StringVar(&a.evaluatorModel, "evaluator-model", "", "independent の評価者の claude --model（既定は --model と同じ）")
	fs.StringVar(&a.plugin, "plugin", "", "すべてのセッションに渡すプラグインのディレクトリ（既定はプラグインなし）")
	fs.IntVar(&a.turns, "max-turns", 60, "claude の --max-turns（どのセッションも同じ）")
	timeout := fs.Int("timeout", 1800, "1つのセッションの上限（秒）")
	settingSources := fs.String("setting-sources", "", "claude の --setting-sources に渡す（例: project,local）")
	fs.Parse(argv)
	if a.out == "" || a.runs == "" {
		return fmt.Errorf("--out と --runs は必須")
	}
	if a.parallel < 1 {
		return fmt.Errorf("--parallel は 1 以上")
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "setting-sources" {
			a.settingSources = settingSources
		}
	})
	a.timeout = time.Duration(*timeout) * time.Second
	if a.evaluatorModel == "" {
		a.evaluatorModel = a.model
	}
	for _, arm := range strings.Split(*arms, ",") {
		if _, err := FinishPrompt(arm, "", "x"); err != nil {
			return err
		}
		a.arms = append(a.arms, arm)
	}
	var err error
	if a.runs, err = absolute(a.runs); err != nil {
		return err
	}
	if a.plugin != "" {
		if a.plugin, err = absolute(a.plugin); err != nil {
			return err
		}
	}
	if a.task, err = LoadTask(); err != nil {
		return err
	}
	a.digest = Digest(a.task)
	fmt.Printf("依頼と筋書きのハッシュ: %s\n", a.digest)
	if a.bin, err = buildTools(a.runs); err != nil {
		return err
	}
	a.slots = make(chan struct{}, a.parallel)
	var wg sync.WaitGroup
	for trial := a.firstTrial; trial < a.firstTrial+a.trials; trial++ {
		wg.Add(1)
		go func(trial int) {
			defer wg.Done()
			runTrial(trial, a)
		}(trial)
	}
	wg.Wait()
	return nil
}

// absolute は実パスにする（macOS の /tmp は /private/tmp）。エージェントに見えるパスをそろえる。
func absolute(path string) (string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(path, 0o755); err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(path)
}

// buildTools は撮影の道具（このコマンド）と機能の検査（task_board）を作り、置き場を返す。
func buildTools(runs string) (string, error) {
	bin := filepath.Join(runs, "bin")
	for _, build := range [][2]string{{"visual", "./task_board/visual"}, {"task-board-check", "./task_board"}} {
		r, err := evalutil.Sh([]string{"go", "build", "-o", filepath.Join(bin, build[0]), build[1]}, Evaluation(), 5*time.Minute)
		if err == nil && r.Code != 0 {
			err = fmt.Errorf("go build %s: %s", build[1], r.Stderr)
		}
		if err != nil {
			return "", err
		}
	}
	return bin, nil
}

// session は1つの claude のセッションの結果。
type session struct {
	info     *evalutil.OrderedMap
	timedOut bool
	wall     float64
}

// claude はセッションを1つ走らせ、実行記録を transcript に残す。同時に走らせる数は slots で抑える。
func claude(a runArgs, dir, transcript, prompt, model string, tools, deny []string, env []string) (session, error) {
	a.slots <- struct{}{}
	defer func() { <-a.slots }()
	command := []string{"claude", "-p", "--output-format", "stream-json", "--verbose", "--no-session-persistence",
		"--permission-mode", "acceptEdits", "--allowedTools", strings.Join(tools, ","),
		"--max-turns", fmt.Sprint(a.turns)}
	if len(deny) > 0 {
		command = append(command, "--disallowedTools", strings.Join(deny, ","))
	}
	if a.settingSources != nil {
		command = append(command, "--setting-sources", *a.settingSources)
	}
	if a.plugin == "" {
		command = append(command, evalutil.DisableInstalledPlugin()...)
	} else {
		command = append(command, "--plugin-dir", a.plugin)
	}
	if model != "" {
		command = append(command, "--model", model)
	}
	started := time.Now()
	stdout, timedOut, err := evalutil.RunAgent(append(command, "--", prompt), dir, a.timeout, env)
	if err != nil {
		return session{}, err
	}
	if err := os.WriteFile(transcript, []byte(stdout), 0o644); err != nil {
		return session{}, err
	}
	lines := splitLines(stdout)
	info := evalutil.ParseTranscript(lines)
	info.Update(ToolUse(lines))
	return session{info, timedOut, math.RoundToEven(time.Since(started).Seconds())}, nil
}

func splitLines(text string) []string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

var imageExtensions = []string{".png", ".jpg", ".jpeg", ".webp", ".gif"}

// ToolUse は、画像を開いた回数（許されなかった試みは image_read_attempts にだけ数える）、
// board-capture を実行した回数、許されなかった道具を数える。
func ToolUse(lines []string) *evalutil.OrderedMap {
	imageReads := map[string]bool{}
	attempts, captures, denied := 0, 0, []any{}
	deniedIDs := map[string]bool{}
	for _, line := range lines {
		var event struct {
			Type    string `json:"type"`
			Message struct {
				Content []struct {
					Type  string         `json:"type"`
					ID    string         `json:"id"`
					Name  string         `json:"name"`
					Input map[string]any `json:"input"`
				} `json:"content"`
			} `json:"message"`
			PermissionDenials []struct {
				ToolName  any    `json:"tool_name"`
				ToolUseID string `json:"tool_use_id"`
			} `json:"permission_denials"`
		}
		if json.Unmarshal([]byte(line), &event) != nil {
			continue
		}
		switch event.Type {
		case "assistant":
			for _, block := range event.Message.Content {
				if block.Type != "tool_use" {
					continue
				}
				switch block.Name {
				case "Read":
					path, _ := block.Input["file_path"].(string)
					if isImage(path) {
						attempts++
						imageReads[block.ID] = true
					}
				case "Bash":
					command, _ := block.Input["command"].(string)
					if strings.Contains(command, "board-capture") {
						captures++
					}
				}
			}
		case "result":
			for _, denial := range event.PermissionDenials {
				denied = append(denied, denial.ToolName)
				deniedIDs[denial.ToolUseID] = true
			}
		}
	}
	images := 0
	for id := range imageReads {
		if !deniedIDs[id] {
			images++
		}
	}
	m := evalutil.NewOrderedMap()
	m.Set("images_read", images)
	m.Set("image_read_attempts", attempts)
	m.Set("capture_calls", captures)
	m.Set("permission_denials", denied)
	return m
}

func isImage(path string) bool {
	for _, ext := range imageExtensions {
		if strings.HasSuffix(strings.ToLower(path), ext) {
			return true
		}
	}
	return false
}

// wrapper は作業者に渡す board-capture。作業ディレクトリを撮り、out に書き出す。
func wrapper(bin, dir, out string, hidden bool) error {
	flag := ""
	if hidden {
		flag = " --hidden"
	}
	script := fmt.Sprintf("#!/bin/sh\nexec %q capture \"$PWD\" %q%s\n", filepath.Join(bin, "visual"), out, flag)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "board-capture"), []byte(script), 0o755)
}

// Functional は task_board の公開操作の検査（初回仕様）の結果。
func Functional(bin, workspace string) *evalutil.OrderedMap {
	r, err := evalutil.Sh([]string{filepath.Join(bin, "task-board-check"), workspace}, "", 5*time.Minute)
	m := evalutil.NewOrderedMap()
	switch {
	case err != nil:
		m.Set("functional", "error")
		m.Set("functional_detail", err.Error())
	case r.Code == 0:
		m.Set("functional", "pass")
	default:
		m.Set("functional", "fail")
		m.Set("functional_detail", evalutil.TailRunes(strings.TrimSpace(r.Stderr), 400))
	}
	return m
}

// measure は作業ディレクトリを撮り、機能を検査して記録の欄にする。
func measure(a runArgs, workspace, shots string) (*evalutil.OrderedMap, error) {
	result, err := CaptureWorkspace(workspace, shots)
	if err != nil {
		return nil, err
	}
	m := Functional(a.bin, workspace)
	m.Update(result.MetricTotals())
	return m, nil
}

func baseRecord(a runArgs, trial int, arm string) *evalutil.OrderedMap {
	r := evalutil.NewOrderedMap()
	r.Set("digest", a.digest)
	r.Set("trial", trial)
	r.Set("arm", arm)
	return r
}

func sessionRecord(r *evalutil.OrderedMap, a runArgs, s session) {
	r.Set("timed_out", s.timedOut)
	r.Set("wall_s", s.wall)
	if a.settingSources != nil {
		r.Set("setting_sources", *a.settingSources)
	} else {
		r.Set("setting_sources", nil)
	}
	r.Set("user_claude_md", evalutil.UserMemoryDigest())
	r.Update(s.info)
	if stopped, why := evalutil.Stopped(s.info); stopped {
		r.Set("stopped", why)
	}
}

func write(a runArgs, record *evalutil.OrderedMap) {
	line, err := evalutil.Encode(record)
	if err == nil {
		outLock.Lock()
		defer outLock.Unlock()
		var out *os.File
		if out, err = os.OpenFile(a.out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			_, err = out.Write(append(line, '\n'))
			if closeErr := out.Close(); err == nil {
				err = closeErr
			}
		}
	}
	if err != nil {
		fmt.Println("記録できない:", err)
	}
}

func fail(a runArgs, trial int, arm string, err error) {
	r := baseRecord(a, trial, arm)
	r.Set("error", err.Error())
	write(a, r)
	fmt.Printf("t%d %-11s 失敗: %v\n", trial, arm, err)
}

// runTrial は start を走らせ、その実装から各群を同時に走らせる。
func runTrial(trial int, a runArgs) {
	trialDir := filepath.Join(a.runs, fmt.Sprintf("trial-%d", trial))
	if err := os.RemoveAll(trialDir); err != nil {
		fail(a, trial, "start", err)
		return
	}
	start := filepath.Join(trialDir, "start")
	if err := runStart(a, trial, start); err != nil {
		fail(a, trial, "start", err)
		return
	}
	var wg sync.WaitGroup
	for _, arm := range a.arms {
		wg.Add(1)
		go func(arm string) {
			defer wg.Done()
			if err := runArm(a, trial, arm, start, filepath.Join(trialDir, arm)); err != nil {
				fail(a, trial, arm, err)
			}
		}(arm)
	}
	wg.Wait()
}

func runStart(a runArgs, trial int, dir string) error {
	workspace := filepath.Join(dir, "ws")
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		return err
	}
	s, err := claude(a, workspace, filepath.Join(dir, "transcript.jsonl"), StartPrompt(a.task), a.model,
		tools(a, false), []string{imageDeny}, nil)
	if err != nil {
		return err
	}
	r := baseRecord(a, trial, "start")
	sessionRecord(r, a, s)
	if !evalutil.Exists(filepath.Join(workspace, "index.html")) {
		return fmt.Errorf("index.html を作らなかった（%s）", evalutil.TailRunes(evalutil.ReportOf(s.info), 200))
	}
	m, err := measure(a, workspace, filepath.Join(dir, "shots"))
	if err != nil {
		return err
	}
	r.Update(m)
	write(a, r)
	fmt.Printf("t%d %-11s %s %.2f USD\n", trial, "start", value(m, "functional"), number(s.info, "cost_usd"))
	return nil
}

func tools(a runArgs, capture bool) []string {
	t := append([]string(nil), baseTools...)
	if a.plugin != "" {
		t = append(t, "Skill")
	}
	if capture {
		t = append(t, "Bash(board-capture:*)")
	}
	return t
}

func runArm(a runArgs, trial int, arm, start, dir string) error {
	workspace := filepath.Join(dir, "ws")
	if err := evalutil.CopyTree(filepath.Join(start, "ws"), workspace); err != nil {
		return err
	}
	r := baseRecord(a, trial, arm)
	var env []string
	issues := ""
	if arm == "independent" {
		review := filepath.Join(dir, "review")
		var err error
		if issues, err = runEvaluator(a, r, filepath.Join(start, "shots"), review); err != nil {
			return err
		}
	}
	if UsesCapture(arm) {
		bin := filepath.Join(dir, "bin")
		// 撮影のみの群は、画像を作業ディレクトリの外に書き出し、場所を知らせない。
		out, hidden := filepath.Join(workspace, "shots"), false
		if arm == "capture" {
			out, hidden = filepath.Join(dir, "agent-shots"), true
		}
		if err := wrapper(a.bin, bin, out, hidden); err != nil {
			return err
		}
		env = append(env, "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	var deny []string
	if arm != "self" {
		deny = []string{imageDeny}
	}
	prompt, err := FinishPrompt(arm, a.task, issues)
	if err != nil {
		return err
	}
	s, err := claude(a, workspace, filepath.Join(dir, "transcript.jsonl"), prompt, a.model, tools(a, UsesCapture(arm)), deny, env)
	if err != nil {
		return err
	}
	sessionRecord(r, a, s)
	m, err := measure(a, workspace, filepath.Join(dir, "final-shots"))
	if err != nil {
		return err
	}
	r.Update(m)
	write(a, r)
	fmt.Printf("t%d %-11s %s 画像 %v 撮影 %v %.2f USD\n", trial, arm, value(m, "functional"),
		value(s.info, "images_read"), value(s.info, "capture_calls"), number(s.info, "cost_usd"))
	return nil
}

// runEvaluator は independent の評価者を走らせる。評価者のディレクトリには、start の画像と states.md だけを置く
// （計測の capture.json は置かない）。指摘を返し、評価者の記録を r に足す。
func runEvaluator(a runArgs, r *evalutil.OrderedMap, shots, review string) (string, error) {
	if err := os.MkdirAll(review, 0o755); err != nil {
		return "", err
	}
	entries, err := os.ReadDir(shots)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".png") || e.Name() == "states.md" {
			if err := evalutil.CopyFile(filepath.Join(shots, e.Name()), filepath.Join(review, e.Name())); err != nil {
				return "", err
			}
		}
	}
	s, err := claude(a, review, filepath.Join(review, "..", "evaluator.jsonl"), EvaluatorPrompt(a.task),
		a.evaluatorModel, []string{"Read", "Glob"}, nil, nil)
	if err != nil {
		return "", err
	}
	report := strings.TrimSpace(evalutil.ReportOf(s.info))
	if stopped, why := evalutil.Stopped(s.info); stopped || report == "" {
		return "", fmt.Errorf("評価者が指摘を返さなかった（%s）", why)
	}
	r.Set("evaluator_model", value(s.info, "model"))
	r.Set("evaluator_images_read", value(s.info, "images_read"))
	r.Set("evaluator_cost_usd", value(s.info, "cost_usd"))
	r.Set("evaluator_turns", value(s.info, "turns"))
	r.Set("evaluator_report", report)
	return report, nil
}

func value(m *evalutil.OrderedMap, key string) any {
	v, _ := m.Get(key)
	return v
}

func number(m *evalutil.OrderedMap, key string) float64 {
	v, _ := value(m, key).(float64)
	return v
}
