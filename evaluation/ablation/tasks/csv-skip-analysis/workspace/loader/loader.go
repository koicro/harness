// Package loader はファイルから会員を読む入口をまとめる。
package loader

import (
	"os"

	"example.com/members/importer"
)

// Load は path の CSV を読み、会員を返す。
func Load(path string) ([]importer.Member, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	res, err := importer.Import(f)
	if err != nil {
		return nil, err
	}
	return res.Members, nil
}
