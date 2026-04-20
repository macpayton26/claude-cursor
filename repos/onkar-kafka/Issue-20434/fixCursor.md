# Fix summary: consumer group epoch when preferred server assignor changes (KIP-848)

## Problem

For consumer groups using the consumer protocol (KIP-848), if **all members** had left (e.g. static temporary leave) and **rejoined** with a different **server-side assignor** while subscriptions stayed the same, the coordinator could **reuse the previous target assignment**. Clients kept the old partition set instead of recomputing with the new majority assignor (e.g. `uniform` → `range`).

## Root cause

In `GroupMetadataManager.consumerGroupHeartbeat`, `bumpGroupEpoch` was driven only by **subscription** changes (topic names and resolved regex). It did **not** consider a change in the group’s **preferred (majority) server assignor**.

`maybeUpdateTargetAssignment` only recomputes when `group.assignmentEpoch() < groupEpoch`. If the group epoch was never bumped, `assignmentEpoch` stayed equal to `groupEpoch`, the method returned early, and the stale target assignment was still served.

## Solution

1. **Detect preferred-assignor changes** before persisting the member update, using the same effective naming rule as assignment:
   - **Before:** `group.preferredServerAssignor().orElse(defaultConsumerGroupAssignor.name())`
   - **After:** `group.computePreferredServerAssignor(member, updatedMember).orElse(defaultConsumerGroupAssignor.name())`

2. **OR** that condition into `bumpGroupEpoch` alongside the existing subscription/regex rules so `updateSubscriptionMetadata` still writes the new epoch and `maybeUpdateTargetAssignment` runs.

3. **Majority behavior:** `computePreferredServerAssignor` applies the full count transition (decrement old member’s assignor, increment new). The epoch bumps only when the **winning** assignor changes, not when a single member’s preference flips but the majority stays the same.

## Code

- **File:** `group-coordinator/src/main/java/org/apache/kafka/coordinator/group/GroupMetadataManager.java`
- **Helper:** `consumerGroupPreferredServerAssignorChanged`
- **Call site:** private `consumerGroupHeartbeat(...)` — `bumpGroupEpoch` now includes `preferredServerAssignorChanged`

## Regression test

- **Class:** `org.apache.kafka.coordinator.group.GroupMetadataManagerTest`
- **Method:** `testStaticMemberRejoinRecomputesTargetAssignmentWhenPreferredServerAssignorChanges`

Preloads a group with assignor `uniform` and assignment `[0,1,2]`; after static leave and rejoin with `range`, the mock assignor returns `[3,4,5]`. The test asserts the heartbeat response reflects the new assignor’s partitions.

## How to run the test

```bash
./gradlew :group-coordinator:test \
  --tests 'org.apache.kafka.coordinator.group.GroupMetadataManagerTest.testStaticMemberRejoinRecomputesTargetAssignmentWhenPreferredServerAssignorChanges'
```
