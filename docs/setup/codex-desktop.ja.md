# Codex のデスクトップアプリに bunker をインストールする

[English](codex-desktop.md) | **日本語**

スクリーンショットは 2026 年 12 月の画面です。画面が変わっていたら、本文のボタン名に従ってください。

## 必要なもの

- ChatGPT のデスクトップアプリ。これが Codex のデスクトップアプリです。
- Windows では、Git for Windows（https://gitforwindows.org/）。bunker のヘルパーはその Git Bash で動きます。スクリプトの実行が無効だと PowerShell に表示されたら、PowerShell で `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned` を一度実行します。
- Bunker の記憶を GitHub に置く場合だけ：`gh`（https://cli.github.com/）をインストールし、`gh auth login` でログインしておきます。

## インストール

1. ChatGPT のデスクトップアプリで、サイドバーの **プラグイン** を選びます。プラグインの一覧が開きます。

   <img src="../../assets/setup/codex-desktop/ja/01-sidebar-plugins.webp" width="860" alt="ChatGPT のデスクトップアプリの左上。サイドバーの「プラグイン」が青い枠で囲まれ、右にプラグインの一覧が開いている。">

2. 右上の **追加** を選び、開いたメニューで **マーケットプレイスを追加** を選びます。

   <img src="../../assets/setup/codex-desktop/ja/02-add-marketplace.webp" width="860" alt="プラグインの一覧の右上。「追加」のメニューが開き、上から 2 つ目の「マーケットプレイスを追加」が青い枠で囲まれている。">

3. 「プラグインマーケットプレイスを追加」の画面で、**ソース** の欄に `masatohoshino/bunker` と入力します。

   <img src="../../assets/setup/codex-desktop/ja/03-source.webp" width="860" alt="「プラグインマーケットプレイスを追加」の画面。masatohoshino/bunker と入力したソースの欄が青い枠で囲まれている。その下に Git ref とスパースパスの欄があり、右下に「マーケットプレイスを追加」のボタンがある。">

4. 画面の **マーケットプレイスを追加** を選びます。Bunker のカードが表示されます。
5. Bunker のカードの **＋**（Bunker をインストール）を選びます。Bunker プラグインをインストールしました と表示されます。

   <img src="../../assets/setup/codex-desktop/ja/04-install-bunker.webp" width="860" alt="bunker マーケットプレイスを追加したあとの画面。Bunker のカードの右にある「＋」が青い枠で囲まれている。">

6. サイドバーの **新しいチャット** を選びます。
7. メッセージ欄の上の、プロジェクトのボタン（フォルダのアイコン）を選びます。
8. 開いた一覧の下の **新しいプロジェクト** を選びます。

   <img src="../../assets/setup/codex-desktop/ja/05-new-project.webp" width="265" alt="プロジェクトの一覧のいちばん下の 2 行。「新しいプロジェクト」が青い枠で囲まれ、その下に「プロジェクトなしで作業」がある。">

9. 「プロジェクトを作成」の画面で、**プロジェクト名** にプロジェクトの名前を入力します。
10. **ソースフォルダー** の **追加** を選び、プロジェクトのフォルダを選びます。

    <img src="../../assets/setup/codex-desktop/ja/06-add-source-folder.webp" width="524" alt="「プロジェクトを作成」の画面。プロジェクト名の欄の下、ソースフォルダーの「追加」が青い枠で囲まれている。右下に「プロジェクトを作成」のボタンがある。">

11. **プロジェクトを作成** を選びます。
12. 「このフォルダーを信頼しますか？」とたずねられたら、**フォルダーを信頼する** を選びます。
13. 次のように入力します。

    ```text
    Bunker の記憶をセットアップして
    ```

14. bunker のルールと起動スクリプトをインストールしてよいか Codex がたずねたら、**一度だけ許可** を選びます。

    <img src="../../assets/setup/codex-desktop/ja/07-allow-once.webp" width="860" alt="承認を求めるカードの下端。「拒否」の右の「一度だけ許可」が青い枠で囲まれている。">

15. Codex を起動し直すよう言われたら、アプリを終了してから開き直します（ChatGPT → ChatGPT を終了、または ⌘Q。Windows では、タスク マネージャーで ChatGPT の「タスクの終了」。ウィンドウを閉じるだけでは終了しません）。
16. 起動し直したら、同じプロジェクトの新しいチャットで、もう一度 `Bunker の記憶をセットアップして` と入力します。

## 確かめる

エージェントが、Bunker の記憶を使えるようになったことと、ファイルのフルパス（このアプリでは `local-default.db` という名前のリンク）または GitHub のリポジトリ名を伝えます。追加したものがあれば、元に戻す方法も伝えます。

次は、README の [2. 使い方](../../README.ja.md#2-使い方) に進みます。
