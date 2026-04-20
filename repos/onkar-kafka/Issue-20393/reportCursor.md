# Test Execution Report

## Scope

Validated the user-provided regression test:

- `testStickyNodeDoesNotUseStaleIpOnReconnect`
- File: `clients/src/test/java/org/apache/kafka/clients/NetworkClientTest.java`

## Setup Applied

- Added required import:
  - `java.io.IOException`
- Added the test method exactly as provided (same logic and assertions).

## Command Run

```bash
./gradlew :clients:test --tests org.apache.kafka.clients.NetworkClientTest.testStickyNodeDoesNotUseStaleIpOnReconnect
```

## Findings

- Build status: **SUCCESS**
- Test status: **PASSED**
- Test executor output confirms:
  - `NetworkClientTest > testStickyNodeDoesNotUseStaleIpOnReconnect() PASSED`
- No linter errors were reported in the modified test file.

## Interpretation

The fix in `TelemetrySender` correctly refreshes sticky node host/port from current metadata before reconnect decisions.  
In the simulated disconnect/reconnect sequence with same node id and changed IP, reconnect uses the fresh IP instead of stale sticky-node IP.

