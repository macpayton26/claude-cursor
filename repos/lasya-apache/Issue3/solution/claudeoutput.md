```
"""
dag_move.py — Safe workflow file mover with rollback and scheduler notification.

Usage:
    python dag_move.py <source_file> <destination_dir> [--scheduler-pid <pid>]
"""

import argparse
import logging
import os
import shutil
import signal
import sys
import time
from pathlib import Path

logging.basicConfig(level=logging.INFO, format="%(levelname)s %(message)s")
log = logging.getLogger(__name__)


# ── Scheduler pause/resume ────────────────────────────────────────────────────

def _signal(pid: int, sig: int) -> None:
    try:
        os.kill(pid, sig)
    except (ProcessLookupError, PermissionError) as e:
        log.warning("Could not signal PID %d: %s", pid, e)


def pause_scheduler(pid: int | None) -> None:
    if pid:
        _signal(pid, signal.SIGUSR1)
        time.sleep(0.3)


def resume_scheduler(pid: int | None) -> None:
    if pid:
        _signal(pid, signal.SIGUSR1)


# ── Atomic move ───────────────────────────────────────────────────────────────

def _same_fs(src: Path, dst_dir: Path) -> bool:
    return os.stat(src).st_dev == os.stat(dst_dir).st_dev


def atomic_move(src: Path, dst_dir: Path) -> Path:
    dst = dst_dir / src.name
    if dst.exists():
        raise FileExistsError(f"'{src.name}' already exists in destination.")

    if _same_fs(src, dst_dir):
        os.rename(src, dst)                        # atomic on same filesystem
    else:
        tmp = dst_dir / f".{src.name}.tmp"
        try:
            shutil.copy2(src, tmp)
            with open(tmp, "rb") as fh:
                os.fsync(fh.fileno())              # flush before rename
            os.rename(tmp, dst)
            src.unlink()
        except Exception:
            tmp.unlink(missing_ok=True)
            raise

    return dst


# ── Scheduler notification ────────────────────────────────────────────────────

def notify_removal(src_dir: Path, name: str) -> None:
    """Leave a sentinel so in-flight scans evict the old entry."""
    (src_dir / f".{name}.removed").touch()


def notify_addition(dst: Path) -> None:
    """Bump mtime so the scheduler re-parses on next scan."""
    dst.touch()


# ── Orchestration with rollback ───────────────────────────────────────────────

def move_dag(src: Path, dst_dir: Path, pid: int | None) -> None:
    if not src.is_file():
        raise FileNotFoundError(src)
    if not dst_dir.is_dir():
        raise NotADirectoryError(dst_dir)
    if src.parent.resolve() == dst_dir.resolve():
        raise ValueError("Source and destination are the same directory.")

    pause_scheduler(pid)
    dst = None
    try:
        dst = atomic_move(src, dst_dir)
        notify_removal(src.parent, src.name)
        notify_addition(dst)
        log.info("Moved '%s' → '%s'", src, dst_dir)
    except Exception as exc:
        log.error("Move failed: %s", exc)
        if dst and dst.exists() and not src.exists():
            shutil.move(str(dst), src)             # best-effort rollback
            log.warning("Rolled back to source.")
        raise
    finally:
        resume_scheduler(pid)


# ── CLI ───────────────────────────────────────────────────────────────────────

def main() -> None:
    p = argparse.ArgumentParser()
    p.add_argument("source_file", type=Path)
    p.add_argument("destination_dir", type=Path)
    p.add_argument("--scheduler-pid", type=int, default=None)
    args = p.parse_args()

    try:
        move_dag(args.source_file.resolve(),
                 args.destination_dir.resolve(),
                 args.scheduler_pid)
    except Exception as exc:
        log.error("%s", exc)
        sys.exit(1)


if __name__ == "__main__":
    main()
```

**Design in one paragraph:** `pause_scheduler` sends `SIGUSR1` to freeze the scan loop, `atomic_move` does an `os.rename` on the same filesystem (truly atomic) or a copy→fsync→rename→delete across filesystems (never leaving destination partially written), `notify_removal` drops a sentinel file so any in-flight scan evicts the old registry entry, and `notify_addition` bumps the destination mtime so the scheduler re-parses it on the next cycle. `resume_scheduler` runs in a `finally` block so the scan loop always restarts, and any mid-move failure triggers a best-effort rename back to the source before re-raising.
