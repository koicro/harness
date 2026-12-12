package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Edit は変異体がファイルに加える置き換え1つ。
type Edit struct{ File, Old, New string }

// Mutant は変異体。Step は検出すべき依頼。
type Mutant struct {
	Name  string
	Step  int
	Edits []Edit
}

func mutantsCommand(argv []string) (bool, error) {
	if len(argv) != 2 {
		return false, errors.New("usage: mutants <課題> <作業用ディレクトリ（リポジトリの外に置く）>")
	}
	survivors, err := RunMutants(argv[0], argv[1])
	return survivors > 0, err
}

// RunMutants は課題の変異体をすべて採点し、検出されなかった数を返す。
func RunMutants(name, work string) (int, error) {
	t, err := LoadTask(name)
	if err != nil {
		return 0, err
	}
	mutants, ok := Mutants[t.Name]
	if !ok {
		return 0, fmt.Errorf("no mutants for %s", t.Name)
	}
	os.RemoveAll(work)
	if err := os.MkdirAll(work, 0o755); err != nil {
		return 0, err
	}
	survivors := 0
	for _, m := range mutants {
		versions := map[int]string{}
		for k := 1; k <= t.LastStep; k++ {
			crate, err := t.ReferenceVersion(k, filepath.Join(work, m.Name, fmt.Sprintf("ref%d", k)))
			if err != nil {
				return survivors, err
			}
			for _, e := range m.Edits {
				path := filepath.Join(crate, e.File)
				text, err := os.ReadFile(path)
				if err != nil {
					return survivors, err
				}
				if !strings.Contains(string(text), e.Old) {
					return survivors, fmt.Errorf("%s: %q not found in %s", m.Name, e.Old, e.File)
				}
				if err := os.WriteFile(path, []byte(strings.ReplaceAll(string(text), e.Old, e.New)), 0o644); err != nil {
					return survivors, err
				}
			}
			versions[k] = crate
		}
		checks, err := Grade(t, versions, t.LastStep, filepath.Join(work, m.Name, "grade"))
		if err != nil {
			return survivors, err
		}
		var target *GradeCheck
		for i := range checks {
			if checks[i].Name == fmt.Sprintf("hidden_step%d", m.Step) {
				target = &checks[i]
			}
		}
		if target == nil {
			return survivors, fmt.Errorf("%s: no hidden_step%d", m.Name, m.Step)
		}
		state := "killed"
		if target.Pass {
			state = "SURVIVED"
			survivors++
		}
		marks := make([]string, len(checks))
		for i, c := range checks {
			mark := "x"
			if c.Pass {
				mark = "o"
			}
			marks[i] = c.Name + "=" + mark
		}
		fmt.Printf("%-32s %s %s by: %s\n", m.Name, state, strings.Join(marks, " "), strings.Join(target.FailedTests, ","))
	}
	fmt.Println("survivors:", survivors)
	return survivors, nil
}
