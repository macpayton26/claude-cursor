Fix introduced in PR
```
run_id = re.sub(r"[^A-Za-z0-9_.~:+-]+", "_", run_id)
```
Added logic (core change)
```
if original_run_id != run_id:
    log.warning(
        "Invalid characters in run_id '%s' replaced with '%s'",
        original_run_id,
        run_id,
    )
```
Key change summary:
* Added sanitization/normalization of run_id using regex replacement
* Added warning log when run_id is modified
* Scheduler restart no longer causes duplicate DAG run failures
* System becomes idempotent and stable during restarts

