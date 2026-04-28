Use an atomic, two-phase move with a small CLI command, and make the scanner treat moves as a coordinated state transition instead of separate delete/create events.

**Design**

Add a command like:
```
workflowctl move /workflows/a.py /archived/a.py
```
**Behavior:**

* Validate source exists and destination does not.
* Acquire a global workflow-move lock so the scanner/scheduler cannot process partial state.
* Mark the workflow as MOVING in in-memory state or a small metadata store.
* Pause scheduling for that workflow.
* Perform an atomic rename when source and destination are on the same filesystem.
* If cross-filesystem move is required, copy to a temp file in the destination directory, fsync, then atomically rename temp to final name, and only then remove the source.
* Update the workflow registry/path index.
* Trigger a single reload for the new path.
* Clear MOVING, release lock, resume scheduling.

**Implementation Approach**

CLI handler
```
from pathlib import Path
import os
import shutil
import tempfile
class WorkflowMoveError(Exception):
    pass
def move_workflow(src: str, dst: str, state_manager, scheduler, loader) -> None:
    src_path = Path(src)
    dst_path = Path(dst)
    if not src_path.exists():
        raise WorkflowMoveError(f"Source not found: {src}")
    if dst_path.exists():
        raise WorkflowMoveError(f"Destination already exists: {dst}")
    workflow_id = state_manager.workflow_id_for_path(str(src_path))
    with state_manager.global_move_lock():
        state_manager.mark_workflow_moving(workflow_id)
        scheduler.pause_workflow(workflow_id)
        try:
            _safe_move_file(src_path, dst_path)
            state_manager.update_workflow_path(workflow_id, str(dst_path))
            loader.reload_workflow(str(dst_path))
            state_manager.remove_old_path(str(src_path))
        except Exception:
            # Best effort recovery: keep paused if state is uncertain
            raise
        finally:
            state_manager.clear_workflow_moving(workflow_id)
            scheduler.resume_workflow(workflow_id)
```

Safe move primitive

```
def _safe_move_file(src: Path, dst: Path) -> None:
    dst.parent.mkdir(parents=True, exist_ok=True)
    try:
        os.replace(src, dst)  # atomic on same filesystem
        return
    except OSError:
        pass
    # Cross-filesystem fallback
    fd, tmp_name = tempfile.mkstemp(prefix=dst.name + ".", dir=str(dst.parent))
    os.close(fd)
    tmp_path = Path(tmp_name)
    try:
        shutil.copy2(src, tmp_path)
        with open(tmp_path, "rb+") as f:
            f.flush()
            os.fsync(f.fileno())
        os.replace(tmp_path, dst)  # atomic publish in destination dir
        src.unlink()
    except Exception:
        if tmp_path.exists():
            tmp_path.unlink()
        raise
```
Runtime consistency rules
* The scanner must ignore files/workflows marked MOVING.
* Scheduling must not occur for a workflow in MOVING state.
*The move must appear as one logical update: old path removed, new path added.
* If the process crashes mid-move:
  * on startup, detect MOVING records,
  * reconcile by checking whether source or destination exists,
  * repair registry/path mapping before resuming scheduling.
Minimal supporting state
```
Store per-workflow metadata:

{
    "workflow_id": "...",
    "path": "/workflows/a.py",
    "state": "ACTIVE" | "MOVING"
}
```
This is enough to keep the solution minimal while preventing inconsistent scheduler behavior during file movement.
