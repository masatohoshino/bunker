# Muse を bunker に加える

[English](muse.md) | **日本語**

## 必要なもの

- GitHub アカウント（ない場合は https://github.com/signup で作ります）
- GitHub に置いた Bunker の記憶（コンピューターにある場合は、先にそのコンピューターのエージェントに `Bunker の記憶を GitHub に移して` と伝えます）。まだない場合は、[このリンク](https://github.com/new?owner=@me&name=bunker-memory&visibility=private&description=Bunker+memory%3A+the+record+of+my+work+with+my+agents%2E) を開いて **Create repository** を選びます。

## インストール

1. Muse アプリで、設定 → コネクター → GitHub を開き、接続します。
2. GitHub の画面で、サインインを求められたらサインインし、**Only select repositories** を選び、`bunker-memory` を選んで、画面下のボタンを選びます。Muse に戻らなければ、自分で Muse に戻ります。
3. 設定 → 権限 → GitHub を開き、読み取りと書き込みがどちらもブロックされていないことを確かめます。
4. ブラウザで [muse.md](../../plugins/bunker/skills/bunker-memory/muse.md) を開きます。GitHub アプリで開いたら、ブラウザで開き直します。アプリでは一部しかコピーできません。
5. **Copy raw file** を選びます。スマホでは、Preview・Code・Blame の右の **…** をタップし、「Raw file content」の **Copy** をタップします。
6. Muse で新しいチャットを始め、コピーした内容を何も変えずに貼ります。Bunker の記憶を別の名前にしている場合は、最後に `My Bunker memory is OWNER/NAME.` の 1 行を足します。
7. 送ります。セットアップでは何も書き込みません。ここで GitHub への書き込みの承認を求められても、承認しません。
8. Muse が `connector.md` を読めなかったと言ったら、`coord` を動かすエージェントに `Bunker の記憶を直して` と頼みます。そのようなエージェントがいなければ、[connector.md](../../plugins/bunker/skills/bunker-memory/connector.md) を `muse.md` と同じようにコピーします。
9. `connector.md` をコピーした場合は、同じチャットに貼って送ります。

## 確かめる

新しいサイドチャット（メニュー → 鉛筆アイコン）を開き、`Bunker の記憶を確かめて` と送ります。Muse が Bunker の記憶は非公開だと言えば完了です。

ほかの答えが返ったときは、[Chat apps](../REFERENCE.md#chat-apps)（英語）を見ます。

次は、README の [2. 使い方](../../README.ja.md#2-使い方) に進みます。
