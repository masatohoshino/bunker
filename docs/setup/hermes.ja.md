# Hermes Agent に bunker をインストールする

[English](hermes.md) | **日本語**

## 必要なもの

Bunker の記憶を GitHub に置く場合だけ：Hermes を動かす OS アカウントで、`gh` をインストールし（<https://cli.github.com/>）、`gh auth login` でログインしておきます。

## インストール

1. Hermes に次を送ります。

   ```text
   https://github.com/masatohoshino/bunker を ~/bunker に clone し、~/bunker/plugins/bunker/skills を ~/.hermes/config.yaml の skills.external_dirs に（すでにあるフォルダは残したまま）加えてから、Bunker の記憶をセットアップして。
   ```

## 確かめる

エージェントが、使う Bunker の記憶と、書き込むときの名前を伝えます。

次は、README の [2. 使い方](../../README.ja.md#2-使い方) に進みます。
