<!-- archmd:start v0.3.9-0.20261129134236-20143a4d9675+dirty -->
<!-- Section layout inspired by https://architecture.md/ -->
<!--
出典: ARCHITECTURE.md Template by timajwilliams (https://github.com/timajwilliams/architecture)。
archmd により節・見出し・説明を再構成し、ID マーカーと更新ルールを追加。
SPDX-License-Identifier: Apache-2.0
ライセンス全文: https://www.apache.org/licenses/LICENSE-2.0.txt
再配布時はこの表示を保持し、Apache-2.0 全文と archmd notices の出典表示を同梱する。
この表示はテンプレート・ルールに適用され、記載対象プロジェクトのライセンスは指定しない。
-->
- Read ARCHITECTURE.md first before working; it summarizes this repository's architecture.
- When your change affects the project structure, components, data stores, external integrations, or deployment, update ARCHITECTURE.md in the same task.
- Update only the affected sections; do not rewrite the whole file.
- Never delete or edit the `<!-- arch:... -->` marker lines. They list every section this document can have, in order.
- If a section has nothing to document, remove its heading and body but keep its marker line. To fill an empty section, write an H2 heading directly under its marker, using the heading text in the marker.
- Be concise. For data stores, list table or collection names only. Put long setup instructions in CONTRIBUTING.md, and remove hint comments once filled in.
- Only document what the repository evidences. Do not invent systems, services, data stores, or integrations; when something is unclear, write "Not confirmed from the repository."
- Before finishing, verify that every component, service, data store, and integration you named actually exists in the repository, and that each major source directory is covered.
- The document should answer: if I need to change X, where do I look and what does it affect? Prefer durable structure over volatile implementation details.
- If `archmd` is installed, run `archmd check` after editing and resolve every ERROR. Without it, keep every ID marker and keep the required sections: project-structure, high-level-diagram, core-components, project-identification.
- If `.architecture/` exists (this requires `archmd`), ARCHITECTURE.md is generated: edit the files in `.architecture/` and then run `archmd build`; never edit ARCHITECTURE.md directly.
回答・ドキュメント・コメントは日本語で書く。

## Markdown の書き方(Emacs で読む前提)

- HTML コメント(`<!-- ... -->`)の直後には、空行を1つ入れる。
- コメントが連続している場合や、1つのコメントが複数行にわたる場合は、間に空行を入れず、続けて書いてよい。
- コードブロックの開始行は、言語名の前にコロンを付ける。
  - 良い例: `````:mermaid ``、`` ```:ts ``
  - 悪い例: `` ```mermaid ``、`` ```ts ``
<!-- archmd:end -->
