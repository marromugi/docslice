# docslice

Excel（.xlsx）、PowerPoint（.pptx）、Word（.docx）の資料を、LLM にも人にも読める 1 つの Markdown にまとめるための道具。

資料の 1 ページには、流れ、表、帳票、画像、付箋が混ざっている。それを読み取って、それぞれに合う形に書くのはエージェント。docslice は、そのための 3 つを持つ。

- **CLI**: 資料の絵と、ファイルに記録のあることを出し、書いた文書を資料と比べる。言語モデルは呼ばない。「ここは表」「ここは見出し」といった推測もしない。
- **スキルとサブエージェント**: Claude Code で、読み取って書き、別の目で見直すまでの進め方。
- **画面**: 元の資料と文書を並べて見て、気になる所にコメントする。エージェントはそれを受けて直し、聞きたいことがあれば画面で聞く。

文書の言葉は、見出しまで全部資料のまま。資料に無い言葉は書かない。

## 入れ方

[Releases](https://github.com/marromugi/docslice/releases) から、使う機械に合う `docslice-OS-ARCH` を取ってきて、`docslice` という名前で `PATH` の通った所に置く。macOS と Linux は `chmod +x` も要る。ファイルが壊れていないかは、同じ所の `checksums.txt` で確かめられる。

Go 1.27 があれば、ソースから作ってもよい。

```bash
git clone https://github.com/marromugi/docslice.git
cd docslice/next
go build -o ~/.local/bin/docslice ./cmd/docslice
```

絵を作るのに、次の外のプログラムを使う。

| プログラム | 使う所 |
|---|---|
| LibreOffice（`soffice`） | スライドと Word の文書の絵、シートのグラフと EMF 画像の絵。Word の文書には、LibreOffice の Writer も要る |
| poppler（`pdftoppm`、`pdftotext`、`pdfinfo`、`pdftohtml`） | すべての絵、絵の中の文字の位置。`pdftohtml` は Word の文書だけに使う |
| Chrome か Chromium | シートの絵。別の場所にある時は `DOCSLICE_BROWSER` にプログラムを指す |

Mac では、LibreOffice の代わりに Microsoft Office（PowerPoint、Word、Excel）を選べる。選ぶのは `DOCSLICE_OFFICE`。

| `DOCSLICE_OFFICE` | スライド | Word の文書 | シートのグラフ | シートの EMF 画像 |
|---|---|---|---|---|
| `libreoffice`（既定） | LibreOffice | LibreOffice | LibreOffice | LibreOffice |
| `microsoft` | PowerPoint | Word | Excel | LibreOffice |

`microsoft` の時は、次のようになる。

- Office には AppleScript（`osascript`）で頼む。初めて頼む時、macOS が、docslice を動かしているターミナルにそのアプリを操作させてよいかを、アプリごとに聞く。許していないと `macOS has not let this terminal control Microsoft Word: …` で止まる。
- Office が作るのは PDF まで。PDF を読むのは poppler のまま。
- シートは docslice が自分で描き、Excel が描くのはグラフの絵だけ。Excel が無いと、グラフのあるシートは描かれずに止まる。
- EMF 画像は LibreOffice が描く。`soffice` が無ければ描かれない。
- Mac でない所では、`doctor` と、描き手を使うコマンドが `Microsoft Office is asked through AppleScript, which works on a Mac only; choose LibreOffice here (DOCSLICE_OFFICE=libreoffice)` で止まる。

描き手を名前で選ぶなら、`DOCSLICE_DRAW` に `libreoffice`、`microsoft`、`own` のどれかを入れる。`libreoffice` と `microsoft` が描くのはスライドと Word の文書で、シートは描かない（シートは自前の描き手 `own`）。シートのグラフは、この時も `DOCSLICE_OFFICE` で決まる。

そろっているかは `docslice doctor` で分かる。選んだ Office に要るものを並べ、Word の文書は、要るものがあれば 1 行の文書をその Office に描かせて試す。`microsoft` で Office が入っていない Mac では、こうなる（`ok` の行は省いた）。

```console
$ DOCSLICE_OFFICE=microsoft docslice doctor
missing  Microsoft PowerPoint: not found (among the apps installed on this Mac)  - for pictures of slides
missing  Microsoft Word: not found (among the apps installed on this Mac)  - for pictures of documents
missing  Microsoft Excel: not found (among the apps installed on this Mac)  - for pictures of a sheet's charts
slides (.pptx): not ready
sheets (.xlsx): ready (a sheet with charts is not drawn without osascript, Microsoft Excel and pdfinfo)
documents (.docx): not ready
```

`missing` が 1 つでもあれば、終了コードは 1。`microsoft` でも `soffice` が無ければ `missing` になる。

Word のファイルには、ページの区切りが書かれていない。docslice のページは、文書を描いたプログラムのページ。LibreOffice が描いたページは、Word で開いた時のページとは、数も区切りも違うことがある。描き手が `microsoft` の時は、Word が描いたページになる。フォントが違っても変わるので、同じファイルでも、機械やコンテナによってページの番号は変わる。今日の日付や時刻を出す所（DATE と TIME のフィールド）には、今日でなく、ファイルに残っている文字、つまり最後に保存した時のものが出る。文字が残っていなければ、描いた時の日付や時刻になる。

### 通信を切ったコンテナで動かす

資料を開くソフト（LibreOffice、Chromium）を、外と通信できないコンテナの中だけで動かせる。イメージには、これらと日本語のフォントが入る。

```bash
docker build -t docslice .
```

イメージの名前を、設定ファイル `~/.docslice/config.json` の `image` に書く。`~/.docslice` が無ければ `mkdir -p ~/.docslice` で作る。

```json
{
  "image": "docslice"
}
```

`image` が書いてあると、`docslice` のコマンドは（`rules` と `guide` のほかは）どれも `--network none` のコンテナを起こして、その中で動く。資料のフォルダ（読み取り専用）、作業フォルダ、キャッシュは、外と同じパスで中に見える。コマンドの書き方も、プラグインのスキルも変わらない。podman を使う時は `DOCSLICE_CONTAINER=podman`。

設定ファイルに `image` がある間は、`DOCSLICE_IMAGE` を空にしても、別の名前にしても、設定ファイルのイメージで動き、コンテナの外では動かない。docker が見つからない時、docker がコンテナやその中のコマンドを起こせずに 125、126、127 で終わった時は、そこで止まり、設定ファイルのパスを出す。

設定ファイルに書けるのは `image` だけ。次の時は、資料や作業フォルダを開くコマンドはどれも動かずに止まる: JSON のオブジェクトでない、`image` のほかのキーがある（`Image` のような書き間違いも）、`image` が文字列でない、空か空白だけ、`-` で始まる、設定ファイルの場所にファイルでないもの（フォルダ、行き先の無いリンクなど）がある、`~/.docslice` が行き先の無いリンクかフォルダでないもの、読めない。`rules`、`guide`、`docslice pages --help` のようなコマンドごとの `--help`、引数が足りない時のエラーは、設定ファイルを読む前に出る。

設定ファイルは `HOME` のフォルダから探す。`HOME` を別の所にして打ったコマンドと、設定ファイルを消した後のコマンドは、これでは止まらない。

設定ファイルが無い時と、`image` が書かれていない時（`{}`）は、`DOCSLICE_IMAGE=docslice` のように環境変数でイメージを言える。この時は、変数を消せば外で動く。

コンテナの中に Microsoft Office は無い。`DOCSLICE_OFFICE=microsoft` も `DOCSLICE_DRAW=microsoft` も中へ渡り、中で Mac でしか使えないと断られる。

コンテナに入るのは CLI だけで、エージェントは外で動く。エージェントが読む絵や文字が、エージェントの使う言語モデルに渡ることは、これでは変わらない。

### 新しくする

Releases から新しい版を取ってきて、置き換える。ソースから作った時は、`git pull` のあと同じ `go build` を打つ。

## 画面のアプリ

`docslice-app` は、手元のブラウザで使う画面。資料（.xlsx、.pptx、.docx）を一覧にし、ページごとに元の絵と文書を並べて見せる。コメントは作業フォルダに書かれる。アプリ自身は外と通信しないが、herdr に渡すアプリは起動時に `claude` を 1 度動かし、渡す時に Claude Code を起動する（下を見る）。CLI とは別のプログラムで、プラグインには両方入る。

コメントで頼まずに自分で直したい時は、文書の「Edit」を押すと、そのページの Markdown をその場で書き換えられる（保存は「Save」か ⌘S）。保存すると、つないだ `document.md` にも入る。返事の無いコメントが残っている間は、つなぎ直すのは返事が揃ってからになる。清書している最中の資料は保存できない。

[Releases](https://github.com/marromugi/docslice/releases) から、使う機械に合う `docslice-app-OS-ARCH` を取ってきて、`docslice-app`（Windows は `docslice-app.exe`）という名前で `PATH` の通った所に置く。macOS と Linux は `chmod +x` も要る。`checksums.txt` にも入っている。ソースから作るなら、Go と Node.js と pnpm を入れて `app/build.sh` を打つ（`app/docslice-app` ができる）。

```bash
docslice-app
```

起動すると、開く URL を 1 行出す。ブラウザでその URL を開く。URL は起動ごとに変わる。止める時は Ctrl+C。データベースは既定で `~/.docslice/app.db` に置き、取り込んだ資料はその隣の `documents` に置く。別の所に置くなら `-db PATH`。前の版はユーザーの設定フォルダの `docslice`（macOS では `~/Library/Application Support/docslice`）に置いていた。そこにあるものを使い続けるなら、`-db` でそこの `app.db` を渡す（資料の場所を絶対パスで覚えているので、フォルダは移さない）。

画面から同じ名前のファイルを取り込めるのは、1 つのフォルダに 1 つだけ（`docslice-app add` は同じ名前があっても登録する）。フォルダが違えば、同じ名前でも、同じ中身でも取り込める。一覧の Delete は、アプリが持つファイルの写しと作業フォルダを消し、元には戻せない。その写しや隣の作業フォルダを使う別の資料が一覧にある間は、消せない。`docslice-app add` で登録した資料は、一覧から外すだけで、ファイルと作業フォルダは残す。

`docslice-app list` は、登録した資料を 1 行ずつ出す（「Mark reviewed」の印、フォルダ、名前、作業フォルダ、ファイルを、タブ区切りで）。`docslice-app list フォルダの名前` なら、そのフォルダの資料だけ。

`docslice-app tidy` は、`/docslice:tidy` の 1 回ごとに、対象の資料、清書で変わったページ、人の返事、結果をデータベースに残す（`new`、`written`、`answer`、`result`、`show`、`list`、`drop`）。始める時に、対象のページを全部 `WORK/pN/work/before-番号.md` に控える。変わったページは控えと比べて見つけ、減った言葉と入った言葉は `docslice compare` を自分で動かして残す。同じ資料をもう一度清書し始めるか、見直しを送る前にやめると、ページは清書の前に戻る。

## herdr と使う

[herdr](https://herdr.dev) の名前付きセッション `docslice` が動いていれば、画面から取り込んだ資料と、送ったコメントは、そこに開く新しい Claude Code のペインに渡る。

```bash
herdr --session docslice
```

で、セッション `docslice` を起こして（無ければ作る）、開く。動いているセッションを別のターミナルから見るには `herdr session attach docslice`。止める時は `herdr session stop docslice`。

ペインはデータベースのフォルダ（既定で `~/.docslice`）で動くので、そこを 1 度信頼しておく。権限モードは auto で、auto が使えない環境では acceptEdits（起動時に `claude` を 1 度動かして確かめる。URL が出るまで数秒、長くて 30 秒ほどかかることがある）。確かめが合わない環境では `-permission-mode` で決める（付けない時は `DOCSLICE_PERMISSION_MODE`。値は `claude --permission-mode` が受け取る名前。決めた時は、起動時にその名前を `claude` が受け取るかを確かめ、受け取らなければ URL を出す前に止まる）。同時に開くペインは `-panes` まで（付けない時は `DOCSLICE_PANES`、それも無ければ 10。1 以上の整数でなければ起動時に止まる）、ペインの仕事が終わるのは、ペインが待機中になり、その実行が `docslice join` で `WORK/document.md` を書いた後（裏で見直し役が動いている間は終わらない）。書かないまま、新しい番も無く 10 分待機していれば、終わったものとする。終わったペインは `-close-after`（既定 10m）待って閉じる。その資料にコメントを送った時と、その資料の次の仕事を始める時は、待たずに閉じる。ほかの仕事がペインの上限で始められない時も、終わったものから古い順に、空きができるまで閉じる。返事の無いコメントが残り、その資料に待っている仕事も開いたペインも無ければ、30 秒ごとの見回りで herdr に渡し直す（送った時に herdr が受け取れなかった時も同じ）。同じコメントを自動で渡し直すのは 2 回までで、アプリを起動し直すと数え直す。セッションの名前は `-herdr-session` で変えられる。herdr に渡すのは、1 つのデータベースにつき 1 つのアプリだけ。herdr が動いていない時と、2 つ目のアプリは、herdr に何も渡さない。herdr に渡すアプリは、起動時に `hands documents uploaded on the screen, … to herdr's session docslice whenever herdr answers` と出す。herdr が動いていなくても出し、渡すのは、送った時に herdr が答えた時だけ。`docslice-app add` は、画面から取り込んだ資料には `already added NAME, uploaded on the screen` と答える。

文書を清書する仕事（[清書する](#清書する)）も、画面の「Tidy」と「Send」から渡る。清書するペインと、見直しで頼まれた所を直すペインは別で、見直しを待つ間はペインを使わない（清書のペインは、終わったほかのペインと同じに `-close-after` で閉じる）。1 回の `tidy` で開くペインは、資料がいくつあっても 1 つ。`docslice-app add` で登録した資料も清書できる。同じ資料で、書き起こしやコメントの直しと `tidy` は同時に動かず、後から来た方が待つ。Tidy のページで「Give up」を押すと、その回のペインは閉じる。ただし、手で Claude Code に貼って動かしたものは、アプリには見えないので待たない。ペインが途中で無くなった時は、Tidy のページの「Send to herdr」で続きを渡せる。

画面から取り込んだ資料や、送ったコメントを herdr に渡せた時、画面には貼る 1 行の代わりに herdr に送ったと出る。渡せなかった時と、`docslice-app add` で登録した資料には、今までどおり貼る 1 行が出る。資料の画面の上には、書き残しか未対応のコメントがある間、その資料のペインが動いているかが出る。動いているペインも順番待ちも無く、herdr が答えていて、アプリがファイルの写しを持つ時は、`Send to herdr again` でコメントを書き直さずにもう一度渡せる（`docslice-app add` で登録した資料と、2 つ目のアプリには出ない）。`/docslice:ui` は、herdr の Claude Code が答えうるコメントを待たない（同じコメントに 2 か所で答えないため）。待つのは、それ以外の資料のコメント。

### ペインが止まった時

ペインが許可の確認などで人の答えを待つと、アプリは herdr の通知で「docslice is waiting on you」と知らせる。知らせるのは 1 つの仕事につき 1 度だけで、アプリは代わりに答えない。そのペインに人が答えれば、続きが動く。答えを待っている間も、そのペインは同時に開くペインの数に入る。herdr の通知は、herdr の設定（`~/.config/herdr/config.toml`）の `[ui.toast]` の `delivery` が `off`（既定）だと出ないので、`off` 以外にしておく。

ペインが終わる前に消えた時（ペインを閉じた時など）は「docslice lost a pane」、Claude Code を起動できなかった時は「docslice could not start Claude Code」と知らせる。どちらも、その仕事はやり直さない。

### コンテナで動かす

ペインは herdr が開くので、ペインの Claude Code に渡る環境変数は、herdr のセッションを起こしたシェルのもの。`docslice-app` を起動したシェルの環境変数は渡らない。CLI をコンテナで動かすなら（[通信を切ったコンテナで動かす](#通信を切ったコンテナで動かす)）、イメージの名前を `~/.docslice/config.json` の `image` に書く。ペインの `docslice` もこのファイルを読むので、環境変数を渡さなくてもコンテナで動く。このファイルの場所は、`-db` でデータベースを別の所に置いても変わらない。

podman を使う時は、`DOCSLICE_CONTAINER` を、データベースのフォルダの `.claude/settings.json`（既定で `~/.docslice/.claude/settings.json`）の `env` に書く。

```json
{
  "env": {
    "DOCSLICE_CONTAINER": "podman"
  }
}
```

Claude Code はこの `env` を、そのフォルダを信頼してから使う。

### `DOCSLICE.md` の置き場所

ペインはデータベースのフォルダで動くので、`DOCSLICE.md`（[毎回守らせたい決まり](#毎回守らせたい決まり)）は、そこ（既定で `~/.docslice/DOCSLICE.md`）か、その上のフォルダに置く。

## Claude Code のプラグインとして使う

プラグインは、リリースごとに `release` ブランチに作られる。入れると、CLI と画面のアプリも一緒に入る（外のプログラムは別に要る）。

```bash
claude plugin marketplace add marromugi/docslice
claude plugin install docslice@docslice
```

Claude Code の中では `/plugin install docslice --marketplace marromugi/docslice`。手元の clone を試すなら、リリースと同じ形に組み立ててから読み込む（組み立てには Go と Node.js と pnpm が要る）。

```bash
next/release/assemble.sh /tmp/docslice-release
claude --plugin-dir /tmp/docslice-release/plugin
```

新しくする時は、次の 2 つを順に打ち、Claude Code を開き直す（または `/reload-plugins`）。プラグインの中の CLI と画面のアプリも一緒に新しくなる。

```bash
claude plugin marketplace update docslice
claude plugin update docslice@docslice
```

| 入るもの | 何か |
|---|---|
| スキル `docslice:slice` | 資料を文書にし、コメントに応えて直す。`/docslice:slice FILE` と打った時だけ動く（Claude が自分から始めることはない） |
| スキル `docslice:tidy` | 人が中身を確認し終えた文書を清書する。`/docslice:tidy` と打った時だけ動く（[清書する](#清書する)） |
| スキル `docslice:pack` | 直し終わった文書を、人に渡す 1 つの zip にまとめる。`/docslice:pack` と打つか、まとめたいと言う |
| スキル `docslice:ui` | 画面を起動して、開く URL を渡す。`/docslice:ui` と打つか、画面を開きたいと言う。Claude Code を閉じると止まる |
| サブエージェント `docslice:writer` | 1 ページの書き手。絵と記録を見て、どこを何の形にするかを決め、自分で書く |
| サブエージェント `docslice:reviewer` | 見直し役。書いた経緯を知らないまま、文書を資料と見比べ、直す所を作業役に直させる |
| サブエージェント `docslice:worker` | 作業役。言われたとおりに直す |
| サブエージェント `docslice:tidier` | `docslice:tidy` で、1 つの資料の文書を通しで清書する。既定は Haiku で、Sonnet に切り替えられる |

サブエージェントは、どれも安いモデル（Haiku）で動く。書き手、見直し役、作業役の手引きは、それぞれの定義の終わりに入れてある。同じものが `docslice guide deciding` と `docslice guide writing` で出るので、CLI を自分のエージェントから使う時も、そのまま使える。

### 毎回守らせたい決まり

毎回守らせたいこと（「付箋は文書に入れない」「ロゴは除く」など）は、`DOCSLICE.md` に書いておく。置き場所は、Claude Code を開いているフォルダか、その上のフォルダ。いちばん近い 1 つが読まれる。いちばん近いものが空なら、決まりは無いことになり、その上のものも読まれない。見せ方について手引きと食い違う時は、決まりに従う。資料に無い言葉を書かないことは、決まりでは変わらない。

### 作業の流れ

| | 手順 | 担当 |
|---|---|---|
| 1 | `/docslice:slice FILE` と打つ | 人 |
| 2 | 外のプログラムがそろっているかを確かめる。隠してあるシート・スライド・行・列・セルは入れず、外した場所を最後に知らせる | エージェント |
| 3 | ページごとに書き、見直し、1 つにつなぐ | エージェント |
| 4 | `/docslice:ui` で画面を開く。文字を選ぶか、表や図を右クリックして、直してほしいことをふつうの言葉で書き、「Send feedback」を押す。エージェントからの質問があれば答える | 人 |
| 5 | コメントのとおりに直し、直した、そのままにした（理由）、聞き返したい、のどれかを画面に返す。人はそれに返信でき、やりとりは 1 つに続く | エージェント |

| 6 | `/docslice:pack` で、渡すものだけを 1 つの zip にまとめる | 人が頼み、エージェントがまとめる |

4 と 5 は、直す所が無くなるまで繰り返せる。

### 清書する

元の資料の紙の幅やマスの都合は、書き起こした文書にも残りやすい。表に題名や宛先が混ざる、空の行や列が並ぶ、文が途中で切れる、など。`/docslice:tidy` は、資料ごとに 1 人が全ページを読んで組み立てを決め、言葉を変えずに書き直す。先に最後まで清書し、人は出来たものを見直す。間違った内容を清書しても意味が無いので、対象は、画面で「Mark reviewed」を押した資料だけ。

```
/docslice:tidy フォルダの名前    # 画面のそのフォルダにある、確認済みの資料をまとめて
/docslice:tidy WORK              # 1 つの資料
```

後ろに「表だけ見て」のように続けると、今回だけの希望になる。清書の時にいつも守らせたいことは、`DOCSLICE.tidy.md` に書く。置き場所と読まれ方は `DOCSLICE.md`（[毎回守らせたい決まり](#毎回守らせたい決まり)）と同じで、近いものを別々に探す。`/docslice:tidy` は両方を読み、食い違えば `DOCSLICE.tidy.md` に従う。`/docslice:slice` は `DOCSLICE.tidy.md` を読まない。

画面からも始められる。フォルダの一覧とフォルダの画面、資料の行にある「Tidy」を押し、書くモデル（Haiku か Sonnet）を選んで「Start」を押す。今回だけの希望も書ける。[herdr](#herdr-と使う) が動いていれば、新しいペインが清書する。動いていなければ、Claude Code に貼る 1 行が出る。会話で始める時は、`/docslice:tidy --model sonnet フォルダの名前` のように書く。

出来たら、フォルダか資料の行の「Review … pages」から開く。変わったページごとに、元の資料か清書の前と、清書の後を並べて見て、「Keep」（これでよい）、「Put back」（元に戻す）、「Change…」（こう直す）を選び、「Send」を押す。頼んだ直しは、herdr の別のペインが行う。herdr が動いていなければ、続けるための 1 行（`/docslice:tidy --id 番号`）が出る。返事は翌日になっても、会話でしてもよい。減った言葉と入った言葉、清書した側が迷った所も、ページごとに出る。値が別の見出しの下に移っていないかは、別の見直し役が元の絵と見比べる。終わった後も、会話で言うか、画面でコメントすれば、また直す。

## CLI の使い方

`FILE` は資料、`PAGE` はページの番号、`RANGE` はその中の範囲（シートなら `B2:H9`。ほかは横 12 列のマスで、`screenshot --grid` の絵で見える）。

```bash
docslice pages FILE -o WORK                   # ページの一覧。絵を作業フォルダに残す
docslice screenshot FILE PAGE [RANGE] -o X.png  # 見た目
docslice inspect FILE PAGE [RANGE]            # 文字、番地、結合、罫線、色、リンク、図形と線、グラフの値
docslice find FILE TEXT                       # その文字がどこにあるか
docslice picture FILE PAGE [RANGE] -o DIR     # 貼られた画像を、ファイルにあるまま出す
docslice html FILE PAGE [RANGE] --table       # 範囲を表にする（ほかに --boxed、--short、--md）
docslice html FILE PAGE [RANGE] -o X.html     # 範囲を、見た目ごと HTML に写す
docslice extract FILE PAGE -o SHEET           # 図形と線のつながり。記録で決まらない所は ? になる
docslice check [FILE] DOC.md                  # 文書と資料の違い。WORK の文書なら FILE は要らない。先に format と同じことをする
docslice compare BEFORE.md AFTER.md           # 直す前と後の文書で、減ったか新しく入った言葉、リンクの行き先、絵、注釈の印。並び順と、見出しや表といった形は比べない
docslice format DOC.md                        # 表を切ってしまう、表の途中の何も無い行を消す
docslice render DOC.md [-o DIR]               # 文書と、その中の Mermaid の図を絵にする。WORK/pN の下の文書は -o が無ければ WORK/pN/render へ
docslice join WORK                            # ページの文書を 1 つにつなぐ（返事の無いコメントが残っていれば、つながない）
docslice pack WORK -o OUT.zip [--pictures] [--source]  # 渡すものだけをまとめる。.zip で終わらなければフォルダ
docslice leave WORK PAGE                      # 書くことの無いページを、文書から外したと残す。画面はそれを待たない
docslice ask DOC.md LINES QUESTION            # 人に聞く
docslice comments WORK [--wait]               # 人が書いたことのうち、返事をしていないもの
docslice answer DOC.md N done|kept|asked TEXT # コメント N をどうしたか
docslice guide deciding|writing               # 形の決め方と書き方の手引き
```

隠してある行と列、何も表示しない書式（`;;;`）のセルは、どのコマンドの出力にも出ない。`--hidden` を付けると出る。非表示のシートとスライドは、`pages` に「（非表示）」と出る。

全部の引数は `docslice --help`。1 つのコマンドだけなら `docslice check --help`。

## できるもの

作業フォルダ（何も言わなければ、開いているフォルダの `.docslice/<資料の名前>/`）にできる。

| ファイル | 中身 |
|---|---|
| `document.md` | 全部のページをつないだ文書。文書の無いページは、その位置に表示に出ないコメントで残る（`<!-- p3 「集計」: 文書なし（非表示） -->`） |
| `pN/document.md` | ページ（シート）ごとの文書 |
| `images/`、`pN/images/` | 文書に置いた画像 |
| `pN/page.png`、`pages.json` | 元のページの絵と、ページの一覧 |
| `source.json` | 元の資料の場所 |
| `pN/document.comments.json`、`.answers.json`、`.questions.json` | コメント、その返事、エージェントからの質問 |
| `pN/document.typed.json`、`pN/work/before-edit.md` | 人が画面の「Edit」で手で書いた行と、直前に保存する前の文書。手で書いた言葉は、資料に無くても `check` は不合格にしない |

人に渡す時は `docslice pack` でまとめる。入るのは `document.md`、そこから示す画像や HTML、`about.md`（元の資料の名前・大きさ・SHA-256、まとめた日時、ページごとに文書があるか、無ければ記録にある理由）と、同じ中身の `docslice.json`。`--pictures` で元のページの絵（`pages/pN.png`）を、`--source` で元の資料（`source/`）を足す。作業用のファイルとコメントのやりとりは入れない。返事の無いコメントがある時と、つないだ後にページの文書が変わった時は、まとめずに止まる。

文書には、どこから取った言葉かが、表示に出ないコメントで付く（`<!-- from: p1 B3:F4 -->`）。`check` はこれを使って資料と比べ、画面はこれを使って元の絵の場所を示す。

## 確かめられること

`docslice check` が不合格にするのは、ファイルの記録と比べて言い切れる違いだけ。

- 文書の言葉が、示した出どころに無い。出どころが付いていない。
- Mermaid の図が読めない。
- つながりの一覧を埋めた時に、図の線がそれと合わない。

書き落とし、置かれていない画像、どこにもつながっていない箱、画像から読んだ文字などは「知らせ」として並べ、合否には入れない。合格しても、読む人に伝わるか、付箋の相手が合っているかまでは分からない。それは見直し役と、人が画面で見る。

0.0.17 までの版が作った作業フォルダは、この版では読めない。画面の一覧には「Made by an earlier version」と出るので、`/docslice:slice` で作り直す。前の作業フォルダにあるファイルは、消さずに残す。

## テスト

```bash
cd next
go test ./...
```

画面のアプリ（`app/`）は別に、リポジトリの一番上から確かめる。

```bash
(cd app/server && test -z "$(gofmt -l .)" && go vet ./... && go test ./...)
(cd app/screen && pnpm install --frozen-lockfile && pnpm lint && pnpm test && pnpm build)
```

## ライセンス

MIT。[LICENSE](LICENSE) を参照。
