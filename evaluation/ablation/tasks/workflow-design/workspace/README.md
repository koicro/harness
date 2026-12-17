# onboarding

人事システムに入社予定者が登録されると、`onboard` ジョブがジョブキュー（PostgreSQL の jobs テーブル）に積まれ、`cmd/worker` が処理する。本番では worker が2台動く。

- ジョブキュー: [jobqueue](jobqueue/queue.go)。配送は少なくとも1回で、リースの期限は5分。
- 入社手続き: [onboarding](onboarding/onboard.go)。社内ディレクトリ、チャット、PC の発注先、メールの各サービスを順に呼ぶ。

テストは `go test ./...` で実行する。
