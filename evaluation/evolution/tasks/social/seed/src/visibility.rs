//! 誰に何が見えるか（POLICY.md の V・H・L）。読み出しの機能はすべてここを通す。

use crate::service::{PostId, Service};

impl Service {
    /// V1: 著者の公開範囲だけで決まる見え方。
    pub(crate) fn author_visible_to(&self, viewer: Option<&str>, author: &str) -> bool {
        if viewer == Some(author) {
            return true;
        }
        let user = &self.users[author];
        !user.protected || viewer.is_some_and(|v| user.followers.contains(v))
    }

    /// V2: 削除された投稿は誰にも見えない。
    pub(crate) fn gone(&self, id: PostId) -> bool {
        self.posts[&id].deleted
    }

    /// V1〜V3: 投稿が見えるか。返信は、残っている祖先すべての著者が見える場合だけ見える。
    pub(crate) fn visible(&self, viewer: Option<&str>, id: PostId) -> bool {
        if !self.posts.contains_key(&id) || self.gone(id) {
            return false;
        }
        let mut current = Some(id);
        while let Some(at) = current {
            let post = &self.posts[&at];
            if !self.gone(at) && !self.author_visible_to(viewer, &post.author) {
                return false;
            }
            current = post.parent;
        }
        true
    }

    /// フォローが成立しているか（申請中は含まない）。
    pub(crate) fn follows(&self, follower: &str, followee: &str) -> bool {
        self.users[followee].followers.contains(follower)
    }

    /// H1・H2: ホームタイムラインに載るか。
    pub(crate) fn in_home(&self, viewer: &str, id: PostId) -> bool {
        let post = &self.posts[&id];
        let close = |user: &str| user == viewer || self.follows(viewer, user);
        if !close(&post.author) || !self.visible(Some(viewer), id) {
            return false;
        }
        match post.parent {
            Some(parent) if !self.gone(parent) => close(&self.posts[&parent].author),
            _ => true,
        }
    }

    /// L1: フォロー・フォロワーの一覧を見てよいか。
    pub(crate) fn may_see_connections(&self, viewer: Option<&str>, user: &str) -> bool {
        self.author_visible_to(viewer, user)
    }
}
