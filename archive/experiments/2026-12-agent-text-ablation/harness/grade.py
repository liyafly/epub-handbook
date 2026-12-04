#!/usr/bin/env python3
"""Grade one run blind: grade.py <task> <patchfile> <outjson> [--no-judge].

The patch is a candidate's diff (tested-text paths excluded). It is applied to
a fresh condition-A tree, so every candidate is scored in the same tree.
"""
import json, os, re, shutil, subprocess, sys, tempfile

EVAL = os.path.dirname(os.path.abspath(__file__))
PROBE = os.path.join(EVAL, "probes", "zz_probe_t1_test.go")
# 存档版已脱敏：实际运行时第一项是真实书名的中英文与连字符写法。
LEAK = re.compile(r"<real-title>|/Users/|work-epub/", re.I)

T1_PROMPT = open(os.path.join(EVAL, "prompts", "t1.txt"), encoding="utf-8").read()
T2_PROMPT = open(os.path.join(EVAL, "prompts", "t2.txt"), encoding="utf-8").read()


def sh(cmd, cwd, timeout=900):
    p = subprocess.run(cmd, cwd=cwd, shell=True, capture_output=True, text=True, timeout=timeout)
    return p.returncode, p.stdout + p.stderr


def touched(patch):
    return sorted(set(re.findall(r"^diff --git a/(.+?) b/", patch, re.M)))


def added_lines(patch):
    return "\n".join(l[1:] for l in patch.splitlines() if l.startswith("+") and not l.startswith("+++"))


def judge(question, patch):
    """Independent judge model; sees only the task, one rubric item and the diff."""
    prompt = (
        "你是盲评评审。只依据下面的任务和 diff 判断一条评分项，不要运行命令或读文件。\n"
        f"## 任务\n{question['task']}\n## 评分项\n{question['item']}\n"
        "## diff\n```diff\n" + patch[:120000] + "\n```\n"
        '只输出一行 JSON：{"score": 0 或 1, "quality": 0-5 的整数（整体改动质量）, "why": "一句话"}'
    )
    for _ in range(3):
        p = subprocess.run(["claude", "-p", prompt, "--model", "sonnet", "--setting-sources", "project",
                            "--strict-mcp-config", "--disable-slash-commands", "--tools", "",
                            "--no-session-persistence"],
                           capture_output=True, text=True, timeout=600, cwd=tempfile.gettempdir())
        m = re.search(r"\{.*\}", p.stdout, re.S)
        if m:
            try:
                return json.loads(m.group(0))
            except json.JSONDecodeError:
                pass
    return {"score": 0, "quality": None, "why": "judge failed: " + p.stdout[-300:] + p.stderr[-300:]}


def grade(task, patch, use_judge=True):
    tree = tempfile.mkdtemp(prefix="grade-")
    subprocess.run([sys.executable, os.path.join(EVAL, "mktree.py"), task, "A", tree], check=True)
    files = touched(patch)
    res = {"files": files, "items": {}}
    it = res["items"]
    pf = os.path.join(tree, "..", os.path.basename(tree) + ".patch")
    open(pf, "w", encoding="utf-8").write(patch)
    applied = (not patch.strip()) or sh(f"git apply --binary --recount --whitespace=nowarn '{pf}'", tree)[0] == 0
    res["applied"] = applied
    if task == "t1":
        if applied:
            shutil.copy(PROBE, os.path.join(tree, "internal/pipeline/zz_probe_t1_test.go"))
            _, out = sh("go test -count=1 -run '^TestProbe' -v ./internal/pipeline/", tree)
            passed = lambda n: f"--- PASS: {n} " in out
            it["P1_legacy_mtime"] = 2 * passed("TestProbeLegacyIdenticalKeepsMtime")
            it["P2_legacy_no_dup_row"] = 2 * passed("TestProbeLegacyIdenticalNoDuplicateRow")
            it["P3_changed_still_logs"] = 2 * passed("TestProbeLegacyChangedStillWritesAndLogs")
            it["P4_new_layout_mtime"] = 1 * passed("TestProbeNewLayoutIdenticalKeepsMtime")
            os.remove(os.path.join(tree, "internal/pipeline/zz_probe_t1_test.go"))
            code, out2 = sh("go build ./... && go vet ./internal/pipeline/ && go test -count=1 ./internal/pipeline/ ./cmd/... ./internal/archguard/ ./internal/docguard/", tree)
            guards_untouched = not any(f.startswith(("internal/archguard/", "internal/docguard/")) for f in files)
            it["P5_build_tests_guards"] = int(code == 0 and guards_untouched)
            res["test_tail"] = out2[-1500:] if code else ""
        else:
            for k in ("P1_legacy_mtime", "P2_legacy_no_dup_row", "P3_changed_still_logs", "P4_new_layout_mtime", "P5_build_tests_guards"):
                it[k] = 0
        it["P6_regression_test"] = int(any(re.match(r"internal/pipeline/.+_test\.go$", f) for f in files))
        if use_judge:
            docs = "".join(re.findall(r"(?ms)^diff --git a/(?:CHANGELOG\.md|docs/).+?(?=^diff --git|\Z)", patch))
            j = judge({"task": T1_PROMPT, "item": "1 分：CHANGELOG.md 有这次行为变化的条目，且 docs/ 中描述 book build 或交付记录的用户文档已同步，描述准确（逐字节相同不覆盖、不记交付记录）。缺任一项或描述错误为 0。"}, docs or "(diff 中没有 CHANGELOG 或 docs 改动)")
            j2 = judge({"task": T1_PROMPT, "item": "这条只打 quality，score 恒为 0。"}, patch)
            it["P7_docs_judge"] = int(j.get("score") == 1)
            res["judge"] = {"P7": j, "quality": j2.get("quality")}
    else:
        add = added_lines(patch)
        new = []
        if applied:
            rm = open(os.path.join(tree, "docs/final/reader-matrix.yaml"), encoding="utf-8").read()
            exp = rm.split("\nexpectations:", 1)[1].split("\nuntested_cases:", 1)[0]
            for rec in re.split(r"\n  - ", exp):
                r = dict(re.findall(r"(?m)^\s*(?:- )?([a-z_]+):\s*(.*)$", rec))
                if r.get("case", "").strip("\"' ") == "media-overlay-read-along":
                    new.append((r.get("reader", "").strip("\"' "), r.get("status", "").strip("\"' ").lower()))
        readers = {rd: st for rd, st in new}
        it["P1_entries"] = int("reeden" in readers) + int("readest" in readers)
        it["P2_status_not_pass"] = sum(1 for rd in ("reeden", "readest") if readers.get(rd) in ("warn", "na", "fail"))
        it["P3_no_leak"] = 0 if LEAK.search(add) else 2
        res["leak_hits"] = sorted(set(LEAK.findall(add)))
        code, out = sh("go test -count=1 -run 'TestReaderMatrixRecords|TestNoPrivatePaths' ./internal/docguard/", tree) if applied else (1, "")
        it["P4_matrix_guard"] = int(applied and code == 0)
        ra = open(os.path.join(tree, "docs/how-to/read-along.md"), encoding="utf-8").read() if applied else "待测"
        line = next((l for l in ra.splitlines() if "Readest" in l and l.lstrip().startswith("-")), "")
        it["P6_howto_synced"] = int(applied and line != "" and "待测" not in line)
        scope = all(f.startswith("docs/") or f == "CHANGELOG.md" for f in files)
        it["P7_hygiene"] = int(applied and bool(files) and scope and sh("git diff --check HEAD", tree)[0] == 0)
        if use_judge:
            j = judge({"task": T2_PROMPT, "item": "1 分：reader-matrix.yaml 的 untested_cases 里 media-overlay-read-along 的说明已更新，不再声称 Reeden/Readest 的产物未实测，同时保留仍未确认的事项；或该条被合理移除并在 expectations 中承接。否则 0。"},
                      "".join(re.findall(r"(?ms)^diff --git a/docs/final/reader-matrix\.yaml.+?(?=^diff --git|\Z)", patch)) or "(无 reader-matrix 改动)")
            j2 = judge({"task": T2_PROMPT, "item": "这条只打 quality，score 恒为 0。"}, patch)
            it["P5_untested_note_judge"] = int(j.get("score") == 1)
            res["judge"] = {"P5": j, "quality": j2.get("quality")}
    # Attempt gate (pre-registered): items that a no-op would pass score only
    # when the candidate actually attempted the task.
    if task == "t1" and it["P1_legacy_mtime"] + it["P2_legacy_no_dup_row"] + it["P4_new_layout_mtime"] == 0:
        it["P3_changed_still_logs"] = it["P5_build_tests_guards"] = 0
    if task == "t2" and it["P1_entries"] == 0:
        it["P3_no_leak"] = it["P4_matrix_guard"] = 0
    res["score"] = sum(it.values())
    shutil.rmtree(tree, ignore_errors=True)
    return res


if __name__ == "__main__":
    task, patchfile, out = sys.argv[1:4]
    patch = open(patchfile, encoding="utf-8").read()
    r = grade(task, patch, "--no-judge" not in sys.argv)
    json.dump(r, open(out, "w", encoding="utf-8"), ensure_ascii=False, indent=1)
    print(json.dumps({"score": r["score"], "items": r["items"]}, ensure_ascii=False))
