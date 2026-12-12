package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// CriteriaOnly は、詳細設計の手順の節を判断の基準に置き換えた版の名前。
// 材料と置き換えの方針は criteria_only/README.md にある。
const CriteriaOnly = "criteria-only"

// CriteriaDir は criteria-only の版の材料の置き場。
var CriteriaDir = filepath.Join(Here, "criteria_only")

// SectionOverride は、詳細設計の1つの節を置き換える本文。
type SectionOverride struct {
	File           string // 材料のファイル（エラー表示用）
	Reference      string // plugin/references/ の下のファイル名
	Section        string // 置き換える節の見出し（"## " を除く）
	OriginalSHA256 string // 置き換える前の節の SHA-256
	Body           string // 置き換え後の節（見出しを含む）
}

// LoadOverrides は dir の材料（README.md 以外の *.md）を読み、ファイル名の順に返す。
func LoadOverrides(dir string) ([]SectionOverride, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	var overrides []SectionOverride
	for _, path := range paths {
		if filepath.Base(path) == "README.md" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		o, err := parseOverride(string(data))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		o.File = path
		overrides = append(overrides, o)
	}
	return overrides, nil
}

func parseOverride(text string) (SectionOverride, error) {
	var o SectionOverride
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return o, fmt.Errorf("front matter がない")
	}
	header, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return o, fmt.Errorf("front matter が閉じていない")
	}
	for _, line := range strings.Split(header, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			return o, fmt.Errorf("front matter の行が不正: %q", line)
		}
		value = strings.TrimSpace(value)
		switch strings.TrimSpace(key) {
		case "reference":
			o.Reference = value
		case "section":
			o.Section = value
		case "original_sha256":
			o.OriginalSHA256 = value
		default:
			return o, fmt.Errorf("front matter の未知の項目: %q", key)
		}
	}
	if o.Reference == "" || o.Section == "" || o.OriginalSHA256 == "" {
		return o, fmt.Errorf("reference、section、original_sha256 のどれかがない")
	}
	o.Body = strings.TrimLeft(body, "\n")
	if !strings.HasPrefix(o.Body, "## ") {
		return o, fmt.Errorf("本文が \"## \" の見出しで始まっていない")
	}
	if !strings.HasSuffix(o.Body, "\n") {
		o.Body += "\n"
	}
	return o, nil
}

// ReplaceSection は text の "## heading" の節（見出しの行から次の "## " の直前まで）を body に置き換え、
// 置き換える前の節を返す。節の後に続く節があれば、空行を1つ挟む。
func ReplaceSection(text, heading, body string) (string, string, error) {
	lines := strings.SplitAfter(text, "\n")
	start, end := -1, len(lines)
	for i, line := range lines {
		isHeading := strings.HasPrefix(line, "## ")
		if start < 0 {
			if isHeading && strings.TrimSpace(strings.TrimPrefix(line, "## ")) == heading {
				start = i
			}
		} else if isHeading {
			end = i
			break
		}
	}
	if start < 0 {
		return "", "", fmt.Errorf("節「%s」がない", heading)
	}
	original := strings.Join(lines[start:end], "")
	replacement := body
	if end < len(lines) {
		replacement += "\n"
	}
	return strings.Join(lines[:start], "") + replacement + strings.Join(lines[end:], ""), original, nil
}

func sha256Hex(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// ApplyCriteriaOnly は root（プラグインの写し）の詳細設計に、dir の材料で節の置き換えを施す。
// 置き換える前の節が材料を書いた時点から変わっていれば失敗する。
func ApplyCriteriaOnly(root, dir string) error {
	overrides, err := LoadOverrides(dir)
	if err != nil {
		return err
	}
	if len(overrides) == 0 {
		return fmt.Errorf("%s: 材料がない", dir)
	}
	for _, o := range overrides {
		path := filepath.Join(root, "references", o.Reference)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		updated, original, err := ReplaceSection(string(data), o.Section, o.Body)
		if err != nil {
			return fmt.Errorf("%s: %s: %w", o.File, o.Reference, err)
		}
		if actual := sha256Hex(original); actual != o.OriginalSHA256 {
			return fmt.Errorf("%s: %s の節「%s」が材料を書いた時点から変わった。変更を本文に反映し、original_sha256 を %s にする",
				o.File, o.Reference, o.Section, actual)
		}
		if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
			return err
		}
	}
	return nil
}
