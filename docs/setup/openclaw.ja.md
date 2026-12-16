# OpenClaw に bunker をインストールする

[English](openclaw.md) | **日本語**

## 必要なもの

Bunker の記憶を GitHub に置く場合だけ：`gh`（<https://cli.github.com/>）を、Gateway の `PATH` から見つかる場所（`/usr/local/bin` や `/opt/homebrew/bin` など）にインストールし、`gh auth login` でログインしておきます。

## インストール

1. Gateway のコンピューターで次を実行します。

   ```sh
   openclaw plugins install bunker --marketplace masatohoshino/bunker
   ```

2. ソースと追加されるスキルの確認を求められたら、内容を読んでから確定します。確認に答えられない環境では、内容を読んだうえで、この行に `--force --accept-capabilities` を付けます。
3. exec の許可リストを使っている場合だけ、次を実行します。`OPENCLAW_STATE_DIR` を設定している場合は、`~/.openclaw` をそのディレクトリに書き換えます。

   ```sh
   openclaw approvals allowlist add "~/.openclaw/extensions/bunker/skills/bunker-memory/scripts/coord"
   ```

4. エージェントに次のように送ります。

   ```text
   Bunker の記憶をセットアップして
   ```

## 確かめる

エージェントが、使う Bunker の記憶と、書き込むときの名前を伝えます。

次は、README の [2. 使い方](../../README.ja.md#2-使い方) に進みます。
