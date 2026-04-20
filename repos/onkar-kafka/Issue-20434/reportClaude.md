# Test Findings Report: Server-Side Assignor Change Fix

**Date**: 2026-04-19
**Test**: `testStaticMembersRejoinWithNewServerAssignor`
**Status**: ❌ FAILED
**Severity**: HIGH - Reveals fundamental flaw in fix approach

---

## Executive Summary

The test case `testStaticMembersRejoinWithNewServerAssignor` was added to `GroupMetadataManagerTest.java` and executed against the current fix implementation. The test **FAILED**, revealing that the fix is **too aggressive** and doesn't correctly handle the majority voting semantics for preferred assignor selection.

**Key Finding**: The fix incorrectly excludes members with epoch -2 (temporarily departed static members) from the preferred assignor calculation, causing premature epoch bumps when only a minority of members rejoin with a different assignor.

---

## Test Execution Results

### Test Failure Details

**Exception**:
```
java.lang.NullPointerException: Cannot invoke "org.apache.kafka.coordinator.group.api.assignor.GroupAssignment.members()" because "newGroupAssignment" is null
    at org.apache.kafka.coordinator.group.modern.TargetAssignmentBuilder.newMemberAssignment(TargetAssignmentBuilder.java:550)
    at org.apache.kafka.coordinator.group.modern.TargetAssignmentBuilder.build(TargetAssignmentBuilder.java:507)
    at org.apache.kafka.coordinator.group.GroupMetadataManager.maybeUpdateTargetAssignment(GroupMetadataManager.java:3912)
```

**Location**: Line 27797 in GroupMetadataManagerTest.java

### What Happened

Looking at the test output logs (line 146):
```
[2026-04-19 21:24:35,273] INFO [GroupId fooup] Bumped group epoch to 11 with metadata hash -3751344233360913837.
```

**When**: Member 2 rejoined with "range" assignor

**What should have happened**:
- No epoch bump (epoch should remain at 10)
- Member 2 should get existing assignment at epoch 10

**What actually happened**:
- Epoch bumped to 11 prematurely
- Range assignor was invoked
- Range assignor returned null (not prepared for this scenario)
- NullPointerException when trying to build assignment

---

## Root Cause Analysis

### The Flawed Fix Logic

**Current Implementation** (in `ConsumerGroup.preferredServerAssignor()`):

```java
public Optional<String> preferredServerAssignor(long committedOffset) {
    // Rebuild counts from members, excluding those with epoch -2
    Map<String, Integer> counts = new HashMap<>();
    for (ConsumerGroupMember member : members.values()) {
        if (member.memberEpoch() != ConsumerGroupHeartbeatRequest.LEAVE_GROUP_STATIC_MEMBER_EPOCH) {
            member.serverAssignorName().ifPresent(name ->
                counts.compute(name, Utils::incValue)
            );
        }
    }
    // ...
}
```

**The Problem**: This excludes members at epoch -2 from voting

### Step-by-Step Breakdown

**Initial State**:
- Member 1: epoch -2, assignor "uniform"
- Member 2: epoch -2, assignor "uniform"
- Member 3: epoch -2, assignor "uniform"
- All at epoch -2 after leaving

**When Member 2 Rejoins with "range"**:

**Expected behavior**:
```
Vote count (including epoch -2 members):
  uniform: 2 (member 1, member 3)
  range: 1 (member 2)
Preferred assignor: "uniform" (majority)
Old preferred: "uniform"
New preferred: "uniform"
Preferred changed: FALSE
Epoch bump: NO
```

**Actual behavior with current fix**:
```
Vote count (excluding epoch -2 members):
  uniform: 0
  range: 1 (member 2 only)
Preferred assignor: "range" (only active member)
Old preferred: "uniform" (or empty)
New preferred: "range"
Preferred changed: TRUE
Epoch bump: YES (to 11)
Range assignor invoked: returns null → NullPointerException
```

### Why Excluding Epoch -2 Members Is Wrong

1. **Semantic Meaning**: Members at epoch -2 are "temporarily departed" but still part of the group
2. **Static Member Guarantee**: Static members retain their instance IDs and assignments across disconnects
3. **Majority Voting**: All members, including temporarily departed ones, contribute to the preferred assignor vote
4. **Rebalance Precision**: Rebalances should only occur when the preferred assignor actually changes based on true majority

---

## Test Scenario Deep Dive

### The Test's Three-Member Scenario

```
Initial: 3 members, all "uniform", epoch 10
├─ All leave (epoch -2)
├─ Member 2 rejoins with "range"
│  ├─ Expected: counts = {uniform: 2, range: 1}
│  ├─ Expected: preferred = "uniform" (majority)
│  ├─ Expected: NO epoch bump
│  └─ Expected: member gets old assignment at epoch 10
└─ Member 3 rejoins with "range"
   ├─ Expected: counts = {uniform: 1, range: 2}
   ├─ Expected: preferred = "range" (majority shifted!)
   ├─ Expected: epoch bump to 11
   └─ Expected: new assignment computed with "range"
```

### What the Test Validates

1. **Precision**: Only rebalance when majority actually shifts
2. **Gradual rejoin**: Handle partial group reconstitution
3. **Voting semantics**: All members vote, including temporarily departed
4. **Efficiency**: Avoid unnecessary rebalances from minority changes
5. **Correctness**: Use correct assignor based on true majority

---

## Impact Assessment

### Tests Affected

| Test Name | Status with Current Fix | Expected Status | Notes |
|-----------|------------------------|-----------------|-------|
| testStaticMembersRejoinWithDifferentAssignor | ✅ PASSING | ✅ PASSING | All members rejoin with same assignor |
| testMajorityAssignorChangeTriggersRebalance | ✅ PASSING | ✅ PASSING | No epoch -2 members involved |
| testSingleMemberAssignorChangeDoesNotBumpEpoch | ✅ PASSING | ✅ PASSING | No epoch -2 members involved |
| **testStaticMembersRejoinWithNewServerAssignor** | ❌ **FAILING** | ✅ PASSING | Partial rejoin with epoch -2 members |

### Why Other Tests Still Pass

The three tests in `AssignorChangeTest.java` don't fail because:

1. **testStaticMembersRejoinWithDifferentAssignor**: ALL members rejoin at once with the same new assignor
   - When all members rejoin, there are no epoch -2 members left to exclude
   - The preferred assignor changes from empty → "range" (all active members vote "range")

2. **testMajorityAssignorChangeTriggersRebalance**: No members at epoch -2
   - Members change assignor preference without leaving
   - All members active, no epoch -2 state

3. **testSingleMemberAssignorChangeDoesNotBumpEpoch**: No members at epoch -2
   - Members change assignor preference without leaving
   - All members active, no epoch -2 state

**The new test is unique** because it has members at epoch -2 while other members are active, revealing the flaw.

---

## Comparison: Original Fix vs Required Fix

### Current (Flawed) Approach

```java
// ConsumerGroup.preferredServerAssignor()
Map<String, Integer> counts = new HashMap<>();
for (ConsumerGroupMember member : members.values()) {
    // ❌ WRONG: Excludes epoch -2 members
    if (member.memberEpoch() != ConsumerGroupHeartbeatRequest.LEAVE_GROUP_STATIC_MEMBER_EPOCH) {
        member.serverAssignorName().ifPresent(name ->
            counts.compute(name, Utils::incValue)
        );
    }
}
```

**Problems**:
- ❌ Excludes temporarily departed members from voting
- ❌ Causes premature epoch bumps
- ❌ Triggers unnecessary rebalances
- ❌ Violates majority voting semantics

### Required (Correct) Approach

```java
// ConsumerGroup.preferredServerAssignor()
Map<String, Integer> counts = new HashMap<>();
for (ConsumerGroupMember member : members.values()) {
    // ✅ CORRECT: Include ALL members in voting
    member.serverAssignorName().ifPresent(name ->
        counts.compute(name, Utils::incValue)
    );
}
```

**Benefits**:
- ✅ Respects majority voting semantics
- ✅ Only bumps epoch when preferred assignor actually changes
- ✅ Avoids unnecessary rebalances
- ✅ Handles partial rejoin scenarios correctly

---

## Why the Original Bug Occurs Without This Fix

Let's trace through the original bug scenario without any fix:

**Original Bug Scenario** (no fix):
```
Initial: 2 members, "uniform", epoch 2
├─ Both leave (epoch -2)
└─ Both rejoin with "range"
   ├─ preferredServerAssignor() → uses serverAssignors map → includes epoch -2 members
   ├─ Counts: {uniform: 2} (from epoch -2 members) + {range: 2} (from rejoining members)
   ├─ Preferred: "uniform" (due to map ordering) or tie
   ├─ No detection of assignor change
   └─ bumpGroupEpoch: FALSE → No epoch bump → Bug!
```

The original bug happened because there was **no detection** of preferred assignor change at all.

### Why My Fix Worked for Original Tests

**With my fix** (excluding epoch -2):
```
Initial: 2 members, "uniform", epoch 2
├─ Both leave (epoch -2)
└─ Both rejoin with "range"
   ├─ preferredServerAssignor() → excludes epoch -2 members
   ├─ Counts: {range: 2} (only active members)
   ├─ Preferred: "range"
   ├─ Old preferred was empty or "uniform"
   ├─ Change detected!
   └─ bumpGroupEpoch: TRUE → Epoch bumps → Tests pass!
```

This worked because when ALL members rejoin together, excluding epoch -2 is OK (there are none left after rejoin).

### Why My Fix Fails for Partial Rejoin

**With my fix** (excluding epoch -2) on partial rejoin:
```
Initial: 3 members, "uniform", epoch 10
├─ All leave (epoch -2)
└─ Member 2 rejoins with "range" (members 1 & 3 still at epoch -2)
   ├─ preferredServerAssignor() → excludes members 1 & 3
   ├─ Counts: {range: 1} (only member 2)
   ├─ Preferred: "range" (false majority!)
   ├─ Old preferred was "uniform"
   ├─ Change detected (incorrectly!)
   └─ bumpGroupEpoch: TRUE → Premature epoch bump → Test fails!
```

This fails because excluding epoch -2 creates a false majority.

---

## Correct Fix Strategy

### The Right Approach

1. **Keep epoch -2 members in the count** for preferred assignor calculation
2. **Detect when preferred assignor changes** by comparing before/after
3. **Bump epoch** only when the majority (preferred) assignor actually changes

### Implementation Outline

**In GroupMetadataManager.consumerGroupHeartbeat()**:

```java
// 1. Capture old preferred assignor (include ALL members, even epoch -2)
Optional<String> oldPreferredAssignor = group.preferredServerAssignor();

// 2. Update member (replace old member with new member)
// ... existing code ...

// 3. Compute new preferred assignor (include ALL members)
Optional<String> newPreferredAssignor = group.preferredServerAssignor();

// 4. Detect change
boolean preferredAssignorChanged = !oldPreferredAssignor.equals(newPreferredAssignor);

// 5. Bump epoch if changed
boolean bumpGroupEpoch =
    subscribedTopicNamesChanged ||
    updateRegularExpressionStatus == UpdateRegularExpressionStatus.REGEX_UPDATED_AND_RESOLVED ||
    preferredAssignorChanged;
```

**In ConsumerGroup.preferredServerAssignor()**:

```java
public Optional<String> preferredServerAssignor(long committedOffset) {
    // Use serverAssignors map directly - it includes all members
    return serverAssignors.entrySet(committedOffset).stream()
        .max(Map.Entry.comparingByValue())
        .map(Map.Entry::getKey);
}
```

**Key Point**: The `serverAssignors` map already includes members at epoch -2. We should **NOT** rebuild it excluding them.

---

## Testing Strategy

### Tests Needed

After implementing the correct fix, the following tests should all pass:

1. ✅ **testStaticMembersRejoinWithDifferentAssignor** (AssignorChangeTest.java)
   - All members leave and rejoin with new assignor
   - Validates: Epoch bumps when all switch

2. ✅ **testMajorityAssignorChangeTriggersRebalance** (AssignorChangeTest.java)
   - Members change preference in-place
   - Validates: Epoch bumps when majority shifts

3. ✅ **testSingleMemberAssignorChangeDoesNotBumpEpoch** (AssignorChangeTest.java)
   - Single member changes preference
   - Validates: No epoch bump for minority change

4. ✅ **testStaticMembersRejoinWithNewServerAssignor** (GroupMetadataManagerTest.java)
   - Partial rejoin with different assignor
   - Validates: Precision - only bump when majority shifts

### Test Coverage Matrix

| Scenario | Epoch -2 Members | Assignor Change | Expected Epoch Bump | Test |
|----------|------------------|-----------------|---------------------|------|
| All rejoin with new assignor | Yes → No | All change | YES | Test 1 |
| In-place majority shift | No | Majority changes | YES | Test 2 |
| In-place minority shift | No | Minority changes | NO | Test 3 |
| Partial rejoin (minority) | Yes | Minority changes | NO | Test 4 |
| Partial rejoin (majority) | Yes | Majority changes | YES | Test 4 |

---

## Recommended Actions

### Immediate

1. **Revert the epoch -2 exclusion logic** in ConsumerGroup.java
   - Remove the conditional check that excludes epoch -2 members
   - Use the original `serverAssignors` map directly

2. **Keep the assignor change detection** in GroupMetadataManager.java
   - The detection logic is correct
   - The issue is only with how we count members

3. **Keep the rate limit bypass** in maybeUpdateTargetAssignment()
   - This part of the fix is correct
   - Bypassing rate limit on epoch bump is necessary

### Code Changes Required

**File**: `ConsumerGroup.java`

Remove the custom logic that excludes epoch -2 members. Use the original implementation:

```java
public Optional<String> preferredServerAssignor(long committedOffset) {
    return serverAssignors.entrySet(committedOffset).stream()
        .max(Map.Entry.comparingByValue())
        .map(Map.Entry::getKey);
}
```

**No changes needed** to `computePreferredServerAssignor(member, updatedMember)` - remove that method entirely and just call `preferredServerAssignor()` twice (before and after update).

### Testing

1. Run all 4 tests after making changes
2. Verify all tests pass
3. Run full group-coordinator test suite
4. Verify no regressions

---

## Technical Insights

### Understanding Static Member Epoch -2

**Epoch -2** (`LEAVE_GROUP_STATIC_MEMBER_EPOCH`) has special meaning:
- Static member has temporarily left
- Instance ID is retained
- Assignments are retained
- Member can rejoin with same instance ID
- **Member is still part of the group** for voting purposes

### Understanding serverAssignors Map

The `serverAssignors` map is a persistent structure that:
- Tracks each member's assignor preference
- Includes members at epoch -2
- Is updated when members join/leave/change preference
- Is used to determine preferred (majority) assignor

**The map already has the right data** - we just need to use it correctly.

### Why the Original Code Was Right

The original `preferredServerAssignor()` implementation was correct:

```java
public Optional<String> preferredServerAssignor(long committedOffset) {
    return serverAssignors.entrySet(committedOffset).stream()
        .max(Map.Entry.comparingByValue())
        .map(Map.Entry::getKey);
}
```

It includes all members (even epoch -2) because that's semantically correct for voting.

**What was missing** was the detection that preferred assignor changed and bumping the epoch accordingly. My fix added that detection, which was correct. The problem was I also changed the vote counting logic, which was wrong.

---

## Conclusion

The test `testStaticMembersRejoinWithNewServerAssignor` successfully revealed a critical flaw in the fix implementation:

**The Flaw**: Excluding members at epoch -2 from preferred assignor calculation violates majority voting semantics and causes premature epoch bumps.

**The Lesson**: Static members at epoch -2 are still part of the group and should participate in preferred assignor voting.

**The Solution**: Revert the epoch -2 exclusion logic while keeping the assignor change detection and rate limit bypass.

**Test Status**: The new test will pass once the fix is corrected to properly handle majority voting semantics.

---

## Appendix: Test Output Analysis

### Key Log Lines

```
Line 145: INFO [GroupId fooup] Static member with instance id instance-id-2 re-joins
Line 146: INFO [GroupId fooup] Bumped group epoch to 11 with metadata hash -3751344233360913837
```

**Analysis**: Epoch bumped when member 2 rejoined, but it shouldn't have because the preferred assignor was still "uniform" (majority: 2 uniform vs 1 range).

### Expected vs Actual

| Event | Expected Epoch | Actual Epoch | Expected Assignor | Actual Assignor |
|-------|----------------|--------------|-------------------|-----------------|
| Member 2 rejoins | 10 | 11 ❌ | "uniform" | "range" ❌ |
| Member 3 rejoins | 11 | N/A (crashed) | "range" | N/A |

The test never reached member 3's rejoin because it crashed when member 2 rejoined prematurely triggered the range assignor.

---

**Report Date**: 2026-04-19
**Report Author**: Claude Sonnet 4.5
**Status**: Analysis Complete - Corrective Actions Identified
