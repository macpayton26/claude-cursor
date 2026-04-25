# Report: `testNoCycles` (user specification) vs current implementation

## Test execution

**Command:**

```bash
./gradlew :connect:mirror:test --tests org.apache.kafka.connect.mirror.MirrorSourceConnectorTest.testNoCycles
```

**Result:** `BUILD FAILED` — 1 test completed, 1 failed.

**JUnit message:**

```text
org.opentest4j.AssertionFailedError: should not allow cycles ==> expected: <false> but was: <true>
    at org.apache.kafka.connect.mirror.MirrorSourceConnectorTest.testNoCycles(MirrorSourceConnectorTest.java:155)
```

**Meaning:** The first assertion in the user-provided test expects `shouldReplicateTopic("source.topic1")` to be **false**, but `MirrorSourceConnector` currently returns **true** for that topic under `DefaultReplicationPolicy` and `SourceAndTarget("source", "target")`.

## Why the implementation returns `true` for `source.topic1`

- **`isCycle`:** For `source.topic1`, `topicSource` is `source`, which is not equal to the target alias `target`, so the method recurses on the upstream segment `topic1`. For `topic1` there is no `topicSource`, so no cycle is detected.
- **Heartbeats mirror guard:** `isHeartbeatsAlreadyMirroredForThisSource` applies only when `isHeartbeatsTopic` is true. `source.topic1` is not a heartbeats topic (`originalTopic` is `topic1`, not `heartbeats`).
- **Topic filter:** The test uses `x -> true`, so the topic is included.

Therefore `shouldReplicateTopic("source.topic1")` remains **allowed** today, which contradicts the first `assertFalse` in the user specification.

## Internal contradiction in the user-provided first block

On the **same** `MirrorSourceConnector` instance (same policy, same `SourceAndTarget`, same filters), the specification requires:

1. `assertFalse(connector.shouldReplicateTopic("source.topic1"), "should not allow cycles");`
2. Later: `assertTrue(connector.shouldReplicateTopic("source.topic1"), "should allow anything else");`

`shouldReplicateTopic("source.topic1")` is a single boolean. It cannot be both `false` and `true`. Even if production were changed so the first assertion passed, the second would fail unless one of these lines is removed or the connector is reconfigured between them.

## Second block (Identity replication policy)

After reassigning `connector` with `IdentityReplicationPolicy` configured with `source.cluster.alias` = `source`, the test expects **all** listed topics (including `source.topic1`, `target.topic1`, etc.) to replicate (`assertTrue`). That block was **not reached** in the failing run because the failure occurred in the first block at line 155.

## Source of truth

The verbatim user test is stored in **`testUser.md`**.
