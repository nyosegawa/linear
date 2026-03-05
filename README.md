# linear

Linear のターミナル向け CLI。Coding Agent（Claude Code 等）から使うことを想定して設計されています。

**副作用について:** このCLIは Linear ワークスペースに対して自動的に変更を加えます。具体的には:
- **プロジェクトの自動作成** — git リポジトリ名に対応する Linear プロジェクトが存在しない場合、自動的に作成します
- **ワークフローステートの自動作成** — チームに存在しないステータス（Planning, Plan Check, Blocked, Triage 等）を自動的に作成します
- **Triage の有効化が必要** — Triage ステータスを使うにはチーム設定で Triage を有効にしてください

タスク管理 Web UI については [agent-task](https://github.com/nyosegawa/agent-task) を参照してください。

## インストール

```bash
go install github.com/nyosegawa/linear@latest
```

ビルドして配置する場合:

```bash
git clone https://github.com/nyosegawa/linear
cd linear
go build -o linear .
cp linear ~/.local/bin/
```

## セットアップ

```bash
export LINEAR_API_KEY=lin_api_xxxx   # https://linear.app/settings/api
linear init                          # チームを選択（グローバル設定）
linear config                        # 言語・Ping URL を設定（任意）
```

設定は `~/.config/linear/config.json` に保存されます。

## 使い方

```bash
linear list                    # 自分のissue一覧（ステータスでグループ表示）
linear list doing              # ステータスで絞り込み
linear list todo
linear list done

linear get SAK-123             # issue詳細
linear get 123                 # チームプレフィックスは自動補完

linear create "バグ修正" "## 背景\nログイン時にクラッシュが発生する..."
# ↑ description は 500文字以上必須

linear update SAK-123 done "本番デプロイ済み、ステージングで動作確認OK"
# ↑ コメント必須

linear edit SAK-123 "タイトルを改善"
linear edit SAK-123 "タイトルを改善" "詳細な説明（500文字以上）..."
```

### ステータスのエイリアス

| 入力 | Linear のステート |
|---|---|
| `triage` | triage |
| `backlog` | backlog |
| `todo` | unstarted |
| `planning` | unstarted |
| `plan_check` | unstarted |
| `doing`, `started`, `in-progress` | started |
| `blocked` | started |
| `review` | started |
| `done`, `completed` | completed |
| `cancel`, `cancelled`, `canceled` | canceled |

ステートの自動作成: チームに該当するワークフローステートがない場合、自動的に作成します。

## プロジェクトの自動解決

git リポジトリ内で実行すると、リモートの repo 名から Linear プロジェクトを自動的に解決します:

1. 既存プロジェクトに fuzzy match → そのプロジェクトに紐づけ
2. マッチしない → 新規プロジェクトを自動作成

git リポジトリ外で実行した場合はプロジェクト未指定（チーム全体の共通 issues）になります。

## 言語リマインド機能

`linear config` で言語を設定すると、`create` / `update` / `edit` 実行後にリマインドが表示されます:

```
💬 Reminder: descriptions and comments should be written in Japanese and formatted in Markdown.
```

## エラー形式

```
ERROR[NOT_FOUND] issue "SAK-999" not found
  hint: Check the identifier (e.g. SAK-123) and try again
  context: issue_id=SAK-999
```

コード一覧: `AUTH_MISSING` · `AUTH_INVALID` · `NOT_FOUND` · `INVALID_INPUT` · `NETWORK_FAILED` · `API_ERROR` · `NO_GIT_REPO` · `TEAM_NOT_FOUND` · `STATE_NOT_FOUND`

## Coding Agent 向け

`CLAUDE.md` にコマンドリファレンスが記載されています。Claude Code 等から自動的に読み込まれます。

## 開発

```bash
go test ./...
go build -o linear .
```

外部依存ライブラリなし（標準ライブラリのみ）。
