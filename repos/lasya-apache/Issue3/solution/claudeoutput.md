```python
"""
run_id_safety.py — Safe run_id generation, validation, and sanitization.

Ensures run_id values are consistent and safe across all system components:
scheduler, metadata store, logging, and task executor.
"""

import hashlib
import re
import unicodedata
import uuid
from datetime import datetime, timezone


# ── Constants ─────────────────────────────────────────────────────────────────

# Only allow alphanumerics, hyphens, underscores, and dots.
# This is the minimal safe set across: filesystems, URLs, log keys, DB columns.
_SAFE_PATTERN = re.compile(r"^[a-zA-Z0-9._-]{1,200}$")
_UNSAFE_CHARS  = re.compile(r"[^a-zA-Z0-9._-]")
_MAX_LENGTH    = 200
_COLLAPSE_SEP  = re.compile(r"[-_.]{2,}")   # collapse repeated separators


# ── Core: validate ────────────────────────────────────────────────────────────

class InvalidRunIdError(ValueError):
    """Raised when a run_id cannot be made safe."""


def is_safe(run_id: str) -> bool:
    """Return True if run_id needs no transformation."""
    return bool(_SAFE_PATTERN.match(run_id))


def validate(run_id: str) -> str:
    """
    Assert run_id is safe; raise InvalidRunIdError otherwise.
    Use at system boundaries (API ingress, scheduler intake, etc.).
    """
    if not isinstance(run_id, str) or not run_id:
        raise InvalidRunIdError("run_id must be a non-empty string.")
    if not _SAFE_PATTERN.match(run_id):
        raise InvalidRunIdError(
            f"Unsafe run_id '{run_id}'. "
            f"Only [a-zA-Z0-9._-] allowed, max {_MAX_LENGTH} chars."
        )
    return run_id


# ── Core: sanitize ────────────────────────────────────────────────────────────

def sanitize(run_id: str) -> str:
    """
    Best-effort clean of an untrusted run_id.
    Preserves readability where possible; falls back to a hash suffix
    when the result would be empty or ambiguous.

    Steps
    -----
    1. Unicode normalize (NFKD) and encode to ASCII, dropping non-ASCII.
    2. Replace every unsafe character with '-'.
    3. Collapse consecutive separators.
    4. Strip leading/trailing separators.
    5. Truncate to _MAX_LENGTH (leaving room for a hash suffix if needed).
    6. If result is empty after cleaning, replace entirely with a hash of
       the original value to guarantee a stable, unique, safe identifier.
    """
    if not isinstance(run_id, str):
        raise InvalidRunIdError("run_id must be a string.")

    # step 1 — unicode normalize
    normalized = unicodedata.normalize("NFKD", run_id)
    ascii_only  = normalized.encode("ascii", errors="ignore").decode("ascii")

    # step 2 — replace unsafe chars
    cleaned = _UNSAFE_CHARS.sub("-", ascii_only)

    # step 3 — collapse separators
    cleaned = _COLLAPSE_SEP.sub("-", cleaned)

    # step 4 — strip edge separators
    cleaned = cleaned.strip("-_.")

    # step 5 — truncate (reserve 9 chars for potential "-<8hexchars>" suffix)
    if len(cleaned) > _MAX_LENGTH - 9:
        cleaned = cleaned[: _MAX_LENGTH - 9]
        cleaned = cleaned.rstrip("-_.")

    # step 6 — fallback to hash when nothing readable remains
    if not cleaned:
        cleaned = "run-" + _hash(run_id)
    elif not is_safe(cleaned):
        # append hash suffix to resolve any residual ambiguity
        cleaned = cleaned + "-" + _hash(run_id)

    return cleaned


def _hash(value: str) -> str:
    """First 8 hex characters of SHA-256 — short, stable, collision-resistant."""
    return hashlib.sha256(value.encode()).hexdigest()[:8]


# ── Core: generate ────────────────────────────────────────────────────────────

def generate(prefix: str = "run") -> str:
    """
    Generate a guaranteed-safe run_id.

    Format: <prefix>-<UTC-datetime>-<8-char-uuid-fragment>
    Example: run-20240315T143022-a3f1b2c4

    Always safe without further sanitization.
    """
    if not prefix or not re.match(r"^[a-zA-Z0-9_-]+$", prefix):
        raise InvalidRunIdError("prefix must be non-empty and match [a-zA-Z0-9_-].")

    ts   = datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%S")
    uid  = uuid.uuid4().hex[:8]
    return f"{prefix}-{ts}-{uid}"


# ── Enforcement layer ─────────────────────────────────────────────────────────

class RunIdEnforcer:
    """
    Drop-in enforcement point for system components.

    Each component (scheduler, metadata store, logger, executor) instantiates
    one of these and calls .enforce() before using any run_id.

    policy="strict"   → validate only; reject unsafe ids (ingress boundary)
    policy="sanitize" → clean and continue; log a warning (internal routing)
    """

    def __init__(self, component: str, policy: str = "strict"):
        if policy not in ("strict", "sanitize"):
            raise ValueError("policy must be 'strict' or 'sanitize'.")
        self.component = component
        self.policy    = policy

    def enforce(self, run_id: str) -> str:
        if is_safe(run_id):
            return run_id

        if self.policy == "strict":
            raise InvalidRunIdError(
                f"[{self.component}] Rejected unsafe run_id: '{run_id}'"
            )

        # sanitize path — warn, clean, continue
        safe = sanitize(run_id)
        import logging
        logging.getLogger(self.component).warning(
            "Unsafe run_id '%s' sanitized to '%s'.", run_id, safe
        )
        return safe


# ── Usage examples ────────────────────────────────────────────────────────────

if __name__ == "__main__":
    # 1. Fresh run — generate a safe id
    new_id = generate("etl")
    print("generated  :", new_id)           # etl-20240315T143022-a3f1b2c4

    # 2. External input — sanitize before use
    external = "my workflow / run #42 (retry)"
    print("sanitized  :", sanitize(external))   # my-workflow-run-42-retry-<hash>

    # 3. Ingress boundary — strict validation
    enforcer = RunIdEnforcer("scheduler", policy="strict")
    try:
        enforcer.enforce("bad id/here")
    except InvalidRunIdError as e:
        print("rejected   :", e)

    # 4. Internal routing — lenient, self-healing
    router = RunIdEnforcer("metadata_store", policy="sanitize")
    safe   = router.enforce("bad id/here")
    print("auto-fixed :", safe)
```

**Design in one paragraph:** Every `run_id` passes through one of three entry points — `generate()` for new runs (always-safe timestamp+UUID format), `sanitize()` for untrusted external input (unicode-normalize → strip unsafe chars → collapse separators → hash-suffix fallback), and `validate()` for strict rejection at API boundaries — all governed by a single regex `[a-zA-Z0-9._-]{1,200}` that is safe across filesystems, URLs, log keys, and database columns. Each system component (scheduler, metadata store, logger, executor) holds a `RunIdEnforcer` configured with either `policy="strict"` (reject at ingress) or `policy="sanitize"` (auto-clean internally), so unsafe values are caught at the earliest possible boundary and never propagate deeper into the system.
