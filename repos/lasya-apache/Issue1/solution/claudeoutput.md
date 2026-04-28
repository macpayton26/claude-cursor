Fix: Update _validate_input_values to accept timedelta:
```
from datetime import timedelta

def _validate_input_values(self) -> None:
    if isinstance(self.poke_interval, timedelta):
        self.poke_interval = self.poke_interval.total_seconds()
    if not isinstance(self.poke_interval, (int, float)) or self.poke_interval < 0:
        raise AirflowException("The poke_interval must be a non-negative number")

    if isinstance(self.timeout, timedelta):
        self.timeout = self.timeout.total_seconds()
    if not isinstance(self.timeout, (int, float)) or self.timeout < 0:
        raise AirflowException("The timeout must be a non-negative number")
```
This normalizes timedelta → float (seconds) before the existing type/range check, so both poke_interval=timedelta(seconds=10) and poke_interval=10.0 work correctly.
