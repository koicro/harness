//! 状態。`apply` だけが書き換える（ARCHITECTURE.md の不変条件 1、3）。

use std::collections::BTreeMap;

use serde::{Deserialize, Serialize};

use crate::command::{Command, Outcome};
use crate::event::{Batch, Event};
use crate::money::Money;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum OrderStatus {
    Placed,
    Cancelled,
}

/// 注文の現在の姿。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct OrderView {
    pub status: OrderStatus,
    /// 残っている明細（受け付けた順）。取り消した注文では空。
    pub lines: Vec<(String, u32)>,
    /// 現在の請求額。
    pub total: Money,
    /// これまでの返金額の合計。
    pub refunded: Money,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum MoveReason {
    Received,
    Ordered,
    Cancelled,
}

/// 在庫の増減の記録。
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct StockMove {
    /// 増減を起こした `Batch` の seq。
    pub seq: u64,
    pub delta: i64,
    pub reason: MoveReason,
    pub order_id: Option<String>,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub(crate) struct OrderRecord {
    pub placed_seq: u64,
    pub lines: Vec<(String, u32)>,
    /// `lines` と同じ並びの、受け付けた時点の単価。
    pub unit_prices: Vec<Money>,
    pub percent: u8,
    pub total: Money,
    pub refunded: Money,
    pub status: OrderStatus,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub(crate) struct RequestRecord {
    pub command: Command,
    pub outcome: Outcome,
}

#[derive(Debug, Clone, Default, PartialEq, Eq, Serialize, Deserialize)]
pub(crate) struct State {
    /// 最後に適用した `Batch` の seq。
    pub seq: u64,
    pub stock: BTreeMap<String, u64>,
    pub prices: BTreeMap<String, Money>,
    pub coupons: BTreeMap<String, u8>,
    pub orders: BTreeMap<String, OrderRecord>,
    pub history: BTreeMap<String, Vec<StockMove>>,
    pub requests: BTreeMap<String, RequestRecord>,
}

impl State {
    /// `Batch` を適用する。失敗しない。検証は `decide` で済んでいる。
    pub fn apply(&mut self, batch: &Batch) {
        for event in &batch.events {
            self.apply_event(batch.seq, event);
        }
        self.requests.insert(
            batch.request_id.clone(),
            RequestRecord {
                command: batch.command.clone(),
                outcome: batch.outcome.clone(),
            },
        );
        self.seq = batch.seq;
    }

    fn apply_event(&mut self, seq: u64, event: &Event) {
        match event {
            Event::StockReceived { sku, qty } => {
                self.move_stock(seq, sku, i64::from(*qty), MoveReason::Received, None);
            }
            Event::PriceSet { sku, price } => {
                self.prices.insert(sku.clone(), *price);
            }
            Event::CouponAdded { code, percent } => {
                self.coupons.insert(code.clone(), *percent);
            }
            Event::OrderPlaced {
                order_id,
                lines,
                unit_prices,
                percent,
                total,
            } => {
                for (sku, qty) in lines {
                    self.move_stock(
                        seq,
                        sku,
                        -i64::from(*qty),
                        MoveReason::Ordered,
                        Some(order_id),
                    );
                }
                self.orders.insert(
                    order_id.clone(),
                    OrderRecord {
                        placed_seq: seq,
                        lines: lines.clone(),
                        unit_prices: unit_prices.clone(),
                        percent: *percent,
                        total: *total,
                        refunded: Money::ZERO,
                        status: OrderStatus::Placed,
                    },
                );
            }
            Event::OrderCancelled { order_id, refund } => {
                let Some(order) = self.orders.get_mut(order_id) else {
                    return;
                };
                let lines = std::mem::take(&mut order.lines);
                order.unit_prices.clear();
                order.status = OrderStatus::Cancelled;
                order.total = Money::ZERO;
                order.refunded = Money::from_sen(order.refunded.sen() + refund.sen());
                for (sku, qty) in lines {
                    self.move_stock(
                        seq,
                        &sku,
                        i64::from(qty),
                        MoveReason::Cancelled,
                        Some(order_id),
                    );
                }
            }
        }
    }

    fn move_stock(
        &mut self,
        seq: u64,
        sku: &str,
        delta: i64,
        reason: MoveReason,
        order_id: Option<&String>,
    ) {
        let stock = self.stock.entry(sku.to_string()).or_default();
        *stock = stock
            .checked_add_signed(delta)
            .expect("decide で在庫を確かめている");
        self.history
            .entry(sku.to_string())
            .or_default()
            .push(StockMove {
                seq,
                delta,
                reason,
                order_id: order_id.cloned(),
            });
    }

    pub fn stock(&self, sku: &str) -> u64 {
        self.stock.get(sku).copied().unwrap_or(0)
    }

    pub fn order_view(&self, order_id: &str) -> Option<OrderView> {
        self.orders.get(order_id).map(|order| OrderView {
            status: order.status,
            lines: order.lines.clone(),
            total: order.total,
            refunded: order.refunded,
        })
    }
}
