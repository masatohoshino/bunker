<p align="center"><img src="assets/readme/banner.ja.webp" width="560" alt="bunker：すべてのエージェントに、ひとつの記憶。"></p>

<p align="center">
  <a href="README.md">English</a> | <b>日本語</b>
</p>

bunker は、AI エージェントに 1 つの共有の記憶を持たせ、仕事をそこから続けられるようにします。

<p align="center">
  <img src="assets/readme/demo.ja.webp" width="880" alt="ノートパソコンの Claude でアプリの公開計画を壁打ちすると、Claude は「作る」「試す」に印がつき 3 つめが「？」の計画カードを示し、「ここまでで記憶して」と頼むと、カードはタブになって、パソコンの横で GitHub と書かれた雲に載った bunker のノートにしまわれる。次の日、デスクトップパソコンの新しい Codex で「壁打ちの続きをしよう」と言うと、タブがノートから同じカードになって現れ、Codex は「あと１つですね」と答え、「？」が「公開」に変わる。">
</p>

仕事の計画、実行、結果、決めたことを共有の記憶に残します。記憶から仕事を進め、仕事を通じて記憶を育てる。この方法を **記憶駆動型ワークフロー**（Memory-Driven Workflow、MDW）と呼びます。

あなたは普段どおり、エージェントに仕事を頼むだけです。記憶の管理はエージェントが行います。エージェントやセッションを変えても、これまでの経緯を説明し直さずに仕事を続けられます。

記憶はローカルの SQLite に保存でき、GitHub Issues を使えば、コンピューターやスマホをまたいで共有できます。

<p align="center">
  <img src="assets/readme/before-after.ja.webp" width="880" alt="導入前と導入後。導入前：人はコンテキストの詰まったリュックを背負い、スマホの ChatGPT に、続いてコンピューターの Claude Code と Codex に、前置きを毎回説明し直し、どのエージェントも首をかしげている。導入後：bunker の猫がエージェント共有の記憶をスマホからコンピューターへ運び、エージェントは人が話す前に前置きを差し出し、人は本題だけを、好きなときに好きな場所で話す。">
</p>

## クイックスタート

### 1. インストール

bunker は、3 つの Agent Skill と小さなヘルパー `coord` を、Agent Plugins という標準の形式で 1 つのプラグインにまとめたものです。この形式を読み込めるエージェントなら、bunker も読み込めます。

#### 環境を選ぶ

<img src="assets/readme/step-plugin.ja.webp" width="220" align="right" alt="プラグイン：bunker の猫が、座っているロボットの背中の差し込み口に小さな青いカートリッジを押し込む。ロボットはあなたのエージェントで、落ち着いて座ったまま。足すのは小さなものだけ。">

使っているエージェントのガイドを開きます。別のコンピューター、スマホ、ChatGPT で使うときは [別のコンピューターやスマホから使う](#別のコンピューターやスマホから使う) を見ます。

- [Claude Code（デスクトップアプリ）](docs/setup/claude-code-desktop.ja.md)
- [Claude Code（ターミナル）](docs/setup/claude-code-terminal.ja.md)
- [Codex（デスクトップアプリ）](docs/setup/codex-desktop.ja.md)
- [Codex（ターミナル）](docs/setup/codex-terminal.ja.md)
- [OpenClaw](docs/setup/openclaw.ja.md)
- [Hermes Agent](docs/setup/hermes.ja.md)

ガイドの最後の行から [2. 使い方](#2-使い方) に戻ります。

### 2. 使い方

1. lead セッションを起動します。lead は、MDW をあなたと進めるセッションです（[読み書きするのは誰か](#読み書きするのは誰か)）。`bunker` スキルが、そのセッションを lead にします。次のように入力します。

   ```text
   /bunker
   ```

   Codex CLI では `$bunker:bunker` と入力します。Codex のデスクトップアプリでは `$bunker` と入力し、一覧の **Lead session** を選びます。lead を使わない場合でも、`bunker-memory` スキルで記憶を読み書きできます（[仕組み](#仕組み)）。

2. やってほしいことを、ふだんエージェントに頼むときと同じように伝えます。lead はその仕事を Mission と Task の案にして見せます（[記憶の形](#記憶の形)）。「はい」と答えると、エージェントが始められる Task に取りかかります。エージェントのアプリが、操作の承認を求めることがあります。

3. あとで、bunker をインストールしたアプリやコンピューターなら、どのセッションからでも、その仕事のことを聞きます（[別のコンピューターやスマホから使う](#別のコンピューターやスマホから使う)）。エージェントは記憶から仕事を探します。返答の 🐾 は、エージェントが記憶から読んだことや、記憶に書き込んだことの印です（[読み書きするのは誰か](#読み書きするのは誰か)）。

Hermes Agent やチャットアプリでは lead を使いません。以前の仕事について聞いたり、覚えてほしいことを伝えたりします。

#### 何を覚えるか

- **決めたことと、残すよう頼んだこと。** このコンピューターのどのフォルダで作業していても、同じ記憶に残ります。
- **lead が作って、会話のあとも残るもの。** リポジトリ、定期的に動くジョブ、下書き。lead はどこに書いたかを 1 行で伝えます。残したくない話題は、そう伝えます。
- **長く続く仕事。** Mission、Task、Note（[記憶の形](#記憶の形)）。
- **あなたを待っていること。** 決めてほしい問いや、あなたにしかできない手順。
- **ファイル。** スクリーンショット、図、PDF、録音。それについて書いた Note や Task の文章の中に、中身を説明する言葉と一緒に置きます。

記憶は、あなたの仕事の記録です。決めたこと、Mission と Task、あなたを待っていること、結果を、あなたが使うすべてのエージェントとアプリで共有します。あなた自身についてのことや、エージェントにどう振る舞ってほしいかは、そのエージェント自身の記憶に残ります。

Claude Code では、どのセッションも、そのことを伝える決まった 1 行で始まります（[フック](#仕組み)）。会話の中で伝えた、仕事についての決定や事実は記憶に残り、残すよう頼んだことも残ります。Codex では、記憶があるコンピューターで、サーバーが起動したあとは、どのセッションにも、何かを計画したり変えたりする前に記憶を探すよう伝える 1 行が届きます（[MCP サーバー](#仕組み)）。ほかのエージェントでは、前の作業に触れたときや、あなたを待っていることを聞いたときに、セッションが記憶を読みます。

## 記憶の形

記憶駆動型ワークフロー（MDW）では、仕事は計画、実行、結果の順に進みます。bunker はそれぞれを Mission、Task、Note として記憶します。どのエージェントやセッションも同じ記憶を読み書きするので、どれからでも仕事を引き継げます。

| 用語 | MDW の段階 | 意味 | 例 |
|---|---|---|---|
| Mission | 計画 | 目指す結果と、どうなれば終わりかという条件。あなたと lead が話して決めます | どのページも 2 秒で開く |
| Task | 実行 | Mission に向けた具体的な作業の 1 つ。1 つのエージェントが始めて終えられる大きさです | 商品一覧をキャッシュする |
| Note | 結果と決めたこと | Task の進み具合と結果。何をして、何がわかり、何を決めたか | 「キャッシュした。6 秒 → 1.4 秒」 |

<p align="center">
  <img src="assets/readme/shape.ja.webp" width="880" alt="GitHub で見た記憶の形を 2 枚のカードで。左のカードの上端から bunker の猫がのぞく。左のカードには Mission と Issue の札：Issue「どのページも 2 秒で開く」#12 に、Done when と 3 つのサブ Issue「遅いページを探す」「商品一覧をキャッシュする」「画像を軽くする」があり、「商品一覧をキャッシュする」が強調されている。その行から点線の矢印が右のカードへ伸びる。右のカードには Task と Sub-issue の札：Issue「商品一覧をキャッシュする」#14 で、そのコメントに Note と Comment の札が付く。コメントは火曜の Codex による「商品一覧に 6 秒かかる」と「キャッシュした：6 秒 → 1.4 秒」、水曜の ChatGPT による「電車で思いついた：レビューは後から読み込む」。">
</p>

Task ごとに 1 つのエージェントが作業し、進み具合を Note に書き残します。あとで聞かれたエージェントは、Task と最後の Note を読み、止まったところから再開します。

## 読み書きするのは誰か

lead セッションはあなたと計画を決め、Task を worker セッションに任せ、結果を読みます。

| | lead | worker |
|---|---|---|
| Mission | 書いて、読む。変えるときはあなたの同意を得る | — |
| Task | 書く。閉じるときに Result（何ができたか）も書く | 読んで作業する |
| Note | 読む。あなたが決めたことも書く | 書く |

<p align="center">
  <img src="assets/readme/roles.ja.webp" width="880" alt="読み書きするのは誰か。男の子で描いたあなたと、ミント色のロボットの lead が話す。真ん中に記憶があり、その上端から bunker の猫がのぞく。記憶には 3 枚のカードが並ぶ：Mission「どのページも 2 秒で開く」、Task「商品一覧をキャッシュする」、Note「キャッシュした：6 秒 → 1.4 秒」。lead は Mission を読んで更新し、Task を書き、Note を読んで、あなたが決めたことをそこに書く。反対側では、Task ごとに 1 体の worker（オレンジ色のロボット）が Task を読み、Note を書く。lead と Mission、lead と Note のあいだの矢印は両向き。ほかの矢印は中身の動く向きに進む：lead から Task へ、Task から worker へ、worker から Note へ。その Note を lead が読んで一巡する。lead と worker を結ぶ矢印はない。">
</p>

絵のロボットはセッションを、Mission、Task、Note のカードは記憶を、bunker の猫は記憶を預かる bunker を表します。

lead セッションを使うとき、あなたが話す相手は lead だけです。lead は会話全体を取りまとめ、あなたの判断やあなたへの作業の依頼の窓口になります（その Task には `🙋 needs decision` か `✋ needs action` のラベルが付きます）。

lead とその worker セッションのあいだの受け渡しは、作業の依頼は Task、結果や進み具合の報告は Note を介して行います。

なお、記憶から読んだことや書き込んだことの終わりには、bunker の猫の足あと 🐾 が付きます。見出しや箇条書きの前の行に付いた 🐾 は、その下のすべてに当てはまります。🐾 のない文は、エージェント自身の推測や提案、または自分がしたことの報告です。

## いつ動くか

<p align="center">
  <img src="assets/readme/lifetimes.ja.webp" width="880" alt="いつ動くかを、月曜から水曜の 3 日間、3 段で。上の段では、ミント色のロボットの lead がずっといる。1 本の長い帯で、そばにあなたがいて、ずっとあなたと話している。真ん中の段は記憶で、すべてが残り続ける。段の左端に bunker の猫がいる。Mission「どのページも 2 秒で開く」は v1 から v2 へ進み、その中に 3 つの Task がそれぞれの Note と並ぶ：遅いページを探す（最も遅い：商品一覧）、商品一覧をキャッシュする（6 秒 → 1.4 秒）、画像を軽くする（半分まで）。下の段では、オレンジ色のロボットの worker が Task ごとに 1 体呼び出される。月曜、火曜、水曜に 1 本ずつ、自分の Task の下に短い帯がある。lead は Mission を読んで更新し、各 Task を書き、各 Note を読んで、あなたが決めたことをそこに書く。各 worker は自分の Task を読み、自分の Note を書く。">
</p>

lead セッションはあなたと共に働き続けます。会話が長くなるとセッションは圧縮されますが、仕事のことは記憶にあるので、lead は記憶を読み直して続けます。worker セッションは自分の Task から始まり、Task と共に終わります。だから、会話が短く済み、使うトークンも少なくなります。

なお、合意した Mission の内容を変えるには、あなたの承認が必要です。あなたが指示するか、エージェントの提案に同意すれば、本文が変わり、版が上がります。日々の進み具合は Note と各 Task の Result にあります（[Mission と Task](#mission-と-task)）。

## 別のコンピューターやスマホから使う

<p align="center">
  <img src="assets/readme/where.ja.webp" width="880" alt="記憶の置き場所を 2 つの場面で。左は見出し「ローカルの記憶｜SQLite」：1 台のノートパソコンの 2 つの窓口に Claude Code と Codex がいて、bunker の猫が SQLite と書かれた 1 つの棚からそれぞれにカードを渡している。右は見出し「クラウドの記憶｜GitHub Issues」：猫がスマホの ChatGPT からカードを持って、GitHub と書かれた書庫の前を走り、同じノートパソコンへ届ける。ノートパソコンには SQLite の棚が残り、スマホには棚がない。">
</p>

**ローカルの記憶は SQLite。** このコンピューターのフォルダ 1 つに保存します。フォルダには SQLite のファイルがあり、その隣にページ `BUNKER.md` と、記憶に保存したファイルが並びます。このコンピューターの Claude Code も Codex も、同じフォルダを使います。

**クラウドの記憶は GitHub Issues。** GitHub に非公開リポジトリを作り、別のコンピューターやスマホからも同じ記憶を使えるようにします。使うときは、エージェントに頼んで、ローカルの記憶をそのリポジトリに移します。このコンピューターには SQLite のキャッシュが残り、読み出しを速くし、GitHub に届かないあいだの書き込みを預かります。記憶は GitHub の Issue になるので、ブラウザや GitHub アプリでそのまま読めます。

### GitHub：クラウドに記憶を置く

<img src="assets/readme/step-github.webp" width="220" align="right" alt="GitHub：雲の上で、bunker の猫が小さなれんがの書庫に青い屋根を載せる。棚にはもう青と黄色のカードが並んでいる。同じ記憶がオンラインに家を持つ。">

あなたがするのは次の 3 つだけで、どれも一度で済みます。足りないものはエージェントが教えてくれます。

1. GitHub アカウントを作ります（すでに持っていれば作る必要はありません）：https://github.com/signup
2. GitHub CLI をインストールします：<https://cli.github.com>（Homebrew が入っていれば、エージェントが `brew install gh` を自分で実行します）
3. ターミナルで `gh auth login` を実行し、質問には既定のまま答えます。

そのうえで、記憶のあるコンピューターで次のように入力します。

```text
Bunker の記憶を GitHub に移して
```

**こうなれば成功：** エージェントが、控えを残した場所と、このコンピューターではこれからリポジトリを使うことを伝えます。記憶は、GitHub にあるあなたの非公開リポジトリ `bunker-memory` に移っています。

**最初から GitHub に置く：** ガイドのセットアップの手順で、代わりに `Bunker の記憶を GitHub にセットアップして` と入力します。OpenClaw は GitHub に記憶を作りません。先に Claude Code か Codex で GitHub にセットアップします。

### 別のコンピューターや OS アカウント

[複数のコンピューターとアカウント](docs/setup/several-machines.ja.md) に沿って進めます。

### プラグインの代わりに指示を使うアプリ

<img src="assets/readme/step-instructions.ja.webp" width="220" align="right" alt="指示：bunker の猫が、スマホの何も映っていない画面にクリーム色のカードを 1 枚差し入れる。スマホに渡すのはプラグインではなく、指示のカード。">

- [ChatGPT](docs/setup/chatgpt.ja.md)
- [スマホの ChatGPT（コンピューターなし）](docs/setup/phone.ja.md)
- [Muse](docs/setup/muse.ja.md)

<br clear="right">

## 仕組み

<p align="center">
  <img src="assets/readme/structure.ja.webp" width="880" alt="bunker の作り。bunker と書かれた枠の上の縁から bunker の猫がのぞき、枠の中に箱が 2 つある。左はプラグイン。スキルが 3 つ：bunker-memory（記憶を読み書きする。以前の作業の話が出たとき）、bunker（lead のスキル。lead と worker を動かす。lead を始めるとき）、bunker-maintenance（セットアップ・点検・修復。頼んだとき、更新のあと）。フックが 1 つ：Claude Code で、セッションの始めに記憶とは何かを伝え、圧縮や再開のあと、待っている件を lead に伝える。MCP サーバーが 1 つで、検索だけをする。コマンドとサブエージェントはない。ヘルパーが 1 つ：coord。記憶に触れるのはここだけで、Go 製のコマンド、実行ファイル 1 つで、すぐ起動する。右は記憶。ローカルは SQLite ファイル。またはクラウドで、あなたの非公開リポジトリの GitHub Issues と、このコンピューター上の SQLite キャッシュ。変更がなければここから読む：速くて、通信も少ない。枠の外に、ミント色とオレンジ色のロボットが並んだ「あなたのエージェント」がいて、スキルを読み、coord を実行する。coord が記憶を読み書きする。">
</p>

bunker は、プラグインと記憶でできています。記憶の置き場所は [別のコンピューターやスマホから使う](#別のコンピューターやスマホから使う) にあります。プラグインの中身は次のとおりです。

- **`bunker-memory`**：記憶を読み書きするスキル。前の作業に触れたとき、何かを残すよう頼んだり決めたことを伝えたりしたとき、worker セッションが Task を始めるときに読まれます。
- **`bunker`**：lead のスキルで、lead セッションとその worker を動かします。lead を始めるときに読まれます。このスキルを起動したセッションが lead です。
- **`bunker-maintenance`**：記憶を用意し、確かめ、直すスキル。頼んだときと、bunker を更新したあとに読まれます。
- **フック**：Claude Code で、このコンピューターに記憶があれば、どのセッションの始めにも、記憶が何かを決まった 1 行で伝えます。会話の圧縮や再開のあとは、代わりに、あなたを待っていることを lead に伝えます。bunker は Codex ではフックに頼りません。Codex やほかのエージェントでは、スキルは必要なときに読まれ、lead が自分で確かめます。
- **MCP サーバー**：Codex で、`coord mcp` がセッションごとに起動します。記憶をいつ見るかを伝える 1 行と、記憶を探すツール `find` を 1 つ渡します。`find` は何も送りません。このコンピューターの Codex CLI がその 1 行をプロンプトに入れるかは `coord doctor` が伝えます。OpenClaw も、エージェントが `find` を使えるように、同じサーバーを起動します。
- **`coord`**：記憶を読み書きする唯一の部品。Go で書かれたバイナリ 1 つで、最初に動くときにこのリポジトリのリリースからダウンロードされ、チェックサムで確かめられます。

bunker には登録もサーバーも要らず、テレメトリを送らず、自分でモデルを呼ぶこともありません。あなたのコンピューターで取得し、書き込み、接続し、読み、動かすのは次のものだけです。

- **取得する**：`coord` のプログラムを、版ごとに 1 回、このリポジトリの GitHub のリリースから取得し、リリースのチェックサムとプラグインが持つチェックサムで確かめて、bunker のデータフォルダ（Linux は `~/.local/share/bunker`、macOS は `~/Library/Application Support/bunker`、Windows は `%LOCALAPPDATA%\bunker`）の `bin/` に置きます。新しい版を取得するとき、そのコンピューターのどのエージェントも 14 日動かしていない版を消します。Codex では、この版のプログラムがまだないときに MCP サーバーが起動すると、別のプロセスで取得を始めます。そのプロセスはセッションが終わっても残り、5 分で終わらなければ止められます。Windows では、サーバーが先に取得します。
- **書き込む**：そのフォルダに記憶を書きます。記憶そのものか、GitHub の記憶のキャッシュです。あなたが同意すれば、セットアップが bunker の許可ルールと、ルールが指すランチャーを書きます。Claude Code では設定フォルダの `bunker` フォルダと、ユーザー設定のランチャーごとのルール、Codex では Codex のホームの `rules/bunker.rules` と `bunker` フォルダです。OpenClaw では、あなたが頼むと（案内の最後の手順）、エージェントが自分の `AGENTS.md` に、記憶を指す 1 行を足します。
- **接続する**：GitHub の記憶とダウンロードのために、あなたとしてサインインした `gh` を通して GitHub に接続します（`gh` で取得できないときは、リリースの公開アドレスから `curl` で取得します）。lead が worker のコミットを push するときは、worker のチェックアウトの git のリモートに接続します。ほかには接続しません。Codex では、`GH_TOKEN` と `GITHUB_TOKEN` があれば、プラグインがそれを MCP サーバーに渡し、そこで `gh` が GitHub の記憶を読めるようにします。
- **読む**：lead が動いているセッションを確かめるとき、このコンピューターのエージェントのセッション一覧（`claude agents --json`、`openclaw sessions`）を読みます。Claude Code では、会話の圧縮や再開のあと、セッションが lead かを知るために、フックが Claude Code から渡されたセッションの記録（transcript）を読みます。`coord` は、アカウントを見分けるためだけに、`gh auth token` で `gh` のトークンを読みます。これはネットワークに出ません。キャッシュには、トークンそのものではなく、塩を加えた SHA-256 の先頭 16 バイトを、そのトークンで読んだ GitHub のログイン名と並べて残します。トークンもハッシュも、どこにも送りません。
- **動かす**：`coord doctor` は、Codex が記憶の最初の 1 行を表示するかを確かめるとき、`codex debug prompt-input` を動かします。モデルは呼びませんが、Codex に設定した MCP サーバーはすべて起動します。lead は worker の変更をコミットするとき、`lead-commit` を通して `git` を動かします。コミットするのは lead が名指したファイルだけで、push は lead が頼んだときだけです。

ChatGPT はプラグインを使わず、GitHub との接続を通して記憶を読み書きするので、できることが少なくなります。

| | 読む | Note を書く | Mission を変える | lead になる |
|---|:-:|:-:|---|:-:|
| Claude Code、Codex、OpenClaw | ✅ | ✅ | ✅ あなたが同意したとき | ✅ |
| Hermes Agent | ✅ | ✅ | ❌ ¹ | ❌ ² |
| ChatGPT | ✅ | ✅ ³ | ✅ ⁴ | ❌ |

1. Mission の下書きと版は lead が作ります。
2. Hermes はプラグインを使わず bunker のスキルを使い、lead には Hermes での手順がありません。
3. 状態、決めたこと、新しい Issue も書きます。
4. 下書きは自由に、`v1` 以降はあなたが同意したときに変えます。Task が開いているあいだは、変えてほしいと Note に残します。

Task の作業をするのは、Claude Code、Codex、OpenClaw、Hermes です。

## 更新

プラグインは、それぞれのエージェントの手順で更新します。

- **Claude のデスクトップアプリ**：プラグインのページで **更新** を押します。古い版のまま表示されるときは、先にマーケットプレイスの **⋮** メニューで **Check for updates**（更新の確認）を選びます（[Claude Code の Issue 93825](https://github.com/anthropics/claude-code/issues/93825)）。
- **ターミナルの Claude Code**：`claude plugin marketplace update bunker` と `claude plugin update bunker@bunker` を順に実行し、Claude Code を起動し直します。自動更新は [公式の手順](https://code.claude.com/docs/en/discover-plugins#keep-plugins-updated)（Keep plugins updated）でオンにできます。
- **Codex**：デスクトップアプリは、起動し直すと更新します。ターミナルでは `codex plugin marketplace upgrade bunker` を実行し、Codex を起動し直します（[公式の手順](https://developers.openai.com/codex/plugins/build)）。
- **OpenClaw**：Gateway のコンピューターで `openclaw gateway stop`、`openclaw plugins update bunker --accept-capabilities`、`openclaw gateway start` を順に実行します。更新には Gateway を止めておく必要があります（[公式の手順](https://docs.openclaw.ai/cli/plugins/uninstall-and-update#update)）。このフラグは新しい版のスキルへの同意なので、先に [CHANGELOG](plugins/bunker/CHANGELOG.md) を読みます。
- **Hermes Agent**：Hermes に、`~/bunker` で `git pull` を実行してから Bunker の記憶を確かめるよう頼みます。0.41.0 へは一度だけ、代わりに次を送ります。

  ```text
  ~/bunker を消して https://github.com/masatohoshino/bunker を ~/bunker に clone し直し、~/.hermes/config.yaml の skills.external_dirs で ~/bunker/skills を ~/bunker/plugins/bunker/skills に置き換えて（ほかのフォルダは残したまま）、Bunker の記憶を確かめて。
  ```
- **ChatGPT と Muse**：CHANGELOG が `connector.md` を貼り直すか `muse.md` を送り直すよう言ったら、[Chat apps](docs/REFERENCE.md#chat-apps)（英語）に沿って進めます。

1 台のコンピューターでは、bunker をすべてのエージェントでまとめて更新します。キャッシュの版を上げた版（0.40.0 など）が一度動くと、古い版は更新するまで `written by a newer coord; update bunker` と言って止まります。何も失われません。

更新のあと、Bunker の記憶を確かめるようエージェントに頼みます。エージェントが、何が変わったかを伝えます。

## 削除

プラグインは、それぞれのエージェントの手順で削除します。

- **Claude Code**：bunker の許可ルールを削除するようエージェントに頼んでから、`claude plugin uninstall bunker@bunker` を実行します。プロジェクト用にインストールした場合は `--scope project` か `--scope local` を付けます。
- **Codex**：`codex plugin remove bunker@bunker` を実行してから、Codex のホーム（`$CODEX_HOME`、既定では `~/.codex`）にある `rules/bunker.rules` と、ランチャーの入った `bunker` フォルダを削除します。
- **OpenClaw**：bunker の 1 行を指示から外すようエージェントに頼んでから、`openclaw plugins uninstall bunker` を実行します。exec の許可リストを使っている場合は、bunker のために実行した `openclaw approvals allowlist add` の行を、`add` を `remove` に替えてもう一度実行します。
- **Hermes Agent**：`~/.hermes/config.yaml` の `skills.external_dirs` から `~/bunker/plugins/bunker/skills` を（ほかのフォルダは残したまま）外し、`~/bunker` を消すよう Hermes に頼みます。

記憶は、bunker のデータフォルダのファイルか、GitHub のリポジトリとして残ります。詳しくは [Retire](docs/REFERENCE.md#retire)（英語）にあります。

## Mixed lead と Split lead

デスクは、同じ関心事の Mission をまとめる 1 語の名前です。Mission にはデスクのラベル（`desk: coding` など）が付き、その Task も同じデスクに入ります。

<p align="center">
  <img src="assets/readme/desk.ja.webp" width="880" alt="デスクとは何かを示す絵。見出しは「デスク」と「同じ関心事の Mission をまとめる名前」。机が 2 つ並び、名札はラベルの形をしている（desk: coding は青、desk: blog は黄色）。desk: coding の机には Mission のカードが 2 枚（どのページも 2 秒で開く と 店頭払いに対応する）、desk: blog の机には 1 枚（週に 1 本、記事を出す）載っている。どのカードにも机と同じ色のラベルが付き、その下に Task が 2 行ある。bunker の猫が 1 枚目のカードの上から覗いている。下の一言は「Mission にはデスクのラベルが付き、その Task も同じデスクに載る」。">
</p>

1 つの lead セッションをすべての仕事を任せる執事のように使うなら Mixed lead、デスクを複数の lead セッションに分けるなら Split lead が向いています。

<p align="center">
  <img src="assets/readme/several-leads.ja.webp" width="880" alt="Mixed lead と Split lead を左右に並べた絵。左の Mixed lead は「すべてを 1 体の lead で」：男の子で描いたあなたは頭に手をやって途方に暮れ、1 体の lead（ミント色のロボット）は両腕を上げて汗をかき、慌てている。その横の会話の枠では、青と黄色の吹き出しが入れ子になって交互に並ぶ。下の一言は「Mission が増えると、1 つの会話に入り交じる」。右の Split lead は「デスクごとに lead を 1 体」：あなたは自信のある笑顔で lead を人差し指で指し、指示を出している。2 体の lead とはそれぞれ「話す」の矢印で結ばれている。どちらも同じミント色のロボットで、青か黄色の差し色で見分けがつき、それぞれラベルの形の名札が付いた机についている（desk: coding は青、desk: blog は黄色）。それぞれが自分の会話の枠を手で示し、枠の中は 1 色だけ。下の一言は「デスクごとに Mission がまとまる」。その下では bunker の猫がウインクしながら、ヒントと書かれた吹き出しの横で指し棒を掲げている。Mixed lead は「Mission が少なく、互いに関係しているうちはこちら」、Split lead は「無関係な Mission が増えてきたら、デスクに分ける」。">
</p>

細々した短い雑務をたくさんこなすなら、1 つの lead で足ります。一方、関連の薄い、複雑で長い仕事を並行して進めると、あなたの認知負荷が先に限界を迎えます。そうしたときは、lead を複数のセッションに分けることをおすすめします。

### Split lead の始め方

lead セッションごとにウィンドウを開きます。1 つ目の lead は `/bunker` で始めると、デスクのない仕事と、どの lead も受け持たず手放してもいないデスクの仕事を受け持ちます。ほかの lead は、受け持つデスクを添えて始めます。

```text
/bunker coding
```

新しいデスクも同じように始めます。まだないデスクの名前を添えると、lead は新しいデスクとして始めるかを尋ねます。最初の Mission は、そのデスクに作られます。まだデスクのない仕事なら、Mission の番号かその仕事についての短い言葉を添えると、lead が名前を提案します。「blog 以外」のように、デスクを外す言い方もできます。どの lead も自分の仕事だけを見せ、あなたが言うまでそれを受け持ち続けます。`/clear` のあとは、同じ 1 行をもう一度入力します。ほかの lead が受け持つデスクを添えて lead を始めると、デスクは新しい lead に移り、前の lead がそれを 1 行で伝えます。lead は始めるときに、デスクごとの担当の lead、進行中の仕事があるか、最後の変更を表で見せます。どの lead にも、1 つのときと同じように話しかけます。

### 重ならない仕組み

lead セッションは、worker セッションが作業中の Task を確保します。その Task の続きをほかのセッションに頼むと、そのセッションはどの lead が確保しているかを伝えて、あなたに尋ねます。「はい」と答えれば引き継ぎ、「いいえ」なら lead に任せます。その Task のデスクを受け持たない lead は、どの lead が受け持つかを伝え、その lead に任せます。lead のコンピューターが止まったときは、別のコンピューターでそのデスクを添えて lead を始め、仕事を引き継ぐよう伝えます。

## Mission と Task

それぞれが何かは [記憶の形](#記憶の形)、誰が書くかは [読み書きするのは誰か](#読み書きするのは誰か) にあります。自分で書く必要はありません。やりたいことを伝えれば、エージェントが書き留めます。ここには書き方の要点だけを挙げます。

- **Mission** の本文には目標と完了条件（Done when）を書き、版を付けます（`v0.x` は検討中、`v1` で合意）。本文の意味が変わるたびに、なぜ変えたかのコメントが付きます。進捗は本文に書かず、Task の一覧でわかります。
- **Task** の本文は、どのエージェントでもその本文と Mission だけで始められる指示書（Purpose、Done when、Constraints）で、最後に Result を書いて閉じます。Constraints には、Task を担当させたいセルを、書式を付けない `Cell: <cell>` の 1 行で書けます（キーは表記を変えずに書きます。[セル](docs/REFERENCE.md#cells)）。lead セッションのダイジェストはその Task を、そのセルの確保されていない Task と並べます。この行を理由に拒まれる操作はありません。
- **規則の置き場所** は 1 つに決まっています。
  - 1 つのリポジトリでの作業の規則は、そのリポジトリの指示ファイル（`AGENTS.md`、`CLAUDE.md`）に書きます。
  - Mission の制限は Mission に書きます。Task の Constraints は Mission と対象リポジトリの指示ファイルから取り、エージェントが別のリポジトリについて覚えていることからは取りません。
  - ページ `BUNKER.md` に置くのは、次の 2 つを満たす行です。(1) それを知らないエージェントが誤って動くか、あなたが言い直すことになる。(2) 1 つの Mission より長く続き、2 つ以上の場所のエージェントが必要とする（場所は、その行を必要とするエージェントが働くセル、ホスト、リポジトリ）。ただし 1 つのリポジトリでの作業の規則は、この 2 つを満たしても、そのリポジトリの指示ファイルに置きます。ページの行は Settings、Map、Preferences のどれかの下に、日付と出どころへのリンクを付けて 1 行ずつ書きます。Settings は bunker のスキルや lead が読んで使う値で、1 台のコンピューターだけの設定はそのセルの見出しの下に置きます。ページの行はエージェントの作業を狭めたり形を決めたりできますが、広げることはできません。
  - 1 台のコンピューターの事実で、そのコンピューターのエージェントしか必要としないものは、そのハーネスの記憶か指示ファイルに置きます。
  - ページの本文はハーネスの記憶に写しません。写すなら、ページを指す 1 行にします。報告の言語のように、ページを開かなくても毎回のセッションに見えてほしい行は、指示ファイルにも残せます。残すかどうかは、あなたが行ごとに決めます。
  - ページの見出しと、Archive への案内の行は構造なので、この基準の外です。
  - 例：「報告は日本語」や「worker のモデルをホストの既定とは別のものにする」はページの Settings、「1 つのリポジトリのテストの実行方法」はそのリポジトリの指示ファイル、「1 台のコンピューターでのツールの置き場所」はそのハーネスの記憶、「昨日どのセッションがバグを直したか」は Task の Note です。
- **状態のラベル** は誰の番かを示します。`🙋 needs decision` はあなたの判断、`✋ needs action` はあなたにしかできない作業、`⏳ waiting` は外の誰かを待っている状態です。状態のラベルがなければエージェントの番です。

書き方の規則（版の付け方、Done when の番号付け、閉じ方、ラベル）は英語版の [Mission and Task](plugins/bunker/README.md#mission-and-task) が正本です。その下での作業の進め方は [docs/OPERATE.md](plugins/bunker/docs/OPERATE.md) §1 にあります。

## 用語集

README とガイドで、説明より先に出てくる言葉です。1 行ずつ説明します。

- **bunker のルール**（Codex）：セットアップのときに bunker が書く Codex のルール。1 回だけ承認すると、Codex は `coord` と `lead-digest` を確認なしで動かします。
- **bunker のルール**（Claude Code）：セットアップのときに bunker が提案する許可ルール。はい と答えると、Claude Code は読み取りとテキストの書き込みのための bunker のコマンドを、どのターンでも確認なしで動かします（英語の [Claude Code](docs/REFERENCE.md#claude-code) に、何を許可するかと外し方があります）。
- **`BUNKER.md`**（ページ）：Mission が終わっても残すことを書く、Bunker の記憶の最上位にあるただ 1 つのページ。すべてのエージェントが読む設定（Settings）、地図（Map）、好み（Preferences）があります。ページがリンクする詳細は、横のフォルダ（`decisions/`、`lessons/`、`cells/`、`archive/`）に置きます。
- **セル**（cell）：エージェントが働く場所の 1 つで、それぞれのサインインとファイルを持ちます。コンピューター、その中の OS アカウント、コンテナーのどれかです。コンピューターで動くエージェントのセルは、別の名前を付けない限り、そのコンピューターの名前で呼ばれます（英語の [Cells](docs/REFERENCE.md#cells)）。
- **`coord`**：bunker のヘルパーで、プラグインの中で記憶を読み書きする唯一の部品です。エージェントがそのコマンドを動かします。たとえば `coord issue-new` は Mission か Task を新しく作ります（[仕組み](#仕組み)）。
- **Gateway**（OpenClaw）：1 台のコンピューターで OpenClaw のエージェントを動かすプログラム。
- **ハーネス**（harness）：モデルを道具と一緒に動かすエージェントのアプリ。Claude Code、Codex、OpenClaw など。
- **lead**：あなたと仕事の段取りを決め、決めたことを書き留め、Task ごとに worker を始めるセッション（[読み書きするのは誰か](#読み書きするのは誰か)）。
- **lead の報告**：lead があなたに送るもの。終わったこと、あなたを待っていること、lead の提案を 1 行ずつ並べます。
- **`lead-digest`**：すべての Mission と Task の状況を 1 画面にまとめたもの。lead はこれを読んでからあなたに報告します。
- **Mission、Task、Note**：目指す結果、そこへ向けた作業の 1 つ、セッションがしたことと見つけたこと（[記憶の形](#記憶の形)）。
- **Muse**：Meta のアシスタントアプリ。GitHub を通して Bunker の記憶にアクセスします（[ガイド](docs/setup/muse.ja.md)）。
- **Run**：Task に依頼のコメントを書いて worker に渡し、結果のコメントで答えが返ってくる、ひとまとまりの作業（英語の [a Run](docs/REFERENCE.md#handing-work-off-a-run)）。
- **状態**：開いている Mission か Task が誰の番かを示す、1 つのラベル。`🙋 needs decision`、`✋ needs action`、`⏳ waiting` のどれかです。ラベルがなければ、あなたに求めていることはありません（[Mission と Task](#mission-と-task)）。
- **版**（`v0.1`、`v1`、`v2`）：Mission の本文がどの段階のものか。`v0.x` は下書き、`v1` はあなたが合意した本文、`v2` 以降はあなたが合意した変更です。
- **worker**：Task を 1 つ受け持ち、その Note を書いて終わるセッション。

## もっと詳しく

- [docs/setup/](docs/setup/)：エージェントごとのガイドと、スマホだけのガイド、複数のコンピューターとアカウントのガイド
- [How bunker keeps the record](docs/REFERENCE.md)（英語）：このコンピューターと GitHub での記録、ヘルパー `coord`、ファイル、Run、lead セッション、複数の lead、役割ごとのモデル、Mission と Task の設計の理由
- [VISION.md](VISION.md)：誰のためのもので、何を約束するか
- [docs/OPERATE.md](plugins/bunker/docs/OPERATE.md)：エージェント向けの運用の取り決め
- [docs/SYNC.md](docs/SYNC.md)：記録をイベントとして表したもの。`coord export` が出力する形
- [SECURITY.md](SECURITY.md)：認証情報、信頼の境界、既知の穴
- [CONTRIBUTING.ja.md](CONTRIBUTING.ja.md)：Issue、プルリクエスト、サポートの範囲
- [CHANGELOG.md](plugins/bunker/CHANGELOG.md)：版ごとの変更

開発の手順は英語版の [README.md](README.md#development) にあります。

## ライセンス

bunker のコード、文書、画像、動画は、作者が権利を持つ範囲で MIT License（[LICENSE](LICENSE)）です。画像の一部は生成画像です。セットアップガイドにある他の製品のスクリーンショットと、Claude、Codex、ChatGPT、GitHub など名前を挙げた製品の名前とマークはそれぞれの持ち主のもので、このライセンスの外にあります。bunker はそれらから独立しており、それらの推奨を受けたものではありません。`coord` のバイナリに含まれる他のソフトウェアのライセンスは [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES) にあります。
