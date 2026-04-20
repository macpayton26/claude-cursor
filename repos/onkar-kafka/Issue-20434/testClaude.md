# Test Case Documentation: Server-Side Assignor Change Bug

## Overview

This document describes the test cases created to reproduce and validate the fix for a bug in Apache Kafka's consumer group coordinator where changing the server-side assignor does not trigger a rebalance.

**Issue**: When all static members of a consumer group leave and rejoin with a different server-side assignor, the group epoch is not bumped, causing the old assignment to be silently returned instead of recomputing with the new assignor.

---

## Test File Location

**Path**: `group-coordinator/src/test/java/org/apache/kafka/coordinator/group/AssignorChangeTest.java`

**Package**: `org.apache.kafka.coordinator.group`

---

## Test Cases

### 1. testStaticMembersRejoinWithDifferentAssignor()

#### Purpose
Reproduces the exact bug scenario described in the issue: static members leave and rejoin with a different server-side assignor, but the target assignment is not recomputed.

#### Test Scenario

**Setup**:
- Create a consumer group with 2 static members
- Topic: "foo" with 4 partitions
- Two assignors available: "uniform" and "range"

**Test Steps**:

1. **Initial Join with "uniform" assignor**:
   ```
   Member 1 (instance-1): Joins with assignor="uniform"
   Member 2 (instance-2): Joins with assignor="uniform"
   ```
   - Uniform assignor distributes partitions evenly:
     - Member 1 gets partitions [0, 1]
     - Member 2 gets partitions [2, 3]

2. **All Members Leave**:
   ```
   Member 1: Sends LEAVE_GROUP_STATIC_MEMBER_EPOCH (-2)
   Member 2: Sends LEAVE_GROUP_STATIC_MEMBER_EPOCH (-2)
   ```
   - Group epoch after leave: 3

3. **All Members Rejoin with "range" assignor**:
   ```
   Member 1 (instance-1): Joins with assignor="range"
   Member 2 (instance-2): Joins with assignor="range"
   ```
   - Range assignor has different distribution:
     - Member 1 should get partitions [0, 1, 2]
     - Member 2 should get partition [3]

#### Expected Behavior

✅ **Group epoch should be bumped** from 3 to 4 (or higher)
- Reason: Preferred assignor changed from "uniform" to "range"

✅ **Target assignment should be recomputed** using "range" assignor
- Member 1 should receive 3 partitions
- Member 2 should receive 1 partition

✅ **Assignment epoch should be updated** to reflect new assignment

#### Actual Behavior (BUG)

❌ **Group epoch remains at 3**
- The `bumpGroupEpoch` flag does not consider assignor changes
- Epoch is not incremented

❌ **Target assignment is NOT recomputed**
- `groupEpoch > group.assignmentEpoch()` evaluates to false
- `updateTargetAssignment` is never called

❌ **Old assignment is returned**
- Members receive the old "uniform" assignment
- Member 1 gets 2 partitions instead of 3
- Member 2 gets 2 partitions instead of 1

#### Test Assertions

```java
// Verify preferred assignor changed
assertEquals(Optional.of("range"), group.preferredServerAssignor());

// BUG: Group epoch should have been bumped
assertNotEquals(
    groupEpochAfterLeave,
    groupEpochAfterRejoin,
    "Group epoch should be bumped when preferred assignor changes"
);

// BUG: Assignment epoch should have been updated
assertNotEquals(
    assignmentEpochAfterJoin,
    assignmentEpochAfterRejoin,
    "Assignment epoch should be updated when assignor changes"
);

// BUG: Members should get new assignments from "range" assignor
assertEquals(3, rejoinResult1.response().assignment().topicPartitions().get(0).partitions().size());
assertEquals(1, rejoinResult2.response().assignment().topicPartitions().get(0).partitions().size());
```

#### Test Result
**Status**: ❌ **FAILED**
```
AssertionFailedError: Group epoch should be bumped when preferred assignor
changes from 'uniform' to 'range' ==> expected: not equal but was: <3>
```

---

### 2. testMajorityAssignorChangeTriggersRebalance()

#### Purpose
Verify that when the **majority** (preferred) assignor changes through member updates (without leave/rejoin), the group epoch is bumped and rebalance is triggered.

#### Test Scenario

**Setup**:
- Create a consumer group with 3 members
- Topic: "foo" with 6 partitions
- Two assignors available: "uniform" and "range"

**Test Steps**:

1. **All Members Join with "uniform" assignor**:
   ```
   Member 1: assignor="uniform"
   Member 2: assignor="uniform"
   Member 3: assignor="uniform"
   ```
   - Preferred assignor: "uniform" (3 votes)
   - Group epoch: 4

2. **Member 1 Changes to "range"**:
   ```
   Member 1: Updates to assignor="range"
   ```
   - Assignor votes: range=1, uniform=2
   - Preferred assignor: still "uniform" (majority)
   - Expected: Epoch should NOT change

3. **Member 2 Also Changes to "range"**:
   ```
   Member 2: Updates to assignor="range"
   ```
   - Assignor votes: range=2, uniform=1
   - Preferred assignor: NOW "range" (majority changed!)
   - Expected: Epoch SHOULD be bumped

#### Expected Behavior

✅ **After Member 1 changes**: Epoch remains unchanged
- Majority is still "uniform" (2 vs 1)
- No rebalance triggered

✅ **After Member 2 changes**: Epoch is bumped
- Majority switched from "uniform" to "range"
- Rebalance should be triggered

#### Actual Behavior (BUG)

✅ **After Member 1 changes**: Epoch correctly remains unchanged

❌ **After Member 2 changes**: Epoch is NOT bumped
- Even though preferred assignor changed from "uniform" to "range"
- Group epoch remains at 4

#### Test Assertions

```java
// After member 1 changes (no majority shift)
assertEquals(groupEpochBefore, groupEpochAfterFirstChange);

// After member 2 changes (majority shifts to "range")
assertEquals(Optional.of("range"), group.preferredServerAssignor());

// BUG: Epoch should be bumped when majority assignor changes
assertNotEquals(
    groupEpochAfterFirstChange,
    groupEpochAfterSecondChange,
    "Group epoch should be bumped when preferred assignor changes"
);
```

#### Test Result
**Status**: ❌ **FAILED**
```
AssertionFailedError: Group epoch should be bumped when preferred assignor
changes from 'uniform' to 'range' ==> expected: not equal but was: <4>
```

---

### 3. testSingleMemberAssignorChangeDoesNotBumpEpoch()

#### Purpose
Verify that changing a **single member's** assignor preference does NOT bump the epoch when the majority (preferred) assignor remains unchanged. This is a negative test to ensure the fix is precise.

#### Test Scenario

**Setup**:
- Create a consumer group with 3 members
- Topic: "foo" with 6 partitions
- Two assignors available: "uniform" and "range"

**Test Steps**:

1. **All Members Join with "uniform" assignor**:
   ```
   Member 1: assignor="uniform"
   Member 2: assignor="uniform"
   Member 3: assignor="uniform"
   ```
   - Preferred assignor: "uniform" (3 votes)

2. **Only Member 1 Changes to "range"**:
   ```
   Member 1: Updates to assignor="range"
   ```
   - Assignor votes: range=1, uniform=2
   - Preferred assignor: still "uniform" (majority)

#### Expected Behavior

✅ **Epoch should NOT be bumped**
- Preferred assignor is still "uniform" (2 vs 1)
- Individual member preference change doesn't affect majority

✅ **No rebalance should be triggered**

#### Actual Behavior

✅ **Epoch correctly remains unchanged**
- Test passes as expected

#### Test Assertions

```java
// Preferred assignor should still be "uniform" (majority)
assertEquals(Optional.of("uniform"), group.preferredServerAssignor());

// Epoch should NOT be bumped
assertEquals(
    groupEpochBefore,
    groupEpochAfter,
    "Group epoch should NOT be bumped when a single member's preference " +
    "changes but majority assignor remains same"
);
```

#### Test Result
**Status**: ✅ **PASSED**

This test validates that the fix will be precise and only bump the epoch when the **preferred (majority)** assignor actually changes, not on every individual member preference change.

---

## Technical Details

### Helper Methods

The test class includes helper methods to reduce code duplication:

#### setupContext()
```java
private GroupMetadataManagerTestContext setupContext(
    Uuid fooTopicId,
    String fooTopicName,
    int partitions,
    MockPartitionAssignor... assignors
)
```
Creates a test context with metadata image and configured assignors.

#### joinGroup()
```java
private CoordinatorResult<ConsumerGroupHeartbeatResponseData, CoordinatorRecord> joinGroup(
    GroupMetadataManagerTestContext context,
    String groupId,
    String memberId,
    String instanceId,
    String assignor,
    String topicName
)
```
Sends a consumer group heartbeat to join a member with specified assignor.

### Assignor Configurations

#### Uniform Assignor
Distributes partitions evenly across members:
- 4 partitions, 2 members → each gets 2 partitions
- 6 partitions, 3 members → each gets 2 partitions

#### Range Assignor
Assigns contiguous partition ranges:
- 4 partitions, 2 members → member1 gets [0,1,2], member2 gets [3]
- 6 partitions, 3 members → each gets 2 partitions

The different distribution strategies allow the tests to verify that assignments actually change when the assignor changes.

---

## Root Cause Analysis

### Current Code Location

**File**: `group-coordinator/src/main/java/org/apache/kafka/coordinator/group/GroupMetadataManager.java`

**Method**: `consumerGroupHeartbeat()` (private method, around line 2304)

**Problem Code** (lines 2387-2394):
```java
boolean bumpGroupEpoch =
    // Bumping the group epoch signals that the target assignment should be updated. We bump
    // the group epoch when the member has changed its subscribed topic names or the member
    // has changed its subscribed topic regex to a regex that is already resolved. We avoid
    // bumping the group epoch when the new subscribed topic regex has not been resolved
    // yet, since we will have to update the target assignment again later.
    subscribedTopicNamesChanged ||
    updateRegularExpressionStatus == UpdateRegularExpressionStatus.REGEX_UPDATED_AND_RESOLVED;
```

### Issue

The `bumpGroupEpoch` flag only considers:
- ✅ Changes to subscribed topic names
- ✅ Changes to subscribed topic regex
- ❌ **Changes to preferred server assignor** (MISSING)

### Impact

When `bumpGroupEpoch` is false:
1. Group epoch is not incremented
2. Condition `groupEpoch > group.assignmentEpoch()` remains false
3. `maybeUpdateTargetAssignment()` does not compute new assignment
4. Members receive stale assignments from the old assignor

---

## Expected Fix

The fix should:

1. **Compute the preferred assignor BEFORE member update**:
   ```java
   Optional<String> oldPreferredAssignor = group.preferredServerAssignor();
   ```

2. **Update the member** (existing code)

3. **Compute the preferred assignor AFTER member update**:
   ```java
   Optional<String> newPreferredAssignor =
       group.computePreferredServerAssignor(member, updatedMember);
   ```

4. **Check if preferred assignor changed**:
   ```java
   boolean preferredAssignorChanged =
       !oldPreferredAssignor.equals(newPreferredAssignor);
   ```

5. **Include in bumpGroupEpoch condition**:
   ```java
   boolean bumpGroupEpoch =
       subscribedTopicNamesChanged ||
       updateRegularExpressionStatus == UpdateRegularExpressionStatus.REGEX_UPDATED_AND_RESOLVED ||
       preferredAssignorChanged;  // NEW
   ```

---

## Running the Tests

### Execute All Tests
```bash
./gradlew group-coordinator:test --tests AssignorChangeTest
```

### Execute Specific Test
```bash
./gradlew group-coordinator:test --tests AssignorChangeTest.testStaticMembersRejoinWithDifferentAssignor
```

### Expected Results Before Fix

```
AssignorChangeTest.testStaticMembersRejoinWithDifferentAssignor()       FAILED
AssignorChangeTest.testMajorityAssignorChangeTriggersRebalance()        FAILED
AssignorChangeTest.testSingleMemberAssignorChangeDoesNotBumpEpoch()     PASSED

3 tests completed, 2 failed
```

### Expected Results After Fix

```
AssignorChangeTest.testStaticMembersRejoinWithDifferentAssignor()       PASSED
AssignorChangeTest.testMajorityAssignorChangeTriggersRebalance()        PASSED
AssignorChangeTest.testSingleMemberAssignorChangeDoesNotBumpEpoch()     PASSED

3 tests completed, 3 passed
```

---

## Key Insights from Tests

### 1. Preferred Assignor = Majority Assignor

The "preferred" server assignor is determined by majority vote among group members. In `ConsumerGroup.preferredServerAssignor()`:

```java
public Optional<String> preferredServerAssignor() {
    return serverAssignors.entrySet().stream()
        .max(Map.Entry.comparingByValue())
        .map(Map.Entry::getKey);
}
```

The fix must detect when this **majority** assignor changes, not when individual member preferences change.

### 2. Precision is Important

The passing test `testSingleMemberAssignorChangeDoesNotBumpEpoch()` proves that:
- Individual member preference changes should NOT trigger rebalance
- Only when the **majority shifts** should the epoch be bumped
- The fix must be precise to avoid unnecessary rebalances

### 3. Static vs Dynamic Members

The bug affects both:
- **Static members** (with instance IDs) - the primary issue scenario
- **Dynamic members** (without instance IDs) - also affected by assignor changes

The tests cover static members, but the fix will apply to both types.

### 4. Leave/Rejoin vs In-Place Change

The bug manifests in two scenarios:
- **Leave and rejoin** with different assignor (test 1)
- **In-place assignor change** without leaving (test 2)

Both scenarios require the same fix: detect preferred assignor changes.

---

## Edge Cases Covered

### Multiple Assignors
Tests use two assignors ("uniform" and "range") with different partition distribution strategies to ensure assignments actually change.

### Tie-Breaking
When assignor votes are tied (e.g., 2 uniform, 2 range in a 4-member group), the `max()` operation on map entries will consistently select one based on natural ordering. The tests avoid ties by using odd-numbered member counts (2 or 3 members).

### Empty Groups
The tests cover the transition through empty groups (all members leave) to ensure state is properly maintained.

### Static Member Instance IDs
Static members use instance IDs (`instance-1`, `instance-2`) which persist across leave/rejoin cycles, making them ideal for testing this scenario.

---

## Integration with Existing Code

### Compatible with Existing Patterns

The tests follow Kafka's existing test patterns:

- Use `GroupMetadataManagerTestContext` for test setup
- Use `MockPartitionAssignor` for controllable partition assignment
- Use `ConsumerGroupHeartbeatRequestData` for heartbeat requests
- Follow naming conventions: `test{Scenario}{ExpectedBehavior}()`

### Minimal Dependencies

The tests only depend on:
- Existing test infrastructure (`GroupMetadataManagerTestContext`)
- Standard JUnit 5 assertions
- Core group coordinator classes

### No Production Code Changes (Yet)

The tests are written against the current (buggy) code and intentionally fail. Once the fix is implemented in `GroupMetadataManager.java`, these same tests will pass without modification.

---

## Conclusion

These test cases provide comprehensive coverage of the server-side assignor change bug:

✅ **Reproduce the exact issue** - Static members leave/rejoin scenario
✅ **Cover alternative scenarios** - In-place assignor changes
✅ **Validate precision** - Don't trigger on minority changes
✅ **Verify actual behavior** - Check partition assignments, not just epochs
✅ **Follow Kafka patterns** - Integration-ready test code

The failing tests confirm the bug exists and will serve as regression tests once the fix is implemented.

---

## Test Case 4: testStaticMembersRejoinWithNewServerAssignor

### Purpose
Tests the precision of the assignor change detection: verifies that the group epoch is only bumped when the **majority (preferred) assignor** changes, not when individual members rejoin with different assignors.

### Test Scenario

**Setup**:
- Create a consumer group with 3 static members
- Topic: "foo" with 6 partitions
- Two assignors available: "uniform" and "range"
- All members initially using "uniform" assignor at epoch 10

**Initial State**:
```
Member 1 (instance-id-1): partitions [0, 1], assignor "uniform", epoch 10
Member 2 (instance-id-2): partitions [2, 3], assignor "uniform", epoch 10
Member 3 (instance-id-3): partitions [4, 5], assignor "uniform", epoch 10
Group epoch: 10
Assignment epoch: 10
Preferred assignor: "uniform" (votes: uniform=3)
```

**Test Steps**:

1. **All three members leave** (epoch -2):
   ```
   Member 1 → epoch -2
   Member 2 → epoch -2
   Member 3 → epoch -2
   ```
   - All members temporarily leave but remain in group with epoch -2
   - Group epoch: still 10
   - Preferred assignor: still "uniform" (members at epoch -2 still counted)

2. **Member 2 rejoins with "range" assignor**:
   ```
   New member ID for instance-id-2 rejoins with assignor "range"
   ```
   - Assignor vote count: uniform=2 (members 1 & 3 at epoch -2), range=1 (member 2 active)
   - Preferred assignor: still "uniform" (majority)
   - **Expected**: Group epoch remains at 10, no rebalance
   - **Expected**: Member 2 gets back its existing assignment [2, 3] at epoch 10

3. **Member 3 rejoins with "range" assignor**:
   ```
   New member ID for instance-id-3 rejoins with assignor "range"
   ```
   - Assignor vote count: uniform=1 (member 1 at epoch -2), range=2 (members 2 & 3 active)
   - Preferred assignor: NOW "range" (majority shifted!)
   - **Expected**: Group epoch bumps to 11, rebalance triggered
   - **Expected**: New target assignment computed with "range" assignor
   - **Expected**: Member 3 gets assignment [4, 5] at epoch 11

### Expected Behavior

✅ **After Member 2 rejoins**:
- Group epoch: 10 (no change)
- Preferred assignor: "uniform" (no change)
- Member 2 assignment: [2, 3] at epoch 10
- No rebalance triggered

✅ **After Member 3 rejoins**:
- Group epoch: 11 (bumped!)
- Preferred assignor: "range" (changed!)
- Member 3 assignment: [4, 5] at epoch 11
- Rebalance triggered, new target assignment computed

### Key Validation Points

1. **Members at epoch -2 are counted** in the preferred assignor majority calculation
2. **Epoch is NOT bumped** when a minority of members rejoin with different assignor
3. **Epoch IS bumped** when the majority (preferred) assignor actually changes
4. **Static member replacement** works correctly with new member IDs
5. **Precision**: Only trigger rebalance when truly necessary (majority shift)

### Test Code

```java
@Test
public void testStaticMembersRejoinWithNewServerAssignor() {
    String groupId = "fooup";
    String memberId1 = Uuid.randomUuid().toString();
    String memberId2 = Uuid.randomUuid().toString();
    String memberId3 = Uuid.randomUuid().toString();
    String member2RejoinId = Uuid.randomUuid().toString();
    String member3RejoinId = Uuid.randomUuid().toString();

    Uuid fooTopicId = Uuid.randomUuid();
    String fooTopicName = "foo";

    MockPartitionAssignor uniformAssignor = new MockPartitionAssignor("uniform");
    MockPartitionAssignor rangeAssignor = new MockPartitionAssignor("range");

    // ... setup code ...

    // All three members leave
    for (var entry : List.of(
        Map.entry(memberId1, "instance-id-1"),
        Map.entry(memberId2, "instance-id-2"),
        Map.entry(memberId3, "instance-id-3")
    )) {
        context.consumerGroupHeartbeat(/* leave request with epoch -2 */);
    }

    // Member 2 rejoins with "range" - preferred still "uniform", no epoch bump
    CoordinatorResult<...> rejoinResult2 = context.consumerGroupHeartbeat(
        /* rejoin with "range" assignor */
    );

    // Expected: epoch 10, assignment [2, 3]
    assertResponseEquals(
        new ConsumerGroupHeartbeatResponseData()
            .setMemberEpoch(10)
            .setAssignment(/* partitions [2, 3] */),
        rejoinResult2.response()
    );

    // Member 3 rejoins with "range" - preferred shifts to "range", epoch bumps
    CoordinatorResult<...> rejoinResult3 = context.consumerGroupHeartbeat(
        /* rejoin with "range" assignor */
    );

    // Expected: epoch 11, assignment [4, 5]
    assertResponseEquals(
        new ConsumerGroupHeartbeatResponseData()
            .setMemberEpoch(11)
            .setAssignment(/* partitions [4, 5] */),
        rejoinResult3.response()
    );
}
```

### Test Result

**Status**: ❌ **FAILED** (Reveals issue with current fix implementation)

**Error**:
```
NullPointerException: Cannot invoke "org.apache.kafka.coordinator.group.api.assignor.GroupAssignment.members()" because "newGroupAssignment" is null
```

**Root Cause**:
The current fix excludes members with epoch -2 from the preferred assignor calculation. When member 2 rejoins:
- Only member 2 (with "range") is counted
- Preferred assignor becomes "range" (not "uniform")
- Group epoch bumps to 11 prematurely
- Range assignor is invoked but has no prepared assignment → NullPointerException

**What This Reveals**:
The fix is too aggressive. Members at epoch -2 should still be counted in the preferred assignor majority calculation. Only when the actual majority shifts should the epoch bump.

### Implications for Fix

The original fix needs to be revised:

❌ **Current approach**: Exclude epoch -2 members from preferred assignor calculation
- Problem: Causes premature epoch bumps when minority rejoins with different assignor
- Problem: Doesn't respect majority voting semantics

✅ **Correct approach**: Include epoch -2 members in preferred assignor calculation
- Keep all members (including epoch -2) in the vote count
- Only bump epoch when the preferred (majority) assignor truly changes
- This ensures precision: rebalance only when necessary

### Edge Case Insights

This test case reveals critical edge cases:

1. **Partial rejoin scenario**: Not all members rejoin at once
2. **Minority vs majority**: Individual member changes shouldn't trigger rebalance
3. **Static member state**: Members at epoch -2 are "temporarily departed" but still part of the group
4. **Voting semantics**: All members vote on preferred assignor, regardless of epoch
5. **Rebalance precision**: Only rebalance when the outcome would actually differ

This test is essential for validating that the fix is precise and doesn't cause unnecessary rebalances.
