# Claude のデスクトップアプリに bunker をインストールする

[English](claude-code-desktop.md) | **日本語**

スクリーンショットは 2026 年 12 月の画面です。画面が変わっていたら、本文のボタン名に従ってください。

## 必要なもの

- Windows では、Git for Windows（https://gitforwindows.org/）。bunker のヘルパーとフックはその Git Bash で動きます。
- Bunker の記憶を GitHub に置く場合だけ：`gh`（https://cli.github.com/）をインストールし、`gh auth login` でログインしておきます。

## インストール

1. Claude のデスクトップアプリで、サイドバーの **プラグイン** を選びます。プラグインの一覧が開きます。

   <img src="../../assets/setup/claude-code-desktop/ja/01-sidebar-plugins.webp" width="860" alt="Claude のデスクトップアプリの左上。サイドバーの「プラグイン」が青い枠で囲まれ、右にプラグインの一覧が開いている。">

2. 右上の **追加** を選び、開いたメニューで **マーケットプレイスを追加** を選びます。

   <img src="../../assets/setup/claude-code-desktop/ja/02-add-marketplace.webp" width="860" alt="プラグインの一覧の右上。「追加」のメニューが開き、その最後の「マーケットプレイスを追加」が青い枠で囲まれている。">

3. **リポジトリから追加** を選びます。URL を入れる画面に変わります。
4. **URL** の欄（リポジトリを選択）に `masatohoshino/bunker` と入力します。

   <img src="../../assets/setup/claude-code-desktop/ja/03-repository-url.webp" width="860" alt="「マーケットプレイスを追加」の画面。URL の欄「リポジトリを選択」が青い枠で囲まれている。右下に「キャンセル」と「同期」がある。">

5. 欄に開く一覧で、`masatohoshino/bunker` を選びます。

   <img src="../../assets/setup/claude-code-desktop/ja/04-choose-repository.webp" width="860" alt="URL の欄に masatohoshino/bunker と入力したところ。開いた一覧の、bunker と masatohoshino の 2 行からなる項目が青い枠で囲まれている。">

6. **同期** を選びます。Bunker の行が表示されます。
7. Bunker の行で **このコンピューターに追加** を選びます。

   <img src="../../assets/setup/claude-code-desktop/ja/05-add-to-this-computer.webp" width="860" alt="同期のあとのプラグインの画面。Bunker の行の右端にある「このコンピューターに追加」が青い枠で囲まれている。">

8. コードを実行するコンポーネントが含まれている可能性がある、と表示されたら **続ける** を選びます。Bunker の行に 追加済み と表示されます。
9. サイドバーの **新規作成** を選びます。
10. 入力欄の下の **フォルダを選択** を選び、**フォルダを開く…** を選んで、プロジェクトのフォルダを選びます。

    <img src="../../assets/setup/claude-code-desktop/ja/06-open-folder.webp" width="860" alt="新しいセッションの入力欄。その下の「フォルダを選択」からメニューが開き、いちばん下の「フォルダを開く…」が青い枠で囲まれている。">

11. 「このワークスペースを信頼しますか？」とたずねられたら、**ワークスペースを信頼** を選びます。
12. 次のように入力します。

    ```text
    Bunker の記憶をセットアップして
    ```

13. 返答が bunker の許可ルールを提案し、ルールを追加するボタンと追加しないボタンが表示されたら、どちらかを選びます。追加すると、Claude Code は Bunker の記憶の読み取りとテキストの書き込みを、毎回たずねずに行います（[何を許可するか](../REFERENCE.md#claude-code)、英語）。追加しなければ、どのセッションでも bunker のコマンドのたびにたずねるので、最初の計画だけで何度も承認することがあります。書き込む前に Claude Code がたずねたら、**Yes** を選びます。

    <img src="../../assets/setup/claude-code-desktop/ja/07-permission-rules.webp" width="860" alt="セットアップの返答の最後。ルールを追加してよいかという問いの下に、2 つのボタンの例「追加して」と「追加しない」が並び、「追加して」が青い枠で囲まれている。ボタンの文言は返答ごとに変わる。">

## 確かめる

エージェントが、Bunker の記憶を使えるようになったことと、ファイルのフルパスまたは GitHub のリポジトリ名を伝えます。追加したものがあれば、元に戻す方法も伝えます。

次は、README の [2. 使い方](../../README.ja.md#2-使い方) に進みます。
