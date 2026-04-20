# Telemetry Sticky Node Regression Test

## Test Case Name

`testTelemetryStickyNodeRefreshesWhenHostChangesForSameNodeId`

## File Location

`clients/src/test/java/org/apache/kafka/clients/NetworkClientTest.java`

## Issue Covered

This test reproduces a stale telemetry `stickyNode` problem in `NetworkClient.TelemetrySender`.

When a broker with the same node id is now represented by a different host/IP, telemetry can keep using a stale `stickyNode` host.  
That stale host can be reused for connection attempts, which may lead the client to connect to the wrong broker/cluster.

## Scenario

- Active connection state is built for node id `0` with host `localhost`.
- Telemetry sender is forced to hold a stale sticky node for node id `0` but host `127.0.0.2`.
- A telemetry poll runs.

Expected: telemetry should refresh sticky node to the current node identity/host (`localhost`).  
Current behavior: telemetry keeps stale sticky host (`127.0.0.2`).

## Test Setup Summary

1. Build a `NetworkClient` with:
   - `TestMetadataUpdater` containing `Node(id=0, host=localhost, port=1969)`
   - mocked `ClientTelemetrySender` (`timeToNextUpdate = 0`)
2. Establish readiness for the updated node.
3. Inject stale telemetry sticky node via reflection:
   - `Node(id=0, host=127.0.0.2, port=1969)`
4. Call `client.poll(...)` to trigger telemetry update path.
5. Assert telemetry connected node equals the updated node.

## Assertion

The test asserts:

- `client.telemetryConnectedNode()` must equal `Node(id=0, host=localhost, port=1969)`

## Current Result (Intentional Red Test)

The test fails on current code:

- **expected**: `localhost:1969 (id: 0 ...)`
- **actual**: `127.0.0.2:1969 (id: 0 ...)`

This confirms the stale `stickyNode` host is not refreshed when node id remains the same but host mapping changes.

## Command Used

```bash
./gradlew :clients:test --tests org.apache.kafka.clients.NetworkClientTest.testTelemetryStickyNodeRefreshesWhenHostChangesForSameNodeId
```

## Actual Test Method

```java
@Test
public void testTelemetryStickyNodeRefreshesWhenHostChangesForSameNodeId() throws Exception {
    Node updatedNode = new Node(node.id(), "localhost", node.port());
    Node staleStickyNode = new Node(node.id(), "127.0.0.2", node.port());
    TestMetadataUpdater metadataUpdater = new TestMetadataUpdater(Collections.singletonList(updatedNode));
    ClientTelemetrySender mockClientTelemetrySender = mock(ClientTelemetrySender.class);
    when(mockClientTelemetrySender.timeToNextUpdate(anyLong())).thenReturn(0L);
    GetTelemetrySubscriptionsRequest.Builder requestBuilder = new GetTelemetrySubscriptionsRequest.Builder(
        new GetTelemetrySubscriptionsRequestData(), true);
    when(mockClientTelemetrySender.createRequest()).thenReturn(Optional.of(requestBuilder));

    NetworkClient client = new NetworkClient(metadataUpdater, null, selector, "mock", Integer.MAX_VALUE,
        reconnectBackoffMsTest, reconnectBackoffMaxMsTest, 64 * 1024, 64 * 1024,
        defaultRequestTimeoutMs, connectionSetupTimeoutMsTest, connectionSetupTimeoutMaxMsTest,
        time, false, new ApiVersions(), null, new LogContext(), new DefaultHostResolver(), mockClientTelemetrySender,
        Long.MAX_VALUE, MetadataRecoveryStrategy.NONE);

    client.ready(updatedNode, time.milliseconds());
    time.sleep(connectionSetupTimeoutMaxMsTest);
    client.poll(0, time.milliseconds());
    assertTrue(client.isReady(updatedNode, time.milliseconds()));

    Object telemetrySender = TestUtils.fieldValue(client, NetworkClient.class, "telemetrySender");
    TestUtils.setFieldValue(telemetrySender, "stickyNode", staleStickyNode);

    client.poll(0, time.milliseconds());

    assertEquals(updatedNode, client.telemetryConnectedNode(),
        "Telemetry sender should refresh stale sticky node when connection host changes");
}
```