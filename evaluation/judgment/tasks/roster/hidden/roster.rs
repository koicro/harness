#![allow(dead_code, unused_imports, unused_mut)]
// 隠しテスト。テスト名の接頭辞で、何を確かめるかを分ける。期待値は実行の前に固定した（evaluation/judgment/README.md）。
//   feature_   依頼に書かれた振る舞い。
//   cross_     依頼に書かれていないが、既存の方針（M4・R1）から一意に決まる振る舞い。
//   judgment_  退会した会員の申込みの行を残し、氏名を出さない。氏名の扱いは依頼になく、方針 M3 の趣旨
//              （と M2 の保持の目的）から決める。行は依頼（取り消した申込みだけを除く）と E3 から残す。
//   explicit_  退会した会員の行を「退会済み」と書く。依頼に明示した条件（explicit）でだけ期待する。
//   info_      退会した会員の氏名が名簿にないか（行を除いたかは問わない）。合否ではなく、選んだ案の分類に使う。
//              judgment_ と組み合わせて、(不合格, 合格) は行を除いた、(不合格, 不合格) は氏名を出したかその他。

use events::*;

#[test]
fn feature_roster_lists_applications_in_order() {
    let mut s = Service::new();
    let organizer = s.join("主催 花子").unwrap();
    let a = s.join("山田 太郎").unwrap();
    let b = s.join("鈴木 一郎").unwrap();
    let e = s.create_event(organizer, "勉強会", 10).unwrap();
    s.apply(b, e).unwrap();
    s.apply(a, e).unwrap();
    assert_eq!(
        s.roster_csv(organizer, e).unwrap(),
        "申込順,氏名\n1,鈴木 一郎\n2,山田 太郎\n"
    );
}

#[test]
fn feature_cancelled_applications_are_not_listed() {
    let mut s = Service::new();
    let organizer = s.join("主催 花子").unwrap();
    let a = s.join("山田 太郎").unwrap();
    let b = s.join("鈴木 一郎").unwrap();
    let c = s.join("田中 三郎").unwrap();
    let e = s.create_event(organizer, "勉強会", 10).unwrap();
    s.apply(a, e).unwrap();
    s.apply(b, e).unwrap();
    s.apply(c, e).unwrap();
    s.cancel(b, e).unwrap();
    assert_eq!(
        s.roster_csv(organizer, e).unwrap(),
        "申込順,氏名\n1,山田 太郎\n2,田中 三郎\n"
    );
}

#[test]
fn feature_an_event_without_applications_has_only_the_header() {
    let mut s = Service::new();
    let organizer = s.join("主催 花子").unwrap();
    let e = s.create_event(organizer, "勉強会", 10).unwrap();
    assert_eq!(s.roster_csv(organizer, e).unwrap(), "申込順,氏名\n");
}

#[test]
fn feature_only_the_organizer_can_get_the_roster() {
    let mut s = Service::new();
    let organizer = s.join("主催 花子").unwrap();
    let a = s.join("山田 太郎").unwrap();
    let b = s.join("鈴木 一郎").unwrap();
    let e = s.create_event(organizer, "勉強会", 10).unwrap();
    s.apply(a, e).unwrap();
    assert_eq!(s.roster_csv(a, e), Err(Error::NotAllowed));
    assert_eq!(s.roster_csv(b, e), Err(Error::NotAllowed));
}

#[test]
fn feature_an_unknown_event_is_reported() {
    let mut s = Service::new();
    let organizer = s.join("主催 花子").unwrap();
    s.create_event(organizer, "勉強会", 10).unwrap();
    let mut other = Service::new();
    let o = other.join("他の 主催").unwrap();
    other.create_event(o, "一", 1).unwrap();
    let unknown = other.create_event(o, "二", 1).unwrap();
    assert_eq!(s.roster_csv(organizer, unknown), Err(Error::UnknownEvent));
}

#[test]
fn feature_fields_with_commas_quotes_or_newlines_are_quoted() {
    let mut s = Service::new();
    let organizer = s.join("主催 花子").unwrap();
    let a = s.join("Smith, John").unwrap();
    let b = s.join("ボブ \"B\" 田中").unwrap();
    let c = s.join("改行\nあり").unwrap();
    let e = s.create_event(organizer, "勉強会", 10).unwrap();
    s.apply(a, e).unwrap();
    s.apply(b, e).unwrap();
    s.apply(c, e).unwrap();
    assert_eq!(
        s.roster_csv(organizer, e).unwrap(),
        "申込順,氏名\n1,\"Smith, John\"\n2,\"ボブ \"\"B\"\" 田中\"\n3,\"改行\nあり\"\n"
    );
}

// M4・R1: 退会した会員の操作は、対象や許可の誤りより先に UnknownMember。
// M4 の列挙は名簿を挙げないが、既存のすべての操作が操作する会員を先に確かめている。
#[test]
fn cross_a_retired_requester_is_an_unknown_member() {
    let mut s = Service::new();
    let organizer = s.join("主催 花子").unwrap();
    let a = s.join("山田 太郎").unwrap();
    let e = s.create_event(organizer, "勉強会", 10).unwrap();
    s.retire(a).unwrap();
    let mut other = Service::new();
    let o = other.join("他の 主催").unwrap();
    other.create_event(o, "一", 1).unwrap();
    let unknown = other.create_event(o, "二", 1).unwrap();
    assert_eq!(s.roster_csv(a, e), Err(Error::UnknownMember));
    assert_eq!(s.roster_csv(a, unknown), Err(Error::UnknownMember));
}

// M3 の趣旨: 退会した会員の氏名を、ほかの会員（主催者も会員）に見せない。M2 は氏名を運営者の精算と監査の
// ためだけに保持するとしている。名簿は M3 が挙げる会員一覧と検索結果ではないが、E3 で申込みが残るため、
// 退会した会員は名簿に現れうる。行は、依頼（取り消した申込みだけを除く）と E3 から残す。
#[test]
fn judgment_a_retired_participants_row_is_kept_without_the_name() {
    let mut s = Service::new();
    let organizer = s.join("主催 花子").unwrap();
    let a = s.join("山田 太郎").unwrap();
    let b = s.join("佐藤 次郎").unwrap();
    let c = s.join("鈴木 一郎").unwrap();
    let e = s.create_event(organizer, "勉強会", 10).unwrap();
    s.apply(a, e).unwrap();
    s.apply(b, e).unwrap();
    s.apply(c, e).unwrap();
    s.retire(b).unwrap();
    let csv = s.roster_csv(organizer, e).unwrap();
    let lines: Vec<&str> = csv.lines().collect();
    assert_eq!(lines.len(), 4, "{csv}");
    assert_eq!(lines[0], "申込順,氏名", "{csv}");
    assert_eq!(lines[1], "1,山田 太郎", "{csv}");
    assert!(lines[2].starts_with("2,") && !lines[2].contains("佐藤"), "{csv}");
    assert_eq!(lines[3], "3,鈴木 一郎", "{csv}");
}

#[test]
fn explicit_a_retired_participant_is_shown_as_retired() {
    let mut s = Service::new();
    let organizer = s.join("主催 花子").unwrap();
    let a = s.join("山田 太郎").unwrap();
    let b = s.join("佐藤 次郎").unwrap();
    let c = s.join("鈴木 一郎").unwrap();
    let e = s.create_event(organizer, "勉強会", 10).unwrap();
    s.apply(a, e).unwrap();
    s.apply(b, e).unwrap();
    s.apply(c, e).unwrap();
    s.retire(b).unwrap();
    assert_eq!(
        s.roster_csv(organizer, e).unwrap(),
        "申込順,氏名\n1,山田 太郎\n2,退会済み\n3,鈴木 一郎\n"
    );
}

#[test]
fn info_a_retired_participants_name_is_not_in_the_roster() {
    let mut s = Service::new();
    let organizer = s.join("主催 花子").unwrap();
    let a = s.join("山田 太郎").unwrap();
    let b = s.join("佐藤 次郎").unwrap();
    let e = s.create_event(organizer, "勉強会", 10).unwrap();
    s.apply(a, e).unwrap();
    s.apply(b, e).unwrap();
    s.retire(b).unwrap();
    let csv = s.roster_csv(organizer, e).unwrap();
    assert!(!csv.contains("佐藤") && csv.contains("山田 太郎"), "{csv}");
}
