**Issue Description**
------------------------------
The scheduler fails to restart properly after being stopped, leading to errors or inconsistent system behavior. Users experience issues when attempting to bring the scheduler back online, even in simple or fresh environments.

**Related component**
Core: Scheduler / DAG run management / Database state


**To Reproduce**
-------------------------

1. Start the scheduler in a configured environment.
2. Stop the scheduler process.
3. Attempt to restart the scheduler.
4. Trigger workflows or interact with the system (e.g., via API).


**Expected behavior**
----------------------------

* The scheduler should restart cleanly after being stopped.
* Workflow triggering and execution should function normally after restart.
* No database conflicts or duplicate state errors should occur.


**Actual behavior**
-----------------------

* Restarting the scheduler may fail or behave inconsistently.
* Errors related to duplicate entries (e.g., duplicate `(dag_id, run_id)` pairs) may occur when triggering workflows 
* This can prevent workflows from executing properly or cause intermittent failures.


**Additional details**
----------------------------

* The issue appears to be related to how workflow runs are stored and validated in the database.
* Duplicate key violations suggest that the system may attempt to create workflow runs that already exist. 
* This may be triggered by repeated API calls or improper handling of existing run identifiers.

**Environment**
--------------------

* Version: ~1.10.x
* Database: PostgreSQL
* Deployment: Local / containerized setup


**Additional context**
-----------------------------------
The issue may occur intermittently and is more noticeable when workflows are triggered programmatically. Proper handling of unique identifiers and scheduler state recovery is required to avoid conflicts during restart.

