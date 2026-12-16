# ChatGPT を bunker に加える

[English](chatgpt.md) | **日本語**

## 必要なもの

- GitHub に置いた Bunker の記憶（コンピューターにある場合は、先にそのコンピューターのエージェントに `Bunker の記憶を GitHub に移して` と伝えます）。まだない場合は、代わりに [スマホの ChatGPT で bunker を始める](phone.ja.md) に沿って進めます。
- ChatGPT アプリか https://chatgpt.com （Plus 以上）

## インストール

1. GitHub をすでに ChatGPT につないでいるなら、手順 1 と 2 は飛ばします。https://github.com/settings/installations を開き、ChatGPT の行の **Configure** で `bunker-memory` を加えて保存し、手順 3 へ進みます。そうでなければ、ChatGPT で、設定 → プラグイン → GitHub を開き、接続します。
2. GitHub の画面で **Only select repositories** を選び、`bunker-memory` を選んで保存します。
3. どの端末からでも、ChatGPT で新しいプロジェクトを作ります（名前は自由です）。bunker は、このプロジェクトのチャットで使います。
4. プロジェクトの指示に、次の 1 行をコピーして貼ります。Bunker の記憶を別の名前にしている場合は、`bunker-memory` をその名前に書き換えます。

   ```text
   At the start of every chat, read skills/bunker-memory/connector.md in my bunker-memory repository and follow it.
   ```

## 確かめる

プロジェクトのチャットで `Bunker の記憶を確かめて` と送ります。「非公開」か「プライベート」と返れば完了です。

ほかの答えが返ったときは、[Chat apps](../REFERENCE.md#chat-apps)（英語）を見ます。

次は、README の [2. 使い方](../../README.ja.md#2-使い方) に進みます。
