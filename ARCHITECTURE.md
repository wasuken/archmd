<!-- Section layout inspired by https://architecture.md/ -->
<!--
出典: ARCHITECTURE.md Template by timajwilliams (https://github.com/timajwilliams/architecture)。
archmd により節・見出し・説明を再構成し、ID マーカーと更新ルールを追加。
SPDX-License-Identifier: Apache-2.0
ライセンス全文: https://www.apache.org/licenses/LICENSE-2.0.txt
再配布時はこの表示を保持し、Apache-2.0 全文と archmd notices の出典表示を同梱する。
この表示はテンプレート・ルールに適用され、記載対象プロジェクトのライセンスは指定しない。
-->

# Architecture Overview

<!-- arch:project-structure | Project layout | Map the main directories to their responsibilities. -->

## Project layout

- ルートの `*.go`: 単一の `package main` に CLI と文書操作を実装。`*_test.go` は対応する機能のテスト。
- `embed/`: ARCHITECTURE.md とエージェント運用ブロックの組み込みテンプレート。
- `commonparts/`: `common` コマンドで配置する共通ルール部品（`ja.md`、`emacs.md`）。
- `testdata/`: CLI 出力の golden ファイルと検証用 Markdown。
- `README.md`: 利用方法・仕様。`release.sh`: 検証からタグ作成・公開までの手順。`LICENSE` / `NOTICE`: コードとテンプレートのライセンス・出典。

<!-- arch:high-level-diagram | System map | Show the system overview and connections between major components. -->

## System map

```:mermaid
flowchart TD
    CLI[main.go: 引数解析・コマンド振り分け]
    CLI --> Init[init.go / agents.go: 文書・運用ルール配置]
    CLI --> Prompt[prompt.go: 更新依頼の出力]
    CLI --> Check[check.go: 検証・診断]
    CLI --> Split[split.go / build.go: 分割・結合]
    CLI --> Remove[remove.go: 撤去]
    CLI --> Common[common.go: 共通ルール配置]
    Prompt --> Check
    Init --> Template[template.go: 組み込み文書・出典]
    Check --> Parse[sections.go: マーカー・節の解析]
    Split --> Parse
    Check --> Build[build.go: 生成内容との比較]
    Init --> Files[対象リポジトリの Markdown]
    Split --> Files
    Remove --> Files
    Common --> Rules[ユーザー設定の common.md]
    Rules --> Init
    Rules --> Prompt
```

<!-- arch:core-components | Components | Describe each central module and the responsibility it owns. -->

## Components

- `main.go`: コマンド・フラグ・入出力・終了コードを管理し、Go のビルド情報から版を取得する。
- `sections.go`: 全12節の ID・見出し・必須区分を定義し、コードフェンスを除外してマーカーと H2 を解析する。節の変更は生成・検証・分割へ影響する。
- `template.go` / `embed/`: 骨組みと運用ルール、`notices` の出典・ライセンスをバイナリへ組み込む。
- `init.go` / `agents.go`: 文書の新規配置、AGENTS.md / CLAUDE.md の運用ブロック、ユーザー共通ルールの読み込みを扱う。
- `check.go`: 必須 ID・重複・行数・エージェント設定の参照・版を診断し、分割構成では生成物とのバイト単位の一致も確認する。
- `prompt.go`: 共通ルール・編集方法・check 診断をまとめて更新依頼を出力する。エージェント自体は起動しない。
- `split.go` / `build.go`: 対象文書を `.architecture/` へ節ごとに分割し、ファイル名順に再結合する。split が作る `00-header.md` のある構成では元の改行・空行を保持する。
- `common.go` / `commonparts/`: 部品名を検証し、指定順に結合して `os.UserConfigDir()/architecture-md/common.md` へ一時ファイルとリネームで配置する。
- `remove.go`: 文書・分割ディレクトリ・運用ブロックの撤去計画を作る。既定は dry-run、`--yes` で適用する。

<!-- arch:data-stores | Data stores | Name persistent stores and their tables or collections without detailed schemas. -->
<!-- arch:external-integrations | External services | Identify outside services and the reason each connection exists. -->
<!-- arch:deployment-infrastructure | Build and deploy | Outline where the system runs and how changes reach it. -->

## Build and deploy

ローカルで実行する CLI。`go build -o archmd .` で組み込み資源を含む単一バイナリを生成する。
`release.sh` はクリーンな `main` と `origin/main` の一致を要求し、検証、パッチ版タグの作成、AGENTS.md のブロック再生成・必要なコミット、再ビルドと check を行う。確認後に Git のブランチとタグを push する（`--no-push` でローカルまで）。

<!-- arch:decisions | Key decisions | Summarize each decision and its reason in one line. -->

## Key decisions

- Go 標準ライブラリと組み込み資源で完結し、実行時の LLM・ネットワーク依存を持たない。
- 全12節の ID マーカーを残し、文書の構造を維持しながら本文のない節を許容する。
- 運用ルールを AGENTS.md / CLAUDE.md に配置し、archmd がない環境でも文書を維持できるようにする。

<!-- arch:security-considerations | Security | Summarize access boundaries and protections for sensitive information. -->

## Security

`remove.go` は対象直下のシンボリックリンク・想定外のファイル種別と、不正・入れ子の運用ブロックを変更前に拒否する。
`split.go` は重複 ID とファイル名に安全に使えない ID を書き込み前に拒否する。`common.go` は全部品の検証・読み込みを終えてから設定ファイルを置換し、既存ファイルの置換は確認または `--yes` を必要とする。

<!-- arch:dev-testing-environment | Development and testing | Name essential development tools and checks and link to setup instructions. -->

## Development and testing

`go.mod` の Go 指定は 1.27。検証は `go test ./...`、`go vet ./...`、`gofmt -l .`。各機能の単体テストと `testdata/` の golden ファイルで文書処理・CLI 出力を確認する。利用・ビルド手順は [README.md](README.md) を参照する。
このリポジトリには `.architecture/` がなく、ARCHITECTURE.md を直接編集して `archmd check` で検証する。

<!-- arch:future-considerations | Roadmap and known debt | Record likely architectural changes and unresolved design constraints. -->
<!-- arch:project-identification | About this project | Identify this project, its repository and maintainers, and its last reviewed date (YYYY-MM-DD). -->

## About this project

archmd は ARCHITECTURE.md とエージェント向け運用ルールの配置・検証を補助する CLI。リポジトリ・Go モジュールは `github.com/wasuken/archmd`。最終確認日: 2026-11-29。

<!-- arch:glossary | Glossary | Define local terminology that a new contributor needs to understand. -->
