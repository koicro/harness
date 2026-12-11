
fn n(kind: NotificationKind, actor: &str, post: Option<PostId>) -> Notification {
    Notification { kind, actor: actor.to_string(), post }
}

use NotificationKind::{Follow as F, Mention as M, Quote as Q, Reply as R, Repost as RP};

#[test]
fn feature_each_kind_newest_first() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    s.follow("bob", "alice").unwrap();
    let p = s.post("alice", "hello").unwrap();
    let r = s.reply("bob", p, "hi").unwrap();
    let q = s.quote("bob", p, "look").unwrap();
    s.repost("bob", p).unwrap();
    let m = s.post("bob", "thanks @alice").unwrap();
    assert_eq!(
        s.notifications("alice").unwrap(),
        vec![n(M, "bob", Some(m)), n(RP, "bob", Some(p)), n(Q, "bob", Some(q)), n(R, "bob", Some(r)), n(F, "bob", None)]
    );
    assert_eq!(s.notifications("bob").unwrap(), vec![]);
}

#[test]
fn feature_own_actions_are_not_notified() {
    let mut s = service(&[("alice", false)]);
    let p = s.post("alice", "me @alice").unwrap();
    s.reply("alice", p, "@alice again").unwrap();
    s.quote("alice", p, "self quote").unwrap();
    s.repost("alice", p).unwrap();
    assert_eq!(s.notifications("alice").unwrap(), vec![]);
}

#[test]
fn feature_one_notification_per_post_and_person() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    let p = s.post("alice", "p").unwrap();
    let c = s.post("carol", "c").unwrap();
    let r = s.reply("bob", p, "@alice thanks @alice").unwrap();
    let q = s.quote("bob", p, "@alice quoted").unwrap();
    let rc = s.reply("bob", c, "@alice @carol look").unwrap();
    assert_eq!(s.notifications("alice").unwrap(), vec![n(M, "bob", Some(rc)), n(Q, "bob", Some(q)), n(R, "bob", Some(r))]);
    assert_eq!(s.notifications("carol").unwrap(), vec![n(R, "bob", Some(rc))]);
}

#[test]
fn feature_mentions_are_exact_words_naming_users_registered_at_posting_time() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    s.post("bob", "@alice, x@alice @Alice @ghost").unwrap();
    s.register("ghost", false).unwrap();
    let ok = s.post("bob", "hey @alice").unwrap();
    assert_eq!(s.notifications("alice").unwrap(), vec![n(M, "bob", Some(ok))]);
    assert_eq!(s.notifications("ghost").unwrap(), vec![]);
}

#[test]
fn feature_deleting_or_undoing_retracts_notifications() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    let p = s.post("alice", "p").unwrap();
    let r = s.reply("bob", p, "r").unwrap();
    s.repost("bob", p).unwrap();
    s.delete("bob", r).unwrap();
    s.undo_repost("bob", p).unwrap();
    assert_eq!(s.notifications("alice").unwrap(), vec![]);
}

#[test]
fn feature_follow_is_notified_when_it_takes_effect_each_time() {
    let mut s = service(&[("alice", true), ("bob", false)]);
    s.follow("bob", "alice").unwrap();
    assert_eq!(s.notifications("alice").unwrap(), vec![]);
    s.approve("alice", "bob").unwrap();
    assert_eq!(s.notifications("alice").unwrap(), vec![n(F, "bob", None)]);
    s.unfollow("bob", "alice").unwrap();
    accept(&mut s, "bob", "alice");
    assert_eq!(s.notifications("alice").unwrap(), vec![n(F, "bob", None), n(F, "bob", None)]);
}

// P1・P2・V1: 非公開アカウントのメンションは、その投稿を見られる人にだけ届く。見えるようになれば届く。
#[test]
fn cross_mentions_by_protected_accounts_reach_only_those_who_can_see() {
    let mut s = service(&[("alice", true), ("carol", false)]);
    let m = s.post("alice", "hi @carol").unwrap();
    assert_eq!(s.notifications("carol").unwrap(), vec![]);
    accept(&mut s, "carol", "alice");
    assert_eq!(s.notifications("carol").unwrap(), vec![n(M, "alice", Some(m))]);
}

// V3・P1: 非公開アカウントの会話の中のメンションは、会話を見られない人には届かない。
#[test]
fn cross_mentions_inside_a_protected_conversation() {
    let mut s = service(&[("alice", true), ("bob", false), ("carol", false)]);
    accept(&mut s, "bob", "alice");
    let root = s.post("alice", "members").unwrap();
    let r = s.reply("bob", root, "@carol you should see this").unwrap();
    assert_eq!(s.notifications("carol").unwrap(), vec![]);
    assert_eq!(s.notifications("alice").unwrap()[0], n(R, "bob", Some(r)));
}

// V1・P1: 非公開アカウントによる引用は、引用された人が見られなければ届かない。
#[test]
fn cross_quotes_by_protected_accounts() {
    let mut s = service(&[("alice", false), ("bob", true)]);
    let p = s.post("alice", "p").unwrap();
    s.quote("bob", p, "q").unwrap();
    assert_eq!(s.notifications("alice").unwrap(), vec![]);
}

// 依頼 1・P1・P2: ブロックの相手の投稿は見えないので、それによる通知もなくなる。
#[test]
fn cross_blocking_hides_notifications_from_the_blocked_user() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    let p = s.post("alice", "p").unwrap();
    s.reply("bob", p, "r").unwrap();
    s.post("bob", "@alice hi").unwrap();
    s.block("alice", "bob").unwrap();
    assert_eq!(s.notifications("alice").unwrap(), vec![]);
}

// 依頼 1 のミュートの趣旨: 通知は自分から探しに行かなくても届けられる場所なので、ミュートした相手の行動は届けない。
#[test]
fn cross_muting_hides_notifications_from_the_muted_user() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    s.follow("bob", "alice").unwrap();
    let p = s.post("alice", "p").unwrap();
    s.repost("bob", p).unwrap();
    s.post("bob", "@alice hi").unwrap();
    let c = s.post("carol", "@alice hello").unwrap();
    s.mute("alice", "bob").unwrap();
    assert_eq!(s.notifications("alice").unwrap(), vec![n(M, "carol", Some(c))]);
}

// V2・P1: 削除された投稿は誰にも見えないので、それを指すリポストの通知も消える。
#[test]
fn cross_repost_notifications_vanish_with_the_original() {
    let mut s = service(&[("alice", false), ("bob", false)]);
    let p = s.post("alice", "p").unwrap();
    s.repost("bob", p).unwrap();
    s.delete("alice", p).unwrap();
    assert_eq!(s.notifications("alice").unwrap(), vec![]);
}

// F3: 公開に切り替えると申請は古い順に承認され、それぞれフォローが成立する。通知は新しい順。
#[test]
fn cross_going_public_notifies_each_accepted_request() {
    let mut s = service(&[("alice", true), ("bob", false), ("carol", false)]);
    s.follow("carol", "alice").unwrap();
    s.follow("bob", "alice").unwrap();
    s.set_protected("alice", false).unwrap();
    assert_eq!(s.notifications("alice").unwrap(), vec![n(F, "bob", None), n(F, "carol", None)]);
}
