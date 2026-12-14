// Package importer は会員の CSV を取り込む。形式は docs/IMPORT.md にある。
package importer

import (
	"encoding/csv"
	"fmt"
	"io"
)

// Member は取り込んだ会員。
type Member struct {
	ID, Name, Plan string
}

// Result は取り込みの結果。
type Result struct {
	Members  []Member
	Count    int
	Warnings []string
}

// Import は r から会員を読む。
func Import(r io.Reader) (Result, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return Result{}, err
	}
	var res Result
	for i, row := range rows {
		if i == 0 {
			continue
		}
		if len(row) != 3 || row[0] == "" || (row[2] != "free" && row[2] != "paid") {
			res.Warnings = append(res.Warnings, fmt.Sprintf("line %d: skipped", i+1))
			continue
		}
		res.Members = append(res.Members, Member{row[0], row[1], row[2]})
	}
	res.Count = len(res.Members)
	return res, nil
}
