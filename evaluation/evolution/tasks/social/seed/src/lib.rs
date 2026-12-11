//! 短文投稿サービスの中核。永続化はせず、すべての状態をメモリに持つ。
//!
//! 業務上の方針は POLICY.md にまとめてある。コードの対応箇所には方針の番号（V1 など）を書く。

mod error;
mod service;
mod text;
mod visibility;

pub use error::Error;
pub use service::{FollowStatus, PostId, PostView, Service};
