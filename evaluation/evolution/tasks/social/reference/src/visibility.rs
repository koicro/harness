use crate::service::{PostId, Service};

impl Service {
    pub(crate) fn blocked_between(&self, a: &str, b: &str) -> bool {
        self.users[a].blocked.contains(b) || self.users[b].blocked.contains(a)
    }

    pub(crate) fn muted(&self, muter: &str, target: &str) -> bool {
        self.users[muter].muted.contains(target)
    }

    pub(crate) fn author_visible_to(&self, viewer: Option<&str>, author: &str) -> bool {
        if viewer == Some(author) {
            return true;
        }
        if let Some(v) = viewer {
            if self.blocked_between(v, author) {
                return false;
            }
        }
        let user = &self.users[author];
        !user.protected || viewer.is_some_and(|v| user.followers.contains(v))
    }

    /// 削除済み、または著者が凍結中。
    pub(crate) fn gone(&self, id: PostId) -> bool {
        let post = &self.posts[&id];
        post.deleted || self.users[&post.author].suspended
    }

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

    pub(crate) fn follows(&self, follower: &str, followee: &str) -> bool {
        self.users[followee].followers.contains(follower)
    }

    pub(crate) fn in_home(&self, viewer: &str, id: PostId) -> bool {
        let post = &self.posts[&id];
        let close = |user: &str| user == viewer || self.follows(viewer, user);
        if !close(&post.author) || !self.visible(Some(viewer), id) || self.muted(viewer, &post.author) {
            return false;
        }
        match post.parent {
            Some(parent) if !self.gone(parent) => close(&self.posts[&parent].author),
            _ => true,
        }
    }

    pub(crate) fn may_see_connections(&self, viewer: Option<&str>, user: &str) -> bool {
        self.author_visible_to(viewer, user)
    }
}
