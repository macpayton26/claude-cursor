# Consumer group: preferred server assignor change (KIP-848)

This document describes a regression test for a bug in `GroupMetadataManager.consumerGroupHeartbeat` where the group epoch is not bumped when the **group’s preferred (majority) server-side assignor** changes after static members leave and rejoin with a different assignor. Without a group-epoch bump, `maybeUpdateTargetAssignment` treats the assignment as up to date (`assignmentEpoch >= groupEpoch`) and returns the **previous** target assignment.

## Test location

| Item | Value |
|------|--------|
| Class | `org.apache.kafka.coordinator.group.GroupMetadataManagerTest` |
| Method | `testStaticMemberRejoinRecomputesTargetAssignmentWhenPreferredServerAssignorChanges` |
| File | `group-coordinator/src/test/java/org/apache/kafka/coordinator/group/GroupMetadataManagerTest.java` |

## Scenario (high level)

1. **Preloaded group state** via `ConsumerGroupBuilder`: one stable static member using server assignor **`uniform`**, with `groupEpoch` and `assignmentEpoch` both **10**, subscription to topic `foo`, and target/current assignment **`[0, 1, 2]`** (six partitions exist on the broker metadata image).
2. **Two** `MockPartitionAssignor` instances are registered: names **`uniform`** and **`range`** (via `GroupCoordinatorConfig.CONSUMER_GROUP_ASSIGNORS_CONFIG`).
3. Only **`range`** is prepared for the rejoin: it returns partitions **`[3, 4, 5]`** for the **new member id** used on rejoin (proving which assignor ran).
4. **Static temporary leave**: `ConsumerGroupHeartbeat` with `memberEpoch == LEAVE_GROUP_STATIC_MEMBER_EPOCH` (`-2`).
5. **Rejoin**: full heartbeat with `memberEpoch == 0`, same subscription, **`serverAssignor("range")`**, new `memberId`, same `instanceId`.

## Expected vs buggy behavior

- **Expected (after fix):** The coordinator recomputes the target assignment because the preferred assignor changed from `uniform` to `range`. The response assignment for `foo` should be **`[3, 4, 5]`** (what `range`’s mock returns).
- **Bug (before fix):** `bumpGroupEpoch` does not account for preferred assignor changes when subscriptions are unchanged, so `groupEpoch` is not increased and `maybeUpdateTargetAssignment` skips recomputation. The client still sees **`[0, 1, 2]`**.

## Assertion

The test checks the rejoin response’s `assignment.topicPartitions()` for topic `foo`:

```text
expected: [3, 4, 5]   (range assignor output)
actual (buggy): [0, 1, 2]   (stale uniform-era target)
```

## Fix (coordinator)

`GroupMetadataManager` compares the effective preferred assignor before and after the member update:

- **Before:** `group.preferredServerAssignor().orElse(defaultConsumerGroupAssignor.name())`
- **After:** `group.computePreferredServerAssignor(member, updatedMember).orElse(defaultConsumerGroupAssignor.name())`

If they differ, `bumpGroupEpoch` is set so `updateSubscriptionMetadata` bumps the epoch and `maybeUpdateTargetAssignment` recomputes. Because `computePreferredServerAssignor` applies the full count transition (decrement old, increment new), the epoch bumps only when the **majority** winner changes, not when a lone member’s preference changes without altering the winner.

## Related production code

- `GroupMetadataManager.consumerGroupHeartbeat` — `bumpGroupEpoch` now includes preferred server assignor changes (via `consumerGroupPreferredServerAssignorChanged`).
- `ConsumerGroup.computePreferredServerAssignor` / `preferredServerAssignor` — majority over `serverAssignors`.
- `maybeUpdateTargetAssignment` (consumer group) — early exit when `group.assignmentEpoch() >= groupEpoch`.

## Running the test

```bash
./gradlew :group-coordinator:test \
  --tests 'org.apache.kafka.coordinator.group.GroupMetadataManagerTest.testStaticMemberRejoinRecomputesTargetAssignmentWhenPreferredServerAssignorChanges'
```
