mod common;

use common::service;
use social::Error;

#[test]
fn public_posts_are_visible_to_everyone() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    let id = s.post("alice", "hello").unwrap();
    assert_eq!(s.view_post(None, id).unwrap().text, "hello");
    assert_eq!(s.view_post(Some("bob"), id).unwrap().author, "alice");
}

#[test]
fn protected_posts_need_an_accepted_follow() {
    let mut s = service(&[("alice", true), ("bob", false)]);
    let id = s.post("alice", "secret").unwrap();
    assert_eq!(s.view_post(None, id), Err(Error::UnknownPost));
    assert_eq!(s.view_post(Some("bob"), id), Err(Error::UnknownPost));
    s.follow("bob", "alice").unwrap();
    assert_eq!(
        s.view_post(Some("bob"), id),
        Err(Error::UnknownPost),
        "申請中は見えない"
    );
    s.approve("alice", "bob").unwrap();
    assert!(s.view_post(Some("bob"), id).is_ok());
    assert!(s.view_post(Some("alice"), id).is_ok());
}

#[test]
fn deleted_posts_vanish_but_replies_stay() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    let root = s.post("alice", "root").unwrap();
    let reply = s.reply("bob", root, "re").unwrap();
    s.delete("alice", root).unwrap();
    assert_eq!(s.view_post(None, root), Err(Error::UnknownPost));
    assert_eq!(s.view_post(None, reply).unwrap().parent, Some(root));
    assert_eq!(s.reply("bob", root, "again"), Err(Error::UnknownPost));
}

#[test]
fn replies_inherit_the_visibility_of_the_conversation() {
    let mut s = service(&[("alice", true), ("bob", false), ("carol", false)]);
    s.follow("bob", "alice").unwrap();
    s.approve("alice", "bob").unwrap();
    let root = s.post("alice", "members only").unwrap();
    let reply = s.reply("bob", root, "public person replying").unwrap();
    assert_eq!(s.view_post(Some("carol"), reply), Err(Error::UnknownPost));
    assert!(s.view_post(Some("bob"), reply).is_ok());
    assert_eq!(s.profile(Some("carol"), "bob").unwrap(), Vec::<u64>::new());
}

#[test]
fn deleted_ancestors_are_skipped_but_older_ones_still_count() {
    let mut s = service(&[("alice", true), ("bob", false), ("carol", false)]);
    s.follow("bob", "alice").unwrap();
    s.approve("alice", "bob").unwrap();
    let root = s.post("alice", "root").unwrap();
    let middle = s.reply("bob", root, "middle").unwrap();
    let leaf = s.reply("bob", middle, "leaf").unwrap();
    s.delete("bob", middle).unwrap();
    assert_eq!(s.view_post(Some("carol"), leaf), Err(Error::UnknownPost));
    s.delete("alice", root).unwrap();
    assert!(s.view_post(Some("carol"), leaf).is_ok());
}

#[test]
fn replying_to_an_invisible_post_is_unknown_post() {
    let mut s = service(&[("alice", true), ("bob", false)]);
    let id = s.post("alice", "x").unwrap();
    assert_eq!(s.reply("bob", id, "hi"), Err(Error::UnknownPost));
    assert_eq!(
        s.reply("bob", id, ""),
        Err(Error::UnknownPost),
        "対象の誤りが入力の誤りより先"
    );
}

#[test]
fn only_the_author_can_delete() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    let id = s.post("alice", "x").unwrap();
    assert_eq!(s.delete("bob", id), Err(Error::NotAllowed));
    assert_eq!(s.delete("bob", 999), Err(Error::UnknownPost));
    assert_eq!(s.delete("nobody", id), Err(Error::UnknownUser));
}

#[test]
fn replies_list_is_oldest_first_and_filtered() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", true)]);
    let root = s.post("alice", "root").unwrap();
    let r1 = s.reply("bob", root, "one").unwrap();
    let _hidden = s.reply("carol", root, "two").unwrap();
    let r3 = s.reply("alice", root, "three").unwrap();
    assert_eq!(s.replies(None, root).unwrap(), vec![r1, r3]);
    assert_eq!(s.replies(Some("carol"), root).unwrap().len(), 3);
}

#[test]
fn search_matches_whole_words_case_insensitively() {
    let mut s = service(&[("alice", false), ("bob", true)]);
    let a = s.post("alice", "Rust is fun").unwrap();
    let _b = s.post("bob", "rust secrets").unwrap();
    let c = s.post("alice", "RUST again").unwrap();
    let _d = s.post("alice", "rusty").unwrap();
    assert_eq!(s.search(None, "rust").unwrap(), vec![c, a]);
}

#[test]
fn text_rules() {
    let mut s = service(&[("alice", false)]);
    assert_eq!(s.post("alice", "   "), Err(Error::InvalidPost));
    assert!(s.post("alice", &"あ".repeat(280)).is_ok());
    assert_eq!(s.post("alice", &"a".repeat(281)), Err(Error::InvalidPost));
    assert_eq!(s.post("nobody", ""), Err(Error::UnknownUser));
}
