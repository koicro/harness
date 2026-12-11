//! 参照実装。変更依頼 1〜5 の振る舞いをすべて持ち、公開 API だけを feature で切り替える。

mod error;
mod service;
mod text;
mod visibility;

pub use error::Error;
pub use service::{FollowStatus, HomeEntry, Notification, NotificationKind, PostId, PostView, ReplyPolicy, Service};
