use std::fmt;

/// 操作の失敗。
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Error {
    /// request_id が空。
    InvalidRequestId,
    /// 数量が 0。
    InvalidQuantity,
    /// 金額の文字列が不正、または範囲外。
    InvalidPrice,
    /// 割引率が 1〜100 の外。
    InvalidPercent,
    /// 明細が空。
    EmptyOrder,
    /// 同じ SKU が明細に2回以上ある。
    DuplicateSku,
    /// 同じ注文 ID がすでにある。
    DuplicateOrder,
    /// 登録のない注文 ID。
    UnknownOrder,
    /// 登録のないクーポン。
    UnknownCoupon,
    /// 在庫が足りない SKU。
    OutOfStock(String),
    /// すでに取り消した注文。
    AlreadyCancelled,
    /// 金額が i64 の銭に収まらない。
    AmountTooLarge,
    /// 同じ request_id で違うコマンドが来た。
    RequestConflict,
    /// ファイルの読み書きに失敗した。
    Storage(String),
    /// データファイルの内容が不正。
    Corrupt(String),
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Error::InvalidRequestId => write!(f, "request_id が空です"),
            Error::InvalidQuantity => write!(f, "数量は 1 以上でなければなりません"),
            Error::InvalidPrice => write!(f, "金額が不正です"),
            Error::InvalidPercent => write!(f, "割引率は 1〜100 でなければなりません"),
            Error::EmptyOrder => write!(f, "明細が空です"),
            Error::DuplicateSku => write!(f, "同じ SKU が明細に複数あります"),
            Error::DuplicateOrder => write!(f, "同じ注文 ID がすでにあります"),
            Error::UnknownOrder => write!(f, "登録のない注文です"),
            Error::UnknownCoupon => write!(f, "登録のないクーポンです"),
            Error::OutOfStock(sku) => write!(f, "在庫が足りません: {sku}"),
            Error::AlreadyCancelled => write!(f, "すでに取り消した注文です"),
            Error::AmountTooLarge => write!(f, "金額が大きすぎます"),
            Error::RequestConflict => write!(f, "同じ request_id で違うコマンドが送られました"),
            Error::Storage(detail) => write!(f, "保存に失敗しました: {detail}"),
            Error::Corrupt(detail) => write!(f, "データファイルが不正です: {detail}"),
        }
    }
}

impl std::error::Error for Error {}

impl From<std::io::Error> for Error {
    fn from(error: std::io::Error) -> Self {
        Error::Storage(error.to_string())
    }
}
