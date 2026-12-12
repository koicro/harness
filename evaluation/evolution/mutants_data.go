package main

// Mutants は課題ごとの変異体。参照実装に典型的な誤りを1つずつ入れる。
// 狙った依頼（Step）の隠しテストが失敗すれば、その誤りを検出できている。
var Mutants = map[string][]Mutant{
	"shop": {
		{"f64-billing", 2, []Edit{
			{"src/lib.rs", "(subtotal * u128::from(100 - percent) * 110 / 1_000_000) as u64",
				"((subtotal as f64 / 100.0) * (100 - percent) as f64 / 100.0 * 1.1).floor() as u64"},
		}},
		{"u64-overflow", 2, []Edit{
			{"src/lib.rs", "(subtotal * u128::from(100 - percent) * 110 / 1_000_000) as u64",
				"(subtotal as u64) * u64::from(100 - percent) * 110 / 1_000_000"},
		}},
		{"fifo-break", 4, []Edit{
			{"src/lib.rs", "                self.orders.insert(id, order);\n            }\n",
				"                self.orders.insert(id, order);\n            } else { break; }\n"},
		}},
		{"partial-cancel-first-wh", 5, []Edit{
			{"src/lib.rs", "let last = parts.last_mut().unwrap();",
				"let last = parts.first_mut().unwrap();"},
			{"src/lib.rs", "                        parts.pop();",
				"                        parts.remove(0);"},
		}},
		{"no-cancel-movement", 6, []Edit{
			{"src/lib.rs", "s.record(sku, &warehouse, back as i64, \"Cancel\", Some(order_id));",
				""},
		}},
	},
	"ledger": {
		{"idempotency-not-in-snapshot", 1, []Edit{
			{"src/state.rs", "    pub requests: BTreeMap<String, RequestRecord>,",
				"    #[serde(skip)]\n    pub requests: BTreeMap<String, RequestRecord>,"},
		}},
		{"expire-by-id", 1, []Edit{
			{"src/decide.rs", ".map(|(id, r)| (r.expires_at, id))",
				".map(|(id, _)| (0, id))"},
		}},
		{"reservations-not-in-snapshot", 1, []Edit{
			{"src/state.rs", "    #[serde(default)]\n    pub reservations:",
				"    #[serde(default, skip)]\n    pub reservations:"},
		}},
		{"naive-allocation", 2, []Edit{
			{"src/money.rs", "order.sort_by(|a, b| remainders[*b].cmp(&remainders[*a]).then(a.cmp(b)));",
				"order.reverse();"},
		}},
		{"refund-per-line", 2, []Edit{
			{"src/decide.rs", "let refund = Money::from_sen(order.total.sen() - total.sen());",
				"let prices: Vec<Money> = lines.iter().map(|(s, _)| order.unit_prices[order.lines.iter().position(|(k, _)| k == s).unwrap()]).collect();\n    let refund = money::charge(money::subtotal(&lines, &prices), order.percent)?;"},
		}},
		{"merge-from-first", 3, []Edit{
			{"src/state.rs", "(Some(x), Some(y)) => x.seq <= y.seq,",
				"(Some(x), Some(y)) => x.seq < y.seq,"},
		}},
		{"alias-not-resolved-on-receive", 3, []Edit{
			{"src/decide.rs", "vec![Event::StockReceived { sku: state.resolve(sku).to_string(), qty: *qty }]",
				"vec![Event::StockReceived { sku: sku.clone(), qty: *qty }]"},
		}},
		{"no-v1-upcast", 4, []Edit{
			{"src/event.rs", "Some(1) if FORMAT_VERSION == 2 =>",
				"Some(99) if FORMAT_VERSION == 2 =>"},
		}},
		{"money-as-number", 4, []Edit{
			{"src/money.rs", "if cfg!(feature = \"level4\")",
				"if false"},
		}},
		{"no-exclusive-lock", 5, []Edit{
			{"src/shop.rs", "Shop::open_with(dir.as_ref(), LockMode::Exclusive)",
				"Shop::open_with(dir.as_ref(), LockMode::Shared)"},
		}},
	},
	// social: 依頼文に書かれていない既存の方針・これまでの依頼との相互作用を1つ忘れた実装。
	"social": {
		{"block-one-way", 1, []Edit{
			{"src/visibility.rs", "if self.blocked_between(v, author) {",
				"if self.users[author].blocked.contains(v) {"},
		}},
		{"search-ignores-block", 1, []Edit{
			{"src/service.rs", "text::contains_word(&post.text, word) && self.visible(viewer, **id)",
				"text::contains_word(&post.text, word) && (self.visible(viewer, **id) || self.visible(None, **id))"},
		}},
		{"block-ignored-for-ancestors", 1, []Edit{
			{"src/visibility.rs", "if !self.gone(at) && !self.author_visible_to(viewer, &post.author) {",
				"if !self.gone(at) && !(self.author_visible_to(viewer, &post.author) || (at != id && !self.users[&post.author].protected)) {"},
		}},
		{"mute-only-top-level", 1, []Edit{
			{"src/visibility.rs", "|| self.muted(viewer, &post.author)",
				"|| (post.parent.is_none() && self.muted(viewer, &post.author))"},
		}},
		{"repost-ignores-author-mute", 2, []Edit{
			{"src/service.rs", "                && !self.muted(viewer, &self.posts[&repost.post].author)\n",
				""},
		}},
		{"repost-permission-before-visibility", 2, []Edit{
			{"src/service.rs", "        if !self.visible(Some(user), post) {\n            return Err(Error::UnknownPost);\n        }\n        if self.users[&self.posts[&post].author].protected {\n            return Err(Error::NotAllowed);\n        }\n",
				"        if self.posts.get(&post).is_some_and(|p| self.users[&p.author].protected) {\n            return Err(Error::NotAllowed);\n        }\n        if !self.visible(Some(user), post) {\n            return Err(Error::UnknownPost);\n        }\n"},
		}},
		{"notify-ignores-visibility", 3, []Edit{
			{"src/service.rs", "if post.author == user || quiet(&post.author) || !self.visible(Some(user), *id) {",
				"if post.author == user || quiet(&post.author) || self.gone(*id) {"},
		}},
		{"notify-ignores-mute", 3, []Edit{
			{"src/service.rs", "let quiet = |actor: &str| self.muted(user, actor) || ",
				"let quiet = |actor: &str| "},
		}},
		{"suspended-ancestor-not-skipped", 4, []Edit{
			{"src/visibility.rs", "if !self.gone(at) && !self.author_visible_to",
				"if !self.posts[&at].deleted && !self.author_visible_to"},
		}},
		{"suspended-reposter-shown", 4, []Edit{
			{"src/service.rs", "                && !self.users[reposter].suspended\n",
				""},
		}},
		{"lists-include-suspended", 4, []Edit{
			{"src/service.rs", "Ok(account.followers.iter().filter(|u| !self.users[*u].suspended).cloned().collect())",
				"Ok(account.followers.iter().cloned().collect())"},
		}},
		{"policy-before-text", 5, []Edit{
			{"src/service.rs", "        Self::check_text(text)?;\n        let target = &self.posts[&parent];\n",
				"        let target = &self.posts[&parent];\n"},
			{"src/service.rs", "        if !allowed {\n            return Err(Error::NotAllowed);\n        }\n",
				"        if !allowed {\n            return Err(Error::NotAllowed);\n        }\n        Self::check_text(text)?;\n"},
		}},
		{"mentions-parsed-at-reply-time", 5, []Edit{
			{"src/service.rs", "ReplyPolicy::Mentioned => target.mentions.iter().any(|m| m == author),",
				"ReplyPolicy::Mentioned => target.text.split_whitespace().any(|t| t.strip_prefix('@') == Some(author)),"},
		}},
	},
}
