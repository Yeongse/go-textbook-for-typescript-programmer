#!/usr/bin/env python3
"""教材を1枚のHTMLに組み立てる。

  python3 verify.py   # コード例を実行して examples/_out/ に出力を保存
  python3 build.py    # src/*.html + examples + figs → dist/index.html

原稿（src/chNN.html）で使える記法：
  {{code path|表示名}}      コードを表示
  {{out path}}              実行結果（verify.py が保存したもの）を表示
  {{run path|表示名}}       コード＋実行結果
  {{cmp a.ts b.go}}         左右に並べて表示
  {{cmprun a.ts b.go}}      左右に並べて、それぞれの実行結果も表示
  {{outcode path}}          実行結果をGoコードとして表示（gofmt後の姿など）
  {{term path}}             ターミナルの記録
  {{fig 名前|キャプション}}  図（figs.py）
  {{figref 名前}}           「図1-2」の形の参照
"""
import html
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent
SRC, EX, DIST = ROOT / "src", ROOT / "examples", ROOT / "dist"
OUT = EX / "_out"
sys.path.insert(0, str(ROOT))
import figs  # noqa: E402

BOOK = "TypeScriptから学ぶGo"

# (id, 番号, タイトル, 目標ページ, 原稿あり)
CHAPTERS = [
    ("home", "", "はじめに", 3, True),
    ("ch01", "1", "環境と最初のプログラム", 8, True),
    ("ch02", "2", "基本文法", 12, True),
    ("ch03", "3", "データ構造", 12, True),
    ("ch04", "4", "メソッドとinterface", 12, True),
    ("ch05", "5", "エラー処理", 10, True),
    ("ch06", "6", "パッケージとジェネリクス", 10, True),
    ("ch07", "7", "並行処理", 18, True),
    ("ch08", "8", "メモリとランタイムのしくみ", 12, True),
    ("ch09", "9", "標準ライブラリ：HTTP・JSON・DB", 14, True),
    ("ch10", "10", "テストとプロファイル", 10, True),
    ("ch11", "11", "台帳サービスを作る", 20, True),
    ("ch12", "12", "Goでアルゴリズムを解く", 14, True),
    ("ch13", "13", "付録：早見表・落とし穴・用語集", 8, True),
]

LIGHT = {
    "bg": "#FFFFFF", "ink": "#3C3C3C", "main": "#2F3237", "line": "#DDDBD5", "hair": "#E6E4DE",
    "sub": "#6B6B6B", "soft": "#EEEEEC", "tint": "#F5F5F3", "mk": "#F9DC72", "hi": "#E5B521",
    "ts": "#8A94A6", "arrow": "#A3A5A8", "hl-s": "#7A5B00",
}

# ---------- シンタックスハイライト ----------
GO_KW = set("break case chan const continue default defer else fallthrough for func go goto if import "
            "interface map package range return select struct switch type var".split())
GO_BI = set("bool byte complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string "
            "uint uint8 uint16 uint32 uint64 uintptr any true false nil iota append cap clear close copy "
            "delete len make max min new panic print println recover".split())
TS_KW = set("const let var function return if else for while do switch case default break continue new class "
            "extends implements interface type enum import export from as async await try catch finally throw "
            "typeof instanceof in of void null undefined true false this".split())
TS_BI = set("number string boolean bigint unknown any never object symbol Map Set Array Promise Error "
            "console Math Number".split())
TOKEN = re.compile(
    r"(?P<c>//[^\n]*|/\*.*?\*/)"
    r"|(?P<s>\"(?:\\.|[^\"\\\n])*\"|'(?:\\.|[^'\\\n])*'|`[^`]*`)"
    r"|(?P<n>\b0[xX][0-9a-fA-F_]+\b|\b\d[\d_]*(?:\.\d+)?(?:[eE][+-]?\d+)?\b)"
    r"|(?P<w>[A-Za-z_]\w*)", re.S)


def highlight(text, lang):
    if lang not in ("go", "ts"):
        return html.escape(text)
    kw, bi = (GO_KW, GO_BI) if lang == "go" else (TS_KW, TS_BI)
    out, pos = [], 0
    for m in TOKEN.finditer(text):
        out.append(html.escape(text[pos:m.start()]))
        tok, kind = m.group(0), m.lastgroup
        if kind == "w":
            cls = "k" if tok in kw else ("t" if tok in bi else None)
        else:
            cls = kind
        out.append(f'<span class="{cls}">{html.escape(tok)}</span>' if cls else html.escape(tok))
        pos = m.end()
    out.append(html.escape(text[pos:]))
    return "".join(out)


LANG_NAME = {"go": "Go", "ts": "TypeScript", "txt": "テキスト"}


def lang_of(path):
    return {".go": "go", ".ts": "ts"}.get(Path(path).suffix, "txt")


def code_block(rel, label=None, text=None, lang=None):
    lang = lang or lang_of(rel)
    if text is None:
        text = (EX / rel).read_text(encoding="utf-8")
    text = text.rstrip("\n")
    name = label or Path(rel).name
    return (f'<div class="code" data-lang="{lang}"><div class="code-h"><span class="lang {lang}">{LANG_NAME[lang]}</span>'
            f'<span class="fn">{html.escape(name)}</span><button class="copy" type="button">コピー</button></div>'
            f'<pre><code>{highlight(text, lang)}</code></pre></div>')


def read_out(rel):
    p = OUT / (rel + ".out")
    if not p.exists():
        raise SystemExit(f"出力がありません（verify.py を先に実行）: {rel}")
    return p.read_text(encoding="utf-8").rstrip("\n")


def out_block(rel):
    stem = Path(rel).stem
    kind, title = "ok", "出力"
    if stem.endswith("_err"):
        kind, title = "err", "コンパイルエラー"
    elif stem.endswith("_panic"):
        kind, title = "err", "実行時エラー（panic）"
    elif stem.endswith("_vet"):
        kind, title = "err", "go vet の指摘"
    return f'<div class="outp {kind}"><div class="outp-h"><span>{title}</span></div><pre>{html.escape(read_out(rel))}</pre></div>'


def term_block(rel):
    lines = []
    for ln in read_out(rel).split("\n"):
        if ln.startswith("$ "):
            lines.append(f'<span class="p">$</span> <b>{html.escape(ln[2:])}</b>')
        else:
            lines.append(html.escape(ln))
    return ('<div class="term"><div class="code-h"><span class="lang">ターミナル</span></div><pre>'
            + "\n".join(lines) + "</pre></div>")


CJK = "\u3000-\u303f\u3040-\u30ff\u3400-\u9fff\uff00-\uffef"
INLINE = "code|strong|a|dfn|mark|b"


def _tight(t):
    t = re.sub(rf"([{CJK}]) +([!-~])", r"\1\2", t)
    return re.sub(rf"([!-~]) +([{CJK}])", r"\1\2", t)


def tighten(raw):
    """日本語と英数字のあいだの半角スペースを取る（コードの中は触らない）。"""
    out, depth = [], 0
    for part in re.split(r"(<[^>]+>|\{\{[^}]*\}\})", raw):
        if part.startswith("{{"):
            head, sep, cap = part[2:-2].partition("|")
            out.append("{{" + head + sep + _tight(cap) + "}}")
        elif part.startswith("<"):
            if re.match(r"<(code|pre)\b", part):
                depth += 1
            elif re.match(r"</(code|pre)>", part):
                depth -= 1
            out.append(part)
        else:
            out.append(_tight(part) if depth == 0 else part)
    s = "".join(out)
    s = re.sub(rf"([{CJK}]) +(<(?:{INLINE})\b)", r"\1\2", s)
    s = re.sub(rf"(</(?:{INLINE})>) +([{CJK}])", r"\1\2", s)
    s = re.sub(rf"(</(?:{INLINE})>) +(<(?:{INLINE})\b)", r"\1\2", s) if False else s
    return s


def add_markers(raw, log):
    """節ごとに、最初の強調を黄色のマーカーにする（すでに mark がある節と練習問題は除く）。"""
    parts = re.split(r"(?=<h2 )", raw)
    for i, sec in enumerate(parts):
        if "<mark>" in sec or re.match(r'<h2 id="[\w-]+-ex"', sec):
            continue
        m = re.search(r"<strong>([^<]{6,40})</strong>(?!：)", sec)
        if m:
            parts[i] = sec[:m.start()] + f"<mark>{m.group(1)}</mark>" + sec[m.end():]
            log.append(m.group(1))
    return "".join(parts)


def prepare(raw, log):
    raw = raw.replace("<ul>", "<ol>").replace("</ul>", "</ol>")
    return add_markers(tighten(raw), log)


DIRECTIVE = re.compile(r"\{\{(code|out|run|cmp|cmprun|outcode|term|fig|figref)\s+([^}]*)\}\}")


def render_chapter(cid, no, raw, fig_no):
    counter = {"n": 0}

    def sub(m):
        kind, arg = m.group(1), m.group(2).strip()
        main, _, extra = arg.partition("|")
        main, extra = main.strip(), extra.strip() or None
        if kind == "code":
            return code_block(main, extra)
        if kind == "out":
            return out_block(main)
        if kind == "run":
            return f'<div class="runbox">{code_block(main, extra)}{out_block(main)}</div>'
        if kind in ("cmp", "cmprun"):
            a, b = main.split()
            cols = []
            for f in (a, b):
                inner = code_block(f) + (out_block(f) if kind == "cmprun" else "")
                cols.append(f"<div>{inner}</div>")
            return f'<div class="cmp">{"".join(cols)}</div>'
        if kind == "outcode":
            return code_block(main, extra or "gofmt 後", text=read_out(main), lang="go")
        if kind == "term":
            return term_block(main)
        if kind == "fig":
            counter["n"] += 1
            label = fig_no[main]
            svg = figs.render(main)
            return (f'<figure class="fig" id="{cid}-fig-{main}"><div class="fig-b">{svg}</div>'
                    f'<figcaption><b>{label}</b>{html.escape(extra or "")}</figcaption></figure>')
        if kind == "figref":
            return f'<a class="figref" href="#{cid}-fig-{main}">{fig_no[main]}</a>'
        raise ValueError(kind)

    return DIRECTIVE.sub(sub, raw)


def tokens_css(d):
    return "".join(f"--{k}:{v};" for k, v in d.items())


def main():
    written = [c for c in CHAPTERS if c[4]]
    sections, toc, marks = [], [], []
    for i, (cid, no, title, pages, ok) in enumerate(CHAPTERS):
        num = f"{int(no):02d}" if no else ""
        if not ok:
            toc.append(f'<li class="planned"><span><span class="no">{num}</span>{html.escape(title)}</span><em>準備中</em></li>')
            continue
        raw = prepare((SRC / f"{cid}.html").read_text(encoding="utf-8"), marks)
        fig_no, n = {}, 0
        for m in re.finditer(r"\{\{fig\s+([\w-]+)", raw):
            n += 1
            fig_no[m.group(1)] = f"図{no}-{n}"
        body = render_chapter(cid, no, raw, fig_no)
        subs = re.findall(r'<h2 id="([\w-]+)">(.*?)</h2>', body)
        sub_html = "".join(f'<li><a href="#{sid}">{st}</a></li>' for sid, st in subs)
        toc.append(f'<li data-ch="{cid}"><a href="#{cid}"><span class="no">{num}</span>{html.escape(title)}</a>'
                   + (f'<ol class="sub">{sub_html}</ol>' if subs else "") + "</li>")
        wi = written.index(CHAPTERS[i])
        prev_c = written[wi - 1] if wi > 0 else None
        next_c = written[wi + 1] if wi + 1 < len(written) else None
        pager = '<nav class="pager" aria-label="前後の章">'
        pager += (f'<a class="prev" href="#{prev_c[0]}"><small>前へ</small>{html.escape(prev_c[2])}</a>' if prev_c else "<span></span>")
        pager += (f'<a class="next" href="#{next_c[0]}"><small>次へ</small>{html.escape(next_c[2])}</a>' if next_c
                  else '<span class="next soon"><small>次へ</small>続きの章は準備中です</span>')
        pager += "</nav>"
        sections.append(f'<section class="chapter" id="{cid}">{body}{pager}</section>')

    css = (ROOT / "assets" / "style.css").read_text(encoding="utf-8")
    js = (ROOT / "assets" / "app.js").read_text(encoding="utf-8")
    theme = f":root{{{tokens_css(LIGHT)}color-scheme:light;}}"
    page = f"""<!DOCTYPE html>
<html lang="ja">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{BOOK}</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@500;700&amp;family=Montserrat:wght@500;700;900&amp;family=Noto+Sans+JP:wght@500;700;900&amp;display=swap" rel="stylesheet">
<style>
{theme}
{css}
</style>
</head>
<body>
<a class="skip" href="#main">本文へ移動</a>
<header class="topbar"><button id="menu" type="button" aria-controls="side" aria-expanded="false">目次</button><a class="brand" href="#home">{BOOK}</a></header>
<div class="shell">
<nav class="side" id="side" aria-label="目次">
<a class="brand" href="#home"><span class="mark">Go</span>{BOOK}</a>
<ol class="toc">{''.join(toc)}</ol>
</nav>
<main id="main">
{''.join(sections)}
</main>
</div>
<script>
{js}
</script>
</body>
</html>
"""
    DIST.mkdir(exist_ok=True)
    (DIST / "index.html").write_text(page, encoding="utf-8")
    if "--marks" in sys.argv:
        print("\n".join(marks))
    print(f"dist/index.html {len(page.encode('utf-8')) / 1024:.0f} KB, chapters={len(sections)}")


if __name__ == "__main__":
    main()
