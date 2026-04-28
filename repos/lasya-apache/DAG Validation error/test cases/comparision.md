## Claude: 
* Created a self-contained test environment (stub class)
* Adds multiple test cases
* Covers the negative cases, edge cases, baseline (regression)
* Created multiple tests, poke_interval failure, timeout failure, success case
* Took time around 13 sec to generate test cases


## Cursor:
* Created only 1 test case
* Used real system class
* Directly tied to real behavior
* Took around 8 sec to generate the test case
  

| Criteria | 	Claude |	Cursor |
|----------| ---------| --------|
Reproduces bug	|✅ |	✅
Real system usage	| ❌ |	✅
Test coverage	 | 5/5	| 2/5
Edge cases |	✅	| ❌
TDD quality	| 5/5	| 2/5
Practical usability |	3/5	| 4/5

Overall Winner: Claude (slightly) because
* Better test coverage
* Better TDD alignment
* Includes edge cases + regression test

## Conclusion:

Claude generated a more comprehensive test suite with multiple scenarios, including edge cases and regression checks, demonstrating strong adherence to TDD principles. Cursor, on the other hand, produced a more realistic and directly executable test by leveraging the actual system components, but lacked coverage and depth. 
Claude behaves like a “test designer,” while Cursor behaves like a “developer writing a quick reproduction test".
