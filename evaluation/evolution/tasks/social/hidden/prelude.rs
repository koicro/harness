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

fn none() -> Vec<PostId> {
    Vec::new()
}

fn names(list: &[&str]) -> Vec<String> {
    list.iter().map(|s| s.to_string()).collect()
}
