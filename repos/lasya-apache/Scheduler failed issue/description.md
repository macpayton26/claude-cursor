**ISSUE DESCRIPTION:**
After stopping the scheduler while tasks are still running, restarting the scheduler leads to failures due to database inconsistencies (e.g., primary key violations). The scheduler fails to recover task states correctly, resulting in crashes or inability to resume execution.

Related component
Core: Scheduler / Task state management / Metadata database

**To Reproduce:**

Start a DAG with multiple running tasks.
Stop the Airflow scheduler while tasks are in progress.
Restart the scheduler.
Observe errors during scheduler initialization.

**Expected behavior:**

Scheduler should recover gracefully
Existing task states should be restored correctly
No database constraint violations should occur

**Actual behavior:**

Scheduler restart triggers database errors (e.g., primary key violations)
Task states are not reconciled properly
Scheduler may fail to start or behave inconsistently ()

**Additional details:**

Issue likely caused by improper handling of task state persistence
Missing reconciliation logic between in-memory and persisted state
Restart logic does not ensure idempotency

**Environment:**

Apache Airflow version: 2.0.0rc3
OS: Linux
Deployment: Kubernetes / Local

**Additional context:**
This issue highlights challenges in distributed schedulers where recovery after failure must be consistent and idempotent. Improper recovery logic can lead to duplicated or conflicting task entries.
