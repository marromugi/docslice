---
name: ui
description: docslice の画面（docslice-app）を起動して、開く URL を利用者に渡す。利用者が、docslice の画面や UI を開きたい、作った資料を一覧で見たい、文書を画面で見て直したいと言った時に使う。
argument-hint: "[FILE WORK]"
allowed-tools: Bash("${CLAUDE_PLUGIN_ROOT}/bin/docslice-app"), Bash("${CLAUDE_PLUGIN_ROOT}/bin/docslice-app" add *)
---

# 画面を開く

`docslice-app` は、手元のブラウザで使う画面。これまでに作った資料の一覧と、資料ごとの絵と文書を見せ、利用者の指摘を作業フォルダに送る。外とは通信しない。

1. 引数に FILE と WORK がある時は、先に一覧へ足す。どちらも絶対パスで渡す。もう一覧にあれば `already added` と出るだけで、何も変わらない。

   ```bash
   "${CLAUDE_PLUGIN_ROOT}/bin/docslice-app" add FILE WORK
   ```

2. 画面を、バックグラウンドで起動する（Bash の `run_in_background`）。止めるまで動き続けるコマンドなので、終わるのを待たない。

   ```bash
   "${CLAUDE_PLUGIN_ROOT}/bin/docslice-app"
   ```

3. 出力の 1 行目が、開く URL（`http://127.0.0.1:…/…/`）。出力を読んで、そのまま利用者に渡す。URL は書き換えない。出ていなければ、出力のエラーを伝える。

この会話で前に起動したものがまだ動いていれば、起動し直さず、その URL を渡す。

利用者に、次のことも伝える。

- 画面は、この Claude Code を閉じると止まる。次に開く時は `/docslice:ui`。URL は起動ごとに変わる。
- 直してほしいことは、page.md の選んだ行にも、ページ全体にも、絵の上に引いた箱ごとにも、ふつうの言葉で書ける。
- 画面で書いた指摘は、送ると、Claude Code に貼る 1 行が出る。それを貼ると、書いたとおりに文書が直る。書き直した page.md から消えた文字があれば、画面のそのページに出る。
- 画面で page.md を書き直して保存した時は、すぐ作業フォルダに書かれる。貼るものはない。`document.md` には、`docslice document FILE WORK` で作り直すと出る。

利用者が止めてと言ったら、起動したバックグラウンドのコマンドを止める。
