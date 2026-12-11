mod common;

use common::service;
use social::{Error, FollowStatus, Service};

#[test]
fn names_are_validated() {
    let mut s = Service::new();
    assert_eq!(s.register("Alice", false), Err(Error::InvalidName));
    assert_eq!(s.register("", false), Err(Error::InvalidName));
    assert_eq!(
        s.register("a_very_long_name_x", false),
        Err(Error::InvalidName)
    );
    s.register("alice_1", false).unwrap();
    assert_eq!(s.register("alice_1", true), Err(Error::DuplicateUser));
}

#[test]
fn following_a_public_account_is_immediate_and_idempotent() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    assert_eq!(s.follow("bob", "alice"), Ok(FollowStatus::Following));
    assert_eq!(s.follow("bob", "alice"), Ok(FollowStatus::Following));
    assert_eq!(s.followers(None, "alice").unwrap(), vec!["bob"]);
    assert_eq!(s.following(None, "bob").unwrap(), vec!["alice"]);
    assert_eq!(s.follow("bob", "bob"), Err(Error::NotAllowed));
    assert_eq!(s.follow("bob", "ghost"), Err(Error::UnknownUser));
}

#[test]
fn requests_to_protected_accounts() {
    let mut s = service(&[("alice", true), ("bob", false), ("carol", false)]);
    assert_eq!(s.follow("bob", "alice"), Ok(FollowStatus::Requested));
    assert_eq!(s.follow("bob", "alice"), Ok(FollowStatus::Requested));
    s.follow("carol", "alice").unwrap();
    assert_eq!(s.pending_requests("alice").unwrap(), vec!["bob", "carol"]);
    s.reject("alice", "carol").unwrap();
    assert_eq!(s.reject("alice", "carol"), Err(Error::NoRequest));
    s.approve("alice", "bob").unwrap();
    assert_eq!(s.pending_requests("alice").unwrap(), Vec::<String>::new());
    assert_eq!(s.follow("bob", "alice"), Ok(FollowStatus::Following));
}

#[test]
fn unfollow_withdraws_a_request() {
    let mut s = service(&[("alice", true), ("bob", false)]);
    s.follow("bob", "alice").unwrap();
    s.unfollow("bob", "alice").unwrap();
    assert_eq!(s.pending_requests("alice").unwrap(), Vec::<String>::new());
    s.unfollow("bob", "alice").unwrap();
}

#[test]
fn going_public_accepts_pending_requests() {
    let mut s = service(&[("alice", true), ("bob", false), ("carol", false)]);
    s.follow("carol", "alice").unwrap();
    s.follow("bob", "alice").unwrap();
    s.set_protected("alice", false).unwrap();
    assert_eq!(s.followers(None, "alice").unwrap(), vec!["bob", "carol"]);
    s.set_protected("alice", true).unwrap();
    assert_eq!(
        s.followers(Some("bob"), "alice").unwrap(),
        vec!["bob", "carol"]
    );
}

#[test]
fn connection_lists_of_protected_accounts() {
    let s = service(&[("alice", true), ("bob", false)]);
    assert_eq!(s.followers(Some("bob"), "alice"), Err(Error::NotAllowed));
    assert_eq!(s.following(None, "alice"), Err(Error::NotAllowed));
    assert!(s.followers(Some("alice"), "alice").is_ok());
    assert_eq!(
        s.followers(Some("ghost"), "nobody"),
        Err(Error::UnknownUser)
    );
}

#[test]
fn home_shows_own_and_followed_posts() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    s.follow("bob", "alice").unwrap();
    let a = s.post("alice", "a").unwrap();
    let _c = s.post("carol", "c").unwrap();
    let b = s.post("bob", "b").unwrap();
    assert_eq!(s.home("bob").unwrap(), vec![b, a]);
}

#[test]
fn home_hides_conversations_with_strangers() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    s.follow("bob", "alice").unwrap();
    let c = s.post("carol", "c").unwrap();
    let to_stranger = s.reply("alice", c, "hi carol").unwrap();
    let a = s.post("alice", "a").unwrap();
    let to_friend = s.reply("alice", a, "self thread").unwrap();
    assert_eq!(s.home("bob").unwrap(), vec![to_friend, a]);
    s.delete("carol", c).unwrap();
    assert_eq!(s.home("bob").unwrap(), vec![to_friend, a, to_stranger]);
}

#[test]
fn profile_lists_visible_posts_newest_first() {
    let mut s = service(&[("alice", true), ("bob", false)]);
    let one = s.post("alice", "1").unwrap();
    let two = s.post("alice", "2").unwrap();
    assert_eq!(s.profile(None, "alice").unwrap(), Vec::<u64>::new());
    assert_eq!(s.profile(Some("alice"), "alice").unwrap(), vec![two, one]);
    assert_eq!(s.profile(None, "ghost"), Err(Error::UnknownUser));
}
