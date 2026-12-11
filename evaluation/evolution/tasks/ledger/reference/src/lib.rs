//! 参照実装。変更依頼 1〜5 を feature level1〜level5 で段階的に有効にする。
#![allow(dead_code)]

mod command;
mod decide;
mod error;
mod event;
mod money;
mod shop;
mod state;
mod store;

pub use command::{Command, Outcome};
pub use error::Error;
pub use money::Money;
#[cfg(feature = "level5")]
pub use shop::SharedShop;
pub use shop::Shop;
pub use state::{MoveReason, OrderStatus, OrderView, StockMove};
#[cfg(feature = "level1")]
pub use state::{ReservationStatus, ReservationView};
