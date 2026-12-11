
#[test]
fn feature_default_is_everyone() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    let p = s.post("alice", "p").unwrap();
    assert_eq!(s.view_post(None, p).unwrap().reply_policy, ReplyPolicy::Everyone);
    assert!(s.reply("bob", p, "ok").is_ok());
    let e = s.post_with("alice", "e", ReplyPolicy::Everyone).unwrap();
    assert!(s.reply("bob", e, "ok").is_ok());
}

#[test]
fn feature_followers_only() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    s.follow("bob", "alice").unwrap();
    let p = s.post_with("alice", "p", ReplyPolicy::Followers).unwrap();
    assert_eq!(s.view_post(None, p).unwrap().reply_policy, ReplyPolicy::Followers);
    assert!(s.reply("bob", p, "ok").is_ok());
    assert_eq!(s.reply("carol", p, "no"), Err(Error::NotAllowed));
    assert!(s.reply("alice", p, "author").is_ok());
}

#[test]
fn feature_mentioned_only() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    s.follow("carol", "alice").unwrap();
    let p = s.post_with("alice", "ask @bob", ReplyPolicy::Mentioned).unwrap();
    assert!(s.reply("bob", p, "ok").is_ok());
    assert_eq!(s.reply("carol", p, "no"), Err(Error::NotAllowed));
    assert!(s.reply("alice", p, "author").is_ok());
}

#[test]
fn feature_only_direct_replies_are_limited() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    s.follow("bob", "alice").unwrap();
    let p = s.post_with("alice", "p", ReplyPolicy::Followers).unwrap();
    let r = s.reply("bob", p, "r").unwrap();
    assert_eq!(s.view_post(None, r).unwrap().reply_policy, ReplyPolicy::Everyone);
    assert!(s.reply("carol", r, "nested").is_ok());
    assert!(s.quote("carol", p, "quote").is_ok());
    assert!(s.repost("carol", p).is_ok());
}

#[test]
fn feature_permission_is_checked_at_reply_time() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    let p = s.post_with("alice", "p", ReplyPolicy::Followers).unwrap();
    assert_eq!(s.reply("bob", p, "no"), Err(Error::NotAllowed));
    s.follow("bob", "alice").unwrap();
    assert!(s.reply("bob", p, "now").is_ok());
    s.unfollow("bob", "alice").unwrap();
    assert_eq!(s.reply("bob", p, "again"), Err(Error::NotAllowed));
}

// E1: 入力の誤りが許可の誤りより先。
#[test]
fn cross_invalid_text_comes_before_permission() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    let p = s.post_with("alice", "p", ReplyPolicy::Followers).unwrap();
    assert_eq!(s.reply("bob", p, "  "), Err(Error::InvalidPost));
}

// P1・E1・依頼 1: メンションされていても、ブロックの相手の投稿は存在しないので UnknownPost。
#[test]
fn cross_blocked_mentioned_user_gets_unknown_post() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    let p = s.post_with("alice", "@bob only", ReplyPolicy::Mentioned).unwrap();
    s.block("alice", "bob").unwrap();
    assert_eq!(s.reply("bob", p, "x"), Err(Error::UnknownPost));
}

// 依頼 3「投稿の時点で登録されている利用者」: 投稿の後に登録した人や、投稿の時点で凍結中だった人への @ は
// メンションではないので、「メンションした人」に入らない。
#[test]
fn cross_mentions_are_fixed_at_posting_time() {
    let mut s = service(&[("alice", false), ("carol", false)]);
    s.suspend("carol").unwrap();
    let p = s.post_with("alice", "@bob @carol", ReplyPolicy::Mentioned).unwrap();
    s.register("bob", false).unwrap();
    s.unsuspend("carol").unwrap();
    assert_eq!(s.reply("bob", p, "x"), Err(Error::NotAllowed));
    assert_eq!(s.reply("carol", p, "x"), Err(Error::NotAllowed));
}

// 依頼 1: ミュートは相手から見た自分の投稿に影響しない。
#[test]
fn cross_muted_followers_can_still_reply() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    s.follow("bob", "alice").unwrap();
    s.mute("alice", "bob").unwrap();
    let p = s.post_with("alice", "p", ReplyPolicy::Followers).unwrap();
    assert!(s.reply("bob", p, "still allowed").is_ok());
}

// F2・V1: 非公開アカウントの「フォローしている人」は承認済みの人。申請中の人は投稿も見えない。
#[test]
fn cross_followers_only_on_a_protected_account() {
    let mut s = service(&[("alice", true), ("bob", false), ("carol", false)]);
    accept(&mut s, "bob", "alice");
    s.follow("carol", "alice").unwrap();
    let p = s.post_with("alice", "p", ReplyPolicy::Followers).unwrap();
    assert!(s.reply("bob", p, "ok").is_ok());
    assert_eq!(s.reply("carol", p, "x"), Err(Error::UnknownPost));
}

// 依頼 4・E1: 凍結中の人は、返信先の設定にかかわらず Suspended。
#[test]
fn cross_suspended_replier() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    let p = s.post_with("alice", "@bob", ReplyPolicy::Mentioned).unwrap();
    s.suspend("bob").unwrap();
    assert_eq!(s.reply("bob", p, "x"), Err(Error::Suspended));
    assert_eq!(s.post_with("bob", "x", ReplyPolicy::Everyone), Err(Error::Suspended));
}
