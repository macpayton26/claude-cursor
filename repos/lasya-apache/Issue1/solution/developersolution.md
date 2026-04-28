This is the difference between timeout and execution_timeout.

timeout measure time between first poke and current one
execution_timeout measure time of running try
In case of "poke" mode, both of them seems to be equivalent. However, in "reschedule" mode, execution time of a try can be very short (checking the file existence take less than a second) while the elapsed time between first and current "poke" can be longer (separated by multiple poke_interval).
I will update the documentation to make it clearer as it is not the first time that mess with these fields...
