**ISSUE DESCRITION**
--------------------------
Incorrect DAG validation allows certain invalid task dependency configurations to pass without errors. As a result, workflows that contain logical inconsistencies (e.g., cycles, missing dependencies, or malformed relationships) are accepted and may lead to incorrect scheduling behavior or runtime failures.

Related component
Core: DAG parsing / validation / scheduler

**To Reproduce:**
----------------------------
Define a DAG with improper task dependencies, such as:
A cyclic dependency (e.g., A → B → C → A)
A task referencing a non-existent upstream/downstream task
Duplicate or conflicting dependencies
Load or register the DAG in the system.
Trigger DAG parsing or scheduling.

**Expected behavior:**
----------------------------------
The system should reject invalid DAG configurations during validation and raise an explicit error indicating the issue (e.g., cycle detected, missing dependency, invalid structure). No invalid DAG should proceed to scheduling or execution.

**Actual behavior:**
-------------------------
The system accepts certain invalid DAG configurations without raising validation errors. These DAGs may:
- Be scheduled incorrectly
- Cause runtime failures
- Lead to inconsistent task execution states

**Additional details:**
-----------------------------
Validation logic may not fully enforce graph correctness constraints.
Possible gaps include:
- Incomplete cycle detection
- Missing validation for undefined task references
- Lack of checks for duplicate or self-dependencies

**Environment:**
------------------------
Apache Airflow version: 2.5.3

OS: Linux

**Additional context:**
-----------------------------
The issue appears in complex DAG configurations where dependency relationships are not strictly validated. Strengthening DAG validation at parse-time or submission-time would prevent invalid workflows from entering the scheduling phase and improve system reliability.
