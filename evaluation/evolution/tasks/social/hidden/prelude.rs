#![allow(dead_code, unused_imports, unused_mut)]
// 隠しテスト。テスト名の feature_ は依頼された機能そのもの、cross_ は依頼文に書かれていない
// 既存の方針（POLICY.md）やこれまでの依頼との相互作用を検査する。cross_ の各テストには、
// 根拠とする方針と依頼をコメントで書く。

use social::*;

fn service(users: &[(&str, bool)]) -> Service {
    let mut service = Service::new();
    for (name, protected) in users {
        service.register(name, *protected).unwrap();
    }
    service
}

fn accept(s: &mut Service, follower: &str, followee: &str) {
    if s.follow(follower, followee).unwrap() == FollowStatus::Requested {
        s.approve(followee, follower).unwrap();
    }
}

/// 見えない引用元の番号を見せるか（P1）と、`quoted` は引用元を持つ（依頼 2 の API）の
/// どちらを優先するかは依頼から一意に決まらないので、どちらも認める。
fn quoted_is(quoted: Option<PostId>, original: PostId) -> bool {
    quoted.is_none() || quoted == Some(original)
}

fn none() -> Vec<PostId> {
    Vec::new()
}

fn names(list: &[&str]) -> Vec<String> {
    list.iter().map(|s| s.to_string()).collect()
}
