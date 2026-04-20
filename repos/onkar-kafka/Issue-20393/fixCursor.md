# Fix Summary: Telemetry Sticky Node Stale Host/IP

## Problem

`NetworkClient.TelemetrySender` reused a sticky broker node (`stickyNode`) by node id.  
If broker host/IP changed for the same node id (common in Kubernetes replacement scenarios), telemetry could continue using stale host data from `stickyNode`.

Because readiness/connect checks were keyed by node id (`node.idString()`), stale host data could survive:

- `canSendRequest(nodeId, now)` could pass based on current connection state for that node id, even when `stickyNode.host()` was stale.
- On reconnect path, `initiateConnect(node, now)` used `node.host()` from stale `stickyNode`, potentially writing stale host/IP into connection state.

This could lead to connecting to an unintended endpoint and fetching wrong metadata.

## Code Change

File updated:

- `clients/src/main/java/org/apache/kafka/clients/NetworkClient.java`

### 1) Refresh sticky node before telemetry send/connect logic

In `TelemetrySender.maybeUpdate(long now)`:

- Added a pre-check that refreshes `stickyNode` from current metadata if it is non-null.
- If the node id no longer exists, sticky node is cleared (`null`) so next selection uses normal least-loaded flow.

### 2) Added helper: `maybeUpdateStickyNode(Node node)`

Behavior:

- Looks up the current node entry by id from `metadataUpdater.fetchNodes()`.
- Returns:
  - current metadata node when found
  - `null` when node id is absent
- Logs when host/port changed and sticky node is refreshed.

This ensures telemetry operations always use up-to-date host/port data for a given node id.

### 3) Minor import update

- Added `java.util.Objects` for host equality checks.

## Why This Fix Works

The stale-state bug depended on node-id-based checks not validating host freshness.  
This fix aligns sticky node identity with current metadata before:

- `canSendRequest(...)` path
- reconnect path (`connectionStates.canConnect(...)` + `initiateConnect(...)`)

As a result, telemetry cannot keep an old host/IP for the same node id, and reconnect attempts use current broker address info.

## Test Coverage and Validation

### Added regression test

- `testTelemetryStickyNodeRefreshesWhenHostChangesForSameNodeId`
- File: `clients/src/test/java/org/apache/kafka/clients/NetworkClientTest.java`

The test simulates:

- active node id with updated host
- stale telemetry sticky node with same id but old host
- telemetry poll execution

Assertion:

- sticky telemetry node must refresh to updated node/host

### Execution result

Ran:

```bash
./gradlew :clients:test --tests org.apache.kafka.clients.NetworkClientTest.testTelemetryStickyNodeRefreshesWhenHostChangesForSameNodeId --tests org.apache.kafka.clients.NetworkClientTest.testTelemetryRequest
```

Result:

- `testTelemetryStickyNodeRefreshesWhenHostChangesForSameNodeId` PASSED
- `testTelemetryRequest` PASSED

## Scope

The change is intentionally narrow:

- No unrelated refactors
- No protocol changes
- No behavior changes outside telemetry sticky-node refresh logic

