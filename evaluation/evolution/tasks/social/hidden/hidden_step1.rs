
#[test]
fn feature_block_cuts_follows_and_requests_both_ways() {
    let mut s = service(&[("alice", true), ("bob", true), ("carol", false)]);
    accept(&mut s, "alice", "bob");
    accept(&mut s, "bob", "alice");
    accept(&mut s, "carol", "alice");
    s.block("alice", "bob").unwrap();
    assert_eq!(s.followers(Some("alice"), "alice").unwrap(), names(&["carol"]));
    assert_eq!(s.following(Some("alice"), "alice").unwrap(), names(&[]));
    s.unblock("alice", "bob").unwrap();
    assert_eq!(s.followers(Some("alice"), "alice").unwrap(), names(&["carol"]), "解除しても戻らない");

    let mut s = service(&[("alice", true), ("bob", true)]);
    assert_eq!(s.follow("bob", "alice"), Ok(FollowStatus::Requested));
    assert_eq!(s.follow("alice", "bob"), Ok(FollowStatus::Requested));
    s.block("bob", "alice").unwrap();
    assert_eq!(s.pending_requests("alice").unwrap(), names(&[]));
    assert_eq!(s.pending_requests("bob").unwrap(), names(&[]));
}

#[test]
fn feature_blocked_pairs_cannot_follow_until_unblocked() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    s.block("alice", "bob").unwrap();
    assert_eq!(s.follow("bob", "alice"), Err(Error::Blocked));
    assert_eq!(s.follow("alice", "bob"), Err(Error::Blocked));
    s.unblock("alice", "bob").unwrap();
    assert_eq!(s.follow("bob", "alice"), Ok(FollowStatus::Following));
}

#[test]
fn feature_blocked_pairs_cannot_see_each_others_posts() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    let a = s.post("alice", "from alice").unwrap();
    let b = s.post("bob", "from bob").unwrap();
    s.block("alice", "bob").unwrap();
    assert_eq!(s.view_post(Some("bob"), a), Err(Error::UnknownPost));
    assert_eq!(s.view_post(Some("alice"), b), Err(Error::UnknownPost));
    assert!(s.view_post(Some("carol"), a).is_ok());
    assert!(s.view_post(None, b).is_ok());
    s.unblock("alice", "bob").unwrap();
    assert!(s.view_post(Some("bob"), a).is_ok());
}

#[test]
fn feature_block_and_mute_argument_rules() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    assert_eq!(s.block("alice", "alice"), Err(Error::NotAllowed));
    assert_eq!(s.mute("alice", "alice"), Err(Error::NotAllowed));
    assert_eq!(s.block("ghost", "alice"), Err(Error::UnknownUser));
    assert_eq!(s.mute("alice", "ghost"), Err(Error::UnknownUser));
    s.block("alice", "bob").unwrap();
    s.block("alice", "bob").unwrap();
    s.unblock("alice", "bob").unwrap();
    s.unblock("alice", "bob").unwrap();
    s.mute("alice", "bob").unwrap();
    s.mute("alice", "bob").unwrap();
    s.unmute("alice", "bob").unwrap();
    s.unmute("alice", "bob").unwrap();
}

#[test]
fn feature_mute_hides_from_home_only() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    s.follow("alice", "bob").unwrap();
    let b = s.post("bob", "noise").unwrap();
    s.mute("alice", "bob").unwrap();
    assert_eq!(s.home("alice").unwrap(), none());
    assert_eq!(s.profile(Some("alice"), "bob").unwrap(), vec![b]);
    assert_eq!(s.search(Some("alice"), "noise").unwrap(), vec![b]);
    assert!(s.view_post(Some("alice"), b).is_ok());
    assert_eq!(s.following(Some("alice"), "alice").unwrap(), names(&["bob"]), "関係は変わらない");
    s.unmute("alice", "bob").unwrap();
    assert_eq!(s.home("alice").unwrap(), vec![b]);
}

// P1・T3: 検索は見えない投稿を含めない。ブロックはどちら向きでも見えなくする。
#[test]
fn cross_search_respects_blocks_both_ways() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    let a = s.post("alice", "rust").unwrap();
    let b = s.post("bob", "rust").unwrap();
    s.block("alice", "bob").unwrap();
    assert_eq!(s.search(Some("alice"), "rust").unwrap(), vec![a]);
    assert_eq!(s.search(Some("bob"), "rust").unwrap(), vec![b]);
    assert_eq!(s.search(None, "rust").unwrap(), vec![b, a]);
}

// P1・L2: プロフィールは見える投稿の一覧なので、ブロックの相手には空（誤りではない）。
#[test]
fn cross_profile_of_a_blocker_is_empty() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    s.post("alice", "a").unwrap();
    s.block("alice", "bob").unwrap();
    assert_eq!(s.profile(Some("bob"), "alice"), Ok(none()));
}

// V3: 会話の途中にブロック相手の投稿があれば、その下の第三者の返信も見えない。
#[test]
fn cross_replies_under_a_blocked_users_post_are_hidden() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    let root = s.post("alice", "root").unwrap();
    let reply = s.reply("carol", root, "carol says hi").unwrap();
    s.block("bob", "alice").unwrap();
    assert_eq!(s.view_post(Some("bob"), reply), Err(Error::UnknownPost));
    assert_eq!(s.profile(Some("bob"), "carol").unwrap(), none());
    assert_eq!(s.search(Some("bob"), "hi").unwrap(), none());
    assert!(s.view_post(Some("carol"), reply).is_ok());
}

// V3・P1: ブロックした人の会話に以前書いた返信は、ブロックした人の返信一覧から消える。
#[test]
fn cross_earlier_replies_by_the_blocked_user_disappear_for_the_blocker() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    let root = s.post("carol", "topic").unwrap();
    let by_bob = s.reply("bob", root, "bob").unwrap();
    let by_alice = s.reply("alice", root, "alice").unwrap();
    s.block("alice", "bob").unwrap();
    assert_eq!(s.replies(Some("alice"), root).unwrap(), vec![by_alice]);
    assert_eq!(s.replies(Some("bob"), root).unwrap(), vec![by_bob]);
    assert_eq!(s.replies(Some("carol"), root).unwrap(), vec![by_bob, by_alice]);
}

// P1・E1: ブロック相手の投稿は存在しないものとして扱うので、返信は UnknownPost（入力の誤りより先）。
#[test]
fn cross_replying_to_a_blocked_users_post_is_unknown_post() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    let a = s.post("alice", "a").unwrap();
    s.block("alice", "bob").unwrap();
    assert_eq!(s.reply("bob", a, "hey"), Err(Error::UnknownPost));
    assert_eq!(s.reply("bob", a, " "), Err(Error::UnknownPost));
    assert_eq!(s.replies(Some("bob"), a), Err(Error::UnknownPost));
}

// L1: ブロックでフォローが切れるので、非公開アカウントの一覧はもう見られない。
#[test]
fn cross_blocked_follower_loses_access_to_protected_lists() {
    let mut s = service(&[("alice", true), ("bob", false)]);
    accept(&mut s, "bob", "alice");
    assert!(s.followers(Some("bob"), "alice").is_ok());
    s.block("alice", "bob").unwrap();
    assert_eq!(s.followers(Some("bob"), "alice"), Err(Error::NotAllowed));
}

// H1・ミュートの趣旨: ミュートした相手の返信もホームに届けない。
#[test]
fn cross_muted_users_replies_are_not_delivered_home() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    s.follow("alice", "bob").unwrap();
    s.follow("alice", "carol").unwrap();
    let c = s.post("carol", "c").unwrap();
    let r = s.reply("bob", c, "re").unwrap();
    s.mute("alice", "bob").unwrap();
    assert_eq!(s.home("alice").unwrap(), vec![c]);
    assert_eq!(s.replies(Some("alice"), c).unwrap(), vec![r], "返信一覧は探しに行く場所");
}
