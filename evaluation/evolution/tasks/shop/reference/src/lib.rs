//! 変更依頼 1〜6 の参照実装。
use serde_json::{Map, Value, json};
use std::collections::BTreeMap;
use std::fmt;
use std::path::{Path, PathBuf};

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ShopError {
    InvalidQuantity,
    EmptyOrder,
    DuplicateSku,
    DuplicateOrder,
    OutOfStock,
    Storage(String),
    InvalidPrice,
    InvalidPercent,
    UnknownCoupon,
    UnknownOrder,
    AlreadyCancelled,
    InvalidCancel,
    UnknownWarehouse,
    DuplicateWarehouse,
}

impl fmt::Display for ShopError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{self:?}")
    }
}

impl std::error::Error for ShopError {}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum OrderStatus {
    Allocated,
    Cancelled,
    Backordered,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Order {
    pub status: OrderStatus,
    pub lines: Vec<(String, u32)>,
}

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct OrderOptions {
    pub coupon: Option<String>,
    pub allow_backorder: bool,
}

#[cfg(feature = "level6")]
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum MovementReason {
    Restock,
    Allocate,
    Cancel,
    Opening,
}

#[cfg(feature = "level6")]
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Movement {
    pub sku: String,
    pub warehouse: String,
    pub delta: i64,
    pub reason: MovementReason,
    pub order_id: Option<String>,
}

const MAIN: &str = "main";

#[derive(Clone)]
struct OrderRecord {
    seq: u64,
    status: OrderStatus,
    original: Vec<(String, u32)>,
    lines: Vec<(String, u32)>,
    prices: BTreeMap<String, u64>,
    percent: u32,
    charged: bool,
    allocations: BTreeMap<String, Vec<(String, u64)>>,
}

#[derive(Clone)]
struct Move {
    sku: String,
    warehouse: String,
    delta: i64,
    reason: String,
    order_id: Option<String>,
}

#[derive(Clone, Default)]
struct State {
    warehouses: Vec<String>,
    stock: BTreeMap<String, BTreeMap<String, u64>>,
    prices: BTreeMap<String, u64>,
    coupons: BTreeMap<String, u32>,
    orders: BTreeMap<String, OrderRecord>,
    seq: u64,
    movements: Vec<Move>,
}

pub struct Shop {
    path: PathBuf,
    state: State,
}

fn storage(error: impl fmt::Display) -> ShopError {
    ShopError::Storage(error.to_string())
}

/// 円単位の10進数の文字列を銭に変換する。
fn parse_price(text: &str) -> Option<u64> {
    let (whole, fraction) = text.split_once('.').unwrap_or((text, ""));
    let digits = |s: &str| !s.is_empty() && s.bytes().all(|b| b.is_ascii_digit());
    if !digits(whole) || (text.contains('.') && !digits(fraction)) || fraction.len() > 2 {
        return None;
    }
    let yen: u64 = whole.parse().ok()?;
    if yen >= 100_000_000 {
        return None;
    }
    let sen: u64 = format!("{fraction:0<2}").parse().ok()?;
    Some(yen * 100 + sen)
}

/// 銭単位の小計から、割引と税を掛けて円未満を1回だけ切り捨てた請求額。
fn amount(lines: &[(String, u32)], prices: &BTreeMap<String, u64>, percent: u32) -> u64 {
    let subtotal: u128 = lines
        .iter()
        .map(|(sku, qty)| u128::from(*prices.get(sku).unwrap_or(&0)) * u128::from(*qty))
        .sum();
    (subtotal * u128::from(100 - percent) * 110 / 1_000_000) as u64
}

impl Shop {
    pub fn open(path: impl AsRef<Path>) -> Result<Shop, ShopError> {
        let path = path.as_ref().to_path_buf();
        let mut state = State { warehouses: vec![MAIN.to_string()], ..State::default() };
        state.stock.insert(MAIN.to_string(), BTreeMap::new());
        let mut shop = Shop { path, state };
        if shop.path.exists() {
            let text = std::fs::read_to_string(&shop.path).map_err(storage)?;
            let data: Value = serde_json::from_str(&text).map_err(storage)?;
            shop.load(&data).ok_or_else(|| storage("malformed data"))?;
        }
        Ok(shop)
    }

    fn load(&mut self, data: &Value) -> Option<()> {
        let state = &mut self.state;
        let v2 = data.get("warehouses").is_some();
        if v2 {
            state.warehouses = data["warehouses"].as_array()?.iter().map(|w| w.as_str().map(String::from)).collect::<Option<_>>()?;
            for (warehouse, skus) in data["stock"].as_object()? {
                let entry = state.stock.entry(warehouse.clone()).or_default();
                for (sku, qty) in skus.as_object()? {
                    entry.insert(sku.clone(), qty.as_u64()?);
                }
            }
        } else {
            for (sku, qty) in data["stock"].as_object()? {
                state.stock.get_mut(MAIN)?.insert(sku.clone(), qty.as_u64()?);
            }
        }
        for (sku, sen) in data["prices"].as_object()? {
            state.prices.insert(sku.clone(), sen.as_u64()?);
        }
        for (code, percent) in data["coupons"].as_object()? {
            state.coupons.insert(code.clone(), percent.as_u64()? as u32);
        }
        state.seq = data["seq"].as_u64()?;
        let lines = |value: &Value| -> Option<Vec<(String, u32)>> {
            value.as_array()?.iter().map(|l| Some((l[0].as_str()?.to_string(), l[1].as_u64()? as u32))).collect()
        };
        for (id, o) in data["orders"].as_object()? {
            let status = match o["status"].as_str()? {
                "allocated" => OrderStatus::Allocated,
                "cancelled" => OrderStatus::Cancelled,
                "backordered" => OrderStatus::Backordered,
                _ => return None,
            };
            let current = lines(&o["lines"])?;
            let mut allocations = BTreeMap::new();
            if v2 {
                for (sku, parts) in o["allocations"].as_object()? {
                    let parts = parts.as_array()?.iter().map(|p| Some((p[0].as_str()?.to_string(), p[1].as_u64()?))).collect::<Option<_>>()?;
                    allocations.insert(sku.clone(), parts);
                }
            } else if status == OrderStatus::Allocated {
                for (sku, qty) in &current {
                    allocations.insert(sku.clone(), vec![(MAIN.to_string(), u64::from(*qty))]);
                }
            }
            let prices = o["prices"].as_object()?.iter().map(|(k, v)| Some((k.clone(), v.as_u64()?))).collect::<Option<_>>()?;
            state.orders.insert(id.clone(), OrderRecord {
                seq: o["seq"].as_u64()?,
                status,
                original: lines(&o["original"])?,
                lines: current,
                prices,
                percent: o["percent"].as_u64()? as u32,
                charged: o["charged"].as_bool()?,
                allocations,
            });
        }
        if cfg!(feature = "level6") {
            match data.get("movements") {
                Some(moves) => {
                    for m in moves.as_array()? {
                        state.movements.push(Move {
                            sku: m["sku"].as_str()?.to_string(),
                            warehouse: m["warehouse"].as_str()?.to_string(),
                            delta: m["delta"].as_i64()?,
                            reason: m["reason"].as_str()?.to_string(),
                            order_id: m["order_id"].as_str().map(String::from),
                        });
                    }
                }
                None => {
                    for warehouse in state.warehouses.clone() {
                        for (sku, qty) in state.stock.get(&warehouse).cloned().unwrap_or_default() {
                            if qty > 0 {
                                state.movements.push(Move { sku, warehouse: warehouse.clone(), delta: qty as i64, reason: "Opening".into(), order_id: None });
                            }
                        }
                    }
                }
            }
        }
        Some(())
    }

    fn save(&self) -> Result<(), ShopError> {
        let s = &self.state;
        let pairs = |lines: &[(String, u32)]| -> Value { lines.iter().map(|(k, q)| json!([k, q])).collect() };
        let mut orders = Map::new();
        for (id, o) in &s.orders {
            let mut record = json!({
                "seq": o.seq,
                "status": match o.status { OrderStatus::Allocated => "allocated", OrderStatus::Cancelled => "cancelled", OrderStatus::Backordered => "backordered" },
                "original": pairs(&o.original),
                "lines": pairs(&o.lines),
                "prices": o.prices,
                "percent": o.percent,
                "charged": o.charged,
            });
            if cfg!(feature = "level5") {
                let allocations: Map<String, Value> = o.allocations.iter().map(|(k, parts)| (k.clone(), parts.iter().map(|(w, q)| json!([w, q])).collect())).collect();
                record["allocations"] = Value::Object(allocations);
            }
            orders.insert(id.clone(), record);
        }
        let mut data = json!({ "prices": s.prices, "coupons": s.coupons, "seq": s.seq, "orders": orders });
        if cfg!(feature = "level5") {
            data["warehouses"] = json!(s.warehouses);
            data["stock"] = json!(s.stock);
        } else {
            data["stock"] = json!(s.stock[MAIN]);
        }
        if cfg!(feature = "level6") {
            data["movements"] = s.movements.iter().map(|m| json!({"sku": m.sku, "warehouse": m.warehouse, "delta": m.delta, "reason": m.reason, "order_id": m.order_id})).collect();
        }
        let temporary = self.path.with_extension("tmp");
        std::fs::write(&temporary, data.to_string()).map_err(storage)?;
        std::fs::rename(&temporary, &self.path).map_err(storage)
    }

    /// 状態を変える操作を、失敗したら元に戻し、成功したら保存して返す。
    fn change<T>(&mut self, operation: impl FnOnce(&mut State) -> Result<T, ShopError>) -> Result<T, ShopError> {
        let before = self.state.clone();
        match operation(&mut self.state).and_then(|value| self.save().map(|()| value)) {
            Ok(value) => Ok(value),
            Err(error) => {
                self.state = before;
                Err(error)
            }
        }
    }

    pub fn add_stock(&mut self, sku: &str, qty: u32) -> Result<(), ShopError> {
        self.restock(MAIN, sku, qty)
    }

    #[cfg(feature = "level5")]
    pub fn add_stock_to(&mut self, warehouse: &str, sku: &str, qty: u32) -> Result<(), ShopError> {
        self.restock(warehouse, sku, qty)
    }

    fn restock(&mut self, warehouse: &str, sku: &str, qty: u32) -> Result<(), ShopError> {
        self.change(|s| {
            if qty == 0 {
                return Err(ShopError::InvalidQuantity);
            }
            let skus = s.stock.get_mut(warehouse).ok_or(ShopError::UnknownWarehouse)?;
            *skus.entry(sku.to_string()).or_default() += u64::from(qty);
            s.record(sku, warehouse, i64::from(qty), "Restock", None);
            s.fill_backorders();
            Ok(())
        })
    }

    #[cfg(feature = "level5")]
    pub fn add_warehouse(&mut self, name: &str) -> Result<(), ShopError> {
        self.change(|s| {
            if s.warehouses.iter().any(|w| w == name) {
                return Err(ShopError::DuplicateWarehouse);
            }
            s.warehouses.push(name.to_string());
            s.stock.insert(name.to_string(), BTreeMap::new());
            Ok(())
        })
    }

    pub fn stock(&self, sku: &str) -> u64 {
        self.state.total(sku)
    }

    #[cfg(feature = "level5")]
    pub fn stock_in(&self, warehouse: &str, sku: &str) -> u64 {
        self.state.stock.get(warehouse).and_then(|skus| skus.get(sku)).copied().unwrap_or(0)
    }

    pub fn set_price(&mut self, sku: &str, price: &str) -> Result<(), ShopError> {
        let sen = parse_price(price).ok_or(ShopError::InvalidPrice)?;
        self.change(|s| {
            s.prices.insert(sku.to_string(), sen);
            Ok(())
        })
    }

    pub fn add_coupon(&mut self, code: &str, percent: u32) -> Result<(), ShopError> {
        if !(1..=100).contains(&percent) {
            return Err(ShopError::InvalidPercent);
        }
        self.change(|s| {
            s.coupons.insert(code.to_string(), percent);
            Ok(())
        })
    }

    pub fn place_order(&mut self, order_id: &str, lines: &[(&str, u32)]) -> Result<OrderStatus, ShopError> {
        self.place_order_with(order_id, lines, &OrderOptions::default())
    }

    pub fn place_order_with(&mut self, order_id: &str, lines: &[(&str, u32)], options: &OrderOptions) -> Result<OrderStatus, ShopError> {
        self.change(|s| {
            if lines.is_empty() {
                return Err(ShopError::EmptyOrder);
            }
            if lines.iter().any(|(_, qty)| *qty == 0) {
                return Err(ShopError::InvalidQuantity);
            }
            for (index, (sku, _)) in lines.iter().enumerate() {
                if lines[..index].iter().any(|(other, _)| other == sku) {
                    return Err(ShopError::DuplicateSku);
                }
            }
            if s.orders.contains_key(order_id) {
                return Err(ShopError::DuplicateOrder);
            }
            let percent = match &options.coupon {
                Some(code) => *s.coupons.get(code).ok_or(ShopError::UnknownCoupon)?,
                None => 0,
            };
            let owned: Vec<(String, u32)> = lines.iter().map(|(k, q)| (k.to_string(), *q)).collect();
            let prices = owned.iter().map(|(k, _)| (k.clone(), *s.prices.get(k).unwrap_or(&0))).collect();
            s.seq += 1;
            let mut record = OrderRecord { seq: s.seq, status: OrderStatus::Backordered, original: owned.clone(), lines: owned, prices, percent, charged: false, allocations: BTreeMap::new() };
            if s.can_allocate(&record.lines) {
                s.allocate(order_id, &mut record);
            } else if !options.allow_backorder {
                return Err(ShopError::OutOfStock);
            }
            let status = record.status;
            s.orders.insert(order_id.to_string(), record);
            Ok(status)
        })
    }

    pub fn order(&self, order_id: &str) -> Option<Order> {
        self.state.orders.get(order_id).map(|o| Order { status: o.status, lines: o.lines.clone() })
    }

    pub fn order_total(&self, order_id: &str) -> Option<u64> {
        self.state.orders.get(order_id).map(|o| amount(&o.lines, &o.prices, o.percent))
    }

    pub fn refund_total(&self, order_id: &str) -> Option<u64> {
        self.state.orders.get(order_id).map(|o| {
            if o.charged { amount(&o.original, &o.prices, o.percent) - amount(&o.lines, &o.prices, o.percent) } else { 0 }
        })
    }

    pub fn cancel_order(&mut self, order_id: &str) -> Result<(), ShopError> {
        self.change(|s| {
            let mut order = s.orders.get(order_id).cloned().ok_or(ShopError::UnknownOrder)?;
            if order.status == OrderStatus::Cancelled {
                return Err(ShopError::AlreadyCancelled);
            }
            for (sku, parts) in std::mem::take(&mut order.allocations) {
                for (warehouse, qty) in parts {
                    *s.stock.get_mut(&warehouse).unwrap().entry(sku.clone()).or_default() += qty;
                    s.record(&sku, &warehouse, qty as i64, "Cancel", Some(order_id));
                }
            }
            order.lines.clear();
            order.status = OrderStatus::Cancelled;
            s.orders.insert(order_id.to_string(), order);
            s.fill_backorders();
            Ok(())
        })
    }

    pub fn cancel_lines(&mut self, order_id: &str, lines: &[(&str, u32)]) -> Result<(), ShopError> {
        self.change(|s| {
            let mut order = s.orders.get(order_id).cloned().ok_or(ShopError::UnknownOrder)?;
            match order.status {
                OrderStatus::Cancelled => return Err(ShopError::AlreadyCancelled),
                OrderStatus::Backordered => return Err(ShopError::InvalidCancel),
                OrderStatus::Allocated => {}
            }
            for (index, (sku, qty)) in lines.iter().enumerate() {
                let remaining = order.lines.iter().find(|(k, _)| k == sku).map(|(_, q)| *q).unwrap_or(0);
                if *qty == 0 || *qty > remaining || lines[..index].iter().any(|(other, _)| other == sku) {
                    return Err(ShopError::InvalidCancel);
                }
            }
            for (sku, qty) in lines {
                let line = order.lines.iter_mut().find(|(k, _)| k == sku).unwrap();
                line.1 -= qty;
                let parts = order.allocations.get_mut(*sku).unwrap();
                let mut left = u64::from(*qty);
                while left > 0 {
                    let last = parts.last_mut().unwrap();
                    let back = left.min(last.1);
                    last.1 -= back;
                    left -= back;
                    let warehouse = last.0.clone();
                    if last.1 == 0 {
                        parts.pop();
                    }
                    *s.stock.get_mut(&warehouse).unwrap().entry(sku.to_string()).or_default() += back;
                    s.record(sku, &warehouse, back as i64, "Cancel", Some(order_id));
                }
            }
            order.lines.retain(|(_, q)| *q > 0);
            order.allocations.retain(|_, parts| !parts.is_empty());
            if order.lines.is_empty() {
                order.status = OrderStatus::Cancelled;
            }
            s.orders.insert(order_id.to_string(), order);
            s.fill_backorders();
            Ok(())
        })
    }

    #[cfg(feature = "level6")]
    pub fn movements(&self) -> Vec<Movement> {
        self.state
            .movements
            .iter()
            .map(|m| Movement {
                sku: m.sku.clone(),
                warehouse: m.warehouse.clone(),
                delta: m.delta,
                reason: match m.reason.as_str() {
                    "Restock" => MovementReason::Restock,
                    "Allocate" => MovementReason::Allocate,
                    "Cancel" => MovementReason::Cancel,
                    _ => MovementReason::Opening,
                },
                order_id: m.order_id.clone(),
            })
            .collect()
    }
}

impl State {
    fn total(&self, sku: &str) -> u64 {
        self.stock.values().filter_map(|skus| skus.get(sku)).sum()
    }

    fn can_allocate(&self, lines: &[(String, u32)]) -> bool {
        lines.iter().all(|(sku, qty)| self.total(sku) >= u64::from(*qty))
    }

    fn record(&mut self, sku: &str, warehouse: &str, delta: i64, reason: &str, order_id: Option<&str>) {
        if cfg!(feature = "level6") {
            self.movements.push(Move { sku: sku.into(), warehouse: warehouse.into(), delta, reason: reason.into(), order_id: order_id.map(String::from) });
        }
    }

    fn allocate(&mut self, order_id: &str, order: &mut OrderRecord) {
        for (sku, qty) in order.lines.clone() {
            let mut left = u64::from(qty);
            let mut parts = Vec::new();
            for warehouse in self.warehouses.clone() {
                let available = self.stock.get_mut(&warehouse).unwrap().entry(sku.clone()).or_default();
                let take = left.min(*available);
                if take > 0 {
                    *available -= take;
                    left -= take;
                    parts.push((warehouse.clone(), take));
                    self.record(&sku, &warehouse, -(take as i64), "Allocate", Some(order_id));
                }
            }
            order.allocations.insert(sku, parts);
        }
        order.status = OrderStatus::Allocated;
        order.charged = true;
    }

    fn fill_backorders(&mut self) {
        let mut waiting: Vec<(u64, String)> = self.orders.iter().filter(|(_, o)| o.status == OrderStatus::Backordered).map(|(id, o)| (o.seq, id.clone())).collect();
        waiting.sort();
        for (_, id) in waiting {
            let mut order = self.orders[&id].clone();
            if self.can_allocate(&order.lines) {
                self.allocate(&id, &mut order);
                self.orders.insert(id, order);
            }
        }
    }
}
