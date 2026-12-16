# ターミナルの Claude Code に bunker をインストールする

[English](claude-code-terminal.md) | **日本語**

## 必要なもの

- Windows では、Git for Windows（https://gitforwindows.org/）。bunker のヘルパーとフックはその Git Bash で動きます。
- Bunker の記憶を GitHub に置く場合だけ：`gh`（https://cli.github.com/）をインストールし、`gh auth login` でログインしておきます。

## インストール

1. プロジェクトのフォルダで `claude` を起動します。
2. フォルダを信頼するか Claude Code がたずねたら、2 つめの選択肢の **Yes, I trust this folder** を選びます。
3. 次のように入力します。

   ```text
   /plugin marketplace add masatohoshino/bunker
   ```

4. 次のように入力します。

   ```text
   /plugin install bunker@bunker
   ```

5. 次のように入力します。

   ```text
   Bunker の記憶をセットアップして
   ```

6. セットアップの返答で bunker の許可ルールを提案されたら、はい か いいえ で答えます。はい なら、Claude Code は Bunker の記憶の読み取りとテキストの書き込みを、毎回たずねずに行います（[何を許可するか](../REFERENCE.md#claude-code)、英語）。いいえ なら、どのセッションでも bunker のコマンドのたびにたずねるので、最初の計画だけで何度も承認することがあります。書き込む前に Claude Code がたずねたら、**Yes** を選びます。

途中で Claude Code が自分の確認（どこにインストールするか、bunker のスキルを使うか）をたずねたら、**Yes** か最初の選択肢を選びます。

## 確かめる

エージェントが、Bunker の記憶を使えるようになったことと、ファイルのフルパスまたは GitHub のリポジトリ名を伝えます。追加したものがあれば、元に戻す方法も伝えます。

次は、README の [2. 使い方](../../README.ja.md#2-使い方) に進みます。
