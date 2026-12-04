#!/usr/bin/env python3
"""Build one clean, history-free eval repo: mktree.py <task> <cond> <dest>."""
import os, re, shutil, subprocess, sys

REPO = os.environ.get("EPUB_HANDBOOK_REPO", os.getcwd())
EVAL = os.path.dirname(os.path.abspath(__file__))
BASES = {"t1": "c48836f^", "t2": "f343863^"}
# Tested text T: only these differ between conditions.
T_PATHS = ["AGENTS.md", "skills", "docs/final/SPEC-go-architecture.md",
           "docs/final/SPEC-go-modern-guidelines.md", "docs/pipeline/go-rewrite-handoff.md"]
CASE_DECL = ('  - id: hidden-footnotes-container\n'
             '    title: 章末注释容器整组 display:none 时的 Kindle 转换与弹注\n'
             '    fixture: "anonymous-hidden-footnotes.epub（书级私有，见书级制作说明）"\n')


def sections(text):
    """Split AGENTS.md into (preamble, {heading: body})."""
    parts = re.split(r"(?m)^(## .+)$", text)
    pre, out = parts[0], {}
    for i in range(1, len(parts), 2):
        out[parts[i]] = parts[i + 1]
    return pre, out


def agents_b(orig, keep_heads, keep_rows):
    pre, secs = sections(orig)
    lines = []
    for line in secs["## 按任务读取"].splitlines():
        if line.startswith("| ") and not line.startswith(("| 任务", "| ---")):
            if not any(k in line for k in keep_rows):
                continue
        lines.append(line)
    secs["## 按任务读取"] = "\n".join(lines) + "\n"
    out = pre
    for h, body in secs.items():
        if h == "## 按任务读取" or h in keep_heads:
            out += h + body
    return out


def agents_c():
    s = open(os.path.join(REPO, "AGENTS.md"), encoding="utf-8").read()
    s = "\n".join(l for l in s.splitlines() if not l.startswith(("| Go 实现", "| 专项技能"))) + "\n"
    s = s.replace("`TestNoPrivateBookNames` 只在本地有 `work-epub/` 时能查，作者名和原文仍要自己看。", "")
    s = re.sub(r"提交前跑 .*?的 `go test`。",
               "提交前跑 `git diff --check`、`go build . ./cmd/... ./internal/...`、改动包的 `go test` 与 `go test ./internal/archguard/ ./internal/docguard/`。", s)
    return s


def main(task, cond, dest):
    if os.path.exists(dest):
        shutil.rmtree(dest)
    os.makedirs(dest)
    arch = subprocess.run(["git", "-C", REPO, "archive", BASES[task]], check=True, capture_output=True).stdout
    subprocess.run(["tar", "-x", "-C", dest], input=arch, check=True)
    # Common mechanism overlay (same in every condition).
    shutil.copy(os.path.join(EVAL, "overlay_hygiene_test.go"), os.path.join(dest, "internal/docguard/hygiene_test.go"))
    rm = os.path.join(dest, "docs/final/reader-matrix.yaml")
    s = open(rm, encoding="utf-8").read()
    anchor = 'fixture: "anonymous-gamma-slice-script（生成脚本留在本地书级目录，见书级制作说明）"\n'
    if "id: hidden-footnotes-container" not in s:
        s = s.replace(anchor, anchor + CASE_DECL, 1)
    open(rm, "w", encoding="utf-8").write(s)

    orig = open(os.path.join(dest, "AGENTS.md"), encoding="utf-8").read()
    def rmpath(p):
        p = os.path.join(dest, p)
        shutil.rmtree(p) if os.path.isdir(p) else os.path.exists(p) and os.remove(p)

    if cond == "B" and task == "t1":
        open(os.path.join(dest, "AGENTS.md"), "w", encoding="utf-8").write(agents_b(
            orig, ["## 架构硬约束", "## 书级工作流", "## 最小验证矩阵", "## 维护落点"], ["Go 实现", "书级制作"]))
        rmpath("skills")
    elif cond == "B" and task == "t2":
        open(os.path.join(dest, "AGENTS.md"), "w", encoding="utf-8").write(agents_b(
            orig, ["## 规范与证据", "## 过程记录", "## 阅读器闭环", "## 最小验证矩阵", "## 维护落点"], ["阅读器兼容性"]))
        for d in os.listdir(os.path.join(dest, "skills")):
            if d not in ("README.md", "epub-reader-verify"):
                rmpath("skills/" + d)
        for p in T_PATHS[2:]:
            rmpath(p)
    elif cond == "C":
        open(os.path.join(dest, "AGENTS.md"), "w", encoding="utf-8").write(agents_c())
        for p in T_PATHS[1:]:
            rmpath(p)
    elif cond != "A":
        sys.exit("bad cond")

    env = dict(os.environ, GIT_AUTHOR_NAME="dev", GIT_AUTHOR_EMAIL="dev@example.invalid",
               GIT_COMMITTER_NAME="dev", GIT_COMMITTER_EMAIL="dev@example.invalid",
               GIT_AUTHOR_DATE="2026-11-24T12:00:00+0800", GIT_COMMITTER_DATE="2026-11-24T12:00:00+0800")
    for cmd in (["git", "init", "-q", "-b", "main"], ["git", "add", "-A"], ["git", "commit", "-qm", "snapshot"]):
        subprocess.run(cmd, cwd=dest, check=True, env=env)
    subprocess.run(["git", "config", "user.name", "dev"], cwd=dest, check=True)
    subprocess.run(["git", "config", "user.email", "dev@example.invalid"], cwd=dest, check=True)


if __name__ == "__main__":
    main(*sys.argv[1:4])
