# docslice

Excel（.xlsx）、PowerPoint（.pptx）、Word（.docx）の資料を、エージェントが読める文書（Markdown）と構造のデータに変える CLI。

CLI は言語モデルを呼ばない。ファイルから読み取れる事実と絵を出し、「どこがひとまとまりか」「これは表か図か」といった判断はエージェントから受け取る。判断しきれない所は隠さず「怪しい所」として出し、エージェントか人が答える。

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

描き手を名前で選ぶなら、コマンドの名前の前に `--draw libreoffice|microsoft|own` を書くか、`DOCSLICE_DRAW` に入れる。`libreoffice` と `microsoft` が描くのはスライドと Word の文書で、シートは描かない（シートは自前の描き手 `own`）。シートのグラフは、この時も `DOCSLICE_OFFICE` で決まる。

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
export DOCSLICE_IMAGE=docslice
```

`DOCSLICE_IMAGE` を立てておくと、`docslice` のどのコマンドも `--network none` のコンテナを起こして、その中で動く。資料のフォルダ（読み取り専用）、作業フォルダ、キャッシュは、外と同じパスで中に見える。コマンドの書き方も、プラグインのスキルも変わらない。podman を使う時は `DOCSLICE_CONTAINER=podman`。

コンテナの中に Microsoft Office は無い。`DOCSLICE_OFFICE=microsoft` も `--draw microsoft` も中へ渡り、中で Mac でしか使えないと断られる。

コンテナに入るのは CLI だけで、エージェントは外で動く。エージェントが読む絵や文字が、エージェントの使う言語モデルに渡ることは、これでは変わらない。

### 新しくする

Releases から新しい版を取ってきて、置き換える。ソースから作った時は、`git pull` のあと同じ `go build` を打つ。

## 画面のアプリ

`docslice-app` は、手元のブラウザで使う画面。資料（.xlsx と .pptx。.docx はまだ取り込めない）を一覧にし、CLI が作業フォルダに残したものを見せ、それへの返事と、画面で書き直した `page.md` を作業フォルダに書く。CLI とは別のプログラムで、プラグインには両方入る。

[Releases](https://github.com/marromugi/docslice/releases) から、使う機械に合う `docslice-app-OS-ARCH` を取ってきて、`docslice-app`（Windows は `docslice-app.exe`）という名前で `PATH` の通った所に置く。macOS と Linux は `chmod +x` も要る。`checksums.txt` にも入っている。ソースから作るなら、Go と Node.js と pnpm を入れて `app/build.sh` を打つ（`app/docslice-app` ができる）。

```bash
docslice-app
```

起動すると、開く URL を 1 行出す。ブラウザでその URL を開く。URL は起動ごとに変わる。止める時は Ctrl+C。データベースは既定で `~/.docslice/app.db` に置き、取り込んだ資料はその隣の `documents` に置く。別の所に置くなら `-db PATH`。前の版はユーザーの設定フォルダの `docslice`（macOS では `~/Library/Application Support/docslice`）に置いていた。そこにあるものを使い続けるなら、`-db` でそこの `app.db` を渡す（資料の場所を絶対パスで覚えているので、フォルダは移さない）。

画面から同じ名前のファイルを取り込めるのは、1 つのフォルダに 1 つだけ（`docslice-app add` は同じ名前があっても登録する）。フォルダが違えば、同じ名前でも、同じ中身でも取り込める。一覧の Delete は、アプリが持つファイルの写しと作業フォルダを消し、元には戻せない。その写しや隣の作業フォルダを使う別の資料が一覧にある間は、消せない。`docslice-app add` で登録した資料は、一覧から外すだけで、ファイルと作業フォルダは残す。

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
| スキル `docslice:slice` | 資料を文書にする一周の進め方。`/docslice:slice FILE` と打った時だけ動く（Claude が自分から始めることはない）。始める時に、資料を画面の一覧に足す（Word の文書は、画面がまだ扱えないので足さない） |
| スキル `docslice:ui` | 画面のアプリを起動して、開く URL を渡す。`/docslice:ui` と打つか、画面を開きたいと言う。Claude Code を閉じると止まる |
| サブエージェント `docslice:worker` | 絵を見て決める作業（領域、怪しい所、並べ方、領域の整形、利用者の言葉での書き直し）をすべて受け持つ作業役。既定は安いモデル（Haiku） |

作業役への指示は [skills/slice/](skills/slice/) にある。CLI を自分のエージェントから使う時も、そのまま手順として使える。

### 毎回守らせたい決まり

毎回守らせたいこと（「付箋は文書に入れない」「ロゴは除く」「見出しは体言止め」など）は、`DOCSLICE.md` に書いておく。置き場所は、Claude Code を開いているフォルダか、その上のフォルダ。いちばん近い 1 つが読まれる。

スキルと作業役は、作業の初めに `docslice rules` でこれを読み、手順と食い違う時は決まりに従う。利用者の言葉が無いのに文書の文字を書き換えないことと、作業役が動かしてよいコマンド・書いてよいファイルは、決まりでは変わらない。

### 作業の流れ

| | 手順 | 担当 |
|---|---|---|
| 1 | `/docslice:slice FILE` と打つ | Human |
| 2 | 外のプログラムがそろっているかを確かめる。無ければ伝えて止まる | Agent |
| 3 | 非表示のシートがあれば、読むかどうかを聞く | Agent |
| 4 | 読むかどうかを答える | Human |
| 5 | ページごとに、絵を見て領域を決め、文書を作る | Agent |
| 6 | 怪しい所を確かめて直す。決められないものは残す | Agent |
| 7 | 文書の順番と見出しを整える。スライドの、読み方のコメントを付けた領域は、文字を変えずに並べ方と形を整える | Agent |
| 8 | できたファイルを伝える。怪しい所はエージェントだけが使い、人には見せない | Agent |
| 9 | `arranged.md` を読む。違う所があれば、`/docslice:ui` で画面を開いて直してほしいことを書き、送ると出てくる 1 行を貼る（Word の文書は画面で開けないので、直してほしいことを会話で伝える） | Human |
| 10 | 送られたものを取り込み、書かれたとおりにそのページの `page.md` を書き直し、文字がファイルのものかを突き合わせ、直ったものと直せなかったものを伝える。違う所が無くなるまで 9 と 10 を繰り返す | Agent |

画面でできることは 2 つ。どちらも、できた `page.md` についてのもの。

- 直してほしいことを、ふつうの言葉で書く。`page.md` の選んだ行にも、ページ全体にも、絵の上に引いた箱ごとにも書ける。「この表は 2 つに分けて」「ここは画像にして」など。領域の分け方は気にしなくてよい。エージェントは、書かれた言葉と `page.md` と資料のファイルだけを見て、そのとおりに `page.md` を書き直す
- ページの `page.md` を、その場で書き直して保存する（「Edit」）。すぐ作業フォルダに書かれるので、送らなくてよい。`document.md` には、次に `docslice document` を打った時に出る

書き直した文書にファイルにも前の `page.md` にも言葉にも無い文字があれば、その書き直しは使われず、`page.md` は前のまま残る。文字を絵から読み違えても、文書には入らない。正しい文字を違う行や箱に置いた間違いは、この突き合わせでは分からない。

書き直した `page.md` から、ファイルにある文字が消えていれば、画面のそのページに出る。消すように頼んだものなら、そのままでよい。

## 流れ

`WORK` は作業フォルダ。ページ（シート）ごとに `WORK/pN/` ができる。

```bash
docslice grid FILE WORK          # 1. 絵と事実を出す
#    エージェントが WORK/pN/areas.json を書く（領域の範囲・種類・短い説明）
docslice build FILE WORK         # 2. ページごとの文書と、怪しい所
docslice document FILE WORK      # 3. 全体をつなぐ
docslice answer FILE WORK ...    # 4. 怪しい所に答える（答えるたびに作り直す）
docslice arrange list FILE WORK  # 5. 文書をかたまりの一覧にする
#    エージェントが WORK/outline.json を書く（順番と見出し）
docslice shape list FILE WORK    # 6. コメント（reshape）のある領域を一覧にする（スライドだけ）
#    エージェントが WORK/pN/shape_K.md を書く（その領域の文字の並べ方と形）
docslice shape check FILE WORK pN-K  # その整形が、領域の文字をそのまま持っているか
docslice arrange apply FILE WORK # 7. 並べた文書。文字が合う整形は、その領域の文字の代わりに置く
docslice words FILE WORK --from FILE   # 8. 人の言葉を取り込む。WORK/pN/words.json に残る
#    エージェントが、言葉のとおりに書き直した文書を WORK/pN/page.draft.md に書く
docslice check FILE WORK N             # 下書きの文字を、ファイルと突き合わせる
docslice check FILE WORK N --followed LAST  # どこにも無い文字が無ければ、下書きを page.md にし、LAST 番までの言葉を従ったものにする
```

Excel の非表示のシートを読むかどうかは `--hidden include|skip`（`grid`、`build`、`document`）で決める。何も言わなければ読む。答えは `WORK/hidden.json` に残る。`docslice pages FILE` が、非表示のシートを `hidden p2 名前` の形で出す。

`grid` は、ページを何から描いたかの印を `WORK/drawing.json` に残す（LibreOffice か Microsoft Office ならファイルと、描かれたページと語。自前の描き手ならファイルと、シートのグラフと EMF 画像を描くプログラムの名前）。`build`、`answer`（`--from` も）、`words`、同じ作業フォルダへの `grid` は今の描画と比べ、違えば（フォントが違う、ファイルが変わった、描き手が違う、シートのグラフや EMF 画像を描くプログラムが違う、今日の日付や時刻を出すスライドを描き直した）止まる。Word の文書は、描画が変わるとページも変わるので、`document` と `arrange` も止まる。`DOCSLICE_OFFICE` を変えると、シートではグラフを描くプログラムが、スライドと Word の文書では（描き手を名前で選んでいなければ）描き手が変わるので、前の作業フォルダの `grid`、`build`、`answer` は止まる。Word の文書の `document` と `arrange` は、作業フォルダの印にある描き手で描くので、これだけでは止まらない。書くのは実行の記録（`WORK/events.jsonl`）だけ。ページと領域は作った時の絵にしか合わないので、新しい作業フォルダで `grid` からやり直す。印の無い作業フォルダ（印を残す前に作ったもの）は比べずに進む。

page.md は手で仕上げてよい（画面でも、エディタでも）。`build` は書いた page.md の指紋を `pN/page.md.sha256` に残し、次に作る時、指紋と違う page.md のページがあれば何も書かずに止まる（`p2 page.md: changed by hand …`）。`answer` も、そのページを作り直すので止まる。`answer --from` は、そのページへの答えを断って先へ進む。手直しを捨てて作り直すなら `build` に `--edited overwrite` を付ける。`document.md` にも `arranged.md` にも手直しが出る。手直しのあるページは、`arranged.md` では領域に分けず、ページ全体を 1 つのかたまり（`pN-page`）として置く。作り直したページでは、従った言葉も、まだ従っていないものに戻る（`document` が `words not followed yet` の行で知らせる）。

領域を決める時と、怪しい所を確かめる時は、ファイルの中身を直接見られる。

```bash
docslice look FILE PAGE RANGE       # その範囲に何があるか
docslice find FILE PAGE TEXT        # その文字がどこにあるか
docslice crop FILE WORK PAGE RANGE  # その範囲だけの絵
```

コマンドと `areas.json` の書き方の詳しい説明は `docslice --help`。

## できるもの

作業フォルダ（`WORK`）の中にできる。

| ファイル | 中身 |
|---|---|
| `document.md` | ページ順の文書 |
| `arranged.md` | 順番と見出しを整えた文書。整形のある領域は、整えた形で出る |
| `shapes.md`、`pN/shape_K.md` | コメントのある領域の一覧と、エージェントが書いた領域ごとの整形 |
| `doubts.json` | 残っている怪しい所と、文字の数の確かめ |
| `pN/page.md`、`pN/area_K.png`、`pN/note_K.png` | ページごとの文書と、図の絵、脚注になった絵 |
| `pN/page.md.sha256` | `build` が最後に書いた page.md の指紋。page.md が手で直されたかを見分ける |
| `pN/words.json`、`pN/words_N.png`、`pN/words_N_A.png` | 人がページに書いた言葉と、選んだ行と箱、箱を描いたページの絵、箱ごとに切り抜いた絵 |
| `pN/page.draft.md` | エージェントが書き直した文書。突き合わせを通るまでの間だけある |
| `pN/check.json` | `docslice check` が見つけた、書き直した page.md から消えた文字 |
| `pN/flow_K.json`、`pN/flow_K.svg` | フロー図の構造（レーンとその入れ子・箱とそのレーン・線と、それぞれの出どころ）と、そこから描き直した図 |
| `images/` | フロー図の箱に付いている絵 |

## 領域の種類と、書き方

`areas.json` の `kind` は次のどれか。

| kind | 何か | 既定の書き方 |
|---|---|---|
| `title` | 題 | 最初の段落を見出し（`#`）に。線や画像があっても絵は置かない |
| `text` `note` | 文章、注記 | ファイルの段落のまま |
| `table` `form` `other` | 表、様式、その他 | ファイルの行と列のまま。スライドと Word の文書の `table` で、ファイルの表がなく図形が行と列に並ぶ時は、その並びの表 |
| `figure` `image` | 図、画像 | 絵を置く。文字に起こさない |
| `flow` | フロー図（スライドでもシートでも） | 絵と、Mermaid の図（レーンは括り） |

種類ごとに、何として書くかを選べる。選んだ内容は `WORK/forms.json` に残る。

```bash
docslice build FILE WORK --flow picture,mermaid,redraw --table picture,words
```

部品は `picture`（ファイルの絵）、`words`（段落と表）、フロー図には `steps`（番号つきの手順）、`mermaid`、`redraw`（構造から描き直した図）。フロー図に `mermaid` と `steps` の両方を書けば、Mermaid の図と番号つきの手順が、書いた順に 1 つずつ置かれる。

## 領域を整える

今ある種類では書ききれない領域（図形で描いた表、循環図など）は、スライドに限り、種類はそのままにして、`areas.json` のその領域に読み方のコメントを残せる。

```json
{"from": "C2", "to": "J6", "kind": "figure", "label": "…", "reshape": "Plan から時計回りに回る循環図。箱の横の文はその箱の説明"}
```

コメントは、領域の種類にも範囲にも、`build` が作る `page.md` と `document.md` にも影響しない。文書ができたあとで、エージェントが領域ごとに、その領域の文字を並べ直した Markdown（整形）を `WORK/pN/shape_K.md` に書く。`arrange apply` は、整形が次のとおりの時だけ、`arranged.md` でその領域の文字の代わりに置く。絵のある領域は、絵のあとに置く。

- その領域にあるファイルの文字（段落と表のセル。文書に書かれていたかどうかによらない）の全部が、1 回ずつ、まるごと入っている。
- ほかにあるのは、Markdown の記号（`###` かそれより深い見出し、`-`、`1.`、`>`、`**`、`|`、文字と文字の間の `<br>`）と空白だけ。

言葉を足した、字を変えた、1 つ漏らした、2 回書いた、段落を途中で切った（途中に改行を入れた、も）、コメントのない領域に書いた、のどれでも、その整形は使われない。領域は整える前のまま出て、理由が `arrange apply` の出力と `arranged.json` の `shapes_not_used` に出る。文書に出る文字は、整形に書かれたものではなく、ファイルの文字で、空白もファイルのまま（文字の中の改行は `<br>`）。

並べ方がコメントに沿っているか、絵と合っているかは、CLI は確かめない。フロー図、Word の文書のページ、シートの領域は整えない。

## 文字の出どころ

文書に書く文字は、ファイル（XML）から読んだものを使う。絵の画素から文字を読むことはない。

| kind | スライド、Word の文書 | シート |
|---|---|---|
| `title` `text` `note` | 図形と本文の段落の文字と階層。順番と箇条書きの記号は、PDF にした時の行の位置から | セルの文字 |
| `table` `form` `other` | 表の行と列。ファイルの表がない `table` は、図形の文字を、図形の位置で行と列に並べたもの | セルの文字と結合、行と列 |
| `figure` `image` | 書かない（絵の中にある） | 書かない（絵の中にある） |
| `flow` | 箱の名前は図形の文字、線は結びつきの記録（なければ線の位置）、レーンは見出しの図形 | 箱と線は同じ。レーンは見出しのセル |

ファイルの記録だけでは決まらない所は、次のようにする。

- スライドと Word の文書で、PDF には出ているのに、読んだ段落にも表にもない行（グラフの中の文字など）は、PDF の文字を書く。同じ高さの文字を 1 行につなぐので、段落や表の形は残らない。何行あったかは `doubts.json` の `text.drawn_lines_not_in_the_file` に出る。
- Word の文書で、段落や表がどのページのどこにあるかは、PDF の文字と照らして決める。見つからないものの場所は、ファイルの書き方から推定し、`facts.json` と `look` に推定と出す。
- フロー図で、結びつきの記録がない線の端は、図形の位置から決める。
- シートで、セルの上に置かれた図形の文字は、シートの終わりに引用として書く。図形からセルへ線が伸びていれば、または吹き出しの先がセルを指していれば、そのセルの脚注にする。`areas.json` に `"notes": [{"range": "H4:J6", "on": "D6"}]` と書けば、その範囲の図形の文字か絵を、線や吹き出しの先によらず、`on` のセルの脚注にする。

## 確かめていること

- ファイルの文字が、文書に書かれたか、図の中にあるか、省かれたかのどれかになっていること。書いたはずの文字が文書に見つからなければ、怪しい所にする。
- フロー図で、ファイルに結びつきの記録がなく位置から決めた所（短い線をつないで 1 本にした線の端は、記録があってもここに入る）と、決めきれなかった所を、構造のデータに残すこと。決めきれなかった所は質問にする。
- フロー図で、図形に結ばれていない線の端を、線の向きに延ばした先（30px 以内）の箱に結ぶこと。端どうしが重なった線は、矢印のない端から矢印のある端までを 1 本の線として読むこと。端が重なる相手を、線の途中に触れる相手より先にとること。曲線ツールで描いた開いた線と、ブロック矢印を、文字を持たない時だけ回転と反転のとおりに線として、線の端にある小さな三角形をその線の側にある端の矢印として読むこと。フロー図とされた領域で何も読めない時、線がなければ「線がありません」、線があれば「線の届く箱がありません」と言うこと。
- フロー図で、位置から決めた線の端、決めきれない線の端、線の届かない箱、文字から作った箱があれば、箱と文字に番号を振った絵で、線を全部書き出す質問（`flow-K-lines`）をすること。その答え（`lines=1>2 2>3:はい`、点線は `~`、空白を含むラベルは `"` で囲む。線がなければ `lines=-`）を、同じ線を 2 度書いても 1 本として、ページから読んだ線の代わりにし、線の届かない箱と文字から作った箱を残さないこと。`accept` なら線を読んだままにし、端ごとの質問を残すこと。線を書き出した後の、元の線の端やラベルへの答えは断ること。読めない答えは断り、線はそのままにすること。箱だけで線のない領域は、箱だけのフロー図として読み、線を書き出す質問に答えるまで「線がありません」も言うこと。
- フロー図で、箱を図形 1 つずつにすること。ファイルのグループは見ない。ぴったり重なる図形は 1 つの箱にし、名前のない図形は、それを含む名前のある箱の一部にすること。
- フロー図で、箱より左か上にあって線の届かない、文字のある図形かセルが 2 つ以上あれば、それに番号を振った絵で、レーンの見出しを選ぶ質問（`flow-K-lanes`）をすること。その答え（`lanes=1 2 4`。レーンがなければ `lanes=-`）の見出しでレーンを作り、入れ子は見出しどうしの位置（外の見出しが内の見出しをまたぐ）で決めること。答えがない間は、縁に沿う線か罫線がフローの中まで続く見出しをレーンとして読むこと。読めない答えと、選んだ見出しのどれかがレーンにならない答え（左に縦に、または上に横に、離れて並ぶ見出しが 2 つない。入れ子にならずに重なる）は断り、レーンはそのままにすること。線を全部書き出す質問では、レーンの見出しにした図形にも番号を振り、番号がこの質問の答えで変わらないようにすること。見出しにぴったり重なる文字の無い図形は、見出しの一部とすること。線の端を見出しにした答えは断ること。
- フロー図で、線が 1 本も届いていない図形と、線の端の近くにあった文字から作った箱を、怪しい所（`link-K`）にすること。箱を全部囲む名前のない四角の枠と、質問の候補になっているものは除く。
- 並べ替えで、かたまりが 1 回ずつ使われ、中身が変わらないこと。
- 領域の整形が、その領域の文字を、1 つも変えず、漏らさず、足さずに持っていること。そうでない整形は使わない。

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
