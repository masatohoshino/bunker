# bunker のリリース

[English](RELEASING.md) | **日本語**

このページが、bunker のリリースのやり方を持ちます：ブランチとそこでプルリクエストが変えてよいもの、リリースの手順と各手順を誰がするか、各手順の戻し方、リリースが頼るリポジトリの設定。`AGENTS.md` と `CONTRIBUTING.md` はここを指します。各手順が何を確かめるかは道具が持っています：`tools/release`（頭にコマンドの一覧）、`tools/release-gate`、`.github/workflows/release.yml`。

## ブランチ

- `main` は既定のブランチで、公開済みのリリースだけを置きます。Claude Code、Codex、OpenClaw はここから入れ、入れた写しはここの版が変わったときに更新されます。`main` を動かすのは、リリースを公開したあとの `tools/release promote` だけです。
- `next` はすべてのプルリクエストを受けます。ここから入れる人はいません：版は前のリリースのままで、変更は CHANGELOG の `## Unreleased` の見出しの下で待ちます。
- `next` へのプルリクエストは、入れた写しに見える変更について `## Unreleased` の下に 1 行を足し（外からのプルリクエストはメンテナーに任せます、`CONTRIBUTING.md`）、版と `coord.sha256` は変えません：変えると CI が拒みます（`tools/release pr-check`）。
- リリースのファイルは Release の流れだけが作ります：手で作ったり載せたりしたバイナリ、手で書いた `coord.sha256`、`prepare` の外で変えた版はありません。

## 各手順を誰がするか

人は、プルリクエストのマージ、タグの push、`publish` と `promote`、公開の場での返信と告知をします。エージェントは `next` へのプルリクエストを開いてそこで止まり、頼まれたときに `prepare`、`release-gate`、`check-assets` を走らせます。

## リリース

要るもの：git、このリポジトリに書ける gh、jq、`.go-version` が名指す Go（`go` でないときは `GO` で名指す）、`release-gate` が入れるエージェントと、npm と OpenClaw が受け付ける Node。

1. `next` を GitHub と同じコミットで、変更のない状態にして、次を走らせます。

   ```sh
   tools/release prepare X.Y.Z
   ```

   `passes` とブランチ `release-X.Y.Z` で終わります。
2. そのコミットを各エージェントに入れて確かめます。

   ```sh
   tools/release-gate --release
   ```

   `all N checks ok` で終わります。この機械にないエージェントは `--skip` で名指し、プルリクエストにも書きます。続けて、OpenClaw の案内の行を、書かれているとおりに最新の OpenClaw で走らせます。

   ```sh
   tools/release-gate --guide
   ```

   使った OpenClaw の版を示し、`all N checks ok` で終わります。失敗したら、`next` で案内か README を直し、リリースをもう一度準備します。知らない質問が出たときは、案内と、`tools/release-gate` の `QUESTIONS` に足します。
3. ブランチを push し、`next` へのプルリクエストを開きます。CI が `release check` のジョブも含めて通ることを確かめます。
4. プルリクエストをマージします。`next` の新しいコミットで CI が `release check` のジョブも含めて通ることを確かめます。
5. そのコミットにタグを付けて push します。

   ```sh
   git tag vX.Y.Z <commit> && git push origin vX.Y.Z
   ```

6. タグの Release の流れを待ちます。`the draft vX.Y.Z waits for a person to publish it` で終わって通ることを確かめます。
7. GitHub（Releases）で下書きのノートを読み、公開します。

   ```sh
   tools/release publish vX.Y.Z --repo masatohoshino/bunker
   ```

   `published vX.Y.Z` で終わります。そのタグの Release の流れが待っているか走っている間は拒みます：流れは下書きを入れ直すためです。
8. `main` をリリースに進めます。

   ```sh
   tools/release promote vX.Y.Z --repo masatohoshino/bunker
   ```

   `main of origin moved to vX.Y.Z` で終わります。
9. エージェント 1 つで bunker を更新し（README の Update）、`coord version` が X.Y.Z を示すことを確かめます。

## 緊急の修正

`next` にあるものを待てない修正のとき：

1. 前のリリースのタグからブランチを作って push します。

   ```sh
   git switch -c fix-X.Y.Z vX.Y.W && git push origin fix-X.Y.Z
   ```

2. 修正を `fix-X.Y.Z` へのプルリクエストにし、新しい `## Unreleased` の見出しの下に 1 行を書いて、マージします。
3. リリースの手順を、`next` の代わりに `fix-X.Y.Z` で行います。
4. `promote` は `vX.Y.Z is not in next of origin` で終わります。`main` から `next` へのプルリクエストでリリースを `next` に戻し、マージのコミットでマージします（squash や rebase はタグのコミットを `next` に入れないため使いません）。`next` に Unreleased の節があると CHANGELOG がぶつかります。そのときは `main` からブランチを作り、`next` をそこにマージして `## Unreleased` を先に、`## X.Y.Z` をその下に置き、そのブランチからプルリクエストを開きます。CI はこのマージをタグのリリースとして確かめます（`tools/release merged`）。

## 手順が失敗したとき

- **Release の流れが失敗した。** コミットが正しく、途中で失敗したとき（実行環境、ネットワーク）は、流れをもう一度走らせます：同じ下書きを空にして入れ直します。`verify` がコミットを拒んだとき、またはもう一度走らせても同じように失敗するとき（コミットかその中の道具が違う）は、タグは公開しないままにします：下書きがあれば消し、CHANGELOG の `## X.Y.Z` の見出しを `## Unreleased` に戻すプルリクエストで `next` を直して、次の版をリリースします。
- **下書きに違うファイルがある。** 手で載せません：流れをもう一度走らせるか、`tools/release check-assets vX.Y.Z --repo masatohoshino/bunker` で違いを見ます。
- **`promote` が拒んだ。** `main` は元のままなので、入れた写しはそのリリースを見ません。誤って公開したリリース（違うファイル、違うコミット）はそのままにし、次の版をリリースして、そのノートで前の版を使わないよう書きます。
- **`main` が違うリリースに進んだ。** 修正を入れた次の版をリリースします。`main` は前にだけ進みます。

## リポジトリの設定

保守する人が一度だけ設定します：

- 既定のブランチは `main`。ブランチ `next` をそこから作ります。
- `main` と `next` のそれぞれのルールセット：強制 push と削除を止め、状態の確認を必須にします。`next` では `coord`、`release check`、`public text`、`main` では `coord` と `release check` です（`public text` はプルリクエストでだけ走り、`promote` は CI が `next` か `fix-X.Y.Z` で確かめたコミットを `main` に push します）。
- タグ `v*` のルールセット：更新（タグは動かさない）と削除を止めます。
- Releases：変更できないリリース（immutable releases）を有効にし、公開したリリースのファイルとタグを変えられないようにします。
- Actions：流れの既定の権限は読むだけ。Release の流れだけが `contents: write` を求めます。

ルールセットは、公開したリリースと下書きを見分けられません：確かめ済みのコミットを `main` に push すれば、公開の前でも通ります。その順は、リリースが公開済みで変更できないことを先に確かめる `promote` が守ります。

`tools/public-text-check` は、リポジトリの外に置く非公開の語の表（`~/.config/bunker/private-words`、または `PUBLIC_TEXT_WORDS` が名指すファイル）の語も拒みます。1 行に 1 つの語か句を書き、この所有者のリポジトリ名ではない非公開の名前に使います。

## 守れないこと

道具も設定も止めないもの：

- 手元の git の設定の `pushInsteadOf` が、`promote` が `--repo` と比べる remote の URL とは別のリポジトリへ push を送る場合。
- 保守する人が `promote` を使わずに `next` を手で `main` に push する場合：ルールセットは確かめ済みのコミットを通し、止めるのはブランチの節の決まりだけです。
- `publish` が走っている間、実行中のものがないと確かめた後に Release の実行が始まる場合：公開したファイルは `promote` がもう一度確かめます。
