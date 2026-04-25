# Fix summary: Mirror Maker 2 recursive `kafka.*.heartbeats` topics

## Problem

With Mirror Maker 2, operators could see long chains of topic names such as `kafka.heartbeats`, `kafka.kafka.heartbeats`, `kafka.kafka.kafka.heartbeats`, and so on. This showed up when replication was misconfigured—most often when **source and target `bootstrap.servers` pointed at the same or overlapping brokers**—so the source cluster’s metadata listed both the real `heartbeats` topic and copies already renamed with the source cluster alias (for example `kafka.heartbeats`).

## Root cause

1. **Heartbeats replication** defaults to on (`heartbeats.replication.enabled`), so `MirrorSourceConnector` replicates heartbeats even when the topic filter (for example `az.*`) does not match them.

2. **`ReplicationPolicy.isHeartbeatsTopic`** treats any topic whose logical original name is `heartbeats` as a heartbeats topic, including already-mirrored names like `kafka.heartbeats`.

3. **`isCycle`** only blocks names whose prefix matches the **target** cluster alias as the chain is walked upward. It does **not** treat “first segment equals **source** alias on a heartbeats-shaped topic” as a cycle, so `kafka.heartbeats` was still eligible for replication. Each pass prepends the source alias again, producing unbounded `kafka.kafka…heartbeats` names.

## Solution

In `MirrorSourceConnector`, add an extra guard used by `shouldReplicateTopic`:

- **`isHeartbeatsAlreadyMirroredForThisSource(topic)`** returns true when the topic is a heartbeats topic **and** `replicationPolicy.topicSource(topic)` equals this connector’s **source** cluster alias (`sourceAndTarget.source()`).

That identifies topics that are **already** the mirror-format heartbeats image for this flow (for example `kafka.heartbeats` when the source alias is `kafka`) and skips replicating them, which stops the prefix loop. Legitimate cases such as `other.heartbeats` on a `kafka → backup` flow are unchanged because `topicSource` is `other`, not `kafka`.

## Code location

- **Production:** `connect/mirror/src/main/java/org/apache/kafka/connect/mirror/MirrorSourceConnector.java` — `shouldReplicateTopic`, new private method `isHeartbeatsAlreadyMirroredForThisSource`.

## Test

- **Unit test:** `MirrorSourceConnectorTest.testShouldNotReplicateHeartbeatsAlreadyPrefixedWithSourceAlias` in `connect/mirror/src/test/java/org/apache/kafka/connect/mirror/MirrorSourceConnectorTest.java`.
- **Run:**  
  `./gradlew :connect:mirror:test --tests org.apache.kafka.connect.mirror.MirrorSourceConnectorTest.testShouldNotReplicateHeartbeatsAlreadyPrefixedWithSourceAlias`

## Operational notes (still recommended)

- Prefer **disjoint** broker URLs per MM2 cluster alias in production.
- Optional: `emit.heartbeats.enabled=false` or `heartbeats.replication.enabled=false` if you do not need heartbeats replication behavior documented for your deployment.
