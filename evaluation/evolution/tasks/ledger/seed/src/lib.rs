//! 在庫・価格・注文を管理するライブラリ。
//!
//! 状態はイベントの列から導く。設計と守るべき不変条件は ARCHITECTURE.md を参照。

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
pub use shop::Shop;
pub use state::{MoveReason, OrderStatus, OrderView, StockMove};
