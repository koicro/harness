package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"
)

// 各版で Codex が見つける Skill を、モデルを呼ばずに確かめる。

const codexPlugin = "engineering-harness@engineering-harness-local"

func codex(args []string, cwd string, env []string) (string, error) {
	r, err := Sh(append([]string{"codex"}, args...), cwd, 30*time.Second, env...)
	if err != nil {
		return "", err
	}
	if r.TimedOut {
		return "", fmt.Errorf("codex %v timed out", args)
	}
	if r.Code != 0 {
		return "", errors.New(r.Stderr)
	}
	return r.Stdout, nil
}

type codexSkill struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Enabled  bool   `json:"enabled"`
	PluginID string `json:"pluginId"`
}

func listSkills(ws string, env []string) ([]codexSkill, error) {
	cmd := exec.Command("codex", "app-server", "--listen", "stdio://")
	cmd.Dir, cmd.Env = ws, append(os.Environ(), env...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	// skills/list の応答が返るまで標準入力を開いておく。
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	timer := time.AfterFunc(30*time.Second, func() { cmd.Process.Kill() })
	defer func() {
		timer.Stop()
		cmd.Process.Kill()
		cmd.Wait()
	}()
	scanner := bufio.NewScanner(stdoutPipe)
	scanner.Buffer(make([]byte, 1<<20), 64<<20)
	request := func(id int, method string, params any) (json.RawMessage, error) {
		line, _ := json.Marshal(map[string]any{"id": id, "method": method, "params": params})
		if _, err := stdin.Write(append(line, '\n')); err != nil {
			return nil, err
		}
		for scanner.Scan() {
			var message struct {
				ID     *int            `json:"id"`
				Error  json.RawMessage `json:"error"`
				Result json.RawMessage `json:"result"`
			}
			if json.Unmarshal(scanner.Bytes(), &message) != nil {
				return nil, fmt.Errorf("invalid message: %s", scanner.Text())
			}
			if message.ID != nil && *message.ID == id {
				if len(message.Error) > 0 {
					return nil, fmt.Errorf("%s", message.Error)
				}
				return message.Result, nil
			}
		}
		return nil, errors.New("Codex closed the connection")
	}
	if _, err := request(1, "initialize", map[string]any{"clientInfo": map[string]string{"name": "pilot", "version": "1"}}); err != nil {
		return nil, err
	}
	raw, err := request(2, "skills/list", map[string]any{"cwds": []string{ws}, "forceReload": true})
	if err != nil {
		return nil, err
	}
	var result struct {
		Data []struct {
			Errors []any        `json:"errors"`
			Skills []codexSkill `json:"skills"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	if len(result.Data) != 1 {
		return nil, fmt.Errorf("expected one entry, got %d", len(result.Data))
	}
	entry := result.Data[0]
	if len(entry.Errors) > 0 {
		return nil, fmt.Errorf("%v", entry.Errors)
	}
	var enabled []codexSkill
	for _, s := range entry.Skills {
		if s.Enabled {
			enabled = append(enabled, s)
		}
	}
	return enabled, nil
}

func lastPart(name string) string {
	parts := strings.Split(name, ":")
	return parts[len(parts)-1]
}

func inspectArm(root, arm string) (others, actual []string, err error) {
	dir := filepath.Join(root, arm)
	home := filepath.Join(dir, "home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		return nil, nil, err
	}
	env := []string{"CODEX_HOME=" + home}
	ws := filepath.Join(dir, "ws")
	Prepare("snow-alert", ws)
	if arm != "none" {
		market := filepath.Join(dir, "market")
		if err := CopyTree(filepath.Join(Root, ".agents/plugins"), filepath.Join(market, ".agents/plugins")); err != nil {
			return nil, nil, err
		}
		if err := CopyTree(filepath.Join(root, "variants", arm), filepath.Join(market, "plugin")); err != nil {
			return nil, nil, err
		}
		if _, err := codex([]string{"plugin", "marketplace", "add", market}, ws, env); err != nil {
			return nil, nil, err
		}
		if _, err := codex([]string{"plugin", "add", codexPlugin}, ws, env); err != nil {
			return nil, nil, err
		}
	}
	skills, err := listSkills(ws, env)
	if err != nil {
		return nil, nil, err
	}
	var own []codexSkill
	others, actual = []string{}, []string{}
	for _, s := range skills {
		if s.PluginID == codexPlugin {
			own = append(own, s)
			actual = append(actual, lastPart(s.Name))
		} else {
			others = append(others, s.Name)
		}
	}
	sort.Strings(others)
	sort.Strings(actual)
	expected := []string{}
	if arm != "none" {
		for _, r := range References {
			if arm != "minus-"+r.Skill {
				expected = append(expected, r.Skill)
			}
		}
		sort.Strings(expected)
	}
	if !reflect.DeepEqual(actual, expected) {
		return nil, nil, fmt.Errorf("%s: expected %v, got %v", arm, expected, actual)
	}
	for _, s := range own {
		path := s.Path
		refs := filepath.Join(filepath.Dir(filepath.Dir(filepath.Dir(path))), "references")
		for _, file := range []string{path, filepath.Join(refs, "COMMON_RULES.md"), filepath.Join(refs, referenceOf(lastPart(s.Name)))} {
			if info, err := os.Stat(file); err != nil || !info.Mode().IsRegular() {
				return nil, nil, fmt.Errorf("not found: %s", file)
			}
		}
	}
	if removed, ok := strings.CutPrefix(arm, "minus-"); ok {
		plugin := filepath.Dir(filepath.Dir(filepath.Dir(own[0].Path)))
		if exists(filepath.Join(plugin, "references", referenceOf(removed))) {
			return nil, nil, fmt.Errorf("%s: excluded reference still installed", arm)
		}
	}
	return others, actual, nil
}

func codexArmsCommand() error {
	version, err := exec.Command("codex", "--version").Output()
	if err != nil {
		return err
	}
	fmt.Println(strings.TrimSpace(string(version)))
	root, err := os.MkdirTemp("", "codex-arms-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	arms, err := BuildVariants(filepath.Join(Root, "plugin"), filepath.Join(root, "variants"))
	if err != nil {
		return err
	}
	baseline, _, err := inspectArm(root, "none")
	if err != nil {
		return err
	}
	fmt.Printf("none: 0 harness Skills, %d other Skills\n", len(baseline))
	for _, arm := range arms {
		others, actual, err := inspectArm(root, arm)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(others, baseline) {
			return fmt.Errorf("%s: other Skills changed", arm)
		}
		fmt.Printf("%s: %d harness Skills, expected names and files OK\n", arm, len(actual))
	}
	return nil
}
