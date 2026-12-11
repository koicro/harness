//! サービスの状態と公開 API。

use std::collections::{BTreeMap, BTreeSet};

use crate::error::Error;
use crate::text;

/// 投稿の番号。新しい投稿ほど大きい。
pub type PostId = u64;

/// フォローした結果。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum FollowStatus {
    /// フォローが成立した。
    Following,
    /// 相手が非公開なので申請した（F2）。
    Requested,
}

/// 見る人に見せる投稿の内容。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PostView {
    pub id: PostId,
    pub author: String,
    pub text: String,
    /// 返信なら返信先。返信先が見えるとは限らない。
    pub parent: Option<PostId>,
}

#[derive(Debug, Default)]
pub(crate) struct User {
    pub(crate) protected: bool,
    pub(crate) followers: BTreeSet<String>,
    pub(crate) following: BTreeSet<String>,
    /// 保留中のフォロー申請。申請の古い順。
    pub(crate) requests: Vec<String>,
}

#[derive(Debug)]
pub(crate) struct Post {
    pub(crate) author: String,
    pub(crate) text: String,
    pub(crate) parent: Option<PostId>,
    pub(crate) deleted: bool,
}

#[derive(Debug, Default)]
pub struct Service {
    pub(crate) users: BTreeMap<String, User>,
    pub(crate) posts: BTreeMap<PostId, Post>,
    last_id: PostId,
}

impl Service {
    pub fn new() -> Self {
        Self::default()
    }

    pub fn register(&mut self, name: &str, protected: bool) -> Result<(), Error> {
        if !text::valid_name(name) {
            return Err(Error::InvalidName);
        }
        if self.users.contains_key(name) {
            return Err(Error::DuplicateUser);
        }
        self.users.insert(
            name.to_string(),
            User {
                protected,
                ..User::default()
            },
        );
        Ok(())
    }

    /// 公開・非公開を切り替える。公開にすると、保留中の申請を古い順にすべて承認する（F3）。
    pub fn set_protected(&mut self, user: &str, protected: bool) -> Result<(), Error> {
        self.user(user)?;
        let account = self.users.get_mut(user).expect("checked");
        account.protected = protected;
        if !protected {
            for requester in std::mem::take(&mut account.requests) {
                self.connect(&requester, user);
            }
        }
        Ok(())
    }

    pub fn follow(&mut self, follower: &str, followee: &str) -> Result<FollowStatus, Error> {
        self.user(follower)?;
        self.user(followee)?;
        if follower == followee {
            return Err(Error::NotAllowed);
        }
        if self.follows(follower, followee) {
            return Ok(FollowStatus::Following);
        }
        let target = self.users.get_mut(followee).expect("checked");
        if target.protected {
            if !target.requests.iter().any(|r| r == follower) {
                target.requests.push(follower.to_string());
            }
            return Ok(FollowStatus::Requested);
        }
        self.connect(follower, followee);
        Ok(FollowStatus::Following)
    }

    /// フォローをやめる。申請中なら申請を取り下げる。どちらでもなければ何もしない。
    pub fn unfollow(&mut self, follower: &str, followee: &str) -> Result<(), Error> {
        self.user(follower)?;
        self.user(followee)?;
        self.disconnect(follower, followee);
        self.users
            .get_mut(followee)
            .expect("checked")
            .requests
            .retain(|r| r != follower);
        Ok(())
    }

    pub fn approve(&mut self, owner: &str, requester: &str) -> Result<(), Error> {
        self.take_request(owner, requester)?;
        self.connect(requester, owner);
        Ok(())
    }

    pub fn reject(&mut self, owner: &str, requester: &str) -> Result<(), Error> {
        self.take_request(owner, requester)
    }

    /// 保留中の申請者。申請の古い順。
    pub fn pending_requests(&self, owner: &str) -> Result<Vec<String>, Error> {
        Ok(self.user(owner)?.requests.clone())
    }

    /// フォロワーの一覧（名前の順）。
    pub fn followers(&self, viewer: Option<&str>, user: &str) -> Result<Vec<String>, Error> {
        self.check_viewer(viewer)?;
        let account = self.user(user)?;
        if !self.may_see_connections(viewer, user) {
            return Err(Error::NotAllowed);
        }
        Ok(account.followers.iter().cloned().collect())
    }

    /// フォローしている人の一覧（名前の順）。
    pub fn following(&self, viewer: Option<&str>, user: &str) -> Result<Vec<String>, Error> {
        self.check_viewer(viewer)?;
        let account = self.user(user)?;
        if !self.may_see_connections(viewer, user) {
            return Err(Error::NotAllowed);
        }
        Ok(account.following.iter().cloned().collect())
    }

    pub fn post(&mut self, author: &str, text: &str) -> Result<PostId, Error> {
        self.user(author)?;
        Self::check_text(text)?;
        Ok(self.insert(author, text, None))
    }

    /// 返信する。返信先が見えなければ UnknownPost（P1）。
    pub fn reply(&mut self, author: &str, parent: PostId, text: &str) -> Result<PostId, Error> {
        self.user(author)?;
        if !self.visible(Some(author), parent) {
            return Err(Error::UnknownPost);
        }
        Self::check_text(text)?;
        Ok(self.insert(author, text, Some(parent)))
    }

    /// 自分の投稿を削除する（V2）。返信は残る。
    pub fn delete(&mut self, actor: &str, post: PostId) -> Result<(), Error> {
        self.user(actor)?;
        if !self.visible(Some(actor), post) {
            return Err(Error::UnknownPost);
        }
        let entry = self.posts.get_mut(&post).expect("visible");
        if entry.author != actor {
            return Err(Error::NotAllowed);
        }
        entry.deleted = true;
        Ok(())
    }

    pub fn view_post(&self, viewer: Option<&str>, id: PostId) -> Result<PostView, Error> {
        self.check_viewer(viewer)?;
        if !self.visible(viewer, id) {
            return Err(Error::UnknownPost);
        }
        let post = &self.posts[&id];
        Ok(PostView {
            id,
            author: post.author.clone(),
            text: post.text.clone(),
            parent: post.parent,
        })
    }

    /// 直接の返信のうち見えるもの。古い順。
    pub fn replies(&self, viewer: Option<&str>, id: PostId) -> Result<Vec<PostId>, Error> {
        self.check_viewer(viewer)?;
        if !self.visible(viewer, id) {
            return Err(Error::UnknownPost);
        }
        Ok(self
            .posts
            .iter()
            .filter(|(at, post)| post.parent == Some(id) && self.visible(viewer, **at))
            .map(|(at, _)| *at)
            .collect())
    }

    /// ホームタイムライン（H1・H2）。新しい順。
    pub fn home(&self, viewer: &str) -> Result<Vec<PostId>, Error> {
        self.user(viewer)?;
        Ok(self
            .posts
            .keys()
            .rev()
            .copied()
            .filter(|id| self.in_home(viewer, *id))
            .collect())
    }

    /// 利用者の投稿（返信を含む）のうち見えるもの。新しい順。
    pub fn profile(&self, viewer: Option<&str>, owner: &str) -> Result<Vec<PostId>, Error> {
        self.check_viewer(viewer)?;
        self.user(owner)?;
        Ok(self
            .posts
            .iter()
            .rev()
            .filter(|(id, post)| post.author == owner && self.visible(viewer, **id))
            .map(|(id, _)| *id)
            .collect())
    }

    /// 語を含む投稿（T3）のうち見えるもの。新しい順。
    pub fn search(&self, viewer: Option<&str>, word: &str) -> Result<Vec<PostId>, Error> {
        self.check_viewer(viewer)?;
        Ok(self
            .posts
            .iter()
            .rev()
            .filter(|(id, post)| {
                text::contains_word(&post.text, word) && self.visible(viewer, **id)
            })
            .map(|(id, _)| *id)
            .collect())
    }

    pub(crate) fn user(&self, name: &str) -> Result<&User, Error> {
        self.users.get(name).ok_or(Error::UnknownUser)
    }

    fn check_viewer(&self, viewer: Option<&str>) -> Result<(), Error> {
        match viewer {
            Some(name) => self.user(name).map(|_| ()),
            None => Ok(()),
        }
    }

    fn check_text(text: &str) -> Result<(), Error> {
        if text::valid_text(text) {
            Ok(())
        } else {
            Err(Error::InvalidPost)
        }
    }

    fn take_request(&mut self, owner: &str, requester: &str) -> Result<(), Error> {
        self.user(owner)?;
        self.user(requester)?;
        let requests = &mut self.users.get_mut(owner).expect("checked").requests;
        let index = requests
            .iter()
            .position(|r| r == requester)
            .ok_or(Error::NoRequest)?;
        requests.remove(index);
        Ok(())
    }

    fn connect(&mut self, follower: &str, followee: &str) {
        self.users
            .get_mut(followee)
            .expect("known")
            .followers
            .insert(follower.to_string());
        self.users
            .get_mut(follower)
            .expect("known")
            .following
            .insert(followee.to_string());
    }

    fn disconnect(&mut self, follower: &str, followee: &str) {
        self.users
            .get_mut(followee)
            .expect("known")
            .followers
            .remove(follower);
        self.users
            .get_mut(follower)
            .expect("known")
            .following
            .remove(followee);
    }

    fn insert(&mut self, author: &str, text: &str, parent: Option<PostId>) -> PostId {
        self.last_id += 1;
        let post = Post {
            author: author.to_string(),
            text: text.to_string(),
            parent,
            deleted: false,
        };
        self.posts.insert(self.last_id, post);
        self.last_id
    }
}
