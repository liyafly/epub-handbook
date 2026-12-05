"""On-disk cache for the deterministic part of a subset job.

A cached entry holds the subset font bytes and the results of the checks that
depend only on (master font bytes, required code points, variation, target,
epub-font and fontTools versions): make_subset warnings, verify() checks and
the not-in-master list. Checks that read the book's text harvest are never
cached; the caller reruns them every time.

EPUB_FONT_CACHE=<dir> picks the directory; EPUB_FONT_CACHE=off disables it.
Default: the platform user cache directory. Any read or write problem falls
back to a normal (uncached) run.
"""

from __future__ import annotations

import hashlib
import json
import os
import sys
import tempfile
from pathlib import Path

SCHEMA = 1
MAX_ENTRIES = 64


def cache_dir() -> Path | None:
    value = os.environ.get("EPUB_FONT_CACHE")
    if value is not None:
        if value.strip().lower() in {"", "off", "0", "false", "no"}:
            return None
        return Path(value)
    home = Path.home()
    if sys.platform == "darwin":
        return home / "Library" / "Caches" / "epub-font"
    if os.name == "nt":
        base = os.environ.get("LOCALAPPDATA")
        return Path(base) / "epub-font" / "Cache" if base else None
    base = os.environ.get("XDG_CACHE_HOME")
    return (Path(base) if base else home / ".cache") / "epub-font"


def key(parts: dict) -> str:
    blob = json.dumps({"schema": SCHEMA, **parts}, sort_keys=True, ensure_ascii=True, separators=(",", ":"))
    return hashlib.sha256(blob.encode("ascii")).hexdigest()


def codepoints_digest(codepoints) -> str:
    return hashlib.sha256(",".join(map(str, sorted(codepoints))).encode("ascii")).hexdigest()


def load(k: str) -> tuple[bytes, dict] | None:
    root = cache_dir()
    if root is None:
        return None
    meta_path, font_path = root / f"{k}.json", root / f"{k}.font"
    try:
        meta = json.loads(meta_path.read_text(encoding="utf-8"))
        data = font_path.read_bytes()
        if meta.get("schema") != SCHEMA or hashlib.sha256(data).hexdigest() != meta.get("sha256"):
            return None
        os.utime(meta_path)
        return data, meta
    except (OSError, ValueError):
        return None


def store(k: str, data: bytes, meta: dict) -> None:
    root = cache_dir()
    if root is None:
        return
    try:
        root.mkdir(parents=True, exist_ok=True)
        record = {**meta, "schema": SCHEMA, "sha256": hashlib.sha256(data).hexdigest()}
        _atomic_write(root / f"{k}.font", data)
        _atomic_write(root / f"{k}.json", json.dumps(record, ensure_ascii=False, sort_keys=True).encode("utf-8"))
        _prune(root)
    except (OSError, TypeError, ValueError):
        pass


def _atomic_write(path: Path, data: bytes) -> None:
    fd, tmp = tempfile.mkstemp(dir=path.parent, prefix=".tmp-")
    try:
        with os.fdopen(fd, "wb") as handle:
            handle.write(data)
        os.replace(tmp, path)
    except BaseException:
        Path(tmp).unlink(missing_ok=True)
        raise


def _prune(root: Path) -> None:
    metas = sorted(root.glob("*.json"), key=lambda p: p.stat().st_mtime, reverse=True)
    for old in metas[MAX_ENTRIES:]:
        old.unlink(missing_ok=True)
        old.with_suffix(".font").unlink(missing_ok=True)
