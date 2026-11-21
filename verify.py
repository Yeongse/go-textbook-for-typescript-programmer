#!/usr/bin/env python3
"""コード例をすべて実行し、結果を examples/_out/ に保存する。失敗が1つでもあれば終了コード1。

ファイル名の規則：
  x.go          gofmt済み・go vet通過・正常終了を確認し、標準出力を保存
  x_err.go      コンパイルエラーになることを確認し、エラーを保存
  x_vet.go      go vet が指摘することを確認し、指摘を保存
  x_panic.go    panic することを確認し、出力とpanicの先頭を保存
  x_raw.go      gofmt をかけた結果を保存（整形前の見本）
  x.ts          tsc --strict で型検査し、node で実行して標準出力を保存
  x.term        1行目 `#cwd <dir>`、以降のコマンドを順に実行して記録
  go.mod のあるディレクトリは .term から実行する（単体実行の対象外）
"""
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent
EX = ROOT / "examples"
OUT = EX / "_out"
WORK = Path("/tmp/gobook")
ENV = dict(os.environ, GOTOOLCHAIN="local", GOFLAGS="-mod=mod", GOPROXY="off", GOTELEMETRY="off", NO_COLOR="1")
fails = []


def sh(cmd, cwd, shell=False):
    r = subprocess.run(cmd, cwd=cwd, env=ENV, capture_output=True, text=True, shell=shell, timeout=180)
    return r.returncode, r.stdout, r.stderr


def save(rel, text):
    p = OUT / (str(rel) + ".out")
    p.parent.mkdir(parents=True, exist_ok=True)
    p.write_text(text.rstrip("\n") + "\n", encoding="utf-8")


def clean_err(s):
    lines = [ln for ln in s.splitlines() if not ln.startswith("# ") and not ln.startswith("exit status")]
    return "\n".join(lines)


def check(cond, rel, msg, detail=""):
    if not cond:
        fails.append(f"{rel}: {msg}\n{detail}")


def in_module(p):
    d = p.parent
    while d != EX and d != d.parent:
        if (d / "go.mod").exists():
            return True
        d = d.parent
    return False


def run_go(p):
    rel = p.relative_to(EX)
    stem, cwd, name = p.stem, p.parent, p.name
    if stem.endswith("_raw"):
        rc, out, err = sh(["gofmt", name], cwd)
        check(rc == 0, rel, "gofmt が失敗", err)
        save(rel, out)
        return
    rc, out, err = sh(["gofmt", "-l", name], cwd)
    check(out.strip() == "", rel, "gofmt されていない")
    if stem.endswith("_err"):
        rc, out, err = sh(["go", "run", name], cwd)
        check(rc != 0, rel, "コンパイルエラーになるはずが成功した")
        save(rel, clean_err(err))
    elif stem.endswith("_vet"):
        rc, out, err = sh(["go", "vet", name], cwd)
        check(rc != 0, rel, "go vet が指摘するはずが何も出なかった")
        save(rel, clean_err(err))
    elif stem.endswith("_panic"):
        rc, out, err = sh(["go", "run", name], cwd)
        check(rc != 0 and ("panic:" in err or "fatal error:" in err), rel, "panic するはずがしなかった", err)
        head = err.split("\n\n")[0]
        save(rel, (out + head).rstrip("\n") + "\n（以下、スタックトレースが続く）")
    else:
        rc, out, err = sh(["go", "vet", name], cwd)
        check(rc == 0, rel, "go vet の指摘あり", err)
        rc, out, err = sh(["go", "run", name], cwd)
        check(rc == 0, rel, "実行に失敗", err)
        save(rel, out)


def run_ts(p):
    rel = p.relative_to(EX)
    rc, out, err = sh(["tsc", "--noEmit", "--strict", "--target", "es2022", "--lib", "es2022,dom",
                       "--moduleDetection", "force", p.name], p.parent)
    check(rc == 0, rel, "tsc の型エラー", out + err)
    rc, out, err = sh(["node", p.name], p.parent)
    check(rc == 0, rel, "node で実行に失敗", err)
    save(rel, out)


def run_term(p):
    rel = p.relative_to(EX)
    lines = p.read_text(encoding="utf-8").splitlines()
    assert lines[0].startswith("#cwd "), rel
    src = EX / lines[0][5:].strip()
    work = WORK / src.name
    if work.exists():
        shutil.rmtree(work)
    shutil.copytree(src, work)
    rec = []
    for cmd in lines[1:]:
        if not cmd.strip():
            continue
        expect_fail = cmd.startswith("!")
        cmd = cmd.lstrip("!")
        rc, out, err = sh(cmd, work, shell=True)
        check((rc != 0) == expect_fail, rel, f"コマンドの成否が想定と違う: {cmd}", out + err)
        text = (out + err).rstrip("\n").replace(str(WORK), "~/gobook")
        text = "\n".join(ln for ln in text.splitlines() if not ln.startswith("exit status"))
        rec.append(f"$ {cmd}" + ("\n" + text if text else ""))
    save(rel, "\n".join(rec))


def main():
    only = sys.argv[1] if len(sys.argv) > 1 else ""
    if OUT.exists() and not only:
        shutil.rmtree(OUT)
    n = 0
    for p in sorted(EX.rglob("*")):
        if OUT in p.parents or not p.is_file() or only not in str(p):
            continue
        if p.suffix == ".go" and not in_module(p):
            run_go(p)
        elif p.suffix == ".ts" and not in_module(p):
            run_ts(p)
        elif p.suffix == ".term":
            run_term(p)
        else:
            continue
        n += 1
    print(f"{n} 件を実行、失敗 {len(fails)} 件")
    for f in fails:
        print("NG", f)
    sys.exit(1 if fails else 0)


if __name__ == "__main__":
    main()
