# スマホの ChatGPT で bunker を始める

[English](phone.md) | **日本語**

## 必要なもの

- GitHub アカウント（ない場合は https://github.com/signup で作ります）
- ChatGPT アプリ（Plus 以上）

## インストール

1. Bunker の記憶がもうコンピューターにあるなら、手順 1 と 2 は飛ばします。そのコンピューターのエージェントに `Bunker の記憶を GitHub に移して` と伝え、手順 3 へ進みます。そうでなければ、次のリンクを開きます。サインインを求められたら、サインインします。

   https://github.com/new?owner=@me&name=bunker-memory&visibility=private&description=Bunker+memory%3A+the+record+of+my+work+with+my+agents%2E

2. **Create repository** をタップします。
3. GitHub をすでに ChatGPT につないでいるなら、手順 3 と 4 は飛ばします。https://github.com/settings/installations を開き、ChatGPT の行の **Configure** で `bunker-memory` を加えて **Save** をタップし、手順 5 へ進みます。そうでなければ、ChatGPT アプリで、設定 → プラグイン → GitHub を開き、接続します。
4. GitHub の画面で **Only select repositories** を選び、`bunker-memory` を選んで、画面下のボタンをタップします。
5. ChatGPT アプリで、新しいプロジェクトを作ります（名前は自由です）。bunker は、このプロジェクトのチャットで使います。
6. スマホのブラウザで、[connector.md](../../plugins/bunker/skills/bunker-memory/connector.md) を開きます。GitHub アプリで開いたら、ブラウザで開き直します。アプリでは一部しかコピーできません。
7. Preview・Code・Blame の右の **…** をタップし、「Raw file content」の **Copy** をタップします。
8. プロジェクトの画面の右上のメニューから「指示を編集」を開き、コピーした内容を貼ります。

## 確かめる

プロジェクトのチャットで `Bunker の記憶を確かめて` と送ります。「非公開」か「プライベート」と返れば完了です。

ほかの答えが返ったときは、[Chat apps](../REFERENCE.md#chat-apps)（英語）を見ます。

次は、README の [2. 使い方](../../README.ja.md#2-使い方) に進みます。
