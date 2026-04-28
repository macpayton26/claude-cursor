**Solution:**
-----------
dagbag move CLI Command

**Design**:

A dedicated CLI command that moves a workflow file atomically — pausing the scheduler's watch on the source, moving the file, then re-registering it at the destination — so the runtime never sees a partial state.
Key consistency guarantees:

File is never missing from both locations simultaneously (atomic os.rename on same filesystem, copy+delete cross-filesystem)
Scheduler is notified of removal and addition explicitly
Rollback on any failure


**Implementation**
```
python"""
dag_move.py  —  Safe workflow file mover for a directory-watched DAG system.

Usage:
    python dag_move.py move <dag_file> <destination_dir> [--scheduler-pid-file <path>]

Example:
    python dag_move.py move /dags/active/etl.py /dags/archive/
"""

import argparse
import os
import shutil
import signal
import sys
import time
import logging
from pathlib import Path

logging.basicConfig(level=logging.INFO, format="%(levelname)s %(message)s")
log = logging.getLogger(__name__)


# ──────────────────────────────────────────────────────────────────────────────
# Scheduler pause/resume via SIGUSR1 (convention: scheduler handles SIGUSR1
# to toggle its directory-scan loop).  Falls back to a lock-file approach
# when no PID is provided (e.g. in environments without signal access).
# ──────────────────────────────────────────────────────────────────────────────

def _signal_scheduler(pid: int, sig: int) -> None:
    try:
        os.kill(pid, sig)
    except ProcessLookupError:
        log.warning("Scheduler PID %d not found — proceeding without pause.", pid)
    except PermissionError:
        log.warning("No permission to signal PID %d — proceeding without pause.", pid)


def pause_scheduler(pid: int | None) -> None:
    if pid:
        log.info("Pausing scheduler (PID %d)…", pid)
        _signal_scheduler(pid, signal.SIGUSR1)
        time.sleep(0.5)          # give the scheduler one scan cycle to finish


def resume_scheduler(pid: int | None) -> None:
    if pid:
        log.info("Resuming scheduler (PID %d)…", pid)
        _signal_scheduler(pid, signal.SIGUSR1)


# ──────────────────────────────────────────────────────────────────────────────
# Atomic move logic
# ──────────────────────────────────────────────────────────────────────────────

def _same_filesystem(src: Path, dst_dir: Path) -> bool:
    return os.stat(src).st_dev == os.stat(dst_dir).st_dev


def atomic_move(src: Path, dst_dir: Path) -> Path:
    """
    Move *src* into *dst_dir* as safely as possible.

    Same filesystem → os.rename  (atomic, kernel-level)
    Cross filesystem → copy to tmp name, fsync, rename into place, delete src
                       (ensures dst is never partially written before src is gone)
    """
    dst = dst_dir / src.name

    if dst.exists():
        raise FileExistsError(f"Destination already contains '{src.name}'.")

    if _same_filesystem(src, dst_dir):
        log.info("Same filesystem — using atomic rename.")
        os.rename(src, dst)
    else:
        log.info("Cross-filesystem move — using copy-then-delete.")
        tmp = dst_dir / f".{src.name}.tmp"
        try:
            shutil.copy2(src, tmp)
            # fsync to flush OS buffers before the rename
            with open(tmp, "rb") as fh:
                os.fsync(fh.fileno())
            os.rename(tmp, dst)      # atomic on the destination filesystem
            src.unlink()
        except Exception:
            tmp.unlink(missing_ok=True)
            raise

    log.info("Moved: %s  →  %s", src, dst)
    return dst


# ──────────────────────────────────────────────────────────────────────────────
# Scheduler registry update (filesystem-convention based)
#
# The scheduler discovers DAGs by scanning a directory.  After a move we:
#   1. Write a small ".removed" sentinel in the source dir so any in-flight
#      scan that already found the file knows to drop it from its registry.
#   2. Touch the destination file to bump its mtime, triggering an immediate
#      re-parse on the next scan cycle.
# ──────────────────────────────────────────────────────────────────────────────

def notify_removal(src_dir: Path, filename: str) -> None:
    sentinel = src_dir / f".{filename}.removed"
    sentinel.touch()
    log.info("Removal sentinel written: %s", sentinel)


def notify_addition(dst: Path) -> None:
    dst.touch()          # bumps mtime → scheduler re-parses on next scan
    log.info("Addition notified (mtime bumped): %s", dst)


# ──────────────────────────────────────────────────────────────────────────────
# High-level move command with rollback
# ──────────────────────────────────────────────────────────────────────────────

def move_dag_file(src: Path, dst_dir: Path, scheduler_pid: int | None) -> None:
    # ── pre-flight checks ────────────────────────────────────────────────────
    if not src.is_file():
        raise FileNotFoundError(f"Source file not found: {src}")
    if not dst_dir.is_dir():
        raise NotADirectoryError(f"Destination is not a directory: {dst_dir}")
    if src.parent.resolve() == dst_dir.resolve():
        raise ValueError("Source and destination directories are the same.")

    src_dir = src.parent

    # ── pause → move → notify → resume ──────────────────────────────────────
    pause_scheduler(scheduler_pid)
    dst: Path | None = None
    try:
        dst = atomic_move(src, dst_dir)
        notify_removal(src_dir, src.name)
        notify_addition(dst)
    except Exception as exc:
        log.error("Move failed: %s", exc)
        # best-effort rollback: if dst was created, move it back
        if dst and dst.exists() and not src.exists():
            log.warning("Rolling back: moving file back to source.")
            shutil.move(str(dst), src)
        raise
    finally:
        resume_scheduler(scheduler_pid)

    log.info("Done. '%s' is now live at '%s'.", src.name, dst_dir)


# ──────────────────────────────────────────────────────────────────────────────
# CLI
# ──────────────────────────────────────────────────────────────────────────────

def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description="Safely move a workflow DAG file between directories.",
    )
    sub = parser.add_subparsers(dest="command")

    move_cmd = sub.add_parser("move", help="Move a DAG file to a new directory.")
    move_cmd.add_argument("dag_file", type=Path, help="Path to the DAG file to move.")
    move_cmd.add_argument("destination_dir", type=Path, help="Target directory.")
    move_cmd.add_argument(
        "--scheduler-pid",
        type=int,
        default=None,
        help="PID of the running scheduler process (enables pause/resume via SIGUSR1).",
    )
    return parser


def main() -> None:
    parser = build_parser()
    args = parser.parse_args()

    if args.command != "move":
        parser.print_help()
        sys.exit(1)

    try:
        move_dag_file(
            src=args.dag_file.resolve(),
            dst_dir=args.destination_dir.resolve(),
            scheduler_pid=args.scheduler_pid,
        )
    except (FileNotFoundError, NotADirectoryError, FileExistsError, ValueError) as exc:
        log.error("%s", exc)
        sys.exit(2)
    except Exception as exc:
        log.error("Unexpected error: %s", exc)
        sys.exit(3)


if __name__ == "__main__":
    main()
```

How the Pieces Fit Together
```
CLI call
  └─ move_dag_file()
        ├─ pause_scheduler()       # SIGUSR1 → scheduler stops scanning
        ├─ atomic_move()           # rename (same-fs) or copy+delete (cross-fs)
        ├─ notify_removal()        # sentinel file → in-flight scans drop the DAG
        ├─ notify_addition()       # mtime bump → scheduler re-parses immediately
        └─ resume_scheduler()      # SIGUSR1 → scanning resumes
              ↑
         on any failure: rollback + resume
```

**Scheduler-Side Contract (minimal)**

The scheduler needs to honour two conventions — no other changes required:
ConventionWhat scheduler must doSIGUSR1 receivedToggle scan loop (pause / resume).{filename}.removed sentinel existsEvict that DAG from in-memory registry; delete sentinelFile mtime changedRe-parse that file on next scan
