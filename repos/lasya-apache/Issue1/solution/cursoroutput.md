Use this fix in airflow/sensors/base.py so timedelta works for both poke_interval and timeout:
```
from datetime import timedelta
from airflow.exceptions import AirflowException
def _coerce_to_seconds(value, field_name: str) -> float:
    if isinstance(value, timedelta):
        value = value.total_seconds()
    if not isinstance(value, (int, float)) or value < 0:
        raise AirflowException(f"The {field_name} must be a non-negative number")
    return float(value)
def _validate_input_values(self) -> None:
    self.poke_interval = _coerce_to_seconds(self.poke_interval, "poke_interval")
    self.timeout = _coerce_to_seconds(self.timeout, "timeout")
```
If you need immediate DAG-load workaround (without patching Airflow), pass seconds directly:

```
check_file = S3KeySensor(
    task_id="check_file",
    bucket_key="example_key",
    bucket_name="example_bucket",
    poke_interval=10,   # instead of timedelta(seconds=10)
    timeout=60,         # instead of timedelta(seconds=60)
)
```
