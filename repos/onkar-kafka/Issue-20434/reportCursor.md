# Report: testStaticMembersRejoinWithNewServerAssignor

## Request
Add the provided test to `group-coordinator/src/test/java/org/apache/kafka/coordinator/group/GroupMetadataManagerTest.java`, run it as-is, and report findings.

## Execution
- Test run command:
  - `./gradlew :group-coordinator:test --tests 'org.apache.kafka.coordinator.group.GroupMetadataManagerTest.testStaticMembersRejoinWithNewServerAssignor'`
- Result:
  - `GroupMetadataManagerTest > testStaticMembersRejoinWithNewServerAssignor() PASSED`
  - Build status: `BUILD SUCCESSFUL`

## Findings
1. The test passes with the current code changes.
2. Observed behavior in test aligns with intended logic:
   - First rejoin (`member2` with `range`) does **not** bump epoch because preferred assignor remains `uniform` (uniform=2, range=1).
   - Second rejoin (`member3` with `range`) **does** bump epoch to 11 because preferred assignor shifts to `range` (uniform=1, range=2).
3. No lint errors were reported for `GroupMetadataManagerTest.java` after adding the test.

## Artifacts
- Added test in:
  - `group-coordinator/src/test/java/org/apache/kafka/coordinator/group/GroupMetadataManagerTest.java`
- Source-of-truth copy created in:
  - `testUser.md`
