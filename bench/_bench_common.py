"""Shared workspace bootstrap, CBC library path, and provenance helpers for bench scripts.

All scripts in `bench/` set `sys.dont_write_bytecode = True` before importing this module
so execution never leaves `__pycache__` directories in the working tree.
"""

from __future__ import annotations

import glob
import hashlib
import importlib.metadata
import os
import platform
import shutil
import subprocess
import sys
from datetime import UTC, datetime
from typing import Any

GOBLIN_ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
REPO_ROOT = os.path.abspath(os.path.join(GOBLIN_ROOT, ".."))
CBC_DIST_DIR = os.path.join(GOBLIN_ROOT, "third_party", "Cbc", "dist")


def bootstrap_venv(*, include_pulp: bool = False) -> None:
    """Add the sibling PuLP virtualenv site-packages (and optional vendored PuLP) to sys.path."""
    pattern = os.path.join(
        REPO_ROOT, "pulp", ".venv", "lib", "python*", "site-packages"
    )
    for cand_site in sorted(glob.glob(pattern)):
        if cand_site not in sys.path:
            sys.path.insert(0, cand_site)
    if include_pulp:
        vendored_pulp = os.path.join(REPO_ROOT, "pulp")
        if (
            os.path.isdir(os.path.join(vendored_pulp, "pulp"))
            and vendored_pulp not in sys.path
        ):
            sys.path.insert(0, vendored_pulp)


def prepend_cbc_lib_dir() -> None:
    """Prepend the vendored CBC shared library directory to LD_LIBRARY_PATH when present."""
    cbc_lib_dir = os.path.join(CBC_DIST_DIR, "lib")
    if os.path.isdir(cbc_lib_dir):
        ld = os.environ.get("LD_LIBRARY_PATH", "")
        if cbc_lib_dir not in ld.split(":"):
            os.environ["LD_LIBRARY_PATH"] = f"{cbc_lib_dir}:{ld}" if ld else cbc_lib_dir


def cpu_affinity() -> str:
    """Return the CPUs allowed for the current process compressed into range notation."""
    if not hasattr(os, "sched_getaffinity"):
        return "unknown"
    cpus = sorted(os.sched_getaffinity(0))
    ranges: list[str] = []
    start = prev = cpus[0]
    for cpu in [*cpus[1:], -1]:
        if cpu != prev + 1:
            ranges.append(str(start) if start == prev else f"{start}-{prev}")
            start = cpu
        prev = cpu
    return ",".join(ranges)


def repo_provenance() -> dict[str, Any]:
    """Collect git revision, dirty status, source fingerprint, kernel release, and UTC timestamp."""
    git_commit = "unknown"
    git_dirty = True
    try:
        git_commit = subprocess.check_output(
            ["git", "rev-parse", "HEAD"], cwd=GOBLIN_ROOT, text=True, timeout=5
        ).strip()
        status = subprocess.check_output(
            ["git", "status", "--porcelain", "--", ".", ":(exclude)bench/results"],
            cwd=GOBLIN_ROOT,
            text=True,
            timeout=5,
        ).strip()
        git_dirty = len(status) > 0
    except (OSError, subprocess.SubprocessError):
        pass

    fingerprint = subprocess.check_output(
        ["go", "run", "./cmd/goblin-bench", "-print-fingerprint"],
        cwd=GOBLIN_ROOT,
        text=True,
        timeout=30,
    ).strip()

    return {
        "git_commit": git_commit,
        "git_dirty": git_dirty,
        "source_fingerprint": fingerprint,
        "uname_release": platform.uname().release,
        "measured_at": datetime.now(UTC).strftime("%Y-%m-%dT%H:%M:%SZ"),
    }


def detect_pulp_version() -> str:
    """Return active PuLP version."""
    import pulp

    ver = getattr(pulp, "__version__", None)
    if ver:
        return str(ver)
    try:
        return importlib.metadata.version("PuLP")
    except importlib.metadata.PackageNotFoundError:
        return "unknown"


def file_sha256_short(path: str) -> str:
    """Return 16-char SHA-256 prefix."""
    if not path or not os.path.isfile(path):
        return "unknown"
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        while chunk := fh.read(65536):
            h.update(chunk)
    return h.hexdigest()[:16]


def detect_cbc_version(cbc_path: str, *, log_tag: str = "bench") -> str:
    """Probe the installed COIN-OR CBC executable for its version string, returning 'unknown' on probe failure."""
    if not cbc_path or not os.path.isfile(cbc_path):
        return "unknown"
    cbc_lib_dir = os.path.join(CBC_DIST_DIR, "lib")
    env = dict(os.environ)
    if os.path.isdir(cbc_lib_dir):
        ld = env.get("LD_LIBRARY_PATH", "")
        env["LD_LIBRARY_PATH"] = f"{cbc_lib_dir}:{ld}" if ld else cbc_lib_dir
    try:
        out = subprocess.check_output(
            [cbc_path, "-quit"], text=True, stderr=subprocess.STDOUT, env=env, timeout=5
        )
        lines = [line.strip() for line in out.splitlines() if line.strip()]
        for s in lines:
            if s.startswith("Version:"):
                return s.split("Version:", 1)[1].strip()
        for s in lines:
            if "CBC" in s or "Coin" in s:
                return s.split(" \u2014", 1)[0].strip()
    except (OSError, subprocess.SubprocessError) as exc:
        print(f"[{log_tag}] CBC version probe failed: {exc}", file=sys.stderr)
    return "unknown"


def make_cbc_solver(
    *, log_tag: str = "bench", mip: bool = True, time_limit_s: float | None = None
) -> tuple[Any, str]:
    """Build a single-threaded PuLP COIN-OR CBC solver and return `(solver, path)`."""
    import pulp

    _ = log_tag
    prepend_cbc_lib_dir()
    mip_opts = ["ratioGap=1e-6", "allowableGap=1e-6"] if mip else []
    solver_kwargs: dict[str, Any] = {
        "msg": False,
        "mip": mip,
        "threads": 1,
        "options": mip_opts,
    }
    if time_limit_s is not None:
        solver_kwargs["timeLimit"] = time_limit_s
        solver_kwargs["timeMode"] = "elapsed"

    candidates = [
        os.environ.get("CBC_BIN", ""),
        os.path.join(CBC_DIST_DIR, "bin", "cbc"),
        shutil.which("cbc") or "",
    ]
    for cand in candidates:
        if cand and os.path.isfile(cand) and os.access(cand, os.X_OK):
            return pulp.COIN_CMD(path=cand, **solver_kwargs), cand

    pulp_cbc = getattr(pulp, "PULP_CBC_CMD", None)
    if pulp_cbc is not None:
        solver = pulp_cbc(**solver_kwargs)
        if solver.available():
            return solver, getattr(solver, "path", "") or ""

    solver = pulp.COIN_CMD(**solver_kwargs)
    return solver, getattr(solver, "path", "") or ""
