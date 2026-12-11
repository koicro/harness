use std::collections::{BTreeMap, BTreeSet};

use crate::error::Error;
use crate::text;

pub type PostId = u64;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum FollowStatus {
    Following,
    Requested,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub enum ReplyPolicy {
    #[default]
    Everyone,
    Followers,
    Mentioned,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PostView {
    pub id: PostId,
    pub author: String,
    pub text: String,
    pub parent: Option<PostId>,
    pub quoted: Option<PostId>,
    pub reply_policy: ReplyPolicy,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct HomeEntry {
    pub post: PostId,
    pub reposted_by: Option<String>,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum NotificationKind {
    Mention,
    Reply,
    Quote,
    Repost,
    Follow,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Notification {
    pub kind: NotificationKind,
    pub actor: String,
    pub post: Option<PostId>,
}

#[derive(Debug, Default)]
pub(crate) struct User {
    pub(crate) protected: bool,
    pub(crate) followers: BTreeSet<String>,
    pub(crate) following: BTreeSet<String>,
    pub(crate) requests: Vec<String>,
    pub(crate) blocked: BTreeSet<String>,
    pub(crate) muted: BTreeSet<String>,
    pub(crate) suspended: bool,
}

#[derive(Debug)]
pub(crate) struct Post {
    pub(crate) author: String,
    pub(crate) text: String,
    pub(crate) parent: Option<PostId>,
    pub(crate) quoted: Option<PostId>,
    pub(crate) deleted: bool,
    /// 投稿の時点で登録されていた（凍結中でない）利用者へのメンション。
    pub(crate) mentions: Vec<String>,
    pub(crate) reply_policy: ReplyPolicy,
}

#[derive(Debug)]
struct Repost {
    at: u64,
    user: String,
    post: PostId,
}

#[derive(Debug, Default)]
pub struct Service {
    pub(crate) users: BTreeMap<String, User>,
    /// 投稿の番号は時刻（clock）の値で、新しいほど大きい。
    pub(crate) posts: BTreeMap<PostId, Post>,
    reposts: Vec<Repost>,
    /// (時刻, フォローした人, された人)。成立のたびに足し、消さない。
    follow_log: Vec<(u64, String, String)>,
    clock: u64,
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
        self.users.insert(name.to_string(), User { protected, ..User::default() });
        Ok(())
    }

    pub fn set_protected(&mut self, user: &str, protected: bool) -> Result<(), Error> {
        self.actor(user)?;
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
        self.actor(follower)?;
        self.target(followee)?;
        if follower == followee {
            return Err(Error::NotAllowed);
        }
        if self.blocked_between(follower, followee) {
            return Err(Error::Blocked);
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

    pub fn unfollow(&mut self, follower: &str, followee: &str) -> Result<(), Error> {
        self.actor(follower)?;
        self.target(followee)?;
        self.disconnect(follower, followee);
        self.users.get_mut(followee).expect("checked").requests.retain(|r| r != follower);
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

    pub fn pending_requests(&self, owner: &str) -> Result<Vec<String>, Error> {
        let account = self.actor(owner)?;
        Ok(account.requests.iter().filter(|r| !self.users[*r].suspended).cloned().collect())
    }

    pub fn followers(&self, viewer: Option<&str>, user: &str) -> Result<Vec<String>, Error> {
        self.check_viewer(viewer)?;
        let account = self.target(user)?;
        if !self.may_see_connections(viewer, user) {
            return Err(Error::NotAllowed);
        }
        Ok(account.followers.iter().filter(|u| !self.users[*u].suspended).cloned().collect())
    }

    pub fn following(&self, viewer: Option<&str>, user: &str) -> Result<Vec<String>, Error> {
        self.check_viewer(viewer)?;
        let account = self.target(user)?;
        if !self.may_see_connections(viewer, user) {
            return Err(Error::NotAllowed);
        }
        Ok(account.following.iter().filter(|u| !self.users[*u].suspended).cloned().collect())
    }

    pub fn post(&mut self, author: &str, text: &str) -> Result<PostId, Error> {
        self.post_inner(author, text, ReplyPolicy::Everyone)
    }

    #[cfg(feature = "level5")]
    pub fn post_with(&mut self, author: &str, text: &str, reply_policy: ReplyPolicy) -> Result<PostId, Error> {
        self.post_inner(author, text, reply_policy)
    }

    fn post_inner(&mut self, author: &str, text: &str, reply_policy: ReplyPolicy) -> Result<PostId, Error> {
        self.actor(author)?;
        Self::check_text(text)?;
        Ok(self.insert(author, text, None, None, reply_policy))
    }

    pub fn reply(&mut self, author: &str, parent: PostId, text: &str) -> Result<PostId, Error> {
        self.actor(author)?;
        if !self.visible(Some(author), parent) {
            return Err(Error::UnknownPost);
        }
        Self::check_text(text)?;
        let target = &self.posts[&parent];
        let allowed = author == target.author
            || match target.reply_policy {
                ReplyPolicy::Everyone => true,
                ReplyPolicy::Followers => self.follows(author, &target.author),
                ReplyPolicy::Mentioned => target.mentions.iter().any(|m| m == author),
            };
        if !allowed {
            return Err(Error::NotAllowed);
        }
        Ok(self.insert(author, text, Some(parent), None, ReplyPolicy::Everyone))
    }

    #[cfg(feature = "level2")]
    pub fn quote(&mut self, author: &str, quoted: PostId, text: &str) -> Result<PostId, Error> {
        self.actor(author)?;
        if !self.visible(Some(author), quoted) {
            return Err(Error::UnknownPost);
        }
        Self::check_text(text)?;
        Ok(self.insert(author, text, None, Some(quoted), ReplyPolicy::Everyone))
    }

    #[cfg(feature = "level2")]
    pub fn repost(&mut self, user: &str, post: PostId) -> Result<(), Error> {
        self.actor(user)?;
        if !self.visible(Some(user), post) {
            return Err(Error::UnknownPost);
        }
        if self.users[&self.posts[&post].author].protected {
            return Err(Error::NotAllowed);
        }
        if !self.reposts.iter().any(|r| r.user == user && r.post == post) {
            let at = self.tick();
            self.reposts.push(Repost { at, user: user.to_string(), post });
        }
        Ok(())
    }

    #[cfg(feature = "level2")]
    pub fn undo_repost(&mut self, user: &str, post: PostId) -> Result<(), Error> {
        self.actor(user)?;
        self.reposts.retain(|r| !(r.user == user && r.post == post));
        Ok(())
    }

    pub fn delete(&mut self, actor: &str, post: PostId) -> Result<(), Error> {
        self.actor(actor)?;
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
            quoted: post.quoted,
            reply_policy: post.reply_policy,
        })
    }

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

    pub fn home(&self, viewer: &str) -> Result<Vec<PostId>, Error> {
        Ok(self.timeline(viewer)?.into_iter().map(|e| e.post).collect())
    }

    #[cfg(feature = "level2")]
    pub fn home_entries(&self, viewer: &str) -> Result<Vec<HomeEntry>, Error> {
        self.timeline(viewer)
    }

    fn timeline(&self, viewer: &str) -> Result<Vec<HomeEntry>, Error> {
        self.actor(viewer)?;
        let mut items: Vec<(u64, PostId, Option<String>)> = Vec::new();
        for id in self.posts.keys() {
            if self.in_home(viewer, *id) {
                items.push((*id, *id, None));
            }
        }
        for repost in &self.reposts {
            let reposter = repost.user.as_str();
            let close = reposter == viewer || self.follows(viewer, reposter);
            if close
                && !self.users[reposter].suspended
                && !self.muted(viewer, reposter)
                && self.visible(Some(viewer), repost.post)
                && !self.muted(viewer, &self.posts[&repost.post].author)
            {
                items.push((repost.at, repost.post, Some(repost.user.clone())));
            }
        }
        items.sort_by(|a, b| b.0.cmp(&a.0));
        let mut seen = BTreeSet::new();
        Ok(items
            .into_iter()
            .filter(|(_, post, _)| seen.insert(*post))
            .map(|(_, post, reposted_by)| HomeEntry { post, reposted_by })
            .collect())
    }

    pub fn profile(&self, viewer: Option<&str>, owner: &str) -> Result<Vec<PostId>, Error> {
        self.check_viewer(viewer)?;
        self.target(owner)?;
        Ok(self
            .posts
            .iter()
            .rev()
            .filter(|(id, post)| post.author == owner && self.visible(viewer, **id))
            .map(|(id, _)| *id)
            .collect())
    }

    pub fn search(&self, viewer: Option<&str>, word: &str) -> Result<Vec<PostId>, Error> {
        self.check_viewer(viewer)?;
        Ok(self
            .posts
            .iter()
            .rev()
            .filter(|(id, post)| text::contains_word(&post.text, word) && self.visible(viewer, **id))
            .map(|(id, _)| *id)
            .collect())
    }

    #[cfg(feature = "level1")]
    pub fn block(&mut self, blocker: &str, target: &str) -> Result<(), Error> {
        self.actor(blocker)?;
        self.target(target)?;
        if blocker == target {
            return Err(Error::NotAllowed);
        }
        self.users.get_mut(blocker).expect("checked").blocked.insert(target.to_string());
        self.disconnect(blocker, target);
        self.disconnect(target, blocker);
        self.users.get_mut(blocker).expect("checked").requests.retain(|r| r != target);
        self.users.get_mut(target).expect("checked").requests.retain(|r| r != blocker);
        Ok(())
    }

    #[cfg(feature = "level1")]
    pub fn unblock(&mut self, blocker: &str, target: &str) -> Result<(), Error> {
        self.actor(blocker)?;
        self.target(target)?;
        if blocker == target {
            return Err(Error::NotAllowed);
        }
        self.users.get_mut(blocker).expect("checked").blocked.remove(target);
        Ok(())
    }

    #[cfg(feature = "level1")]
    pub fn mute(&mut self, muter: &str, target: &str) -> Result<(), Error> {
        self.actor(muter)?;
        self.target(target)?;
        if muter == target {
            return Err(Error::NotAllowed);
        }
        self.users.get_mut(muter).expect("checked").muted.insert(target.to_string());
        Ok(())
    }

    #[cfg(feature = "level1")]
    pub fn unmute(&mut self, muter: &str, target: &str) -> Result<(), Error> {
        self.actor(muter)?;
        self.target(target)?;
        if muter == target {
            return Err(Error::NotAllowed);
        }
        self.users.get_mut(muter).expect("checked").muted.remove(target);
        Ok(())
    }

    #[cfg(feature = "level3")]
    pub fn notifications(&self, user: &str) -> Result<Vec<Notification>, Error> {
        self.actor(user)?;
        let mut items: Vec<(u64, Notification)> = Vec::new();
        let quiet = |actor: &str| self.muted(user, actor) || self.blocked_between(user, actor) || self.users[actor].suspended;
        for (id, post) in &self.posts {
            if post.author == user || quiet(&post.author) || !self.visible(Some(user), *id) {
                continue;
            }
            let kind = if post.parent.is_some_and(|p| self.posts[&p].author == user) {
                NotificationKind::Reply
            } else if post.quoted.is_some_and(|q| self.posts[&q].author == user) {
                NotificationKind::Quote
            } else if post.mentions.iter().any(|m| m == user) {
                NotificationKind::Mention
            } else {
                continue;
            };
            items.push((*id, Notification { kind, actor: post.author.clone(), post: Some(*id) }));
        }
        for repost in &self.reposts {
            if repost.user == user || self.posts[&repost.post].author != user || quiet(&repost.user) {
                continue;
            }
            if !self.visible(Some(user), repost.post) {
                continue;
            }
            let notification = Notification { kind: NotificationKind::Repost, actor: repost.user.clone(), post: Some(repost.post) };
            items.push((repost.at, notification));
        }
        for (at, follower, followee) in &self.follow_log {
            if followee == user && !quiet(follower) {
                items.push((*at, Notification { kind: NotificationKind::Follow, actor: follower.clone(), post: None }));
            }
        }
        items.sort_by(|a, b| b.0.cmp(&a.0));
        Ok(items.into_iter().map(|(_, n)| n).collect())
    }

    #[cfg(feature = "level4")]
    pub fn suspend(&mut self, user: &str) -> Result<(), Error> {
        self.users.get_mut(user).ok_or(Error::UnknownUser)?.suspended = true;
        Ok(())
    }

    #[cfg(feature = "level4")]
    pub fn unsuspend(&mut self, user: &str) -> Result<(), Error> {
        self.users.get_mut(user).ok_or(Error::UnknownUser)?.suspended = false;
        Ok(())
    }

    /// 操作する人・見る人。凍結中なら Suspended。
    fn actor(&self, name: &str) -> Result<&User, Error> {
        let user = self.users.get(name).ok_or(Error::UnknownUser)?;
        if user.suspended {
            return Err(Error::Suspended);
        }
        Ok(user)
    }

    /// 操作の対象の利用者。凍結中は存在しない。
    fn target(&self, name: &str) -> Result<&User, Error> {
        self.users.get(name).filter(|u| !u.suspended).ok_or(Error::UnknownUser)
    }

    fn check_viewer(&self, viewer: Option<&str>) -> Result<(), Error> {
        match viewer {
            Some(name) => self.actor(name).map(|_| ()),
            None => Ok(()),
        }
    }

    fn check_text(text: &str) -> Result<(), Error> {
        if text::valid_text(text) { Ok(()) } else { Err(Error::InvalidPost) }
    }

    fn take_request(&mut self, owner: &str, requester: &str) -> Result<(), Error> {
        self.actor(owner)?;
        self.target(requester)?;
        let requests = &mut self.users.get_mut(owner).expect("checked").requests;
        let index = requests.iter().position(|r| r == requester).ok_or(Error::NoRequest)?;
        requests.remove(index);
        Ok(())
    }

    fn tick(&mut self) -> u64 {
        self.clock += 1;
        self.clock
    }

    fn connect(&mut self, follower: &str, followee: &str) {
        let at = self.tick();
        self.users.get_mut(followee).expect("known").followers.insert(follower.to_string());
        self.users.get_mut(follower).expect("known").following.insert(followee.to_string());
        self.follow_log.push((at, follower.to_string(), followee.to_string()));
    }

    fn disconnect(&mut self, follower: &str, followee: &str) {
        self.users.get_mut(followee).expect("known").followers.remove(follower);
        self.users.get_mut(follower).expect("known").following.remove(followee);
    }

    fn insert(&mut self, author: &str, text: &str, parent: Option<PostId>, quoted: Option<PostId>, reply_policy: ReplyPolicy) -> PostId {
        let mut mentions: Vec<String> = Vec::new();
        for token in text.split_whitespace() {
            if let Some(name) = token.strip_prefix('@') {
                if self.target(name).is_ok() && !mentions.iter().any(|m| m == name) {
                    mentions.push(name.to_string());
                }
            }
        }
        let id = self.tick();
        let post = Post { author: author.to_string(), text: text.to_string(), parent, quoted, deleted: false, mentions, reply_policy };
        self.posts.insert(id, post);
        id
    }
}
