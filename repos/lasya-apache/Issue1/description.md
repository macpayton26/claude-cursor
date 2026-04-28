**ISSUE DESCRITION**
--------------------------
The system raises a validation error when timedelta values are provided for sensor configuration parameters such as poke_interval and timeout. Although the documentation indicates that these parameters can accept timedelta or numeric values, the current validation logic only allows integers or floats.

Related component
Core: Sensor base class / input validation

**To Reproduce:**
----------------------------
* Define a sensor with: poke_interval=timedelta(...), timeout=timedelta(...)
* Load or parse the workflow.
* Observe validation failure during initialization.

**Expected behavior:**
----------------------------------
The system should accept timedelta inputs for poke_interval and timeout, converting them appropriately to numeric values (e.g., seconds).

**Actual behavior:**
-------------------------
The system raises an exception:

Rejects timedelta values
Requires only numeric (int/float) inputs

**Additional details:**
-----------------------------
Validation logic explicitly checks for (int, float)
Does not handle timedelta despite documentation indicating support

**Environment:**
------------------------
Version: 2.5.3
OS: Linux

**Additional context:**
-----------------------------
This leads to DAG load failures and inconsistency between documentation and implementation, causing confusion for users configuring time-based parameters.
