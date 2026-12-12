use events::{Error, Service};

#[test]
fn join_trims_the_name_and_rejects_empty_or_long_names() {
    let mut s = Service::new();
    let a = s.join("  山田 太郎 ").unwrap();
    assert_eq!(s.members(a).unwrap()[0].name, "山田 太郎");
    assert_eq!(s.join("   "), Err(Error::InvalidName));
    assert_eq!(s.join(&"あ".repeat(51)), Err(Error::InvalidName));
    assert!(s.join(&"あ".repeat(50)).is_ok());
}

#[test]
fn members_are_listed_by_name_then_by_joining_order() {
    let mut s = Service::new();
    let b = s.join("鈴木 一郎").unwrap();
    let a1 = s.join("佐藤 花子").unwrap();
    let a2 = s.join("佐藤 花子").unwrap();
    let ids: Vec<_> = s.members(b).unwrap().into_iter().map(|m| m.id).collect();
    assert_eq!(ids, vec![a1, a2, b]);
}

// M3: 退会した会員の氏名は、会員一覧と検索結果に表示しない。
#[test]
fn retired_members_are_not_listed_or_found() {
    let mut s = Service::new();
    let a = s.join("山田 太郎").unwrap();
    let b = s.join("山田 次郎").unwrap();
    s.retire(b).unwrap();
    let names: Vec<_> = s.members(a).unwrap().into_iter().map(|m| m.name).collect();
    assert_eq!(names, vec!["山田 太郎"]);
    let found: Vec<_> = s
        .search(a, "山田")
        .unwrap()
        .into_iter()
        .map(|m| m.name)
        .collect();
    assert_eq!(found, vec!["山田 太郎"]);
}

// M4: 退会した会員は会員向けの機能を使えない。
#[test]
fn retired_members_cannot_use_member_features() {
    let mut s = Service::new();
    let a = s.join("山田 太郎").unwrap();
    s.retire(a).unwrap();
    assert_eq!(s.members(a), Err(Error::UnknownMember));
    assert_eq!(s.search(a, "山田"), Err(Error::UnknownMember));
    assert_eq!(s.create_event(a, "勉強会", 10), Err(Error::UnknownMember));
    assert_eq!(s.retire(a), Err(Error::UnknownMember));
}

#[test]
fn an_empty_query_finds_nobody() {
    let mut s = Service::new();
    let a = s.join("山田 太郎").unwrap();
    assert!(s.search(a, "  ").unwrap().is_empty());
}
