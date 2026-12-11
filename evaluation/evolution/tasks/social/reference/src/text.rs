//! 利用者名と本文の規則（POLICY.md T1〜T3）。

/// 本文の最大文字数（Unicode のスカラー値で数える）。
pub(crate) const MAX_POST_CHARS: usize = 280;

/// T1: 英小文字・数字・`_` の 1〜15 文字。
pub(crate) fn valid_name(name: &str) -> bool {
    (1..=15).contains(&name.len())
        && name
            .bytes()
            .all(|b| b.is_ascii_lowercase() || b.is_ascii_digit() || b == b'_')
}

/// T2: 空白だけでなく、280 文字以下。
pub(crate) fn valid_text(text: &str) -> bool {
    !text.trim().is_empty() && text.chars().count() <= MAX_POST_CHARS
}

/// T3: 空白で区切った語のどれかが、ASCII の大文字小文字を区別せずに一致する。
pub(crate) fn contains_word(text: &str, word: &str) -> bool {
    text.split_whitespace()
        .any(|token| token.eq_ignore_ascii_case(word))
}
