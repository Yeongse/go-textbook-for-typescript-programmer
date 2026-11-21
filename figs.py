"""図の定義。小さな描画ヘルパーと、章ごとの図を返す関数を置く。
色やフォントは assets/style.css の .fig 以下のクラスで決まる（SVGの中に色は書かない）。"""
import html
import re

FIGS = {}
_CJK = "\u3000-\u303f\u3040-\u30ff\u3400-\u9fff\uff00-\uffef"


def tight(t):
    """日本語と英数字のあいだの半角スペースを取る。"""
    t = re.sub(rf"([{_CJK}]) +([!-~])", r"\1\2", str(t))
    return re.sub(rf"([!-~]) +([{_CJK}])", r"\1\2", t)


def E(s):
    return html.escape(str(s), quote=True)


class Fig:
    def __init__(self, fid, w, h, label):
        self.id, self.w, self.h, self.label = fid, w, h, label
        self.p, self.markers = [], []

    def rect(self, x, y, w, h, cls="bx", rx=6):
        self.p.append(f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{rx}" class="{cls}"/>')

    def text(self, x, y, s, cls="", anchor="start", length=None):
        a = {"start": "", "middle": ' text-anchor="middle"', "end": ' text-anchor="end"'}[anchor]
        c = f' class="{cls}"' if cls else ""
        tl = f' textLength="{length}" lengthAdjust="spacingAndGlyphs"' if length else ""
        if "mono" not in cls:
            s = tight(s)
        self.p.append(f'<text x="{x}" y="{y}"{a}{c}{tl}>{E(s)}</text>')

    def box(self, x, y, w, h, label=None, sub=None, cls="bx", tcls="b", scls="sm i2", rx=6):
        self.rect(x, y, w, h, cls, rx)
        cx = x + w / 2
        if label and sub:
            self.text(cx, y + h / 2 - 3, label, tcls, "middle")
            self.text(cx, y + h / 2 + 14, sub, scls, "middle")
        elif label:
            self.text(cx, y + h / 2 + 4.5, label, tcls, "middle")

    def line(self, x1, y1, x2, y2, cls="ln", dash=False):
        d = " dash" if dash else ""
        self.p.append(f'<line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" class="{cls}{d}"/>')

    def arrow(self, pts, cls="ln", dash=False):
        if cls not in self.markers:
            self.markers.append(cls)
        d = " dash" if dash else ""
        ps = " ".join(f"{x},{y}" for x, y in pts)
        self.p.append(f'<polyline points="{ps}" class="{cls}{d}" marker-end="url(#{self.id}-{cls})"/>')

    def cells(self, x, y, cw, ch, vals, cls="bx", tcls="mono", idx=None, at=None):
        at = at or {}
        for i, v in enumerate(vals):
            self.rect(x + i * cw, y, cw, ch, at.get(i, cls), rx=0)
            if v != "":
                self.text(x + i * cw + cw / 2, y + ch / 2 + 4.5, v, tcls, "middle")
            if idx:
                self.text(x + i * cw + cw / 2, y - 6, idx[i], "mono sm mu", "middle")

    def bracket(self, x1, x2, y, label=None, up=False, tcls="sm i2", cls="ln-mu"):
        t = 5
        if up:
            self.p.append(f'<path d="M{x1 + 2},{y + t} v{-t} H{x2 - 2} v{t}" class="{cls}"/>')
            if label:
                self.text((x1 + x2) / 2, y - 6, label, tcls, "middle")
        else:
            self.p.append(f'<path d="M{x1 + 2},{y - t} v{t} H{x2 - 2} v{-t}" class="{cls}"/>')
            if label:
                self.text((x1 + x2) / 2, y + 15, label, tcls, "middle")

    def svg(self):
        defs = "".join(
            f'<marker id="{self.id}-{c}" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="4.6" markerHeight="4.6" '
            f'orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" class="ah-{c}"/></marker>' for c in self.markers)
        return (f'<svg viewBox="0 0 {self.w} {self.h}" role="img" aria-label="{E(self.label)}">'
                f'<defs>{defs}</defs>{"".join(self.p)}</svg>')


def fig(name):
    def deco(fn):
        FIGS[name] = fn
        return fn
    return deco


def render(name):
    return FIGS[name]().svg()


# ======================================================================
# 第1章
# ======================================================================
@fig("exec-model")
def _():
    f = Fig("exec-model", 760, 276, "TypeScriptは実行時にNode.jsが要る。Goはビルドで機械語の実行ファイルになり、単体で動く")
    f.text(20, 79, "TypeScript", "b ts")
    y = 50
    f.box(120, y, 100, 48, "app.ts", tcls="mono b")
    f.arrow([(220, y + 24), (298, y + 24)])
    f.text(260, y + 14, "tsc", "mono sm", "middle")
    f.box(300, y, 100, 48, "app.js", tcls="mono b")
    f.arrow([(400, y + 24), (468, y + 24)])
    f.text(435, y + 14, "node", "mono sm", "middle")
    f.box(470, y, 170, 48, "Node.jsが解釈実行", cls="bx-ts")
    f.arrow([(640, y + 24), (688, y + 24)])
    f.box(690, y, 56, 48, "CPU", cls="bx-mu")
    f.text(260, y + 68, "型検査して型を消す", "sm i2", "middle")
    f.text(555, y + 68, "実行のたびにNode.jsが要る", "sm i2", "middle")
    f.line(20, 142, 746, 142, "ln-mu", dash=True)
    f.text(20, 209, "Go", "b go")
    y = 180
    f.box(120, y, 100, 48, "main.go", tcls="mono b")
    f.arrow([(220, y + 24), (298, y + 24)], "ln-go")
    f.text(260, y + 14, "go build", "mono sm", "middle")
    f.box(300, y, 220, 48, "機械語の実行ファイル", cls="bx-go")
    f.arrow([(520, y + 24), (688, y + 24)], "ln-go")
    f.text(605, y + 14, "OSが直接起動", "sm", "middle")
    f.box(690, y, 56, 48, "CPU", cls="bx-mu")
    f.text(232, y + 68, "型検査・コンパイル・リンク", "sm i2", "middle")
    f.text(410, y + 68, "これ1つを置けば動く", "sm i2", "middle")
    return f


@fig("binary-anatomy")
def _():
    f = Fig("binary-anatomy", 760, 256, "Node.jsアプリは本体・node_modules・JSの3つが要る。Goは1つの実行ファイルにランタイムまで入る")
    f.text(30, 32, "Node.jsアプリを動かすのに要るもの", "b")
    f.box(30, 48, 300, 52, "Node.js本体（別にインストール）", cls="bx-dash")
    f.box(30, 110, 300, 52, "node_modules（依存パッケージ）")
    f.box(30, 172, 300, 52, "dist/*.js（あなたのコード）", cls="bx-ts")
    f.text(420, 32, "Goアプリを動かすのに要るもの", "b")
    f.rect(420, 48, 310, 190, "bx-go")
    f.text(436, 72, "app（実行ファイル1個）", "b")
    f.box(436, 84, 278, 42, "あなたのコード", tcls="")
    f.box(436, 134, 278, 42, "使った標準ライブラリと依存パッケージ", tcls="")
    f.box(436, 184, 278, 42, "Goランタイム（GC・スケジューラ）", tcls="b")
    return f


@fig("run-vs-build")
def _():
    f = Fig("run-vs-build", 760, 200, "go run は一時的にビルドして実行して捨てる。go build は実行ファイルを残す")
    f.box(20, 24, 150, 44, "go run .", cls="bx-go", tcls="mono b")
    f.arrow([(170, 46), (208, 46)])
    f.box(210, 24, 170, 44, "一時フォルダにビルド")
    f.arrow([(380, 46), (418, 46)])
    f.box(420, 24, 120, 44, "実行")
    f.arrow([(540, 46), (578, 46)])
    f.box(580, 24, 160, 44, "実行ファイルを捨てる", cls="bx-mu", tcls="")
    f.text(20, 88, "開発中の確認用。ビルド結果はキャッシュされるので2回目から速い", "sm i2")
    f.box(20, 116, 150, 44, "go build", cls="bx-go", tcls="mono b")
    f.arrow([(170, 138), (208, 138)])
    f.box(210, 116, 170, 44, "./hello を作る")
    f.arrow([(380, 138), (418, 138)])
    f.box(420, 116, 320, 44, "./hello を何度でも実行・配布")
    f.text(20, 180, "本番に置くのはこちら。動かす先にGoのインストールは要らない", "sm i2")
    return f


@fig("module-tree")
def _():
    f = Fig("module-tree", 760, 320, "モジュールの中にパッケージ（フォルダ）があり、パッケージの中にファイルがある")
    f.rect(20, 20, 470, 280, "bx-bg")
    f.text(36, 46, "モジュール", "b go")
    f.text(112, 46, "example.com/hello", "mono b")
    f.text(36, 65, "go.mod があるフォルダ全体", "sm i2")
    f.rect(40, 84, 190, 196, "bx")
    f.text(56, 110, "package main", "mono b")
    f.text(56, 128, "フォルダ ./", "sm i2")
    f.box(56, 142, 158, 32, "main.go", cls="bx-mu", tcls="mono")
    f.rect(290, 84, 180, 196, "bx")
    f.text(306, 110, "package greet", "mono b")
    f.text(306, 128, "フォルダ ./greet/", "sm i2")
    f.box(306, 142, 148, 32, "greet.go", cls="bx-mu", tcls="mono")
    f.box(306, 184, 148, 32, "greet_test.go", cls="bx-mu", tcls="mono")
    f.arrow([(214, 158), (288, 158)], "ln-go")
    f.text(260, 150, "import", "mono sm go", "middle")
    f.text(515, 60, "TypeScriptでいうと", "b")
    f.text(515, 110, "モジュールはnpmパッケージ")
    f.text(515, 150, "パッケージはフォルダ1つ")
    f.text(515, 190, "TSは1ファイルが1モジュール")
    f.text(515, 230, "_test.goはビルドに入らない")
    return f


# ======================================================================
# 第2章
# ======================================================================
@fig("decl-anatomy")
def _():
    f = Fig("decl-anatomy", 760, 236, "TypeScriptは「名前: 型」、Goは「名前 型」の順で書く。:= は宣言と代入をまとめた短縮形")
    cw, x0 = 11.5, 150

    def row(y, lane, lcls, code, marks, note):
        f.text(20, y, lane, "b " + lcls)
        f.text(x0, y, code, "mono xl", length=round(len(code) * cw, 1))
        for a, b, lab in marks:
            f.bracket(x0 + a * cw, x0 + b * cw, y + 12, lab)
        f.text(480, y, note, "sm i2")

    row(48, "TypeScript", "ts", "let count: number = 10;", [(4, 9, "名前"), (11, 17, "型"), (20, 22, "値")], "名前のあとにコロン、そして型")
    row(122, "Go", "go", "var count int = 10", [(4, 9, "名前"), (10, 13, "型"), (16, 18, "値")], "コロンなし。セミコロンも書かない")
    row(196, "Go（短縮形）", "go", "count := 10", [(6, 8, "宣言＋代入")], "型は右辺から推論。関数の中だけ")
    return f


@fig("num-types")
def _():
    f = Fig("num-types", 760, 300, "TypeScriptの数値は number の1種類。Goは大きさごとに型が分かれ、ふだんは int と float64 を使う")
    x0, px = 150, 6

    def bar(y, name, bits, cls, note, inside=None, ncls="mono b"):
        f.text(20, y + 15, name, ncls)
        f.rect(x0, y, bits * px, 22, cls, rx=3)
        if inside:
            f.text(x0 + bits * px / 2, y + 15.5, inside, "sm", "middle")
        if note:
            f.text(x0 + bits * px + 12, y + 15, note, "sm i2")

    f.text(20, 24, "TypeScript", "b ts")
    bar(34, "number", 64, "bx-ts", "整数も小数もこれ1つ", "64ビット浮動小数点", "mono b ts")
    f.line(20, 72, 740, 72, "ln-mu", dash=True)
    f.text(20, 96, "Go", "b go")
    bar(106, "int8", 8, "bx", "-128 〜 127")
    bar(134, "int32", 32, "bx", "約 ±21億")
    bar(162, "int64", 64, "bx", "約 ±922京")
    bar(190, "int", 64, "bx-go", "ふだん使う整数", "64ビットOSでは64ビット", "mono b go")
    bar(218, "float64", 64, "bx-go", "ふだん使う小数", "number と同じ形式", "mono b go")
    bar(246, "byte", 8, "bx", "uint8 の別名。バイト列に使う")
    bar(274, "rune", 32, "bx", "int32 の別名。Unicodeの1文字")
    return f


@fig("zero-values")
def _():
    f = Fig("zero-values", 760, 186, "Goの変数は宣言しただけで型ごとのゼロ値が入る。undefined にあたる状態はない")
    items = [("int", "0", ""), ("float64", "0", ""), ("string", '""', "空文字列"), ("bool", "false", ""),
             ("*T", "nil", "ポインタ"), ("[]T", "nil", "slice"), ("map[K]V", "nil", ""), ("struct", "各フィールドがゼロ値", "")]
    for i, (t, v, note) in enumerate(items):
        x, y = 20 + (i % 4) * 184, 16 + (i // 4) * 84
        f.rect(x, y, 170, 70, "bx")
        f.text(x + 14, y + 26, t, "mono b")
        f.text(x + 14, y + 53, v, "mono lg go" if len(v) < 8 else "b go")
        if note:
            f.text(x + 156, y + 52, note, "sm i2", "end")
    return f


@fig("string-bytes")
def _():
    f = Fig("string-bytes", 760, 226, "Goの文字列はUTF-8のバイト列。「Go言語」は8バイトで、漢字は1文字が3バイト")
    f.text(20, 28, 's := "Go言語"', "mono lg b")
    f.text(20, 58, "string の実体（2ワード）", "sm i2")
    f.box(20, 66, 110, 34, "ptr", cls="bx", tcls="mono", rx=0)
    f.box(20, 100, 110, 34, "len = 8", cls="bx", tcls="mono", rx=0)
    x0, cw = 250, 58
    f.cells(x0, 72, cw, 40, ["47", "6f", "e8", "a8", "80", "e8", "aa", "9e"], idx=list("01234567"),
            at={2: "bx-go", 3: "bx-go", 4: "bx-go", 5: "bx-go", 6: "bx-go", 7: "bx-go"})
    f.arrow([(130, 83), (248, 83)], "ln-go")
    f.text(250, 48, "バイト位置", "sm i2")
    f.bracket(x0, x0 + cw, 124, "G")
    f.bracket(x0 + cw, x0 + 2 * cw, 124, "o")
    f.bracket(x0 + 2 * cw, x0 + 5 * cw, 124, "言（3バイト）")
    f.bracket(x0 + 5 * cw, x0 + 8 * cw, 124, "語（3バイト）")
    f.text(250, 176, "len(s) は 8。range で回すと rune が 4 つ、位置は 0・1・2・5", "sm")
    f.text(20, 208, "TypeScript", "b ts")
    f.text(110, 208, '"Go言語".length は 4（UTF-16のコード単位の数）。数えている単位が違う', "sm")
    return f


@fig("defer-stack")
def _():
    f = Fig("defer-stack", 760, 200, "defer は積み重なり、関数を抜けるときに上から順に実行される")
    f.text(20, 32, "書いた順", "b")
    for i, name in enumerate("ABC"):
        f.text(20, 76 + i * 44, f"defer {name}()", "mono")
    f.arrow([(150, 114), (268, 114)])
    f.text(209, 104, "上に積む", "sm i2", "middle")
    f.text(270, 32, "積み重ね（後入れ先出し）", "b")
    for i, name in enumerate("CBA"):
        f.box(270, 50 + i * 44, 170, 40, f"{name}()", cls="bx-go" if i == 0 else "bx", tcls="mono b")
        f.arrow([(440, 70 + i * 44), (538, 70 + i * 44)], "ln-go")
        f.text(550, 75 + i * 44, f"{i + 1}番目に実行", "")
    f.text(550, 32, "関数を抜けるとき", "b")
    return f


@fig("pass-by-value")
def _():
    f = Fig("pass-by-value", 760, 244, "値渡しではコピーが増えるだけ。ポインタを渡すと、関数が呼び出し元の変数を書き換えられる")
    f.rect(20, 16, 350, 212, "bx-bg")
    f.text(36, 44, "値渡し", "b")
    f.text(36, 64, "func incValue(n int)", "mono sm")
    f.text(36, 100, "main の変数", "sm i2")
    f.box(36, 108, 130, 44, "x = 1", tcls="mono lg")
    f.text(224, 100, "incValue の変数", "sm i2")
    f.box(224, 108, 130, 44, "n = 1 → 2", cls="bx-mu", tcls="mono lg")
    f.arrow([(166, 130), (222, 130)])
    f.text(194, 122, "コピー", "sm i2", "middle")
    f.text(36, 190, "呼び出し後も x は 1", "b")
    f.text(36, 210, "増えたのはコピーの n だけ", "sm i2")
    f.rect(390, 16, 350, 212, "bx-bg")
    f.text(406, 44, "ポインタ渡し", "b")
    f.text(406, 64, "func incPointer(p *int)", "mono sm")
    f.text(406, 100, "main の変数", "sm i2")
    f.box(406, 108, 130, 44, "x = 1 → 2", cls="bx-go", tcls="mono lg")
    f.text(406, 168, "アドレス 0xc000012090", "mono sm mu")
    f.text(594, 100, "incPointer の変数", "sm i2")
    f.box(594, 108, 130, 44, "p = &x", tcls="mono lg")
    f.arrow([(594, 130), (538, 130)], "ln-go")
    f.text(566, 122, "指す", "sm go", "middle")
    f.text(406, 196, "呼び出し後の x は 2", "b")
    f.text(406, 216, "*p++ が、指す先の x を書き換える", "sm i2")
    return f


@fig("scope-shadow")
def _():
    f = Fig("scope-shadow", 760, 212, "ブロックの中で := を使うと、同じ名前の別の変数ができて外側の変数を隠す")
    f.rect(20, 16, 470, 180, "bx")
    f.text(36, 40, "func main() のスコープ", "sm i2")
    f.text(36, 68, "x := 1", "mono lg")
    f.rect(56, 84, 414, 68, "bx-wa")
    f.text(72, 106, "if ブロックのスコープ", "sm i2")
    f.text(72, 134, "x := 2   // 新しい変数", "mono lg")
    f.text(36, 180, "fmt.Println(x)   // 1", "mono lg")
    f.text(515, 62, "外側の x", "b")
    f.text(515, 81, "ブロックを出ても値は 1 のまま", "sm i2")
    f.text(515, 120, "内側の x", "b wa")
    f.text(515, 139, "同じ名前で外側を隠す", "sm i2")
    f.text(515, 157, "ブロックを出ると消える", "sm i2")
    return f


# ======================================================================
# 第3章
# ======================================================================
@fig("array-vs-ref")
def _():
    f = Fig("array-vs-ref", 760, 204, "Goの配列は代入で全要素がコピーされる。TypeScriptの配列は同じ実体を共有する")
    f.rect(20, 16, 350, 172, "bx-bg")
    f.text(36, 44, "Go", "b go")
    f.text(66, 44, "b := a のあと b[0] = 9", "mono sm")
    f.text(40, 92, "a", "mono b")
    f.cells(70, 68, 50, 38, ["1", "2", "3"])
    f.text(236, 92, "変わらない", "sm i2")
    f.text(40, 152, "b", "mono b")
    f.cells(70, 128, 50, 38, ["9", "2", "3"], at={0: "bx-go"})
    f.text(236, 152, "独立したコピー", "sm i2")
    f.rect(390, 16, 350, 172, "bx-bg")
    f.text(406, 44, "TypeScript", "b ts")
    f.text(488, 44, "const b = a のあと b[0] = 9", "mono sm")
    f.box(410, 68, 50, 38, "a", tcls="mono b")
    f.box(410, 128, 50, 38, "b", tcls="mono b")
    f.cells(566, 98, 50, 38, ["9", "2", "3"], at={0: "bx-ts"})
    f.arrow([(460, 87), (564, 110)], "ln-ts")
    f.arrow([(460, 147), (564, 124)], "ln-ts")
    f.text(641, 160, "1つの配列を2つの名前が指す", "sm i2", "middle")
    return f


@fig("slice-header")
def _():
    f = Fig("slice-header", 760, 262, "sliceは ptr・len・cap の3つを持つ小さなヘッダで、データは別の場所にある基底配列に入っている")
    f.text(20, 30, "s := make([]int, 3, 5)", "mono b")
    f.text(214, 30, "に 10, 20, 30 を入れたところ", "sm i2")
    f.text(20, 66, "slice の実体（ヘッダ・3ワード）", "sm i2")
    f.cells(20, 74, 92, 44, ["ptr", "len = 3", "cap = 5"], at={0: "bx-go"})
    f.text(360, 134, "基底配列（実際のデータ）", "sm i2")
    f.cells(360, 160, 72, 44, ["10", "20", "30", "", ""], idx=list("01234"),
            at={0: "bx-go", 1: "bx-go", 2: "bx-go", 3: "bx-mu", 4: "bx-mu"})
    f.arrow([(66, 118), (66, 182), (358, 182)], "ln-go")
    f.bracket(360, 576, 216, "len = 3：いま読み書きできる範囲")
    f.bracket(360, 720, 242, "cap = 5：配列を作り直さずに伸ばせる上限")
    return f


@fig("slice-share")
def _():
    f = Fig("slice-share", 760, 292, "s[1:3] で作った t は新しいヘッダを持つが、基底配列は s と同じものを見ている")
    x0, cw = 250, 70
    f.cells(x0, 130, cw, 44, ["10", "99", "30", "40", "50"], idx=list("01234"), at={1: "bx-wa"})
    f.text(614, 150, "基底配列", "sm i2")
    f.text(614, 167, "（1つだけ）", "sm i2")
    f.text(224, 72, "s := arr[:]", "mono b")
    f.cells(20, 48, 64, 38, ["ptr", "len 5", "cap 5"], at={0: "bx-go"})
    f.arrow([(52, 86), (52, 152), (248, 152)], "ln-go")
    f.text(224, 270, "t := s[1:3]", "mono b")
    f.cells(20, 246, 64, 38, ["ptr", "len 2", "cap 4"], at={0: "bx-ts"})
    f.arrow([(52, 246), (52, 206), (355, 206), (355, 176)], "ln-ts")
    f.bracket(x0 + cw, x0 + 3 * cw, 96, "t の len = 2", up=True)
    f.bracket(x0 + cw, x0 + 5 * cw, 66, "t の cap = 4（配列の末尾まで）", up=True)
    f.text(420, 270, "t[0] = 99 は、s[1] への書き込みでもある", "b wa")
    return f


@fig("append-grow")
def _():
    f = Fig("append-grow", 760, 252, "容量が足りないと、append は大きい配列を新しく作って中身をコピーし、ヘッダをそちらに向ける")
    f.text(20, 30, "append 前", "b")
    f.cells(20, 42, 64, 36, ["ptr", "len 3", "cap 3"], at={0: "bx-go"})
    f.cells(330, 42, 56, 36, ["1", "2", "3"])
    f.arrow([(52, 78), (52, 96), (358, 96), (358, 80)], "ln-go")
    f.text(512, 58, "配列A（満杯）", "sm")
    f.text(512, 75, "誰も参照しなくなればGCが回収", "sm i2")
    f.text(20, 136, "s = append(s, 4)", "mono b")
    f.arrow([(414, 80), (414, 182)], "ln-mu", dash=True)
    f.text(424, 136, "コピー", "sm i2")
    f.text(20, 174, "append 後", "b")
    f.cells(20, 186, 64, 36, ["ptr", "len 4", "cap 6"], at={0: "bx-go", 1: "bx-go", 2: "bx-go"})
    f.cells(330, 186, 56, 36, ["1", "2", "3", "4", "", ""], at={3: "bx-go", 4: "bx-mu", 5: "bx-mu"})
    f.arrow([(52, 222), (52, 240), (358, 240), (358, 224)], "ln-go")
    f.text(676, 202, "配列B", "sm")
    f.text(676, 219, "（新しく確保）", "sm i2")
    return f


@fig("append-alias")
def _():
    f = Fig("append-alias", 760, 240, "容量に空きがあると append は同じ配列に書く。同じ slice から2回 append すると、同じ場所を上書きする")
    x0, cw = 330, 76
    f.cells(x0, 96, cw, 44, ["1", "2", "3", "4 → 5", ""], idx=list("01234"), at={3: "bx-wa", 4: "bx-mu"})
    rows = [("a", 16, "a := make([]int, 3, 5)", ["ptr", "len 3", "cap 5"], 108),
            ("b", 88, "b := append(a, 4)", ["ptr", "len 4", "cap 5"], 118),
            ("c", 160, "c := append(a, 5)", ["ptr", "len 4", "cap 5"], 128)]
    for name, y, code, vals, ty in rows:
        f.text(28, y + 21, name, "mono b")
        f.cells(50, y, 64, 32, vals)
        f.text(50, y + 48, code, "mono sm mu")
        f.arrow([(242, y + 16), (328, ty)], "ln-go")
    f.bracket(x0 + 3 * cw, x0 + 4 * cw, 152)
    f.text(x0 + 3.5 * cw, 172, "添字3を b と c が取り合う", "b wa", "middle")
    f.text(x0 + 3.5 * cw, 191, "あとから書いた 5 が残る", "sm i2", "middle")
    return f


@fig("map-swiss")
def _():
    f = Fig("map-swiss", 760, 282, "mapはキーのハッシュ値でグループを選び、8個のスロットの制御バイトをまとめて照合して目的のキーを探す")
    f.text(20, 32, "キー", "sm i2")
    f.box(20, 40, 110, 44, '"alice"', tcls="mono b")
    f.arrow([(130, 62), (168, 62)])
    f.box(170, 40, 120, 44, "ハッシュ関数")
    f.arrow([(290, 62), (328, 62)])
    f.text(330, 32, "64ビットのハッシュ値", "sm i2")
    f.box(330, 40, 262, 44, "h1：上位57ビット", rx=0)
    f.box(592, 40, 148, 44, "h2：下位7ビット", cls="bx-go", rx=0)
    f.text(20, 143, "テーブル", "sm i2")
    for i in range(4):
        f.box(100 + i * 105, 120, 95, 36, f"グループ{i}", cls="bx-go" if i == 2 else "bx", tcls="sm b" if i == 2 else "sm")
    f.arrow([(475, 84), (475, 100), (357, 100), (357, 118)])
    f.text(487, 104, "h1 でグループを選ぶ", "sm")
    f.line(357, 156, 357, 200, "ln-mu", dash=True)
    f.text(366, 184, "拡大", "sm mu")
    x0, cw = 150, 72
    f.cells(x0, 204, cw, 28, ["1c", "5a", "空", "07", "空", "空", "33", "空"], tcls="mono sm",
            at={6: "bx-go", 2: "bx-mu", 4: "bx-mu", 5: "bx-mu", 7: "bx-mu"})
    f.cells(x0, 232, cw, 32, ["k: v", "k: v", "", "k: v", "", "", "alice:30", ""], tcls="mono sm",
            at={6: "bx-go", 2: "bx-mu", 4: "bx-mu", 5: "bx-mu", 7: "bx-mu"})
    f.text(20, 223, "制御バイト（h2）", "sm i2")
    f.text(20, 253, "キーと値", "sm i2")
    f.arrow([(685, 84), (685, 176), (618, 176), (618, 202)], "ln-go")
    f.text(674, 150, "h2 を8個まとめて照合", "sm go", "end")
    return f


@fig("struct-layout")
def _():
    f = Fig("struct-layout", 760, 224, "フィールドの並び順で詰め物の量が変わり、同じ中身でもstructのサイズが変わる")
    u = 22

    def row(y, title, parts, total, tcls):
        f.text(20, y - 10, title, "mono sm")
        x = 20
        for label, n, cls in parts:
            f.box(x, y, n * u, 34, label, cls=cls, tcls="sm" if n > 1 else "mono sm b", rx=0)
            x += n * u
        f.text(x + 18, y + 22, f"合計 {total} バイト", tcls)
        for off in range(0, total + 1, 8):
            f.text(20 + off * u, y + 50, str(off), "mono sm mu", "middle")

    row(40, "type Loose struct { A bool; B int64; C bool }",
        [("A", 1, "bx-go"), ("詰め物 7バイト", 7, "bx-mu"), ("B（8バイト）", 8, "bx-go"), ("C", 1, "bx-go"), ("詰め物 7バイト", 7, "bx-mu")], 24, "b wa")
    row(152, "type Tight struct { B int64; A bool; C bool }",
        [("B（8バイト）", 8, "bx-go"), ("A", 1, "bx-go"), ("C", 1, "bx-go"), ("詰め物 6バイト", 6, "bx-mu")], 16, "b go")
    return f


@fig("value-vs-header")
def _():
    f = Fig("value-vs-header", 760, 266, "代入や引数渡しで、値がまるごとコピーされる型と、ヘッダだけコピーされて中身を共有する型がある")
    f.rect(20, 16, 350, 234, "bx-bg")
    f.text(36, 44, "値をまるごとコピーする型", "b")
    f.text(36, 86, "p", "mono b")
    f.box(36, 94, 120, 40, "{1, 2}", tcls="mono")
    f.text(234, 86, "q", "mono b")
    f.box(234, 94, 120, 40, "{1, 2}", tcls="mono")
    f.arrow([(156, 114), (232, 114)])
    f.text(194, 106, "コピー", "sm i2", "middle")
    f.text(36, 196, "q を変えても p は変わらない", "sm")
    f.text(36, 228, "int  float64  bool  string  配列  struct", "mono sm")
    f.rect(390, 16, 350, 234, "bx-bg")
    f.text(406, 44, "ヘッダだけコピーする型", "b")
    f.box(406, 76, 120, 40, "s のヘッダ", tcls="")
    f.box(406, 134, 120, 40, "t のヘッダ", tcls="")
    f.box(610, 105, 114, 40, "中身", cls="bx-go")
    f.arrow([(526, 96), (608, 118)], "ln-go")
    f.arrow([(526, 154), (608, 132)], "ln-go")
    f.text(406, 196, "t から書き換えると s からも見える", "sm")
    f.text(406, 228, "slice  map  ポインタ  channel  関数", "mono sm")
    return f


# ======================================================================
# 内部処理の図（第1〜3章の加筆分）
# ======================================================================
@fig("startup-flow")
def _():
    f = Fig("startup-flow", 760, 150, "実行ファイルを起動すると、ランタイムの準備、変数の初期化、init、mainの順に進む")
    names = ["OSが起動", "ランタイム準備", "変数の初期化", "init関数", "main関数"]
    for i, n in enumerate(names):
        x = 20 + i * 148
        f.box(x, 24, 124, 52, n, cls="bx-go" if i == 4 else "bx")
        if i < 4:
            f.arrow([(x + 124, 50), (x + 146, 50)])
    f.bracket(168, 292, 96, "GCなどが動き出す")
    f.bracket(316, 736, 96, "書いたコード。importされた側が先")
    return f


@fig("eventloop-vs-gmp")
def _():
    f = Fig("eventloop-vs-gmp", 760, 340, "Node.jsは1本のスレッドが待ち行列を1つずつ処理する。GoはgoroutineをPの数だけ同時に、複数のCPUコアで実行する")
    f.rect(20, 16, 350, 308, "bx-bg")
    f.text(36, 46, "Node.js", "b")
    f.cells(36, 64, 52, 38, list("ABCD"))
    f.text(260, 88, "待ち行列")
    f.arrow([(195, 102), (195, 128)])
    f.box(36, 130, 318, 46, "イベントループが1つずつ実行")
    f.arrow([(195, 176), (195, 202)])
    f.box(36, 204, 318, 46, "スレッド1本", cls="bx-ts")
    f.arrow([(195, 250), (195, 266)])
    f.box(36, 268, 318, 40, "CPUコア1つ", cls="bx-mu", tcls="")
    f.rect(390, 16, 350, 308, "bx-bg")
    f.text(406, 46, "Go", "b")
    f.cells(406, 64, 40, 38, ["G"] * 8, tcls="b")
    f.text(406, 122, "goroutine（G）は何千個でも作れる", "sm")
    for i, x in enumerate((406, 574)):
        f.box(x, 138, 150, 42, "P（実行の枠）")
        f.arrow([(x + 75, 180), (x + 75, 202)], "ln-go")
        f.box(x, 204, 150, 46, "M（OSスレッド）", cls="bx-go")
        f.arrow([(x + 75, 250), (x + 75, 266)], "ln-go")
        f.box(x, 268, 150, 40, "CPUコア", cls="bx-mu", tcls="")
    return f


@fig("stack-heap")
def _():
    f = Fig("stack-heap", 760, 252, "関数の中だけで使う変数はスタックに置かれ、関数を抜けたあとも使われる変数はヒープに置かれる")
    f.rect(20, 16, 400, 220, "bx-bg")
    f.text(36, 46, "スタック（関数を抜けると消える）", "b")
    f.rect(36, 62, 368, 66, "bx")
    f.text(52, 100, "main", "mono b")
    f.box(210, 74, 178, 42, "p（アドレス）", cls="bx-go", tcls="")
    f.rect(36, 146, 368, 66, "bx-dash")
    f.text(52, 184, "sumLocal", "mono b")
    f.box(210, 158, 178, 42, "c = {N: 2}", tcls="mono")
    f.rect(450, 16, 290, 220, "bx-bg")
    f.text(466, 46, "ヒープ（GCが回収する）", "b")
    f.box(506, 74, 190, 42, "Counter{N: 1}", cls="bx-go", tcls="mono")
    f.arrow([(388, 95), (504, 95)], "ln-go")
    f.text(466, 170, "newCounterが作ったcは")
    f.text(466, 194, "関数を抜けても残る")
    return f


@fig("gc-mark")
def _():
    f = Fig("gc-mark", 760, 216, "GCは、スタックやグローバル変数からポインタをたどれる値に印を付け、印のない値を回収する")
    f.box(20, 36, 160, 46, "スタックの変数", cls="bx-go")
    f.box(20, 136, 160, 46, "グローバル変数", cls="bx-go")
    for i, n in enumerate("ABC"):
        f.box(236 + i * 116, 36, 70, 46, n, cls="bx-go", tcls="mono b")
    f.arrow([(180, 59), (234, 59)], "ln-go")
    f.arrow([(306, 59), (350, 59)], "ln-go")
    f.arrow([(422, 59), (466, 59)], "ln-go")
    f.box(236, 136, 70, 46, "D", cls="bx-go", tcls="mono b")
    f.arrow([(180, 159), (234, 159)], "ln-go")
    f.box(352, 136, 70, 46, "E", cls="bx-dash", tcls="mono")
    f.box(468, 136, 70, 46, "F", cls="bx-dash", tcls="mono")
    f.arrow([(422, 159), (466, 159)], "ln", dash=True)
    f.text(566, 64, "たどれた値は残す", "b")
    f.text(566, 164, "たどれない値は回収")
    f.text(20, 24, "ルート（たどり始める場所）", "sm")
    return f


@fig("gc-pacing")
def _():
    f = Fig("gc-pacing", 760, 250, "ヒープは確保のたびに増え、目安に届くとGCが走って生き残った量まで減る。これを繰り返す")
    f.line(80, 30, 80, 206, "ln")
    f.line(80, 206, 600, 206, "ln")
    f.line(80, 86, 600, 86, "ln-mu", dash=True)
    f.line(80, 176, 600, 176, "ln-mu", dash=True)
    f.p.append('<polyline points="80,176 240,86 240,176 400,86 400,176 560,86 560,176 600,153" class="ln-go"/>')
    for x in (240, 400, 560):
        f.text(x, 230, "GC", "b", "middle")
    f.text(612, 82, "GCを始める目安", "b")
    f.text(612, 102, "GOGC=100で約2倍", "sm")
    f.text(612, 181, "生き残った量", "b")
    f.text(20, 40, "ヒープ", "sm")
    f.text(330, 246, "時間", "sm", "middle")
    return f


@fig("slice-retain")
def _():
    f = Fig("slice-retain", 760, 196, "大きな配列の一部をスライス式で残すと配列全体が回収されない。コピーして残せば元の配列は回収される")
    f.text(20, 30, "head := load()[:10]", "mono b")
    f.cells(20, 42, 70, 38, ["ptr", "len 10"], at={0: "bx-go"})
    f.arrow([(160, 61), (248, 61)], "ln-go")
    f.rect(250, 42, 490, 38, "bx-go", rx=0)
    f.rect(250, 42, 26, 38, "bx-wa", rx=0)
    f.text(508, 66, "100MBの配列がまるごと残る", "b", "middle")
    f.text(20, 126, "head = slices.Clone(load()[:10])", "mono b")
    f.cells(20, 138, 70, 38, ["ptr", "len 10"], at={0: "bx-go"})
    f.arrow([(160, 157), (248, 157)], "ln-go")
    f.rect(250, 138, 26, 38, "bx-wa", rx=0)
    f.text(290, 162, "10バイトの配列")
    f.box(430, 138, 310, 38, "100MBの配列は回収される", cls="bx-dash", tcls="", rx=0)
    return f


@fig("values-vs-pointers")
def _():
    f = Fig("values-vs-pointers", 760, 262, "値のsliceは要素が1つの配列に連続して並ぶ。ポインタのsliceは要素が1つずつ別の場所に置かれる")
    f.text(20, 64, "[]Item", "mono b")
    f.cells(130, 40, 92, 40, ["Item"] * 5, tcls="mono", cls="bx-go")
    f.text(606, 65, "確保は1回", "b")
    f.line(20, 108, 740, 108, "ln-mu", dash=True)
    f.text(20, 160, "[]*Item", "mono b")
    f.cells(130, 136, 92, 38, ["ptr"] * 4, tcls="mono")
    for i, (x, y) in enumerate([(120, 210), (228, 222), (336, 206), (444, 220)]):
        f.box(x, y, 84, 34, "Item", cls="bx-go", tcls="mono")
        f.arrow([(176 + i * 92, 174), (x + 42, y - 2)], "ln-go")
    f.text(514, 160, "確保は要素の数だけ", "b")
    return f


# ======================================================================
# 第4章
# ======================================================================
@fig("method-call")
def _():
    f = Fig("method-call", 760, 136, "メソッド呼び出しは、レシーバを第1引数にした関数呼び出しと同じ意味になる")
    f.box(20, 30, 240, 54, "a.Deposit(100)", tcls="mono lg")
    f.arrow([(260, 57), (398, 57)])
    f.text(329, 44, "同じ意味", "", "middle")
    f.box(400, 30, 340, 54, "(*Account).Deposit(a, 100)", cls="bx-go", tcls="mono lg")
    f.text(570, 116, "レシーバは、関数の第1引数として渡される", "b", "middle")
    return f


@fig("receiver-copy")
def _():
    f = Fig("receiver-copy", 760, 244, "値レシーバのメソッドは呼び出し元のコピーを受け取り、ポインタレシーバのメソッドは呼び出し元を指すアドレスを受け取る")
    f.rect(20, 16, 350, 212, "bx-bg")
    f.text(36, 44, "値レシーバ", "b")
    f.text(36, 66, "func (c Counter) IncValue()", "mono sm")
    f.text(36, 102, "mainの変数", "sm")
    f.box(36, 110, 130, 44, "c.N = 0", tcls="mono lg")
    f.text(224, 102, "メソッドの中のc", "sm")
    f.box(224, 110, 130, 44, "c.N = 0 → 1", cls="bx-mu", tcls="mono lg")
    f.arrow([(166, 132), (222, 132)])
    f.text(194, 122, "コピー", "sm", "middle")
    f.text(36, 196, "呼び出し元のc.Nは0のまま", "b")
    f.rect(390, 16, 350, 212, "bx-bg")
    f.text(406, 44, "ポインタレシーバ", "b")
    f.text(406, 66, "func (c *Counter) IncPointer()", "mono sm")
    f.text(406, 102, "mainの変数", "sm")
    f.box(406, 110, 130, 44, "c.N = 0 → 1", cls="bx-go", tcls="mono lg")
    f.text(594, 102, "メソッドの中のc", "sm")
    f.box(594, 110, 130, 44, "アドレス", tcls="")
    f.arrow([(594, 132), (538, 132)], "ln-go")
    f.text(566, 122, "指す", "sm", "middle")
    f.text(406, 196, "呼び出し元のc.Nが1になる", "b")
    return f


@fig("embed-layout")
def _():
    f = Fig("embed-layout", 760, 236, "TypeScriptの継承はメソッドを親へ順に探す。Goの埋め込みは、外側のstructの中に内側のstructがそのまま入る")
    f.rect(20, 16, 350, 204, "bx-bg")
    f.text(36, 44, "TypeScriptの継承", "b")
    f.box(36, 66, 120, 42, "uの実体", tcls="")
    f.arrow([(156, 87), (204, 87)], "ln-ts")
    f.box(206, 66, 148, 42, "Userの定義", cls="bx-ts", tcls="")
    f.arrow([(280, 108), (280, 136)], "ln-ts")
    f.box(206, 138, 148, 42, "Entityの定義", cls="bx-ts", tcls="")
    f.text(36, 204, "メソッドを親へ順に探す")
    f.rect(390, 16, 350, 204, "bx-bg")
    f.text(406, 44, "Goの埋め込み", "b")
    f.rect(406, 62, 318, 112, "bx-go")
    f.text(422, 86, "User", "mono b")
    f.rect(422, 98, 150, 62, "bx")
    f.text(438, 121, "Entity", "mono b")
    f.text(438, 145, "ID", "mono")
    f.box(588, 98, 120, 62, "Name", tcls="mono")
    f.text(406, 204, "u.IDはu.Entity.IDの省略形")
    return f


@fig("iface-value")
def _():
    f = Fig("iface-value", 760, 266, "interfaceの値は、型の情報とデータへのポインタの2ワードでできている。メソッドはメソッド表を引いて呼ぶ")
    f.text(20, 30, "var s Shape = Rect{2, 3}", "mono b")
    f.text(20, 66, "interfaceの値（2ワード）", "sm")
    f.box(20, 74, 170, 46, "型の情報", cls="bx-go", rx=0)
    f.box(20, 120, 170, 46, "データ", cls="bx-go", rx=0)
    f.text(430, 40, "メソッド表（型の組ごとに1つ）", "sm")
    f.rect(430, 48, 310, 76, "bx")
    f.text(446, 76, "中身の型はRect", "b")
    f.text(446, 104, "Area → Rect.Area", "mono")
    f.arrow([(190, 97), (428, 86)], "ln-go")
    f.text(430, 166, "中身の値", "sm")
    f.box(430, 174, 310, 46, "Rect{W: 2, H: 3}", tcls="mono")
    f.arrow([(190, 143), (310, 143), (310, 197), (428, 197)], "ln-go")
    f.text(20, 250, "s.Area()は、メソッド表を引いてからRect.Areaを呼ぶ", "b")
    return f


@fig("nil-iface")
def _():
    f = Fig("nil-iface", 760, 206, "interfaceの値がnilと等しいのは、型の情報もデータも入っていないときだけ")
    cols = [("var err error", "なし", "なし", "bx-mu", "bx-mu", "err == nil は true"),
            ("return e（nilの*MyErr）", "*MyErr", "nil", "bx-wa", "bx-mu", "err == nil は false"),
            ("return &MyErr{}", "*MyErr", "アドレス", "bx-go", "bx-go", "err == nil は false")]
    for i, (title, t, d, c1, c2, res) in enumerate(cols):
        x = 20 + i * 250
        f.text(x, 30, title, "mono b")
        f.text(x, 62, "型の情報", "sm")
        f.box(x + 80, 42, 140, 40, t, cls=c1, tcls="mono", rx=0)
        f.text(x, 108, "データ", "sm")
        f.box(x + 80, 88, 140, 40, d, cls=c2, tcls="mono" if d != "なし" and d != "アドレス" else "", rx=0)
        f.text(x, 170, res, "b")
    return f


# ======================================================================
# 第5章
# ======================================================================
@fig("throw-vs-return")
def _():
    f = Fig("throw-vs-return", 760, 304, "例外は途中の関数を飛び越えてcatchまで戻る。Goのエラーは戻り値として1段ずつ返る")
    names = ["handler", "service", "repository"]
    f.rect(20, 16, 350, 272, "bx-bg")
    f.text(36, 44, "TypeScriptの例外", "b")
    for i, n in enumerate(names):
        f.box(36, 62 + i * 70, 180, 44, n, cls="bx-ts" if i != 1 else "bx", tcls="mono")
    f.arrow([(216, 224), (290, 224), (290, 84), (218, 84)], "ln-ts")
    f.text(300, 158, "throw", "mono")
    f.text(36, 274, "serviceを飛び越えてcatchへ")
    f.rect(390, 16, 350, 272, "bx-bg")
    f.text(406, 44, "Goのエラー", "b")
    for i, n in enumerate(names):
        f.box(406, 62 + i * 70, 180, 44, n, cls="bx-go", tcls="mono")
    f.arrow([(496, 202), (496, 178)], "ln-go")
    f.arrow([(496, 132), (496, 108)], "ln-go")
    f.text(600, 194, "errを返す")
    f.text(600, 124, "文脈を足して返す")
    f.text(406, 274, "どの段も、戻り値で受けて次へ渡す")
    return f


@fig("error-chain")
def _():
    f = Fig("error-chain", 760, 176, "%wで包むたびに、エラーは前のエラーを中に持つ。errors.Isとerrors.Asは、この鎖を外側から順にたどる")
    items = [("*fmt.wrapError", "start server: …"), ("*fmt.wrapError", "read settings: …"),
             ("*fs.PathError", "open …json"), ("syscall.Errno", "no such file")]
    for i, (t, msg) in enumerate(items):
        x = 20 + i * 186
        f.text(x, 36, t, "mono sm")
        f.box(x, 46, 160, 50, msg, cls="bx-go" if i == 0 else "bx", tcls="sm")
        if i < 3:
            f.arrow([(x + 160, 71), (x + 184, 71)], "ln-go")
    f.bracket(20, 738, 122, "errors.Is(err, fs.ErrNotExist)は、外側から1つずつ比べていく")
    f.text(20, 166, "いちばん外側が、呼び出し側に返ったerr", "sm")
    return f


@fig("panic-flow")
def _():
    f = Fig("panic-flow", 760, 210, "panicが起きると、deferを実行しながら呼び出し元へさかのぼる。途中でrecoverすれば通常の実行に戻り、しなければプログラムが終了する")
    f.box(20, 74, 120, 50, "panic発生", cls="bx-wa")
    f.arrow([(140, 99), (168, 99)])
    f.box(170, 74, 170, 50, "その関数のdeferを実行")
    f.arrow([(340, 99), (368, 99)])
    f.box(370, 74, 150, 50, "recoverした？", cls="bx-go")
    f.arrow([(520, 86), (548, 50)], "ln-go")
    f.text(520, 58, "はい", "sm", "end")
    f.box(550, 20, 190, 50, "呼び出し元へ通常どおり戻る", tcls="sm b")
    f.arrow([(520, 112), (548, 148)])
    f.text(520, 148, "いいえ", "sm", "end")
    f.box(550, 128, 190, 50, "1つ上の関数のdeferへ", tcls="sm b")
    f.text(740, 198, "上の関数が尽きたら、プログラムは終了", "sm", "end")
    return f


# ======================================================================
# 第6章
# ======================================================================
@fig("layout-internal")
def _():
    f = Fig("layout-internal", 760, 250, "internalの下のパッケージは、internalの親フォルダの配下からしかimportできない")
    f.rect(20, 16, 720, 218, "bx-bg")
    f.text(36, 44, "モジュール", "b")
    f.text(112, 44, "example.com/shop", "mono b")
    f.box(40, 70, 170, 46, "cmd/api", tcls="mono")
    f.box(300, 70, 150, 46, "order", cls="bx-go", tcls="mono b")
    f.box(300, 170, 200, 46, "order/internal/tax", cls="bx-wa", tcls="mono")
    f.box(570, 70, 150, 46, "billing", tcls="mono")
    f.arrow([(210, 93), (298, 93)], "ln-go")
    f.arrow([(375, 116), (375, 168)], "ln-go")
    f.text(387, 148, "使える", "b")
    f.arrow([(645, 116), (645, 193), (502, 193)], "ln", dash=True)
    f.text(655, 160, "使えない", "b")
    f.text(40, 186, "internalを使えるのは")
    f.text(40, 208, "親フォルダorderの配下だけ")
    return f


@fig("import-cycle")
def _():
    f = Fig("import-cycle", 760, 212, "パッケージが互いにimportし合う形は作れない。共通部分を別のパッケージに切り出すと、依存が一方向になる")
    f.rect(20, 16, 350, 180, "bx-bg")
    f.text(36, 44, "互いにimportしている", "b")
    f.box(60, 78, 110, 48, "a", tcls="mono b")
    f.box(220, 78, 110, 48, "b", tcls="mono b")
    f.arrow([(170, 92), (218, 92)])
    f.arrow([(220, 112), (172, 112)])
    f.text(36, 174, "コンパイルエラーになる", "b")
    f.rect(390, 16, 350, 180, "bx-bg")
    f.text(406, 44, "共通部分をcに切り出す", "b")
    f.box(410, 62, 100, 44, "a", tcls="mono b")
    f.box(630, 62, 100, 44, "b", tcls="mono b")
    f.box(520, 124, 100, 44, "c", cls="bx-go", tcls="mono b")
    f.arrow([(460, 106), (460, 146), (518, 146)], "ln-go")
    f.arrow([(680, 106), (680, 146), (622, 146)], "ln-go")
    f.text(406, 186, "依存が一方向になる", "b")
    return f


@fig("mvs")
def _():
    f = Fig("mvs", 760, 240, "同じモジュールが複数の経路から要求されたら、要求された中でいちばん新しいバージョンが選ばれる。要求されていない新しいバージョンは選ばれない")
    f.box(20, 98, 160, 48, "自分のモジュール", cls="bx-go")
    f.box(250, 36, 110, 48, "A v1.2", tcls="mono")
    f.box(250, 160, 110, 48, "B v1.2", tcls="mono")
    f.box(440, 36, 110, 48, "C v1.3", cls="bx-mu", tcls="mono")
    f.box(440, 160, 110, 48, "C v1.4", cls="bx-wa", tcls="mono b")
    f.box(630, 160, 110, 48, "D v1.2", tcls="mono")
    f.box(630, 36, 110, 48, "C v1.5", cls="bx-dash", tcls="mono")
    f.arrow([(180, 110), (248, 66)], "ln-go")
    f.arrow([(180, 134), (248, 178)], "ln-go")
    f.arrow([(360, 60), (438, 60)], "ln-go")
    f.arrow([(360, 184), (438, 184)], "ln-go")
    f.arrow([(550, 184), (628, 184)], "ln-go")
    f.text(495, 232, "Cはv1.3とv1.4が要求された。新しいv1.4を使う", "b", "middle")
    f.text(685, 106, "公開済みでも選ばれない", "sm", "middle")
    return f


@fig("type-set")
def _():
    f = Fig("type-set", 760, 226, "型制約は、型パラメータに入れてよい型の集まりを表す。~intは、基底型がintであるすべての型を含む")
    f.text(20, 28, "type Number interface { ~int | ~int64 | ~float64 }", "mono b")
    f.rect(20, 44, 476, 166, "bx-go")
    f.text(36, 72, "Numberに入る型", "b")
    f.box(36, 88, 100, 42, "int", tcls="mono")
    f.box(150, 88, 100, 42, "int64", tcls="mono")
    f.box(264, 88, 110, 42, "float64", tcls="mono")
    f.box(36, 146, 218, 42, "Money（基底型がint64）", cls="bx-wa", tcls="sm")
    f.box(264, 146, 218, 42, "UserID（基底型がint）", cls="bx-wa", tcls="sm")
    f.text(524, 72, "入らない型", "b")
    f.box(524, 88, 100, 42, "string", cls="bx-mu", tcls="mono")
    f.box(638, 88, 100, 42, "bool", cls="bx-mu", tcls="mono")
    f.box(524, 146, 100, 42, "[]int", cls="bx-mu", tcls="mono")
    f.box(638, 146, 100, 42, "float32", cls="bx-mu", tcls="mono")
    return f


@fig("generics-impl")
def _():
    f = Fig("generics-impl", 760, 262, "TypeScriptのジェネリクスは型を消して1つの関数になる。Goは、メモリ上の形が違う型ごとに機械語を作る")
    f.rect(20, 16, 350, 230, "bx-bg")
    f.text(36, 44, "TypeScript", "b")
    f.box(36, 62, 318, 46, "map<T, U>(xs, f)", cls="bx-ts", tcls="mono")
    f.arrow([(195, 108), (195, 138)], "ln-ts")
    f.box(36, 140, 318, 46, "型を消したJavaScriptの関数が1つ", tcls="")
    f.text(36, 222, "実行時に型の区別はない")
    f.rect(390, 16, 350, 230, "bx-bg")
    f.text(406, 44, "Go", "b")
    f.box(406, 62, 318, 46, "Sum[T Number](xs []T)", cls="bx-go", tcls="mono")
    f.arrow([(481, 108), (481, 138)], "ln-go")
    f.arrow([(649, 108), (649, 138)], "ln-go")
    f.box(406, 140, 150, 46, "int用の機械語", tcls="")
    f.box(574, 140, 150, 46, "float64用の機械語", tcls="")
    f.text(406, 214, "形の違う型ごとにコンパイルする")
    f.text(406, 236, "ポインタ型はまとめて1つ")
    return f


# ======================================================================
# 第7章
# ======================================================================
@fig("seq-vs-conc")
def _():
    f = Fig("seq-vs-conc", 760, 222, "順に実行すると合計の時間、同時に実行するといちばん長いものの時間がかかる")
    f.rect(20, 16, 350, 190, "bx-bg")
    f.text(36, 44, "順に実行する", "b")
    f.box(36, 84, 50, 40, "1", tcls="mono b")
    f.box(86, 84, 100, 40, "2", tcls="mono b")
    f.box(186, 84, 150, 40, "3", tcls="mono b")
    f.text(36, 178, "合計の600ミリ秒かかる", "b")
    f.rect(390, 16, 350, 190, "bx-bg")
    f.text(406, 44, "同時に実行する", "b")
    f.box(406, 58, 50, 30, "1", cls="bx-go", tcls="mono b")
    f.box(406, 94, 100, 30, "2", cls="bx-go", tcls="mono b")
    f.box(406, 130, 150, 30, "3", cls="bx-go", tcls="mono b")
    f.text(406, 190, "いちばん長い300ミリ秒で終わる", "b")
    return f


@fig("chan-kinds")
def _():
    f = Fig("chan-kinds", 760, 216, "バッファなしのchannelは手渡し、バッファありのchannelは決まった数までためられる行列")
    f.rect(20, 16, 350, 184, "bx-bg")
    f.text(36, 44, "バッファなし", "b")
    f.text(134, 44, "make(chan int)", "mono")
    f.box(40, 78, 110, 48, "送る側")
    f.box(240, 78, 110, 48, "受け取る側")
    f.arrow([(150, 102), (238, 102)], "ln-go")
    f.text(195, 92, "手渡し", "b", "middle")
    f.text(36, 160, "相手が現れるまで")
    f.text(36, 182, "先に来たほうが待つ")
    f.rect(390, 16, 350, 184, "bx-bg")
    f.text(406, 44, "バッファあり", "b")
    f.text(504, 44, "make(chan int, 3)", "mono")
    f.box(402, 78, 84, 48, "送る側")
    f.arrow([(486, 102), (510, 102)], "ln-go")
    f.cells(512, 78, 36, 48, ["", "2", "1"], tcls="mono b")
    f.arrow([(620, 102), (644, 102)], "ln-go")
    f.box(646, 78, 84, 48, "受け取る側")
    f.text(406, 160, "空きがあれば送る側は待たない")
    f.text(406, 182, "空なら受け取る側が待つ")
    return f


@fig("race-interleave")
def _():
    f = Fig("race-interleave", 760, 262, "counter++は「読む、足す、書く」の3手順。2つのgoroutineの手順が入り混じると、片方の結果が消える")
    f.text(20, 66, "goroutine A", "b")
    f.text(20, 136, "counter", "mono b")
    f.text(20, 206, "goroutine B", "b")
    f.box(130, 40, 110, 40, "5を読む")
    f.box(270, 180, 110, 40, "5を読む")
    f.box(410, 40, 110, 40, "6を書く")
    f.box(550, 180, 110, 40, "6を書く", cls="bx-wa")
    f.box(130, 112, 280, 36, "5", cls="bx-mu", tcls="mono b")
    f.box(410, 112, 140, 36, "6", cls="bx-mu", tcls="mono b")
    f.box(550, 112, 140, 36, "6", cls="bx-wa", tcls="mono b")
    f.arrow([(185, 112), (185, 82)])
    f.arrow([(325, 148), (325, 178)])
    f.arrow([(465, 80), (465, 110)], "ln-go")
    f.arrow([(605, 180), (605, 150)], "ln-go")
    f.text(410, 250, "足したのは2回、増えたのは1", "b", "middle")
    return f


@fig("share-vs-own")
def _():
    f = Fig("share-vs-own", 760, 234, "データを守る2つの形。鍵をかけて順に触るか、触る役を1つのgoroutineに決めて頼むか")
    f.rect(20, 16, 350, 202, "bx-bg")
    f.text(36, 44, "Mutexで守る", "b")
    for i, y in enumerate((62, 106, 150)):
        f.box(36, y, 80, 34, f"G{i+1}", tcls="mono")
        f.arrow([(116, y + 17), (168, 123)], "ln")
    f.box(170, 104, 76, 38, "Lock", cls="bx-wa", tcls="mono b")
    f.arrow([(246, 123), (278, 123)], "ln-go")
    f.box(280, 96, 76, 54, "データ", cls="bx-go")
    f.text(36, 206, "鍵を取れた1つだけが触る")
    f.rect(390, 16, 350, 202, "bx-bg")
    f.text(406, 44, "1つのgoroutineに持たせる", "b")
    for i, y in enumerate((62, 106, 150)):
        f.box(406, y, 80, 34, f"G{i+1}", tcls="mono")
        f.arrow([(486, y + 17), (524, 123)], "ln")
    f.box(526, 104, 86, 38, "channel", cls="bx-wa", tcls="mono b")
    f.arrow([(612, 123), (638, 123)], "ln-go")
    f.box(640, 96, 88, 54, "持ち主", cls="bx-go")
    f.text(406, 206, "データに触るのは持ち主だけ")
    return f


@fig("context-tree")
def _():
    f = Fig("context-tree", 760, 250, "contextは親子の木になる。取り消しは、取り消したcontextとその子孫にだけ伝わる")
    f.box(310, 16, 140, 42, "root", tcls="mono b")
    f.box(170, 100, 140, 42, "child", cls="bx-wa", tcls="mono b")
    f.box(450, 100, 140, 42, "sibling", tcls="mono b")
    f.box(170, 184, 140, 42, "grand", cls="bx-wa", tcls="mono b")
    f.arrow([(350, 58), (260, 98)], "ln-go")
    f.arrow([(410, 58), (500, 98)], "ln-go")
    f.arrow([(240, 142), (240, 182)], "ln-go")
    f.text(40, 114, "cancelChild()", "mono b")
    f.text(40, 136, "を呼ぶ")
    f.text(326, 211, "一緒に取り消される", "b")
    f.text(606, 126, "影響なし", "b")
    f.text(466, 42, "影響なし", "b")
    return f


@fig("worker-pool")
def _():
    f = Fig("worker-pool", 760, 212, "worker poolは、決まった数のgoroutineが1本のchannelから仕事を取り合う形")
    f.box(20, 82, 110, 48, "仕事を送る")
    f.box(170, 87, 90, 38, "jobs", cls="bx-wa", tcls="mono b")
    f.box(490, 87, 100, 38, "results", cls="bx-wa", tcls="mono b")
    f.box(630, 82, 110, 48, "結果を集める")
    f.arrow([(130, 106), (168, 106)], "ln-go")
    for y in (24, 87, 150):
        f.box(320, y, 110, 38, "worker", cls="bx-go", tcls="mono")
        f.arrow([(260, 106), (318, y + 19)], "ln")
        f.arrow([(430, y + 19), (488, 106)], "ln")
    f.arrow([(590, 106), (628, 106)], "ln-go")
    return f


@fig("pipeline")
def _():
    f = Fig("pipeline", 760, 112, "パイプラインは、段と段をchannelでつなぐ。上流がcloseすると、終わりが下流へ順に伝わる")
    f.box(20, 36, 120, 42, "generate", tcls="mono b")
    f.box(250, 36, 120, 42, "square", tcls="mono b")
    f.box(480, 36, 120, 42, "square", tcls="mono b")
    f.box(680, 36, 60, 42, "main", cls="bx-go", tcls="mono b")
    for x1, x2 in ((140, 248), (370, 478), (600, 678)):
        f.arrow([(x1, 57), (x2, 57)], "ln-go")
    f.text(194, 46, "channel", "mono", "middle")
    f.text(424, 46, "channel", "mono", "middle")
    return f


@fig("goroutine-leak")
def _():
    f = Fig("goroutine-leak", 760, 190, "受け取る相手がいなくなったchannelに送ろうとするgoroutineは、プログラムが終わるまで残る")
    f.box(30, 50, 180, 48, "queryを呼んだ側")
    f.box(300, 50, 160, 48, "ch", cls="bx-wa", tcls="mono b")
    f.box(550, 50, 180, 48, "送ろうとして待つ", cls="bx-go")
    f.arrow([(550, 74), (462, 74)], "ln-go")
    f.arrow([(300, 74), (212, 74)], "ln", dash=True)
    f.text(120, 124, "時間切れで先に帰った", "b", "middle")
    f.text(380, 124, "バッファなし", "b", "middle")
    f.text(640, 124, "ずっと残る", "b", "middle")
    f.text(380, 170, "バッファが1つあれば、送る側は値を置いて終われる", "", "middle")
    return f


@fig("gmp-steal")
def _():
    f = Fig("gmp-steal", 760, 262, "Pは自分の待ち行列からGを取り出して動かす。空になったら、ほかのPの待ち行列から半分を取ってくる")
    f.box(40, 20, 130, 38, "M1", tcls="mono b")
    f.box(420, 20, 130, 38, "M2", tcls="mono b")
    f.box(40, 78, 130, 44, "P1", cls="bx-go", tcls="mono b")
    f.box(420, 78, 130, 44, "P2", cls="bx-go", tcls="mono b")
    f.line(105, 58, 105, 78, "ln-go")
    f.line(485, 58, 485, 78, "ln-go")
    f.cells(190, 78, 40, 44, ["G", "G", "G", "G"], cls="bx-wa", tcls="mono b")
    f.cells(570, 78, 40, 44, ["", "", "", ""])
    f.text(190, 68, "P1の待ち行列", "sm")
    f.text(570, 68, "P2の待ち行列は空", "sm")
    f.arrow([(310, 122), (310, 164), (630, 164), (630, 124)], "ln-go", dash=True)
    f.text(470, 156, "半分を取ってくる", "b", "middle")
    f.text(40, 226, "全体の待ち行列", "b")
    f.cells(190, 200, 40, 44, ["G", "G", "", ""], tcls="mono b")
    f.text(370, 226, "どのPからも取り出せる")
    return f


@fig("gmp-block")
def _():
    f = Fig("gmp-block", 760, 240, "channelやネットワークを待つGは、スレッドを使わずに待つ。システムコールで待つときは、Pが別のスレッドへ移る")
    f.rect(20, 16, 350, 208, "bx-bg")
    f.text(36, 44, "channelやネットワークを待つ", "b")
    f.box(40, 64, 80, 38, "M", tcls="mono b")
    f.box(130, 64, 80, 38, "P", cls="bx-go", tcls="mono b")
    f.box(220, 64, 110, 38, "別のG", cls="bx-wa")
    f.box(40, 126, 140, 38, "待っているG", cls="bx-mu")
    f.text(36, 196, "MとPは、別のGを動かし続ける")
    f.rect(390, 16, 350, 208, "bx-bg")
    f.text(406, 44, "システムコールで待つ", "b")
    f.box(410, 64, 80, 38, "M1", cls="bx-mu", tcls="mono b")
    f.box(500, 64, 140, 38, "待っているG", cls="bx-mu")
    f.box(410, 126, 80, 38, "M2", tcls="mono b")
    f.box(500, 126, 80, 38, "P", cls="bx-go", tcls="mono b")
    f.box(590, 126, 110, 38, "別のG", cls="bx-wa")
    f.text(406, 196, "M1はGと一緒に止まる。PはM2へ移る")
    return f


@fig("stack-grow")
def _():
    f = Fig("stack-grow", 760, 178, "goroutineのスタックは小さく始まり、足りなくなるたびに倍の領域へ引っ越す")
    f.box(70, 96, 130, 30, "2KB", tcls="mono b")
    f.box(315, 66, 130, 60, "4KB", tcls="mono b")
    f.box(560, 6, 130, 120, "8KB", cls="bx-go", tcls="mono b")
    f.arrow([(200, 111), (313, 111)], "ln-go")
    f.arrow([(445, 111), (558, 111)], "ln-go")
    f.text(380, 160, "足りなくなるたびに、倍の領域を確保して中身を写す", "b", "middle")
    return f


# ======================================================================
# 第8章
# ======================================================================
@fig("mem-map")
def _():
    f = Fig("mem-map", 760, 222, "Goのプログラムが使うメモリ。スタックはgoroutineごとに1つ、ヒープは全体で1つ")
    f.rect(20, 16, 720, 190, "bx-bg")
    f.text(36, 44, "1つのプロセス", "b")
    f.box(40, 64, 150, 60, "コードと定数", cls="bx-mu")
    f.box(40, 134, 150, 52, "パッケージ変数", cls="bx-mu")
    f.box(214, 64, 100, 122, "スタック", cls="bx")
    f.box(324, 64, 100, 122, "スタック", cls="bx")
    f.box(434, 64, 60, 122, "…", cls="bx")
    f.box(518, 64, 202, 122, "ヒープ", cls="bx-go")
    f.text(264, 174, "G1", "mono", "middle")
    f.text(374, 174, "G2", "mono", "middle")
    f.text(619, 174, "GCが管理する", "", "middle")
    return f


@fig("size-class")
def _():
    f = Fig("size-class", 760, 250, "ヒープは大きさごとの棚に分かれている。確保は、合う大きさの棚から空きを1つ取るだけで済む")
    f.text(20, 34, "8バイトの棚", "b")
    f.cells(150, 14, 34, 32, ["", "", "", "", "", "", "", "", "", "", "", ""], cls="bx")
    f.text(20, 82, "16バイトの棚", "b")
    f.cells(150, 62, 51, 32, ["", "", "", "", "", "", "", ""], cls="bx")
    f.text(20, 130, "32バイトの棚", "b")
    f.cells(150, 110, 68, 32, ["", "", "", "", "", ""], cls="bx")
    f.rect(150, 14, 34, 32, "bx-wa")
    f.rect(184, 14, 34, 32, "bx-wa")
    f.rect(150, 62, 51, 32, "bx-wa")
    f.rect(150, 110, 68, 32, "bx-wa")
    f.rect(218, 110, 68, 32, "bx-wa")
    f.rect(286, 110, 68, 32, "bx-wa")
    f.text(578, 34, "使用中は黄色", "sm")
    f.text(20, 186, "24バイトのstructを確保する", "b")
    f.arrow([(240, 180), (300, 180)], "ln-go")
    f.text(312, 186, "32バイトの棚の空きを1つ使う", "b")
    f.text(20, 226, "棚はPごとに手元に持っているので、ふつうは鍵を取らずに確保できる")
    return f


@fig("tricolor")
def _():
    f = Fig("tricolor", 760, 236, "マークは、たどり終えた値、これからたどる値、まだ見つかっていない値の3つに分けて進む")
    f.text(20, 30, "途中", "b")
    f.box(20, 44, 70, 40, "根", cls="bx-mu")
    f.box(140, 44, 60, 40, "A", cls="bx-dk", tcls="mono b w")
    f.box(250, 44, 60, 40, "B", cls="bx-wa", tcls="mono b")
    f.box(360, 44, 60, 40, "C", tcls="mono b")
    f.box(250, 110, 60, 40, "D", tcls="mono b")
    f.arrow([(90, 64), (138, 64)], "ln-go")
    f.arrow([(200, 64), (248, 64)], "ln-go")
    f.arrow([(310, 64), (358, 64)], "ln")
    f.text(20, 136, "Dは誰からも指されていない")
    f.box(480, 44, 40, 30, "", cls="bx-dk")
    f.text(532, 64, "たどり終えた")
    f.box(480, 84, 40, 30, "", cls="bx-wa")
    f.text(532, 104, "これからたどる")
    f.box(480, 124, 40, 30, "", cls="bx")
    f.text(532, 144, "まだ見つかっていない")
    f.text(20, 196, "「これからたどる」がなくなったらマーク終了。", "b")
    f.text(20, 220, "「まだ見つかっていない」のまま残ったDが、回収される。", "b")
    return f


@fig("gc-cycle")
def _():
    f = Fig("gc-cycle", 760, 208, "GCの1周。プログラム全体が止まるのは、マークの前後のごく短い時間だけ")
    f.text(20, 34, "プログラム", "b")
    f.text(20, 110, "GC", "b")
    f.box(120, 14, 200, 34, "動いている", cls="bx")
    f.box(328, 14, 222, 34, "動いている（GCと同時）", cls="bx")
    f.box(558, 14, 182, 34, "動いている", cls="bx")
    f.box(120, 90, 200, 34, "休み", cls="bx-mu")
    f.box(328, 90, 222, 34, "マーク", cls="bx-go")
    f.box(558, 90, 182, 34, "スイープ", cls="bx-wa")
    f.line(324, 8, 324, 150, "ln-go")
    f.line(554, 8, 554, 150, "ln-go")
    f.text(324, 172, "全体を止める", "b", "middle")
    f.text(554, 172, "全体を止める", "b", "middle")
    f.text(324, 194, "準備", "", "middle")
    f.text(554, 194, "マークの締め", "", "middle")
    return f


@fig("heap-target")
def _():
    f = Fig("heap-target", 760, 224, "次のGCが始まるヒープの大きさは、生き残った量とGOGCで決まる。メモリ上限に近づくと、上限が優先される")
    f.text(20, 40, "GOGC=100", "mono b")
    f.box(130, 18, 150, 36, "生き残り 50MB", cls="bx-go")
    f.box(280, 18, 150, 36, "新しく使える 50MB", cls="bx")
    f.text(442, 42, "目安は100MB", "b")
    f.text(20, 98, "GOGC=200", "mono b")
    f.box(130, 76, 150, 36, "生き残り 50MB", cls="bx-go")
    f.box(280, 76, 300, 36, "新しく使える 100MB", cls="bx")
    f.text(592, 100, "目安は150MB", "b")
    f.text(20, 156, "上限80MiB", "b")
    f.box(130, 134, 150, 36, "生き残り 50MB", cls="bx-go")
    f.box(280, 134, 90, 36, "30MB", cls="bx-wa")
    f.line(370, 124, 370, 180, "ln-go")
    f.text(382, 158, "上限で打ち切る。GCの回数が増える", "b")
    f.text(20, 208, "新しく使える量 ＝（生き残り ＋ 根）× GOGC ÷ 100")
    return f


@fig("ptr-scan")
def _():
    f = Fig("ptr-scan", 760, 226, "GCは、ポインタを含まない領域の中身を見ない。ポインタのsliceは、要素の数だけたどる先がある")
    f.rect(20, 16, 350, 194, "bx-bg")
    f.text(36, 44, "[]Item", "mono b")
    f.cells(40, 64, 62, 44, ["Item", "Item", "Item", "Item", "…"], cls="bx-go", tcls="mono")
    f.text(36, 150, "ひとかたまり。ポインタを含まない")
    f.text(36, 180, "GCは印を付けるだけで、中を見ない", "b")
    f.rect(390, 16, 350, 194, "bx-bg")
    f.text(406, 44, "[]*Item", "mono b")
    f.cells(410, 64, 62, 34, ["", "", "", "", "…"], cls="bx-go")
    for i in range(4):
        x = 410 + 62 * i
        f.box(x + 6, 124, 50, 30, "Item", cls="bx", tcls="mono sm")
        f.arrow([(x + 31, 90), (x + 31, 122)], "ln")
    f.text(406, 190, "GCは、要素を1つずつたどる", "b")
    return f


@fig("pool-cycle")
def _():
    f = Fig("pool-cycle", 760, 170, "sync.Poolは、使い終わった値を預かり、次に必要な呼び出しへ渡す")
    f.box(40, 56, 170, 48, "リクエストの処理", cls="bx-go")
    f.box(550, 56, 170, 48, "pool", cls="bx-wa", tcls="mono b")
    f.arrow([(548, 68), (212, 68)], "ln-go")
    f.arrow([(212, 92), (548, 92)], "ln-go")
    f.text(380, 52, "Get：あれば使い回し、なければ新しく作る", "", "middle")
    f.text(380, 124, "Put：使い終わったら戻す", "", "middle")
    f.text(380, 158, "poolの中身は、GCのときに捨てられることがある", "b", "middle")
    return f


# ======================================================================
# 第9章
# ======================================================================
@fig("http-flow")
def _():
    f = Fig("http-flow", 760, 150, "リクエストは、Serverが受け、ServeMuxがメソッドとパスで振り分け、Handlerが応答を書く")
    f.box(20, 46, 110, 48, "クライアント")
    f.box(190, 46, 130, 48, "http.Server", cls="bx-go", tcls="mono b")
    f.box(380, 46, 130, 48, "ServeMux", cls="bx-wa", tcls="mono b")
    f.box(570, 46, 170, 48, "Handler", cls="bx-go", tcls="mono b")
    f.arrow([(130, 70), (188, 70)], "ln-go")
    f.arrow([(320, 70), (378, 70)], "ln-go")
    f.arrow([(510, 70), (568, 70)], "ln-go")
    f.text(255, 122, "接続を受ける", "", "middle")
    f.text(445, 122, "振り分ける", "", "middle")
    f.text(655, 122, "応答を書く", "", "middle")
    return f


@fig("middleware-onion")
def _():
    f = Fig("middleware-onion", 760, 226, "ミドルウェアは、Handlerを包むHandler。リクエストは外側から内側へ、応答は内側から外側へ通る")
    f.rect(120, 16, 520, 194, "bx")
    f.text(136, 42, "logging", "mono b")
    f.rect(190, 56, 380, 136, "bx-go")
    f.text(206, 82, "recovering", "mono b")
    f.box(270, 100, 220, 70, "mux（本来の処理）", cls="bx-wa")
    f.arrow([(20, 118), (268, 118)], "ln-go")
    f.arrow([(268, 152), (20, 152)], "ln-go", dash=True)
    f.text(24, 106, "リクエスト", "b")
    f.text(24, 176, "応答", "b")
    return f


@fig("server-goroutines")
def _():
    f = Fig("server-goroutines", 760, 222, "net/httpのサーバーは、接続ごとにgoroutineを1つ起動する。Handlerは、そのgoroutineの中で呼ばれる")
    f.box(20, 86, 150, 48, "接続を待つループ", cls="bx-go")
    for i, y in enumerate((20, 86, 152)):
        f.box(300, y, 200, 48, f"接続{i+1}のgoroutine")
        f.box(560, y, 180, 48, "Handlerを呼ぶ", cls="bx-wa")
        f.arrow([(170, 110), (298, y + 24)], "ln")
        f.arrow([(500, y + 24), (558, y + 24)], "ln-go")
    f.text(180, 60, "go", "mono b")
    return f


@fig("json-map")
def _():
    f = Fig("json-map", 760, 206, "encoding/jsonは、structのタグを見て、フィールドとJSONのキーを対応させる")
    f.rect(20, 16, 330, 174, "bx-bg")
    f.text(36, 44, "Goのstruct", "b")
    f.box(40, 60, 290, 34, 'ID   int    `json:"id"`', tcls="mono")
    f.box(40, 100, 290, 34, 'Name string `json:"name"`', tcls="mono")
    f.box(40, 140, 290, 34, 'Age  int    `json:"age"`', tcls="mono")
    f.rect(430, 16, 310, 174, "bx-bg")
    f.text(446, 44, "JSON", "b")
    f.box(450, 60, 270, 34, '"id": 1', cls="bx-wa", tcls="mono")
    f.box(450, 100, 270, 34, '"name": "alice"', cls="bx-wa", tcls="mono")
    f.box(450, 140, 270, 34, '"age": 30', cls="bx-wa", tcls="mono")
    for y in (77, 117, 157):
        f.arrow([(332, y), (448, y)], "ln-go")
        f.arrow([(448, y), (332, y)], "ln-go")
    return f


@fig("conn-reuse")
def _():
    f = Fig("conn-reuse", 760, 226, "Clientを使い回すと、接続も使い回される。毎回作ると、毎回つなぎ直す")
    f.rect(20, 16, 350, 194, "bx-bg")
    f.text(36, 44, "Clientを使い回す", "b")
    f.box(40, 64, 100, 108, "Client", cls="bx-go", tcls="mono b")
    f.box(260, 64, 90, 108, "サーバー")
    f.line(140, 118, 260, 118, "ln-go")
    f.text(200, 108, "接続1本", "b", "middle")
    f.text(36, 196, "2回目からは、つなぐ手間がない")
    f.rect(390, 16, 350, 194, "bx-bg")
    f.text(406, 44, "毎回Clientを作る", "b")
    f.box(630, 64, 90, 108, "サーバー")
    for i, y in enumerate((64, 102, 140)):
        f.box(410, y, 100, 32, "Client", tcls="mono")
        f.line(510, y + 16, 630, y + 16, "ln")
    f.text(406, 196, "リクエストのたびに、つなぎ直す")
    return f


@fig("db-pool")
def _():
    f = Fig("db-pool", 760, 226, "sql.DBは接続のプール。上限まで接続を開き、足りなければ空くまで待たせる")
    for i, y in enumerate((20, 62, 104, 146)):
        f.box(20, y, 120, 34, f"goroutine {i+1}", cls="bx" if i < 2 else "bx-mu")
    f.rect(240, 16, 260, 194, "bx-bg")
    f.text(256, 44, "sql.DB", "mono b")
    f.text(330, 44, "上限2")
    f.box(260, 62, 220, 38, "接続1", cls="bx-wa")
    f.box(260, 112, 220, 38, "接続2", cls="bx-wa")
    f.text(256, 190, "3つ目からは、空くまで待つ")
    f.box(600, 62, 140, 88, "DB", cls="bx-go")
    f.arrow([(140, 37), (258, 78)], "ln-go")
    f.arrow([(140, 79), (258, 128)], "ln-go")
    f.arrow([(140, 121), (238, 150)], "ln", dash=True)
    f.arrow([(140, 163), (238, 166)], "ln", dash=True)
    f.arrow([(480, 81), (598, 90)], "ln-go")
    f.arrow([(480, 131), (598, 122)], "ln-go")
    return f


@fig("tx-flow")
def _():
    f = Fig("tx-flow", 760, 190, "トランザクションの中の変更は、Commitするまで確定しない。途中で抜ければ、Rollbackですべて取り消される")
    f.box(20, 56, 110, 44, "BeginTx", cls="bx-go", tcls="mono b")
    f.box(180, 56, 120, 44, "引き落とす")
    f.box(350, 56, 120, 44, "残高を確かめる")
    f.box(520, 56, 100, 44, "入金する")
    f.box(670, 56, 70, 44, "Commit", cls="bx-go", tcls="mono b")
    for x1, x2 in ((130, 178), (300, 348), (470, 518), (620, 668)):
        f.arrow([(x1, 78), (x2, 78)], "ln-go")
    f.box(350, 136, 120, 40, "Rollback", cls="bx-wa", tcls="mono b")
    f.arrow([(410, 100), (410, 134)], "ln", dash=True)
    f.text(482, 162, "足りなければ、引き落としごと取り消す")
    f.text(705, 124, "確定", "b", "middle")
    return f


# ======================================================================
# 第10章
# ======================================================================
@fig("test-files")
def _():
    f = Fig("test-files", 760, 210, "テストは、対象と同じフォルダの_test.goに書く。go buildには含まれず、go testのときだけコンパイルされる")
    f.rect(20, 16, 300, 178, "bx-bg")
    f.text(36, 44, "amount/", "mono b")
    f.box(40, 62, 260, 40, "amount.go", tcls="mono")
    f.box(40, 114, 260, 40, "amount_test.go", cls="bx-wa", tcls="mono")
    f.box(430, 28, 130, 40, "go build", cls="bx-go", tcls="mono b")
    f.box(430, 128, 130, 40, "go test", cls="bx-go", tcls="mono b")
    f.box(620, 28, 120, 40, "実行ファイル")
    f.box(620, 128, 120, 40, "テストの結果")
    f.arrow([(300, 76), (428, 48)], "ln")
    f.arrow([(300, 88), (428, 142)], "ln")
    f.arrow([(300, 134), (428, 152)], "ln-go")
    f.arrow([(560, 48), (618, 48)], "ln-go")
    f.arrow([(560, 148), (618, 148)], "ln-go")
    return f


@fig("table-test")
def _():
    f = Fig("table-test", 760, 210, "テーブル駆動テストは、入力と期待値を表にし、1行ずつ同じ手順で確かめる")
    f.cells(20, 20, 150, 34, ["名前", "入力", "期待値"], cls="bx-dk", tcls="b w")
    f.cells(20, 54, 150, 34, ["数字だけ", '"1200"', "1200"], tcls="mono")
    f.cells(20, 88, 150, 34, ["カンマ入り", '"1,200"', "1200"], tcls="mono")
    f.cells(20, 122, 150, 34, ["空文字", '""', "エラー"], tcls="mono")
    f.box(560, 62, 180, 60, "t.Run(名前, 確かめる)", cls="bx-go", tcls="mono")
    for y in (71, 105, 139):
        f.arrow([(470, y), (558, 92)], "ln")
    f.text(20, 190, "ケースを足すときは、表に1行足すだけ", "b")
    return f


@fig("fake-swap")
def _():
    f = Fig("fake-swap", 760, 200, "依存をinterfaceで受け取っておくと、テストでは軽い代役に差し替えられる")
    f.box(20, 70, 150, 50, "Service", cls="bx-go", tcls="mono b")
    f.box(270, 70, 170, 50, "Store（interface）", cls="bx-wa")
    f.box(560, 20, 180, 50, "DBを使う実装")
    f.box(560, 120, 180, 50, "fakeStore（map）", cls="bx-go")
    f.arrow([(170, 95), (268, 95)], "ln-go")
    f.arrow([(440, 85), (558, 48)], "ln")
    f.arrow([(440, 105), (558, 142)], "ln-go")
    f.text(650, 92, "本番", "", "middle")
    f.text(650, 192, "テスト", "b", "middle")
    return f


@fig("bench-loop")
def _():
    f = Fig("bench-loop", 760, 170, "ベンチマークは、合計が1秒ほどになるまで回数を増やして繰り返し、1回あたりの時間を割り出す")
    f.box(20, 50, 110, 44, "N = 1", tcls="mono b")
    f.box(180, 50, 110, 44, "N = 100", tcls="mono b")
    f.box(340, 50, 130, 44, "N = 10000", tcls="mono b")
    f.box(520, 50, 220, 44, "N = 478927", cls="bx-go", tcls="mono b")
    for x1, x2 in ((130, 178), (290, 338), (470, 518)):
        f.arrow([(x1, 72), (x2, 72)], "ln-go")
    f.text(245, 30, "短すぎるので、回数を増やしてやり直す", "", "middle")
    f.text(630, 122, "合計が約1秒に届いた", "b", "middle")
    f.text(630, 148, "かかった時間 ÷ N ＝ ns/op", "", "middle")
    return f


@fig("pprof-flow")
def _():
    f = Fig("pprof-flow", 760, 150, "計測、原因の特定、修正、再計測の順に進める。推測で直さない")
    f.box(20, 46, 140, 50, "計測する", cls="bx-go")
    f.box(215, 46, 140, 50, "プロファイルを取る")
    f.box(410, 46, 140, 50, "重い場所を直す")
    f.box(605, 46, 135, 50, "もう一度測る", cls="bx-go")
    for x1, x2 in ((160, 213), (355, 408), (550, 603)):
        f.arrow([(x1, 71), (x2, 71)], "ln-go")
    f.text(90, 124, "ベンチマーク", "", "middle")
    f.text(285, 124, "どこが重いか", "", "middle")
    f.text(480, 124, "1か所ずつ", "", "middle")
    f.text(672, 124, "効いたか確かめる", "", "middle")
    return f


# ======================================================================
# 第11章
# ======================================================================
@fig("double-entry")
def _():
    f = Fig("double-entry", 760, 232, "1回の送金は、送り元の減少と送り先の増加の2行で記録する。2行の合計は必ず0になる")
    f.box(20, 20, 300, 44, "送金 tr-1：aliceからbobへ300", cls="bx-go")
    f.arrow([(170, 64), (170, 96)], "ln-go")
    f.cells(20, 98, 100, 34, ["送金", "口座", "増減"], cls="bx-dk", tcls="b w")
    f.cells(20, 132, 100, 34, ["tr-1", "alice", "-300"], tcls="mono")
    f.cells(20, 166, 100, 34, ["tr-1", "bob", "+300"], tcls="mono")
    f.text(170, 222, "2行の合計は0", "b", "middle")
    f.cells(440, 98, 150, 34, ["口座", "残高"], cls="bx-dk", tcls="b w")
    f.cells(440, 132, 150, 34, ["alice", "700"], tcls="mono")
    f.cells(440, 166, 150, 34, ["bob", "300"], tcls="mono")
    f.arrow([(322, 150), (438, 150)], "ln")
    f.text(590, 80, "残高は、その口座の増減の合計", "", "middle")
    f.text(590, 222, "全口座の残高の合計は変わらない", "b", "middle")
    return f


@fig("ledger-layers")
def _():
    f = Fig("ledger-layers", 760, 250, "パッケージの依存は、すべて中心のledgerへ向かう。ledgerは、HTTPもDBも知らない")
    f.box(300, 16, 160, 44, "cmd/ledgerd", tcls="mono b")
    f.box(40, 100, 160, 48, "httpapi", tcls="mono b")
    f.rect(280, 86, 200, 78, "bx-go")
    f.text(380, 112, "ledger", "mono b", "middle")
    f.text(380, 136, "Service、Store", "", "middle")
    f.text(380, 156, "Storeはinterface", "sm", "middle")
    f.box(560, 76, 160, 44, "memstore", cls="bx-wa", tcls="mono b")
    f.box(560, 132, 160, 44, "sqlstore", cls="bx-wa", tcls="mono b")
    f.arrow([(200, 124), (278, 124)], "ln-go")
    f.arrow([(560, 98), (482, 110)], "ln-go")
    f.arrow([(560, 154), (482, 142)], "ln-go")
    f.arrow([(320, 60), (150, 98)], "ln", dash=True)
    f.arrow([(380, 60), (380, 84)], "ln", dash=True)
    f.arrow([(440, 60), (620, 74)], "ln", dash=True)
    f.text(40, 172, "HTTPをServiceの呼び出しに直す")
    f.text(560, 198, "Storeを満たす実装")
    f.text(40, 232, "実線はimportの向き。mainだけが全部を知り、組み立てる", "b")
    return f


@fig("idempotency")
def _():
    f = Fig("idempotency", 760, 250, "応答が届かなかったクライアントは、同じキーでやり直す。サーバーは、処理済みのキーなら保存してある結果を返す")
    f.text(20, 30, "クライアント", "b")
    f.text(560, 30, "サーバー", "b")
    f.line(110, 44, 110, 236, "ln-mu")
    f.line(590, 44, 590, 236, "ln-mu")
    f.arrow([(112, 70), (588, 70)], "ln-go")
    f.text(350, 60, "送金を依頼（キー tr-1）", "", "middle")
    f.box(600, 54, 140, 34, "実行して記録", cls="bx-wa")
    f.arrow([(588, 112), (360, 112)], "ln", dash=True)
    f.text(240, 118, "応答が途中で失われた", "b", "middle")
    f.arrow([(112, 158), (588, 158)], "ln-go")
    f.text(350, 148, "同じ依頼をもう一度（キー tr-1）", "", "middle")
    f.box(600, 142, 140, 34, "処理済みと判定")
    f.arrow([(588, 204), (112, 204)], "ln-go")
    f.text(350, 194, "1回目の結果をそのまま返す", "", "middle")
    f.text(350, 236, "送金が実行されるのは1回だけ", "b", "middle")
    return f


@fig("atomic-steps")
def _():
    f = Fig("atomic-steps", 760, 196, "送金の4つの操作は、1つのトランザクションにまとめる。途中で失敗したら、それまでの操作もすべて取り消す")
    f.rect(20, 16, 720, 92, "bx-bg")
    f.text(36, 42, "InTx", "mono b")
    f.box(40, 54, 150, 40, "①送金を記録")
    f.box(215, 54, 150, 40, "②送り元を減らす")
    f.box(390, 54, 150, 40, "③送り先を増やす", cls="bx-wa")
    f.box(565, 54, 160, 40, "④増減を2行記録")
    for x1, x2 in ((190, 213), (365, 388), (540, 563)):
        f.arrow([(x1, 74), (x2, 74)], "ln-go")
    f.arrow([(465, 96), (465, 140)], "ln", dash=True)
    f.text(465, 162, "③で失敗（送り先がない）", "b", "middle")
    f.arrow([(380, 156), (130, 156), (130, 110)], "ln", dash=True)
    f.text(250, 184, "①と②も取り消す", "", "middle")
    return f


@fig("cond-update")
def _():
    f = Fig("cond-update", 760, 250, "残高の確認と更新を別々に行うと、あいだに別の送金が割り込む。1つの文にまとめると、割り込めない")
    f.rect(20, 16, 350, 218, "bx-bg")
    f.text(36, 44, "確認してから更新（2つの文）", "b")
    f.text(36, 74, "A", "mono b")
    f.text(36, 114, "B", "mono b")
    f.box(60, 56, 100, 32, "1000を読む", tcls="sm")
    f.box(120, 96, 100, 32, "1000を読む", tcls="sm")
    f.box(190, 56, 80, 32, "800引く", tcls="sm")
    f.box(250, 96, 80, 32, "800引く", cls="bx-wa", tcls="sm")
    f.text(36, 164, "どちらも「足りる」と判断する")
    f.text(36, 194, "残高は -600 になる", "b")
    f.rect(390, 16, 350, 218, "bx-bg")
    f.text(406, 44, "条件つきの更新（1つの文）", "b")
    f.text(406, 74, "A", "mono b")
    f.text(406, 114, "B", "mono b")
    f.box(430, 56, 190, 32, "800以上なら800引く", tcls="sm")
    f.box(540, 96, 190, 32, "800以上なら800引く", cls="bx-wa", tcls="sm")
    f.text(406, 164, "Bが見る残高は200。条件に合わない")
    f.text(406, 194, "Bは0行の更新。残高は200のまま", "b")
    return f


# ======================================================================
# 第12章
# ======================================================================
@fig("sliding-window")
def _():
    f = Fig("sliding-window", 760, 226, "窓の右端を1つずつ進め、条件が崩れたら左端を進める。どちらの端も、後ろには戻らない")
    chars = list("abcabcbb")
    f.text(20, 44, "右端がaに来た", "b")
    f.cells(200, 20, 50, 40, chars, tcls="mono b")
    f.rect(200, 20, 150, 40, "bx-go")
    f.rect(350, 20, 50, 40, "bx-wa")
    for x, ch in ((225, "a"), (275, "b"), (325, "c"), (375, "a")):
        f.text(x, 45, ch, "mono b", "middle")
    f.text(620, 44, "窓の中にaがある")
    f.text(20, 124, "左端を進める", "b")
    f.cells(200, 100, 50, 40, chars, tcls="mono b")
    f.rect(250, 100, 150, 40, "bx-go")
    for x, ch in ((275, "b"), (325, "c"), (375, "a")):
        f.text(x, 125, ch, "mono b", "middle")
    f.text(620, 124, "窓は bca、長さ3")
    f.text(275, 84, "left", "mono", "middle")
    f.text(375, 84, "right", "mono", "middle")
    f.text(20, 196, "left も right も、文字列を1回なぞるだけ。計算量は O(n)", "b")
    return f


@fig("linked-reverse")
def _():
    f = Fig("linked-reverse", 760, 206, "連結リストの反転は、矢印を1本ずつ逆向きにする。先のノードを見失わないよう、付け替える前に覚えておく")
    f.text(20, 46, "途中", "b")
    xs = [110, 250, 390, 530]
    for i, x in enumerate(xs):
        f.box(x, 22, 80, 40, str(i + 1), cls="bx-wa" if i == 2 else "bx", tcls="mono b")
    f.arrow([(250, 42), (192, 42)], "ln-go")
    f.arrow([(470, 42), (528, 42)], "ln")
    f.text(290, 92, "prev", "mono b", "middle")
    f.text(430, 92, "cur", "mono b", "middle")
    f.text(570, 92, "next", "mono b", "middle")
    f.text(20, 146, "①nextを覚える　②curの矢印をprevへ向ける　③prevとcurを1つ進める", "b")
    f.text(20, 180, "curがnilになったら終わり。prevが新しい先頭")
    return f


@fig("bfs-levels")
def _():
    f = Fig("bfs-levels", 760, 226, "幅優先は、キューを使って根に近い段から順に処理する。その段のノード数を先に数えておくと、段の切れ目がわかる")
    f.box(140, 16, 56, 40, "3", cls="bx-go", tcls="mono b")
    f.box(70, 90, 56, 40, "9", tcls="mono b")
    f.box(210, 90, 56, 40, "20", tcls="mono b")
    f.box(150, 164, 56, 40, "15", tcls="mono b")
    f.box(270, 164, 56, 40, "7", tcls="mono b")
    f.line(160, 56, 104, 90, "ln")
    f.line(176, 56, 232, 90, "ln")
    f.line(228, 130, 184, 164, "ln")
    f.line(248, 130, 292, 164, "ln")
    f.text(400, 42, "1段目", "b")
    f.cells(480, 18, 60, 36, ["3"], cls="bx-go", tcls="mono b")
    f.text(400, 116, "2段目", "b")
    f.cells(480, 92, 60, 36, ["9", "20"], tcls="mono b")
    f.text(400, 190, "3段目", "b")
    f.cells(480, 166, 60, 36, ["15", "7"], tcls="mono b")
    f.text(620, 116, "キューの中身")
    return f


@fig("binary-search")
def _():
    f = Fig("binary-search", 760, 220, "二分探索は、真ん中を見て、答えのない半分を捨てる。「loより左は条件を満たさない」を保ち続ける")
    vals = ["1", "3", "3", "5", "8"]
    f.text(20, 44, "4以上の最初の位置", "b")
    f.cells(240, 20, 70, 40, vals, tcls="mono b", idx=["0", "1", "2", "3", "4"])
    f.rect(380, 20, 70, 40, "bx-wa")
    f.text(415, 45, "3", "mono b", "middle")
    f.text(275, 100, "lo", "mono b", "middle")
    f.text(415, 100, "mid", "mono b", "middle")
    f.text(625, 100, "hi", "mono b", "middle")
    f.text(20, 146, "nums[mid] は3。4より小さいので、midとその左には答えがない", "")
    f.text(20, 176, "lo = mid + 1 として、右半分だけを調べる", "b")
    f.text(20, 206, "見る場所が毎回半分になる。計算量は O(log n)")
    return f


@fig("heap-array")
def _():
    f = Fig("heap-array", 760, 220, "ヒープは、親が子より小さい（または大きい）木を、1本のsliceで表したもの。先頭が常に最小になる")
    f.box(170, 14, 50, 38, "1", cls="bx-go", tcls="mono b")
    f.box(90, 84, 50, 38, "3", tcls="mono b")
    f.box(250, 84, 50, 38, "2", tcls="mono b")
    f.box(50, 154, 50, 38, "7", tcls="mono b")
    f.box(130, 154, 50, 38, "4", tcls="mono b")
    f.line(185, 52, 120, 84, "ln")
    f.line(205, 52, 270, 84, "ln")
    f.line(105, 122, 78, 154, "ln")
    f.line(125, 122, 152, 154, "ln")
    f.text(400, 30, "sliceでの並び", "b")
    f.cells(400, 60, 60, 40, ["1", "3", "2", "7", "4"], tcls="mono b", idx=["0", "1", "2", "3", "4"])
    f.rect(400, 60, 60, 40, "bx-go")
    f.text(430, 85, "1", "mono b", "middle")
    f.text(400, 150, "i番目の子は 2i+1 と 2i+2")
    f.text(400, 180, "入れるのも取り出すのも O(log n)", "b")
    return f


@fig("dp-table")
def _():
    f = Fig("dp-table", 760, 212, "動的計画法は、小さい問題の答えを表に書き、それを使って大きい問題を解く")
    f.text(20, 34, "硬貨は1、3、4。dp[x]はxを作る最小の枚数", "b")
    f.cells(110, 56, 70, 36, ["0", "1", "2", "3", "4", "5", "6"], cls="bx-dk", tcls="mono b w")
    f.cells(110, 92, 70, 36, ["0", "1", "2", "1", "1", "2", "2"], tcls="mono b")
    f.rect(530, 92, 70, 36, "bx-wa")
    f.rect(320, 92, 70, 36, "bx-go")
    f.text(565, 115, "2", "mono b", "middle")
    f.text(355, 115, "1", "mono b", "middle")
    f.text(40, 80, "x", "mono b")
    f.text(40, 116, "dp[x]", "mono b")
    f.arrow([(355, 128), (355, 156), (565, 156), (565, 130)], "ln-go")
    f.text(460, 178, "dp[6] = dp[3] + 1（3を作って、3を1枚足す）", "", "middle")
    f.text(20, 204, "dp[6]の候補は dp[5]+1、dp[3]+1、dp[2]+1。いちばん小さいものを選ぶ")
    return f


@fig("backtrack-alias")
def _():
    f = Fig("backtrack-alias", 760, 226, "pathをそのまま結果に入れると、どの結果も同じ配列を指す。あとからの書き換えが、入れたはずの結果を変える")
    f.rect(20, 16, 350, 194, "bx-bg")
    f.text(36, 44, "そのまま入れる", "b")
    f.box(40, 62, 90, 32, "out[0]", tcls="mono")
    f.box(40, 100, 90, 32, "out[1]", tcls="mono")
    f.box(40, 138, 90, 32, "path", cls="bx-go", tcls="mono b")
    f.cells(210, 100, 44, 34, ["4", "4", "4"], cls="bx-wa", tcls="mono b")
    f.arrow([(130, 78), (208, 108)], "ln")
    f.arrow([(130, 116), (208, 116)], "ln")
    f.arrow([(130, 154), (208, 124)], "ln-go")
    f.text(36, 196, "全部が、同じ配列を見ている")
    f.rect(390, 16, 350, 194, "bx-bg")
    f.text(406, 44, "写して入れる", "b")
    f.box(410, 62, 90, 32, "out[0]", tcls="mono")
    f.box(410, 100, 90, 32, "out[1]", tcls="mono")
    f.box(410, 138, 90, 32, "path", cls="bx-go", tcls="mono b")
    f.cells(580, 62, 44, 32, ["1", "2", "3"], tcls="mono b")
    f.cells(580, 100, 44, 32, ["1", "2", "4"], tcls="mono b")
    f.cells(580, 138, 44, 32, ["4", "4", "4"], cls="bx-wa", tcls="mono b")
    for y in (78, 116, 154):
        f.arrow([(500, y), (578, y)], "ln-go" if y == 154 else "ln")
    f.text(406, 196, "結果ごとに、別の配列を持つ")
    return f


@fig("lru-struct")
def _():
    f = Fig("lru-struct", 760, 206, "LRUキャッシュは、mapと双方向リストを組み合わせる。mapで探し、リストで使った順を保つ")
    f.text(20, 40, "map", "mono b")
    f.cells(90, 16, 70, 38, ["キー1", "キー3"], cls="bx")
    f.text(20, 136, "リスト", "b")
    f.box(90, 112, 130, 42, "1：100", cls="bx-go", tcls="mono b")
    f.box(290, 112, 130, 42, "3：300", tcls="mono b")
    f.arrow([(220, 126), (288, 126)], "ln")
    f.arrow([(288, 142), (220, 142)], "ln")
    f.arrow([(125, 54), (140, 110)], "ln-go")
    f.arrow([(195, 54), (340, 110)], "ln-go")
    f.text(155, 180, "先頭：最近使った", "", "middle")
    f.text(355, 180, "末尾：次に追い出す", "", "middle")
    f.text(480, 100, "探す：mapで O(1)")
    f.text(480, 130, "先頭へ移す：リストで O(1)")
    f.text(480, 160, "追い出す：末尾を外す O(1)")
    return f


# ======================================================================
# 第13章
# ======================================================================
@fig("learning-map")
def _():
    f = Fig("learning-map", 760, 230, "この教材の全体。前の段が、次の段の土台になっている")
    f.box(20, 20, 160, 80, "", cls="bx")
    f.text(100, 48, "書ける", "b", "middle")
    f.text(100, 72, "第1〜3章", "", "middle")
    f.text(100, 92, "文法とデータ構造", "sm", "middle")
    f.box(210, 20, 160, 80, "", cls="bx")
    f.text(290, 48, "設計できる", "b", "middle")
    f.text(290, 72, "第4〜6章", "", "middle")
    f.text(290, 92, "型、エラー、パッケージ", "sm", "middle")
    f.box(400, 20, 160, 80, "", cls="bx-go")
    f.text(480, 48, "中がわかる", "b", "middle")
    f.text(480, 72, "第7〜8章", "", "middle")
    f.text(480, 92, "並行処理とランタイム", "sm", "middle")
    f.box(590, 20, 150, 80, "", cls="bx")
    f.text(665, 48, "作れる", "b", "middle")
    f.text(665, 72, "第9〜11章", "", "middle")
    f.text(665, 92, "API、テスト、台帳", "sm", "middle")
    for x1, x2 in ((180, 208), (370, 398), (560, 588)):
        f.arrow([(x1, 60), (x2, 60)], "ln-go")
    f.box(210, 150, 350, 56, "", cls="bx-wa")
    f.text(385, 174, "面接で示す", "b", "middle")
    f.text(385, 196, "第12章のアルゴリズムと、この章の質問集", "", "middle")
    f.arrow([(290, 100), (330, 148)], "ln")
    f.arrow([(480, 100), (440, 148)], "ln")
    f.arrow([(665, 100), (665, 178), (562, 178)], "ln")
    return f
