# Issue 1:
[Jira Issue KAFKA-20177](https://issues.apache.org/jira/browse/KAFKA-20177): Handle malformed partition.metadata without NullPointerException
- ### [Draft 1]
    - Context
        - (C1.1) The system uses `PartitionMetadataReadBuffer` to read partition metadata from a file (`partition.metadata`).
        - (C1.2) `partition.metadata` holds key/value pairs (like version and topic_id) and might be empty or truncated or contain malformed data.
    - Requirements
        - (Rq1.1) `PartitionMetadataReadBuffer` shall parse the metadata file in a null-safe manner, even when lines are null or empty.
        - (Rq1.2) The system shall explicitly validate key/value lines (such as `version` and `topic_id`).
        - (Rq1.3) If a UUID is malformed during parsing, the system shall throw an `IOException` instead of a `NullPointerException`.
        - (Rq1.4) Encountering an empty file or missing `topic_id` line shall be handled gracefully via the expected malformed file path.
    - Acceptance Criteria
        - (AC1.1) A malformed `partition.metadata` file fails with a controlled `IOException`, not a `NullPointerException`.
        - (AC1.2) Empty metadata files do not trigger `NullPointerException`.
        - (AC1.3) Missing `topic_id` line fails with `IOException`.
        - (AC1.4) Malformed UUID parsing or `ZERO_UUID` triggers `IOException`.
        - (AC1.5) Valid metadata files are parsed successfully and behavior remains unaffected.
        - (AC1.6) Integration tests verify that `PartitionMetadataFile.read()` surfaces a malformed file read as a `KafkaStorageException`.
- [Related Pull Request](https://github.com/apache/kafka/pull/21463)



# Issue 2:
[Jira Issue KAFKA-19809](https://issues.apache.org/jira/browse/KAFKA-19809): CheckStyle version upgrade: 10 -->> 12
- ### [Draft 1]
    - Context
        - (C2.1) The project currently uses CheckStyle version 10.20.2 (from November 2024) for enforcing coding standards.
        - (C2.2) CheckStyle version 12.0.1 (October 2025) has been released containing many rule updates and improvements.
    - Requirements
        - (Rq2.1) The system's CheckStyle dependency shall be upgraded from version 10.20.2 to 12.0.1.
        - (Rq2.2) Any CheckStyle violations introduced by the upgraded ruleset shall be fixed to maintain build success.
    - Acceptance Criteria
        - (AC2.1) The build configuration references CheckStyle version 12.0.1.
        - (AC2.2) The build completes successfully with no new CheckStyle violations.
- [Related Pull Request](https://github.com/apache/kafka/pull/20726)



# Issue 3:
[Jira Issue KAFKA-20110](https://issues.apache.org/jira/browse/KAFKA-20110): Fix generated doc and Javadoc for dynamic configs
- ### [Draft 1]
    - Context
        - (C3.1) The Kafka documentation website and Javadocs generate lists of broker configurations.
        - (C3.2) Certain dynamic configurations (e.g., `follower.replication.throttled.rate`, `leader.replication.throttled.rate`, `replica.alter.log.dirs.io.max.bytes.per.second`) are currently missing from the generated docs.
    - Requirements
        - (Rq3.1) The system shall properly expose metadata for dynamic broker configurations so documentation generators can include them.
        - (Rq3.2) The javadoc for related dynamic configurations must be accurately generated formatting.
    - Acceptance Criteria
        - (AC3.1) `follower.replication.throttled.rate` appears in the generated broker configuration docs.
        - (AC3.2) `leader.replication.throttled.rate` appears in the generated broker configuration docs.
        - (AC3.3) `replica.alter.log.dirs.io.max.bytes.per.second` appears in the generated broker configuration docs.
- [Related Pull Request](https://github.com/apache/kafka/pull/21384)



# Issue 4:
[Jira Issue KAFKA-20137](https://issues.apache.org/jira/browse/KAFKA-20137): Add javadoc to org.apache.kafka.clients.producer
- ### [Draft 1]
    - Context
        - (C4.1) The Java client API for Kafka producers is packaged under `org.apache.kafka.clients.producer`. Some classes or methods in this package lack sufficient Javadoc comments, which impacts developer experience and API usability.
    - Requirements
        - (Rq4.1) The system shall have complete Javadocs for public classes and methods under the `org.apache.kafka.clients.producer` package.
        - (Rq4.2) The added documentation shall clearly explain the purpose, parameters, return values, and any exceptions for producer-related APIs.
    - Acceptance Criteria
        - (AC4.1) Javadocs are added or improved for undocumented public elements in the producer package.
        - (AC4.2) The project builds Javadoc successfully without warnings for missing tags on affected classes.
- [Related Pull Request](https://github.com/apache/kafka/pull/21445)



# Issue 5:
[Jira Issue KAFKA-20183](https://issues.apache.org/jira/browse/KAFKA-20183): Share consumer group fails when group ID contains colon character
- ### [Draft 1]
    - Context
        - (C5.1) Share consumer groups allow consumers to share topic partitions. The share partition key format is defined as `groupId:topicId:partition` (per KIP-932).
        - (C5.2) `SharePartitionKey.validate()` splits the key string on the `:` character and expects exactly 3 tokens.
        - (C5.3) If an end-user provides a `groupId` that contains a `:` character, splitting creates more than 3 tokens. This throws an `IllegalArgumentException` causing a silent failure loop where the share consumer cannot consume any data.
    - Requirements
        - (Rq5.1) The share partition key serialization/deserialization logic shall correctly handle group IDs that contain the `:` character.
        - (Rq5.2) The `SharePartitionKey.validate()` method shall accurately parse and validate keys without strictly relying on a simplistic 3-token split on `:` if colons exist within the `groupId`.
        - (Rq5.3) Share consumers specifying a colon in their group ID shall be able to fetch partitions and consume data normally.
        - (Rq5.4) The FindCoordinator RPC (CoordinatorType.SHARE) shall successfully locate the coordinator for these group IDs instead of throwing error codes.
    - Acceptance Criteria
        - (AC5.1) Running the `kafka-console-share-consumer.sh` with a group ID containing a colon (e.g., `abc:dd`) does not crash or silently fail.
        - (AC5.2) The `SharePartitionKey.validate()` method successfully validates key strings where the group ID part contains one or more colons.
        - (AC5.3) The broker log does not show `IllegalArgumentException: Invalid key format` errors during FindCoordinator RPC matching for such group IDs.
        - (AC5.4) Share consumer successfully connects, joins the group, and fetches topic data with colon-containing group IDs.
- [Related Pull Request](https://github.com/apache/kafka/pull/21471)
