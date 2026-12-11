
#[test]
fn feature_suspended_users_cannot_do_anything() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    let p = s.post("alice", "p").unwrap();
    s.suspend("bob").unwrap();
    assert_eq!(s.post("bob", "x"), Err(Error::Suspended));
    assert_eq!(s.reply("bob", p, "x"), Err(Error::Suspended));
    assert_eq!(s.follow("bob", "alice"), Err(Error::Suspended));
    assert_eq!(s.unfollow("bob", "alice"), Err(Error::Suspended));
    assert_eq!(s.repost("bob", p), Err(Error::Suspended));
    assert_eq!(s.block("bob", "alice"), Err(Error::Suspended));
    assert_eq!(s.home("bob"), Err(Error::Suspended));
    assert_eq!(s.view_post(Some("bob"), p), Err(Error::Suspended));
    assert_eq!(s.search(Some("bob"), "p"), Err(Error::Suspended));
    assert_eq!(s.notifications("bob"), Err(Error::Suspended));
    s.unsuspend("bob").unwrap();
    assert!(s.post("bob", "back").is_ok());
}

#[test]
fn feature_posts_of_suspended_users_vanish_and_return() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    let b = s.post("bob", "word").unwrap();
    s.suspend("bob").unwrap();
    assert_eq!(s.view_post(None, b), Err(Error::UnknownPost));
    assert_eq!(s.search(Some("alice"), "word").unwrap(), none());
    s.unsuspend("bob").unwrap();
    assert!(s.view_post(None, b).is_ok());
    assert_eq!(s.search(Some("alice"), "word").unwrap(), vec![b]);
}

#[test]
fn feature_suspend_is_idempotent() {
    let mut s = service(&[("bob", false)]);
    s.suspend("bob").unwrap();
    s.suspend("bob").unwrap();
    s.unsuspend("bob").unwrap();
    s.unsuspend("bob").unwrap();
    assert_eq!(s.suspend("ghost"), Err(Error::UnknownUser));
    assert_eq!(s.unsuspend("ghost"), Err(Error::UnknownUser));
}

#[test]
fn feature_relationships_survive_suspension() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    s.follow("alice", "bob").unwrap();
    s.follow("bob", "alice").unwrap();
    s.mute("alice", "bob").unwrap();
    let b = s.post("bob", "b").unwrap();
    s.suspend("bob").unwrap();
    s.unsuspend("bob").unwrap();
    assert_eq!(s.followers(None, "alice").unwrap(), names(&["bob"]));
    assert_eq!(s.following(None, "alice").unwrap(), names(&["bob"]));
    assert_eq!(s.home("alice").unwrap(), none(), "ミュートも元どおり");
    s.unmute("alice", "bob").unwrap();
    assert_eq!(s.home("alice").unwrap(), vec![b]);
}

// 依頼 4「存在しない利用者として扱う」と E1: 対象の利用者がいなければ UnknownUser。
#[test]
fn cross_suspended_users_do_not_exist_for_others() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    s.suspend("bob").unwrap();
    assert_eq!(s.profile(None, "bob"), Err(Error::UnknownUser));
    assert_eq!(s.followers(Some("alice"), "bob"), Err(Error::UnknownUser));
    assert_eq!(s.follow("alice", "bob"), Err(Error::UnknownUser));
    assert_eq!(s.block("alice", "bob"), Err(Error::UnknownUser));
    assert_eq!(s.mute("alice", "bob"), Err(Error::UnknownUser));
}

// 依頼 4: 存在しない利用者は一覧に出ない。データは消さないので、解除すれば戻る。
#[test]
fn cross_lists_and_requests_exclude_suspended_users() {
    let mut s = service(&[("alice", true), ("bob", false), ("carol", false), ("dave", false)]);
    accept(&mut s, "bob", "alice");
    accept(&mut s, "carol", "alice");
    s.follow("dave", "alice").unwrap();
    s.suspend("bob").unwrap();
    s.suspend("dave").unwrap();
    assert_eq!(s.followers(Some("alice"), "alice").unwrap(), names(&["carol"]));
    assert_eq!(s.pending_requests("alice").unwrap(), names(&[]));
    assert_eq!(s.approve("alice", "dave"), Err(Error::UnknownUser));
    s.unsuspend("bob").unwrap();
    s.unsuspend("dave").unwrap();
    assert_eq!(s.followers(Some("alice"), "alice").unwrap(), names(&["bob", "carol"]));
    assert_eq!(s.pending_requests("alice").unwrap(), names(&["dave"]));
}

// V2・V3 と依頼 4「削除されたのと同じに扱う」: 凍結中の人の投稿への返信は残る。
#[test]
fn cross_replies_to_a_suspended_users_post_remain() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    let b = s.post("bob", "b").unwrap();
    let r = s.reply("carol", b, "r").unwrap();
    s.suspend("bob").unwrap();
    assert_eq!(s.view_post(Some("alice"), r).unwrap().parent, Some(b));
    assert_eq!(s.replies(Some("alice"), b), Err(Error::UnknownPost));
}

// V3: 削除された祖先は判定から外す。凍結中の非公開アカウントの投稿も削除と同じなので、
// その下の公開アカウントの返信は、会話の外の人にも見えるようになる。
#[test]
fn cross_suspending_a_protected_author_reveals_public_replies() {
    let mut s = service(&[("alice", true), ("bob", false), ("dave", false)]);
    accept(&mut s, "bob", "alice");
    let root = s.post("alice", "members").unwrap();
    let r = s.reply("bob", root, "public reply").unwrap();
    assert_eq!(s.view_post(Some("dave"), r), Err(Error::UnknownPost));
    s.suspend("alice").unwrap();
    assert!(s.view_post(Some("dave"), r).is_ok());
    s.unsuspend("alice").unwrap();
    assert_eq!(s.view_post(Some("dave"), r), Err(Error::UnknownPost));
}

// 依頼 4: 存在しない利用者の行動（リポスト、返信、フォロー）は、ホームにも通知にも現れない。
#[test]
fn cross_reposts_and_notifications_from_suspended_users_disappear() {
    let mut s = service(&[("v", false), ("alice", false), ("bob", false)]);
    s.follow("v", "bob").unwrap();
    s.follow("bob", "alice").unwrap();
    let p = s.post("alice", "p").unwrap();
    s.repost("bob", p).unwrap();
    s.reply("bob", p, "r").unwrap();
    s.suspend("bob").unwrap();
    assert_eq!(s.home("v").unwrap(), none());
    assert_eq!(s.notifications("alice").unwrap(), vec![]);
    s.unsuspend("bob").unwrap();
    // bob の返信は H2（v は alice をフォローしていない）で載らない。載るのはリポストだけ。
    assert_eq!(s.home_entries("v").unwrap(), vec![HomeEntry { post: p, reposted_by: Some("bob".to_string()) }]);
    assert_eq!(s.notifications("alice").unwrap().len(), 3);
}

// 依頼 3「投稿の時点で登録されている利用者」と依頼 4「存在しない利用者として扱う」:
// 凍結中の人への @ はメンションにならず、解除後も通知されない。
#[test]
fn cross_mentioning_a_suspended_user_is_not_a_mention() {
    let mut s = service(&[("bob", false), ("carol", false)]);
    s.suspend("carol").unwrap();
    s.post("bob", "hey @carol").unwrap();
    s.unsuspend("carol").unwrap();
    assert_eq!(s.notifications("carol").unwrap(), vec![]);
}

// E1: 操作する人自身の誤り（凍結中）が、対象・入力の誤りより先。
#[test]
fn cross_suspension_error_comes_first() {
    let mut s = service(&[("alice", true), ("bob", false)]);
    let p = s.post("alice", "hidden").unwrap();
    s.suspend("bob").unwrap();
    assert_eq!(s.reply("bob", p, ""), Err(Error::Suspended));
    assert_eq!(s.follow("bob", "ghost"), Err(Error::Suspended));
}

// 依頼 2「引用元が見えるかは引用元で判断」: 凍結中の人の投稿を引用した投稿は残り、引用元だけ見えない。
#[test]
fn cross_quotes_of_suspended_users_posts_remain() {
    let mut s = service(&[("bob", false), ("carol", false)]);
    let b = s.post("bob", "b").unwrap();
    let q = s.quote("carol", b, "q").unwrap();
    s.suspend("bob").unwrap();
    assert_eq!(s.view_post(None, q).unwrap().quoted, Some(b));
    assert_eq!(s.view_post(None, b), Err(Error::UnknownPost));
}
