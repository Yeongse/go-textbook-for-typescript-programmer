# TypeScriptから学ぶGo（教材のソース一式）

- `dist/index.html` … 教材本体。この1ファイルをブラウザで開けば読める（オフライン可）。
- `src/` … 章ごとの原稿（HTMLの断片）。
- `examples/` … 本文に載せているコード例の実ファイル。`examples/_out/` は実行結果。
- `figs.py` … 図の定義。`assets/` … デザインとスクリプト。

## 作り直す

    python3 verify.py   # コード例をすべて実行し、出力を保存（Go 1.23以降、Node 22、tsc が必要）
    python3 build.py    # dist/index.html を生成

本文のコードと出力は `examples/` から取り込むので、コードを直したら上の2つを順に実行する。

## 中身

全13章、A4で約335ページ。コード例は234件で、`verify.py` がすべて実行して出力を照合する。

- 第11章の台帳サービスは `examples/ch11/ledger/` にある。`go test -race ./...` と `sh demo.sh` で動かせる。
- `-race` を使う例は、Cコンパイラ（gcc）が要る。
- 第9章と第11章のDBの例は、検証用のドライバ（`fakedb`）で動かしている。本物のDBにつなぐときの変更点は、本文の11.8節を参照。
