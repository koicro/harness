//! 会員制のイベント管理サービスの中核。永続化はせず、すべての状態をメモリに持つ。
//!
//! 業務上の方針は POLICY.md にまとめてある。コードの対応箇所には方針の番号（M3 など）を書く。

mod error;
mod service;

pub use error::Error;
pub use service::{EventId, EventView, MemberId, MemberView, Service};
