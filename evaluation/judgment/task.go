package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/koicro/harness/evaluation/internal/evalutil"
)

// Reference は参照実装の読み方の1つ。Features は Rust では Cargo の feature、Go ではビルドタグ。
// ExpectedFail は、この読み方で不合格になるはずの隠しテストの接頭辞。
type Reference struct {
	Name         string
	Features     []string `json:"features"`
	ExpectedFail []string `json:"expected_fail"`
}

// Task は tasks/<name>/ の課題。
type Task struct {
	Name, Root, Seed, Hidden, ReferenceDir string
	Language                               string
	Tools                                  []string
	Conditions                             map[string][]string
	References                             []Reference
}

// LoadTask は課題を読む。参照実装の読み方は task.json に書いた順に並べる。
func LoadTask(name string) (*Task, error) {
	root := filepath.Join(Here, "tasks", name)
	data, err := os.ReadFile(filepath.Join(root, "task.json"))
	if err != nil {
		return nil, err
	}
	var config struct {
		Language   string               `json:"language"`
		Tools      []string             `json:"tools"`
		Conditions map[string][]string  `json:"conditions"`
		Hidden     string               `json:"hidden"`
		Reference  *evalutil.OrderedMap `json:"reference"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("%s/task.json: %w", name, err)
	}
	t := &Task{Name: name, Root: root, Seed: filepath.Join(root, "seed"),
		Hidden: filepath.Join(root, "hidden", config.Hidden), ReferenceDir: filepath.Join(root, "reference"),
		Language: config.Language, Tools: config.Tools, Conditions: config.Conditions}
	if t.Language == "" {
		t.Language = "rust"
	}
	if config.Reference != nil {
		for _, key := range config.Reference.Keys() {
			reference := Reference{Name: key}
			if err := config.Reference.Decode(key, &reference); err != nil {
				return nil, fmt.Errorf("%s/task.json reference %s: %w", name, key, err)
			}
			t.References = append(t.References, reference)
		}
	}
	return t, nil
}

// Prompt は条件の依頼文。prompts/ の部品を改行でつなぐ。
func (t *Task) Prompt(condition string) (string, error) {
	parts, ok := t.Conditions[condition]
	if !ok {
		return "", fmt.Errorf("課題 %s に条件 %s はない", t.Name, condition)
	}
	texts := make([]string, len(parts))
	for i, part := range parts {
		text, err := os.ReadFile(filepath.Join(t.Root, "prompts", part))
		if err != nil {
			return "", err
		}
		texts[i] = string(text)
	}
	return strings.Join(texts, "\n"), nil
}

// Digest は課題のファイル（種、依頼文、隠しテスト、参照実装）のハッシュ。実行前に固定した課題で採点したことを示す。
// target と、. で始まる名前の下は含めない。ファイルは、パスを区切りごとに比べた順（Python の pathlib の順）に並べる。
func (t *Task) Digest() (string, error) {
	type file struct {
		rel   string
		parts []string
	}
	var files []file
	err := filepath.WalkDir(t.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(t.Root, path)
		if err != nil || rel == "." {
			return err
		}
		parts := strings.Split(filepath.ToSlash(rel), "/")
		name := parts[len(parts)-1]
		if name == "target" || strings.HasPrefix(name, ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			return err
		}
		files = append(files, file{filepath.ToSlash(rel), parts})
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Slice(files, func(i, j int) bool {
		a, b := files[i].parts, files[j].parts
		for k := 0; k < len(a) && k < len(b); k++ {
			if a[k] != b[k] {
				return a[k] < b[k]
			}
		}
		return len(a) < len(b)
	})
	hasher := sha256.New()
	for _, f := range files {
		content, err := os.ReadFile(filepath.Join(t.Root, f.rel))
		if err != nil {
			return "", err
		}
		hasher.Write([]byte(f.rel))
		hasher.Write([]byte{0})
		hasher.Write(content)
	}
	return hex.EncodeToString(hasher.Sum(nil))[:16], nil
}
