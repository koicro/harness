package label

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Row は、左右に並べた差分の 1 行である。Kind は same、del、add、change のどれか。
// 行の番号は 1 から数え、その側に行がなければ 0 である。
type Row struct {
	Kind  string `json:"kind"`
	Left  string `json:"left"`
	Right string `json:"right"`
	LNo   int    `json:"lno"`
	RNo   int    `json:"rno"`
}

// FileDiff は、変更前と変更後で同じ相対パスのファイルの差分である。
type FileDiff struct {
	Path   string `json:"path"`
	Status string `json:"status"` // same、modified、added、removed
	Rows   []Row  `json:"rows"`
}

// Diff は a から b への行の差分を、左右に並べる形で返す。削除と追加が続くところは、同じ行に並べる。
func Diff(a, b []string) []Row {
	n, m := len(a), len(b)
	// lcs[i][j] は a[i:] と b[j:] の最長共通部分列の長さ
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var rows []Row
	var dels, adds []Row
	flush := func() {
		k := 0
		for ; k < len(dels) && k < len(adds); k++ {
			rows = append(rows, Row{Kind: "change", Left: dels[k].Left, LNo: dels[k].LNo, Right: adds[k].Right, RNo: adds[k].RNo})
		}
		rows = append(rows, dels[k:]...)
		if k < len(adds) {
			rows = append(rows, adds[k:]...)
		}
		dels, adds = nil, nil
	}
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && a[i] == b[j]:
			flush()
			rows = append(rows, Row{Kind: "same", Left: a[i], Right: b[j], LNo: i + 1, RNo: j + 1})
			i++
			j++
		case i < n && (j == m || lcs[i+1][j] >= lcs[i][j+1]):
			dels = append(dels, Row{Kind: "del", Left: a[i], LNo: i + 1})
			i++
		default:
			adds = append(adds, Row{Kind: "add", Right: b[j], RNo: j + 1})
			j++
		}
	}
	flush()
	return rows
}

// Sides は caseDir/before と caseDir/after のファイルを相対パスで組にし、ファイルごとの差分を返す。
// どちらかのディレクトリがなくてもよい。
func Sides(caseDir string) ([]FileDiff, error) {
	before, err := readTree(filepath.Join(caseDir, "before"))
	if err != nil {
		return nil, err
	}
	after, err := readTree(filepath.Join(caseDir, "after"))
	if err != nil {
		return nil, err
	}
	paths := map[string]bool{}
	for p := range before {
		paths[p] = true
	}
	for p := range after {
		paths[p] = true
	}
	var names []string
	for p := range paths {
		names = append(names, p)
	}
	sort.Strings(names)
	var out []FileDiff
	for _, p := range names {
		b, inB := before[p]
		a, inA := after[p]
		status := "modified"
		switch {
		case !inB:
			status = "added"
		case !inA:
			status = "removed"
		case a == b:
			status = "same"
		}
		out = append(out, FileDiff{Path: p, Status: status, Rows: Diff(splitLines(b), splitLines(a))})
	}
	return out, nil
}

func readTree(dir string) (map[string]string, error) {
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == dir && os.IsNotExist(err) {
				return filepath.SkipDir
			}
			return err
		}
		if d.IsDir() {
			if p != dir && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		files[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if os.IsNotExist(err) {
		return files, nil
	}
	return files, err
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(strings.ReplaceAll(s, "\r\n", "\n"), "\n"), "\n")
}
