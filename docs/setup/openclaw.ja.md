# OpenClaw に bunker をインストールする

[English](openclaw.md) | **日本語**

## 必要なもの

Gateway のコンピューターに `git`：プラグインは GitHub からインストールされます。

Bunker の記憶を GitHub に置く場合だけ：`gh`（<https://cli.github.com/>）を、Gateway の `PATH` から見つかる場所（`/usr/local/bin` や `/opt/homebrew/bin` など）にインストールし、`gh auth login` でログインしておきます。

## インストール

1. Gateway のコンピューターで次を実行します。

   ```sh
   openclaw plugins install bunker --marketplace masatohoshino/bunker
   ```

2. ClawHub の外にあるこのプラグインのソースをインストールするか聞かれます。続けて、プラグインの機能（capabilities）を受け入れるか聞かれることがあります。示されたソースと、プラグインが足すもの（スキル、フック、MCP サーバー）を読んでから、それぞれに `y` と答えます。答えられない環境では、両方を読んだうえで、この行に `--force --accept-capabilities` を付けます。
3. exec の許可リストを使っている場合だけ、次を実行します。`openclaw plugins inspect bunker` が示す `Install path` が `~/.openclaw/extensions/bunker` と違う場合は、その場所に書き換えます。

   ```sh
   openclaw approvals allowlist add "~/.openclaw/extensions/bunker/skills/bunker-memory/scripts/coord"
   ```

4. `/new` で新しいセッションを始めます。プラグインのスキルは次のセッションから使えます。
5. エージェントに次のように送ります。

   ```text
   /skill bunker-maintenance Bunker の記憶をセットアップして
   ```

6. 毎回のセッションで Bunker の記憶を見るように、エージェントに次のように送ります。

   ```text
   /skill bunker-maintenance Bunker の記憶の 1 行を AGENTS.md に足して
   ```

## 確かめる

手順 5 のあと、エージェントが、使う Bunker の記憶と、書き込むときの名前を伝えます。手順 6 のあと、`AGENTS.md` にその 1 行を足したと伝えます。

次は、README の [2. 使い方](../../README.ja.md#2-使い方) に進みます。
