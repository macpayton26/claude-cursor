# Mirror Maker 2: Recursive `kafka.*.heartbeats` Topics — Test Case

## Background

Mirror Maker 2 (MM2) emits a `heartbeats` topic on the target cluster and, by default, replicates heartbeats from the source even when the topic filter (for example `az.*`) does not include them (`heartbeats.replication.enabled` defaults to true in `MirrorSourceConfig`).

If **source and target `bootstrap.servers` point at overlapping brokers** (common misconfiguration or lab setups), the source metadata can list both:

- the real `heartbeats` topic, and  
- a previously created mirror name such as `kafka.heartbeats` (from `DefaultReplicationPolicy`: `formatRemoteTopic("kafka", "heartbeats")`).

`ReplicationPolicy.isHeartbeatsTopic` treats any topic whose logical original name is `heartbeats` as a heartbeats topic, so `kafka.heartbeats`, `kafka.kafka.heartbeats`, and so on all qualify. `MirrorSourceConnector.isCycle` does not treat “first segment equals **source** cluster alias” as a cycle (it focuses on the **target** alias in the name chain). The connector therefore keeps replicating and prepending the source alias, producing the long `kafka.kafka....heartbeats` chains described in the issue.

## Intended behavior (specification for a future fix)

For a replication flow with source alias `kafka` and target alias `backup`, topics that are already mirrored heartbeats **for this source alias**—for example `kafka.heartbeats` and `kafka.kafka.heartbeats`—should **not** be selected for replication again, so the recursion stops. Legitimate upstream names such as `other.heartbeats` when this flow’s source is `kafka` should still replicate (first segment is not the current source alias in that scenario for the nested case; the important guard is “already prefixed with **this** flow’s source alias”).

## Unit test

**Class:** `org.apache.kafka.connect.mirror.MirrorSourceConnectorTest`  
**Method:** `testShouldNotReplicateHeartbeatsAlreadyPrefixedWithSourceAlias`  
**Source file:** `connect/mirror/src/test/java/org/apache/kafka/connect/mirror/MirrorSourceConnectorTest.java`

The test builds a `MirrorSourceConnector` with:

- `SourceAndTarget("kafka", "backup")`  
- `DefaultReplicationPolicy`  
- A topic filter that only includes topics starting with `az.` (so heartbeats are included only via the heartbeats-replication path, mirroring a typical `kafka->backup.topics=az.*` setup)

It then asserts that replication is **disabled** for:

1. `kafka.heartbeats`  
2. `kafka.kafka.heartbeats`

### Code (reference)

```java
@Test
public void testShouldNotReplicateHeartbeatsAlreadyPrefixedWithSourceAlias() {
    DefaultReplicationPolicy policy = new DefaultReplicationPolicy();
    MirrorSourceConnector connector = new MirrorSourceConnector(
        new SourceAndTarget("kafka", "backup"),
        policy,
        topic -> topic.startsWith("az."),
        getConfigPropertyFilter());
    assertFalse(connector.shouldReplicateTopic("kafka.heartbeats"),
        "mirrored heartbeats already prefixed with this flow's source alias must not replicate again");
    assertFalse(connector.shouldReplicateTopic("kafka.kafka.heartbeats"),
        "deeply prefixed heartbeats must not replicate again for the same source alias");
}
```

## How to run

From the repository root:

```bash
./gradlew :connect:mirror:test \
  --tests org.apache.kafka.connect.mirror.MirrorSourceConnectorTest.testShouldNotReplicateHeartbeatsAlreadyPrefixedWithSourceAlias
```

## Current status

`MirrorSourceConnector` skips replication when `isHeartbeatsAlreadyMirroredForThisSource(topic)` is true: the topic is a heartbeats topic (per `ReplicationPolicy`) and its leading name segment equals this flow’s source cluster alias (`topicSource` from `DefaultReplicationPolicy` / heartbeat paths in `IdentityReplicationPolicy`). The unit test **passes** with that guard in place.

## Operational mitigations (no code change)

- Use disjoint broker endpoints for each MM2 cluster alias.  
- Set `emit.heartbeats.enabled=false` if heartbeats are not required.  
- Set `heartbeats.replication.enabled=false` on the source connector if heartbeats should follow the topic filter only.  
- Delete stray topics only on the **backup** cluster when rolling back tests; avoid deleting source user topics unintentionally.
