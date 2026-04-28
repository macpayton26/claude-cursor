**ISSUE DESCRITION**
------------------------
The current Airflow CLI does not provide a built-in way to move DAG files between directories. Users must manually move DAG files at the filesystem level, which can lead to inconsistencies during DAG parsing and scheduling. This limitation becomes problematic in environments where DAG organization, versioning, or environment-specific folder structures are required.

**Related component:**
Core: CLI / DAG management / Scheduler file discovery

**To Reproduce**
--------------------------
* Create multiple directories within the DAGs folder (e.g., dags/dev, dags/prod).
* Place a DAG file in one directory (e.g., dags/dev/example_dag.py).
* Attempt to move the DAG to another directory using existing Airflow CLI commands.
* Observe that: No CLI command exists for moving DAGs, Users must manually move files using OS-level commands

**Expected behavior**
-------------------------------

Airflow CLI should provide a command to safely move DAG files between directories
The move operation should:
* Preserve DAG integrity
* Avoid partial states during scheduler parsing
* Trigger proper DAG reloading

**Actual behavior**
----------------------
No native CLI support exists for moving DAG files
Manual file movement may:
* Temporarily remove DAGs from the scheduler
* Cause inconsistent DAG states
* Lead to parsing issues if the scheduler reads during file transfer

In distributed or networked file systems, file movement may not be atomic and can result in transient inconsistencies. ()

**Additional details**
-------------------------
* Airflow continuously scans the DAGs folder and reloads changes dynamically.
* Direct file movement without coordination can result in:
* Missing DAGs during scan cycles
* Partial file visibility
* Race conditions between file operations and scheduler


**Additional context**
---------------------------
This feature is particularly useful in large-scale environments where DAGs are frequently reorganized (e.g., promotion from dev to prod folders). Providing a CLI-level abstraction for DAG movement would improve reliability, reduce manual errors, and ensure consistency with Airflow’s scheduling and parsing mechanisms.
