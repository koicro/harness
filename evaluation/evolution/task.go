package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/koicro/harness/evaluation/internal/evalutil"
)

// Generator は、依頼 TestStep の移行テストに、依頼 DataStep の版が作るデータを渡すことを表す。
type Generator struct{ TestStep, DataStep int }

// Task は tasks/<name>/ の課題。
type Task struct {
	Name, Root                     string
	Seed, Steps, Hidden, Reference string
	LastStep                       int
	Generators                     []Generator // task.json に書いた順
	Prelude                        string
	Env                            []string // NAME=絶対パス
	ReferenceFeatures              map[int][]string
}

// LoadTask は課題を読む。
func LoadTask(name string) (*Task, error) {
	root := filepath.Join(Here, "tasks", name)
	data, err := os.ReadFile(filepath.Join(root, "task.json"))
	if err != nil {
		return nil, err
	}
	var config struct {
		LastStep          int                 `json:"last_step"`
		Generators        evalutil.OrderedMap `json:"generators"`
		Prelude           *string             `json:"prelude"`
		EnvPaths          map[string]string   `json:"env_paths"`
		ReferenceFeatures map[string][]string `json:"reference_features"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("%s/task.json: %w", name, err)
	}
	t := &Task{
		Name: name, Root: root,
		Seed: filepath.Join(root, "seed"), Steps: filepath.Join(root, "steps"),
		Hidden: filepath.Join(root, "hidden"), Reference: filepath.Join(root, "reference"),
		LastStep: config.LastStep, ReferenceFeatures: map[int][]string{},
	}
	for _, key := range config.Generators.Keys() {
		testStep, err := strconv.Atoi(key)
		if err != nil {
			return nil, err
		}
		var dataStep int
		if err := config.Generators.Decode(key, &dataStep); err != nil {
			return nil, err
		}
		t.Generators = append(t.Generators, Generator{testStep, dataStep})
	}
	if config.Prelude != nil {
		prelude, err := os.ReadFile(filepath.Join(t.Hidden, *config.Prelude))
		if err != nil {
			return nil, err
		}
		t.Prelude = string(prelude)
	}
	names := make([]string, 0, len(config.EnvPaths))
	for k := range config.EnvPaths {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		t.Env = append(t.Env, k+"="+filepath.Join(root, config.EnvPaths[k]))
	}
	for k, v := range config.ReferenceFeatures {
		step, err := strconv.Atoi(k)
		if err != nil {
			return nil, err
		}
		t.ReferenceFeatures[step] = v
	}
	return t, nil
}

// PromptFor は依頼 step の依頼文（共通の前置きと依頼）を返す。
func (t *Task) PromptFor(step int) (string, error) {
	preface, err := os.ReadFile(filepath.Join(t.Steps, "preface.md"))
	if err != nil {
		return "", err
	}
	body, err := os.ReadFile(filepath.Join(t.Steps, fmt.Sprintf("%d.md", step)))
	if err != nil {
		return "", err
	}
	return string(preface) + "\n" + string(body), nil
}

// copySource はクレートを写す。.git と target は写さない。
func copySource(source, target string) error {
	return evalutil.CopyTree(source, target, ".git", "target")
}

// ReferenceVersion は参照実装を、依頼 step までの版として target に作る（既定の feature を切り替える）。
func (t *Task) ReferenceVersion(step int, target string) (string, error) {
	if err := copySource(t.Reference, target); err != nil {
		return "", err
	}
	manifest := filepath.Join(target, "Cargo.toml")
	text, err := os.ReadFile(manifest)
	if err != nil {
		return "", err
	}
	features := t.ReferenceFeatures[step]
	if features == nil {
		features = []string{}
	}
	encoded, err := evalutil.Encode(features)
	if err != nil {
		return "", err
	}
	updated := strings.ReplaceAll(string(text), "[features]\n", "[features]\ndefault = "+string(encoded)+"\n")
	return target, os.WriteFile(manifest, []byte(updated), 0o644)
}

func sameFeatures(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
