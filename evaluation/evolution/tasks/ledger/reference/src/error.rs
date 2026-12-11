use std::fmt;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Error {
    InvalidRequestId,
    InvalidQuantity,
    InvalidPrice,
    InvalidPercent,
    EmptyOrder,
    DuplicateSku,
    DuplicateOrder,
    UnknownOrder,
    UnknownCoupon,
    OutOfStock(String),
    AlreadyCancelled,
    AmountTooLarge,
    RequestConflict,
    Storage(String),
    Corrupt(String),
    #[cfg(feature = "level1")]
    DuplicateReservation,
    #[cfg(feature = "level1")]
    UnknownReservation,
    #[cfg(feature = "level1")]
    ReservationClosed,
    #[cfg(feature = "level1")]
    InvalidExpiry,
    #[cfg(feature = "level1")]
    ClockWentBackwards,
    #[cfg(feature = "level2")]
    InvalidCancel,
    #[cfg(feature = "level3")]
    UnknownSku,
    #[cfg(feature = "level3")]
    InvalidRename,
    #[cfg(feature = "level3")]
    PriceConflict,
    #[cfg(feature = "level5")]
    Locked,
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{self:?}")
    }
}

impl std::error::Error for Error {}

impl From<std::io::Error> for Error {
    fn from(error: std::io::Error) -> Self {
        Error::Storage(error.to_string())
    }
}
