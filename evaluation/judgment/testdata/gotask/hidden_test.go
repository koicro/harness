package zz_hidden

import (
	"testing"

	"example.com/fixture"
)

func Test_feature_double(t *testing.T) {
	if fixture.Double(3) != 6 {
		t.Fatal("Double(3)")
	}
}

func Test_judgment_half(t *testing.T) {
	if !fixture.Half {
		t.Fatal("ビルドタグ half で作っていない")
	}
}

// panic でテストの実行ファイルが止まっても、ほかのテストを採点できることを確かめる。
func Test_cross_panic(t *testing.T) {
	var counts map[string]int
	counts["x"]++
}

func Test_info_after_panic(t *testing.T) {}

// 名前が Test_ で始まらない関数は採点しない。
func TestNotGraded(t *testing.T) {}
