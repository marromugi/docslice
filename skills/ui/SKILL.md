---
name: ui
description: docslice の画面（docslice-app）を起動して、開く URL を利用者に渡す。利用者が、docslice の画面や UI を開きたい、作った文書を一覧で見たい、元の資料と並べて見て直したいと言った時に使う。
argument-hint: "[FILE WORK]"
allowed-tools: Bash("${CLAUDE_PLUGIN_ROOT}/bin/docslice-app"), Bash("${CLAUDE_PLUGIN_ROOT}/bin/docslice-app" add *), Bash("${CLAUDE_PLUGIN_ROOT}/bin/docslice" comments *)
---

# 画面を開く

`docslice-app` は、手元のブラウザで使う画面。これまでの資料の一覧と、資料ごとの元の絵と文書を並べて見せ、利用者のコメントを作業フォルダに残す。アプリ自身は外と通信しないが、herdr に渡すアプリは起動時に `claude` を 1 度動かし、ペインの権限モードを確かめる（決めていなければ auto、使えない環境では acceptEdits）。herdr の名前付きセッション `docslice` が動いていれば、画面から取り込んだ資料、送ったコメント、画面で始めた `tidy` を、そこに開く Claude Code に渡す。同時に開くペインは既定で 10 まで。変えるには、この Claude Code を起動する環境の `DOCSLICE_PANES` に 1 以上の整数を入れておく。ペインの権限モードを決めるには、同じ環境の `DOCSLICE_PERMISSION_MODE` に `claude --permission-mode` が受け取る名前（`acceptEdits` など）を入れておく。`claude` が受け取らない名前なら、アプリは起動時に止まる。

1. 引数に FILE と WORK がある時は、先に一覧へ足す。どちらも絶対パスで渡す。もう一覧にあれば `already added` と出るだけで、何も変わらない。画面から取り込んだ資料なら、行の終わりに `, uploaded on the screen` と付く。引数が無くても、資料の FILE と WORK が分かれば、同じコマンドでそれを確かめられる（一覧に無ければ足される）。

   ```bash
   "${CLAUDE_PLUGIN_ROOT}/bin/docslice-app" add FILE WORK
   ```

2. 画面を、バックグラウンドで起動する（Bash の `run_in_background`）。止めるまで動き続けるコマンドなので、終わるのを待たない。

   ```bash
   "${CLAUDE_PLUGIN_ROOT}/bin/docslice-app"
   ```

3. 出力の、`http://127.0.0.1:` で始まる行が開く URL（`http://127.0.0.1:…/…/`）。出るまで数秒、長くて 30 秒ほどかかることがある。そのまま利用者に渡す。URL は書き換えない。出ていなければ、出力のエラーを伝える。出力には、このアプリが herdr に渡すかどうかも、URL より前に出る。渡すアプリは `hands documents uploaded on the screen, the comments sent on them, and tidying to herdr's session docslice whenever herdr answers` と出す。この行は、herdr が今動いているかどうかに関わらず出る。渡すかどうかは、コメントを送るたびに、その時 herdr が答えるかで決まる。渡さないアプリは `work is not handed to herdr` か `another docslice-app hands this database's work to herdr; this one leaves it to you` と出す。後の方は、同じデータベースの別のアプリが herdr に渡しているという意味。このアプリの画面から送ったコメントで仕事は積まれないが、herdr の Claude Code は、仕事を受けると、その資料のまだ答えの無いコメントに、どの画面から送られたものにも答える。
4. どの資料を見てもらうか分かっていれば、その WORK のコメントを、バックグラウンドで待つ。

   ```bash
   "${CLAUDE_PLUGIN_ROOT}/bin/docslice" comments WORK --wait
   ```

   届いたら、`${CLAUDE_PLUGIN_ROOT}/skills/slice/SKILL.md` の「コメントに応える」を行う。FILE は、`WORK` を作った資料。

   同じコメントに答えるのは 1 か所だけ。2 か所で答えると、費用が 2 倍かかる。画面から取り込んだ資料のコメントは、このデータベースに herdr に渡すアプリがある間（このアプリでも、別のアプリでも）、herdr の Claude Code が答えうる。このアプリが herdr に渡す時、そうした資料に送ったコメントは herdr の Claude Code に渡り、画面には herdr に送ったと出る。herdr が答えなかった時だけ、画面に貼る 1 行が出る。`docslice-app add` で足した資料のコメントは、どのアプリも herdr に渡さない。コメントに応えた後にまた待つ時も、同じことが言える。

この会話で前に起動したものがまだ動いていれば、起動し直さず、その URL を渡す。

利用者に、次のことも伝える。

- 気になる所の文字を選ぶか、表や図を右クリックして、ふつうの言葉でコメントを書き、「Send feedback」を押す。コメントがどこに届くかは、ここで待っているかどうかと合わせて伝える。画面に herdr に送ったと出ていれば、herdr の Claude Code に届いている。1 行が出ていれば、それをここに貼ると届く。
- 送ったコメントには、どれにも「Reply…」から返信でき、やりとりは 1 つのスレッドに続く。
- 画面は、この Claude Code を閉じると止まる。次に開く時は `/docslice:ui`。URL は起動ごとに変わる。

利用者が止めてと言ったら、起動したバックグラウンドのコマンドを止める。
