//! コマンドを検証し、起きることをイベントで表す。状態は読むだけ（ARCHITECTURE.md の不変条件 1）。

use std::collections::BTreeSet;

use crate::command::{Command, Outcome};
use crate::error::Error;
use crate::event::Event;
use crate::money::{self, Money};
use crate::state::{OrderStatus, State};

const PRICE_LIMIT_SEN: i64 = 100_000_000 * 100;

pub(crate) fn decide(state: &State, command: &Command) -> Result<(Vec<Event>, Outcome), Error> {
    match command {
        Command::Receive { sku, qty } => {
            if *qty == 0 {
                return Err(Error::InvalidQuantity);
            }
            Ok((
                vec![Event::StockReceived {
                    sku: sku.clone(),
                    qty: *qty,
                }],
                Outcome::Done,
            ))
        }
        Command::SetPrice { sku, price } => {
            if !(0..PRICE_LIMIT_SEN).contains(&price.sen()) {
                return Err(Error::InvalidPrice);
            }
            Ok((
                vec![Event::PriceSet {
                    sku: sku.clone(),
                    price: *price,
                }],
                Outcome::Done,
            ))
        }
        Command::AddCoupon { code, percent } => {
            if !(1..=100).contains(percent) {
                return Err(Error::InvalidPercent);
            }
            Ok((
                vec![Event::CouponAdded {
                    code: code.clone(),
                    percent: *percent,
                }],
                Outcome::Done,
            ))
        }
        Command::PlaceOrder {
            order_id,
            lines,
            coupon,
        } => place_order(state, order_id, lines, coupon.as_deref()),
        Command::CancelOrder { order_id } => {
            let order = state.orders.get(order_id).ok_or(Error::UnknownOrder)?;
            if order.status == OrderStatus::Cancelled {
                return Err(Error::AlreadyCancelled);
            }
            let refund = order.total;
            Ok((
                vec![Event::OrderCancelled {
                    order_id: order_id.clone(),
                    refund,
                }],
                Outcome::OrderCancelled { refund },
            ))
        }
    }
}

fn place_order(
    state: &State,
    order_id: &str,
    lines: &[(String, u32)],
    coupon: Option<&str>,
) -> Result<(Vec<Event>, Outcome), Error> {
    if state.orders.contains_key(order_id) {
        return Err(Error::DuplicateOrder);
    }
    if lines.is_empty() {
        return Err(Error::EmptyOrder);
    }
    if lines.iter().any(|(_, qty)| *qty == 0) {
        return Err(Error::InvalidQuantity);
    }
    let mut seen = BTreeSet::new();
    if !lines.iter().all(|(sku, _)| seen.insert(sku.as_str())) {
        return Err(Error::DuplicateSku);
    }
    let percent = match coupon {
        Some(code) => *state.coupons.get(code).ok_or(Error::UnknownCoupon)?,
        None => 0,
    };
    if let Some((sku, _)) = lines
        .iter()
        .find(|(sku, qty)| state.stock(sku) < u64::from(*qty))
    {
        return Err(Error::OutOfStock(sku.clone()));
    }
    let unit_prices: Vec<Money> = lines
        .iter()
        .map(|(sku, _)| state.prices.get(sku).copied().unwrap_or(Money::ZERO))
        .collect();
    let total = money::charge(money::subtotal(lines, &unit_prices), percent)?;
    Ok((
        vec![Event::OrderPlaced {
            order_id: order_id.to_string(),
            lines: lines.to_vec(),
            unit_prices,
            percent,
            total,
        }],
        Outcome::OrderPlaced { total },
    ))
}
