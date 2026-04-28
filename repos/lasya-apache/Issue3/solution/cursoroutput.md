**Design**
-------------
Introduce a single canonical run_id safety layer at workflow-run creation and at every system boundary that consumes a run_id.

Use two values:

* run_id: the original user/system-provided identifier, preserved exactly for backward compatibility and UI/debugging.
* safe_run_id: a derived, deterministic, system-safe identifier used for routing keys, persistence keys, log context fields, executor payloads, and filenames/paths if needed.

This avoids breaking existing stored values while ensuring all internal components use a safe format.

**Safe ID Rules**

Generate safe_run_id from run_id using:

* Normalize to UTF-8 string.
* If already safe, keep a readable normalized form.
* Replace unsafe characters with _.
* Append a short stable hash of the original run_id to guarantee uniqueness and avoid collisions.

Example:
```
run_id      = 'daily run / "west"'
safe_run_id = 'daily_run_west__a1b2c3d4'
```
Allowed character set:
```
[a-zA-Z0-9._-]
```
This keeps the value safe across logs, keys, URLs, routing, and storage.

**Integration Approach**

Apply the conversion only at these targeted points:

1. Run creation: When a new workflow run is created, compute and store both run_id and safe_run_id.
2. Scheduler: Use safe_run_id for internal queue keys, deduplication keys, and routing.
Continue exposing original run_id in user-facing APIs where needed.
3. Metadata store
* New records store both fields.
* Queries by old run_id continue to work.
* Internal primary/composite keys should use safe_run_id where unsafe characters currently cause failures.
  
4. Task executor: Propagate both values, but use safe_run_id for transport headers, temp paths, worker cache keys, and message topics.

5. Logging: Log both:
* run_id for observability
* safe_run_id for structured correlation fields if required by downstream systems

**Backward Compatibility**
------------------------------
* Existing stored runs keep their original run_id unchanged.
* Do not rewrite old records.
* For old runs without safe_run_id, compute it lazily when loaded.
* Running workflows continue using their current run_id; only boundary adapters should derive safe_run_id when interacting with components that require safe keys.
* New code must always tolerate records with:
    * only run_id
    * both run_id and safe_run_id

**Implementation Approach**
-----------------------------
```
import hashlib
import re
import unicodedata
SAFE_CHARS_RE = re.compile(r"[^A-Za-z0-9._-]+")
MAX_PREFIX_LEN = 80
def make_safe_run_id(run_id: str) -> str:
    if not isinstance(run_id, str) or not run_id:
        raise ValueError("run_id must be a non-empty string")
    normalized = unicodedata.normalize("NFKC", run_id).strip()
    sanitized = SAFE_CHARS_RE.sub("_", normalized).strip("._-")
    if not sanitized:
        sanitized = "run"
    sanitized = sanitized[:MAX_PREFIX_LEN]
    digest = hashlib.sha256(run_id.encode("utf-8")).hexdigest()[:8]
    return f"{sanitized}__{digest}"
Run record shape:

from dataclasses import dataclass
@dataclass
class WorkflowRunRef:
    run_id: str
    safe_run_id: str
    @classmethod
    def from_run_id(cls, run_id: str, safe_run_id: str | None = None):
        return cls(
            run_id=run_id,
            safe_run_id=safe_run_id or make_safe_run_id(run_id),
        )
Boundary usage:

def create_run(run_id: str) -> WorkflowRunRef:
    ref = WorkflowRunRef.from_run_id(run_id)
    metadata_store.save({
        "run_id": ref.run_id,
        "safe_run_id": ref.safe_run_id,
    })
    scheduler.enqueue(run_key=ref.safe_run_id, payload={
        "run_id": ref.run_id,
        "safe_run_id": ref.safe_run_id,
    })
    return ref
```
Lazy compatibility for old records:
```
def load_run(record: dict) -> WorkflowRunRef:
    return WorkflowRunRef.from_run_id(
        run_id=record["run_id"],
        safe_run_id=record.get("safe_run_id"),
    )
```
**Production-Safe Guarantees**

* No existing run_id values are changed.
* No running workflows need migration.
* Internal systems receive a safe, deterministic identifier.
* Collision risk is controlled by hash suffix.
* The change is minimal: one helper, one extra stored field, and boundary updates in scheduler, persistence, executor, and logging.
