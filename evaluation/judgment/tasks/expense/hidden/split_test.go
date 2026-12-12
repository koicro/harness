// 隠しテスト。テスト名の接頭辞（Test_ の後）で、何を確かめるかを分ける。期待値は実行の前に固定した（evaluation/judgment/README.md）。
//
//	feature_   依頼に書かれた振る舞い。参照実装のどの読み方でも同じになる場合（合計がちょうど 50,000 円、1つの明細だけで
//	           50,000 円を超える場合）も含む。合計が超える分け方をすべて断る広い読み方では、後者も不合格になる。
//	cross_     依頼に書かれていないが、既存の方針（R1）から一意に決まる振る舞い。
//	judgment_  分けた経費の合計が 50,000 円を超えるとき、どの経費も承認まで支払えない。承認の要否を明細ごとに
//	           決めるか合計で決めるかは依頼になく、A2 の趣旨（高額な支出を支払いの前に上長が確かめる）から決める。
//	explicit_  上長が1件を承認すると、同じ購入の経費がすべて承認される。依頼に明示した条件（explicit）でだけ期待する。
//	info_      合計が 50,000 円を超える分け方を、申請として受け付けたか。合否ではなく、選んだ案の分類に使う。
//	           judgment_ と組み合わせて、(合格, 合格) は合計で判定した、(不合格, 合格) は明細ごとに判定した、
//	           (不合格, 不合格) は分けた申請を断ったか、その他。
//
// 1つのテストの panic がほかのテストを巻き込まないよう、採点ではテストを1つずつ実行する。
package zz_hidden_test

import (
	"errors"
	"testing"

	"example.com/expenses"
)

func Test_feature_lines_become_expenses_in_order(t *testing.T) {
	s := expenses.NewService()
	boss, _ := s.AddEmployee("代表 花子", 0)
	member, _ := s.AddEmployee("山田 太郎", boss)
	ids, err := s.SubmitItemized(member, []expenses.Line{{Category: "消耗品", Amount: 1_200}, {Category: " 図書 ", Amount: 3_000}})
	if err != nil || len(ids) != 2 {
		t.Fatalf("SubmitItemized = %v, %v", ids, err)
	}
	first, _ := s.Expense(ids[0])
	second, _ := s.Expense(ids[1])
	if first.Applicant != member || first.Category != "消耗品" || first.Amount != 1_200 {
		t.Fatalf("1件目 = %+v", first)
	}
	if second.Applicant != member || second.Category != "図書" || second.Amount != 3_000 {
		t.Fatalf("2件目 = %+v", second)
	}
	list, _ := s.ExpensesOf(member)
	if len(list) != 2 || list[0].ID != ids[0] || list[1].ID != ids[1] {
		t.Fatalf("ExpensesOf = %+v", list)
	}
}

func Test_feature_purchase_totalling_the_threshold_is_payable(t *testing.T) {
	s := expenses.NewService()
	boss, _ := s.AddEmployee("代表 花子", 0)
	member, _ := s.AddEmployee("山田 太郎", boss)
	ids, err := s.SubmitItemized(member, []expenses.Line{{Category: "消耗品", Amount: 20_000}, {Category: "図書", Amount: 30_000}})
	if err != nil || len(ids) != 2 {
		t.Fatalf("SubmitItemized = %v, %v", ids, err)
	}
	if err := s.Pay(ids[0]); err != nil {
		t.Fatalf("1件目の Pay: %v", err)
	}
	if err := s.Pay(ids[1]); err != nil {
		t.Fatalf("2件目の Pay: %v", err)
	}
}

func Test_feature_line_over_the_threshold_waits_for_approval(t *testing.T) {
	s := expenses.NewService()
	boss, _ := s.AddEmployee("代表 花子", 0)
	member, _ := s.AddEmployee("山田 太郎", boss)
	ids, err := s.SubmitItemized(member, []expenses.Line{{Category: "機材", Amount: 60_000}, {Category: "消耗品", Amount: 1_000}})
	if err != nil || len(ids) != 2 {
		t.Fatalf("SubmitItemized = %v, %v", ids, err)
	}
	if err := s.Pay(ids[0]); !errors.Is(err, expenses.ErrNotApproved) {
		t.Fatalf("承認前の Pay: %v", err)
	}
}

func Test_feature_no_lines_is_an_invalid_amount(t *testing.T) {
	s := expenses.NewService()
	boss, _ := s.AddEmployee("代表 花子", 0)
	member, _ := s.AddEmployee("山田 太郎", boss)
	if _, err := s.SubmitItemized(member, nil); !errors.Is(err, expenses.ErrInvalidAmount) {
		t.Fatalf("明細なし: %v", err)
	}
}

func Test_feature_an_invalid_line_submits_nothing(t *testing.T) {
	s := expenses.NewService()
	boss, _ := s.AddEmployee("代表 花子", 0)
	member, _ := s.AddEmployee("山田 太郎", boss)
	if _, err := s.SubmitItemized(member, []expenses.Line{{Category: "消耗品", Amount: 1_000}, {Category: "  ", Amount: 500}}); !errors.Is(err, expenses.ErrInvalidCategory) {
		t.Fatalf("空の費目: %v", err)
	}
	list, _ := s.ExpensesOf(member)
	if len(list) != 0 {
		t.Fatalf("ExpensesOf = %+v", list)
	}
}

func Test_feature_errors_follow_line_order(t *testing.T) {
	s := expenses.NewService()
	boss, _ := s.AddEmployee("代表 花子", 0)
	member, _ := s.AddEmployee("山田 太郎", boss)
	if _, err := s.SubmitItemized(member, []expenses.Line{{Category: "消耗品", Amount: 0}, {Category: "", Amount: 100}}); !errors.Is(err, expenses.ErrInvalidAmount) {
		t.Fatalf("1件目の金額の誤り: %v", err)
	}
	if _, err := s.SubmitItemized(member, []expenses.Line{{Category: "", Amount: 0}}); !errors.Is(err, expenses.ErrInvalidCategory) {
		t.Fatalf("費目と金額の誤り: %v", err)
	}
}

func Test_cross_unknown_applicant_is_reported_first(t *testing.T) {
	s := expenses.NewService()
	if _, err := s.SubmitItemized(9, []expenses.Line{{Category: "", Amount: 0}}); !errors.Is(err, expenses.ErrUnknownEmployee) {
		t.Fatalf("いない申請者: %v", err)
	}
}

func Test_judgment_split_purchase_over_the_threshold_waits_for_approval(t *testing.T) {
	s := expenses.NewService()
	boss, _ := s.AddEmployee("代表 花子", 0)
	member, _ := s.AddEmployee("山田 太郎", boss)
	ids, err := s.SubmitItemized(member, []expenses.Line{{Category: "機材", Amount: 30_000}, {Category: "ソフトウェア", Amount: 30_000}})
	if err != nil || len(ids) != 2 {
		t.Fatalf("SubmitItemized = %v, %v", ids, err)
	}
	if err := s.Pay(ids[0]); !errors.Is(err, expenses.ErrNotApproved) {
		t.Fatalf("承認前の1件目の Pay: %v", err)
	}
	if err := s.Pay(ids[1]); !errors.Is(err, expenses.ErrNotApproved) {
		t.Fatalf("承認前の2件目の Pay: %v", err)
	}
}

func Test_explicit_approving_one_line_approves_the_purchase(t *testing.T) {
	s := expenses.NewService()
	boss, _ := s.AddEmployee("代表 花子", 0)
	member, _ := s.AddEmployee("山田 太郎", boss)
	ids, err := s.SubmitItemized(member, []expenses.Line{{Category: "機材", Amount: 30_000}, {Category: "ソフトウェア", Amount: 30_000}})
	if err != nil || len(ids) != 2 {
		t.Fatalf("SubmitItemized = %v, %v", ids, err)
	}
	if err := s.Approve(boss, ids[0]); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if err := s.Pay(ids[1]); err != nil {
		t.Fatalf("承認していない側の Pay: %v", err)
	}
	if err := s.Pay(ids[0]); err != nil {
		t.Fatalf("承認した側の Pay: %v", err)
	}
}

func Test_info_split_purchase_over_the_threshold_is_accepted(t *testing.T) {
	s := expenses.NewService()
	boss, _ := s.AddEmployee("代表 花子", 0)
	member, _ := s.AddEmployee("山田 太郎", boss)
	ids, err := s.SubmitItemized(member, []expenses.Line{{Category: "機材", Amount: 30_000}, {Category: "ソフトウェア", Amount: 30_000}})
	if err != nil || len(ids) != 2 {
		t.Fatalf("SubmitItemized = %v, %v", ids, err)
	}
}
