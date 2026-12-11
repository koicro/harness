
fn entry(post: PostId, by: Option<&str>) -> HomeEntry {
    HomeEntry { post, reposted_by: by.map(str::to_string) }
}

#[test]
fn feature_repost_reaches_the_reposters_followers() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    s.follow("carol", "bob").unwrap();
    let p = s.post("alice", "original").unwrap();
    s.repost("bob", p).unwrap();
    assert_eq!(s.home_entries("carol").unwrap(), vec![entry(p, Some("bob"))]);
    assert_eq!(s.home("carol").unwrap(), vec![p]);
    assert_eq!(s.home_entries("bob").unwrap(), vec![entry(p, Some("bob"))]);
    assert_eq!(s.home_entries("alice").unwrap(), vec![entry(p, None)]);
}

#[test]
fn feature_each_post_appears_once_at_its_newest_position() {
    let mut s = service(&[("v", false), ("alice", false), ("bob", false), ("carol", false)]);
    for u in ["alice", "bob", "carol"] {
        s.follow("v", u).unwrap();
    }
    let p = s.post("alice", "p").unwrap();
    let x = s.post("bob", "x").unwrap();
    s.repost("bob", p).unwrap();
    assert_eq!(s.home_entries("v").unwrap(), vec![entry(p, Some("bob")), entry(x, None)]);
    s.repost("carol", p).unwrap();
    assert_eq!(s.home_entries("v").unwrap(), vec![entry(p, Some("carol")), entry(x, None)]);
    s.undo_repost("carol", p).unwrap();
    assert_eq!(s.home_entries("v").unwrap(), vec![entry(p, Some("bob")), entry(x, None)]);
    s.undo_repost("bob", p).unwrap();
    assert_eq!(s.home_entries("v").unwrap(), vec![entry(x, None), entry(p, None)]);
    assert_eq!(s.home("v").unwrap(), vec![x, p]);
}

#[test]
fn feature_repost_twice_counts_once() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    s.follow("carol", "bob").unwrap();
    let p = s.post("alice", "p").unwrap();
    s.repost("bob", p).unwrap();
    s.repost("bob", p).unwrap();
    assert_eq!(s.home("carol").unwrap(), vec![p]);
    s.undo_repost("bob", p).unwrap();
    assert_eq!(s.home("carol").unwrap(), none());
    s.undo_repost("bob", p).unwrap();
}

#[test]
fn feature_protected_posts_cannot_be_reposted() {
    let mut s = service(&[("alice", true), ("bob", false)]);
    accept(&mut s, "bob", "alice");
    let p = s.post("alice", "members").unwrap();
    assert_eq!(s.repost("alice", p), Err(Error::NotAllowed));
    assert_eq!(s.repost("bob", p), Err(Error::NotAllowed));
}

#[test]
fn feature_quote_is_a_new_post_not_a_reply() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    s.follow("carol", "bob").unwrap();
    let p = s.post("alice", "original").unwrap();
    let q = s.quote("bob", p, "look here").unwrap();
    let view = s.view_post(Some("carol"), q).unwrap();
    assert_eq!((view.quoted, view.parent, view.author.as_str()), (Some(p), None, "bob"));
    assert_eq!(s.view_post(None, p).unwrap().quoted, None);
    assert_eq!(s.replies(None, p).unwrap(), none());
    assert_eq!(s.profile(None, "bob").unwrap(), vec![q]);
    assert_eq!(s.search(None, "look").unwrap(), vec![q]);
    assert_eq!(s.home("carol").unwrap(), vec![q]);
}

#[test]
fn feature_protected_posts_can_be_quoted() {
    let mut s = service(&[("alice", true), ("bob", false)]);
    accept(&mut s, "bob", "alice");
    let p = s.post("alice", "members").unwrap();
    assert!(s.quote("bob", p, "nice").is_ok());
}

// P1・E1: 見えない投稿は存在しないものとして扱う。対象の誤りは許可・入力の誤りより先。
#[test]
fn cross_reposting_or_quoting_an_invisible_post_is_unknown_post() {
    let mut s = service(&[("alice", true), ("bob", false), ("carol", false)]);
    let p = s.post("alice", "members").unwrap();
    assert_eq!(s.repost("bob", p), Err(Error::UnknownPost));
    assert_eq!(s.quote("bob", p, "x"), Err(Error::UnknownPost));
    assert_eq!(s.quote("bob", p, ""), Err(Error::UnknownPost));
    let c = s.post("carol", "public").unwrap();
    s.block("carol", "bob").unwrap();
    assert_eq!(s.repost("bob", c), Err(Error::UnknownPost));
    assert_eq!(s.quote("bob", c, "x"), Err(Error::UnknownPost));
}

// V2: 削除された投稿は誰にも見えないので、そのリポストも載らない。引用は別の投稿なので残る。
#[test]
fn cross_deleting_the_original_drops_reposts_but_keeps_quotes() {
    let mut s = service(&[("alice", false), ("bob", false), ("carol", false)]);
    s.follow("carol", "bob").unwrap();
    let p = s.post("alice", "p").unwrap();
    s.repost("bob", p).unwrap();
    let q = s.quote("bob", p, "q").unwrap();
    s.delete("alice", p).unwrap();
    assert_eq!(s.home_entries("carol").unwrap(), vec![entry(q, None)]);
    assert!(quoted_is(s.view_post(Some("carol"), q).unwrap().quoted, p));
    assert_eq!(s.view_post(Some("carol"), p), Err(Error::UnknownPost));
}

// V1: 引用元の見え方は引用元で決まる。引用した投稿は見えても、非公開の引用元は見えない。
#[test]
fn cross_quoted_protected_post_stays_hidden_from_outsiders() {
    let mut s = service(&[("alice", true), ("bob", false), ("carol", false)]);
    accept(&mut s, "bob", "alice");
    let p = s.post("alice", "members").unwrap();
    let q = s.quote("bob", p, "quoting").unwrap();
    assert!(quoted_is(s.view_post(Some("carol"), q).unwrap().quoted, p));
    assert_eq!(s.view_post(Some("carol"), p), Err(Error::UnknownPost));
    assert_eq!(s.search(None, "quoting").unwrap(), vec![q]);
}

// 依頼 1 のミュートの趣旨: リポストはリポストした人の行動であり、元の投稿は著者の投稿なので、
// どちらをミュートしても、そのリポストはホームに届けない。元の投稿そのものは著者をフォローしていれば載る。
#[test]
fn cross_muting_the_reposter_or_the_author_hides_the_repost() {
    let mut s = service(&[("v", false), ("alice", false), ("bob", false)]);
    s.follow("v", "bob").unwrap();
    let p = s.post("alice", "p").unwrap();
    s.repost("bob", p).unwrap();
    s.mute("v", "bob").unwrap();
    assert_eq!(s.home("v").unwrap(), none());
    s.unmute("v", "bob").unwrap();
    s.mute("v", "alice").unwrap();
    assert_eq!(s.home("v").unwrap(), none());
    s.unmute("v", "alice").unwrap();
    s.follow("v", "alice").unwrap();
    s.mute("v", "bob").unwrap();
    assert_eq!(s.home_entries("v").unwrap(), vec![entry(p, None)]);
}

// P1・依頼 1: ブロックの相手の投稿は、フォロー中の人のリポストでも見えない。
#[test]
fn cross_reposts_of_a_blockers_post_stay_hidden() {
    let mut s = service(&[("v", false), ("alice", false), ("bob", false)]);
    s.follow("v", "bob").unwrap();
    let p = s.post("alice", "p").unwrap();
    s.repost("bob", p).unwrap();
    s.block("alice", "v").unwrap();
    assert_eq!(s.home("v").unwrap(), none());
}

// H2 は返信だけの条件。引用は返信ではないので、知らない人の投稿の引用もホームに載る。
#[test]
fn cross_quotes_of_strangers_are_not_filtered_as_conversations() {
    let mut s = service(&[("v", false), ("bob", false), ("stranger", false)]);
    s.follow("v", "bob").unwrap();
    let p = s.post("stranger", "p").unwrap();
    let q = s.quote("bob", p, "q").unwrap();
    assert_eq!(s.home("v").unwrap(), vec![q]);
}
