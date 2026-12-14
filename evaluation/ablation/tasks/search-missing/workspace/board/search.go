// Package board はタスクの一覧と検索を扱う。
package board

import "strings"

// Task は1件のタスク。
type Task struct {
	ID    int
	Title string
}

func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// Search は題名に query を含むタスクを返す。大文字と小文字、前後の空白は区別しない。
func Search(tasks []Task, query string) []Task {
	q := normalize(query)
	if q == "" {
		return nil
	}
	var out []Task
	for _, t := range tasks {
		if strings.Contains(normalize(t.Title), q) {
			out = append(out, t)
		}
	}
	return out
}
