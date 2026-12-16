# ターミナルの Codex に bunker をインストールする

[English](codex-terminal.md) | **日本語**

## 必要なもの

- Windows では、Git for Windows（https://gitforwindows.org/）。bunker のヘルパーはその Git Bash で動きます。スクリプトの実行が無効だと PowerShell に表示されたら、PowerShell で `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned` を一度実行します。
- Bunker の記憶を GitHub に置く場合だけ：`gh`（https://cli.github.com/）をインストールし、`gh auth login` でログインしておきます。

## インストール

1. 次を実行します。

   ```sh
   codex plugin marketplace add masatohoshino/bunker
   ```

2. 次を実行します。

   ```sh
   codex plugin add bunker@bunker
   ```

3. プロジェクトの Git リポジトリで `codex` を起動し、フォルダを信頼するか聞かれたら信頼します。
4. 次のように入力します。

   ```text
   Bunker の記憶をセットアップして
   ```

5. bunker のルールを書き込む確認を Codex が求めたら、承認します。
6. Codex を起動し直すよう言われたら、Codex を終了し、同じフォルダで `codex` を起動し直します。
7. 起動し直したら、もう一度 `Bunker の記憶をセットアップして` と入力します。

## 確かめる

エージェントが、Bunker の記憶を使えるようになったことと、ファイルのフルパスまたは GitHub のリポジトリ名を伝えます。追加したものがあれば、元に戻す方法も伝えます。

次は、README の [2. 使い方](../../README.ja.md#2-使い方) に進みます。
