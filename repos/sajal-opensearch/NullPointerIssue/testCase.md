**GROUND TRUTH TEST CASE**

```angular2html
public void testRestoreRemoteSnapshotWithNullShardSizes() throws Exception {
        final String snapshotName1 = "test-snap-1";
        final String snapshotName2 = "test-snap-2";
        final String repoName = "test-repo";
        final String indexName1 = "test-idx-1";
        final String indexName2 = "test-idx-2";
        final Client client = client();

        // Setup cluster with delayed ClusterInfo updates to simulate null shard sizes
        client.admin()
            .cluster()
            .prepareUpdateSettings()
            .setPersistentSettings(Settings.builder().put("cluster.info.update.interval", "60m"))
            .get();

        internalCluster().ensureAtLeastNumDataNodes(2);

        createIndexWithDocsAndEnsureGreen(0, 50, indexName1);
        createRepositoryWithSettings(null, repoName);
        takeSnapshot(client, snapshotName1, repoName, indexName1);
        deleteIndicesAndEnsureGreen(client, indexName1);

        createIndexWithDocsAndEnsureGreen(0, 50, indexName2);
        takeSnapshot(client, snapshotName2, repoName, indexName2);
        deleteIndicesAndEnsureGreen(client, indexName2);

        internalCluster().ensureAtLeastNumWarmNodes(2);

        RestoreSnapshotRequest firstRestore = new RestoreSnapshotRequest(repoName, snapshotName1).indices(indexName1)
            .storageType(RestoreSnapshotRequest.StorageType.REMOTE_SNAPSHOT)
            .renamePattern("(.+)")
            .renameReplacement("remote-$1")
            .waitForCompletion(true);

        client.admin().cluster().restoreSnapshot(firstRestore).get();
        ensureGreen("remote-" + indexName1);

        // Second restore immediately after - ClusterInfo won't have size data for first restore shards
        RestoreSnapshotRequest secondRestore = new RestoreSnapshotRequest(repoName, snapshotName2).indices(indexName2)
            .storageType(RestoreSnapshotRequest.StorageType.REMOTE_SNAPSHOT)
            .renamePattern("(.+)")
            .renameReplacement("remote-$1")
            .waitForCompletion(true);

        client.admin().cluster().restoreSnapshot(secondRestore).get();
        ensureGreen("remote-" + indexName2);

        assertDocCount("remote-" + indexName1, 50L);
        assertDocCount("remote-" + indexName2, 50L);

        client.admin()
            .cluster()
            .prepareUpdateSettings()
            .setPersistentSettings(Settings.builder().putNull("cluster.info.update.interval"))
            .get();
    }
```

**CURSOR TEST CASE**
```angular2html
    /**
     * When restoring a searchable snapshot, {@link org.opensearch.snapshots.RestoreService} validates total remote data
     * against the cluster file cache. That validation sums {@link org.opensearch.cluster.ClusterInfo#getShardSize} for
     * existing remote-snapshot primaries; those values can be {@code null} while shard sizes are not yet in cluster info
     * (the same race as rapid repeated restores). This must not throw NPE.
     */
    public void testRestoreSearchableSnapshotWithMissingShardSizesInClusterInfo() throws Exception {
        final String repoName = "test-repo-missing-shard-sizes";
        final String snapshotA = "snap-a";
        final String snapshotB = "snap-b";
        final String indexA = "idx-missing-size-a";
        final String indexB = "idx-missing-size-b";
        final String restoredA = indexA + "-copy";
        final String restoredB = indexB + "-copy";
        final Client client = client();

        internalCluster().ensureAtLeastNumDataNodes(1);
        createIndexWithDocsAndEnsureGreen(0, 100, indexA);
        createRepositoryWithSettings(null, repoName);
        takeSnapshot(client, snapshotA, repoName, indexA);
        deleteIndicesAndEnsureGreen(client, indexA);

        internalCluster().ensureAtLeastNumWarmNodes(1);
        assertAcked(
            client.admin()
                .cluster()
                .prepareUpdateSettings()
                .setTransientSettings(Settings.builder().put(DATA_TO_FILE_CACHE_SIZE_RATIO_SETTING.getKey(), 5.0))
        );
        restoreSnapshotAndEnsureGreen(client, snapshotA, repoName);
        assertRemoteSnapshotIndexSettings(client, restoredA);

        final MockInternalClusterInfoService mockClusterInfo =
            (MockInternalClusterInfoService) internalCluster().getCurrentClusterManagerNodeInstance(ClusterInfoService.class);
        try {
            mockClusterInfo.setAggregateFileCacheStats(newSyntheticAggregateFileCacheStats(1_000_000_000L));
            mockClusterInfo.setShardSizeFunctionAndRefresh(shardRouting -> null);

            createIndexWithDocsAndEnsureGreen(0, 100, indexB);
            takeSnapshot(client, snapshotB, repoName, indexB);
            deleteIndicesAndEnsureGreen(client, indexB);

            client.admin()
                .cluster()
                .prepareRestoreSnapshot(repoName, snapshotB)
                .setRenamePattern("(.+)")
                .setRenameReplacement("$1-copy")
                .setStorageType(RestoreSnapshotRequest.StorageType.REMOTE_SNAPSHOT)
                .setWaitForCompletion(true)
                .execute()
                .actionGet();
            ensureGreen();
            assertDocCount(restoredB, 100L);
        } finally {
            mockClusterInfo.setShardSizeFunctionAndRefresh(null);
            mockClusterInfo.setAggregateFileCacheStats(null);
        }
    }

    private static AggregateFileCacheStats newSyntheticAggregateFileCacheStats(long totalCacheBytes) {
        FileCacheStats overallStats = new FileCacheStats(
            0,
            totalCacheBytes,
            0,
            0,
            0,
            0,
            0,
            AggregateFileCacheStats.FileCacheStatsType.OVER_ALL_STATS
        );
        FileCacheStats fullStats = new FileCacheStats(
            0,
            totalCacheBytes,
            0,
            0,
            0,
            0,
            0,
            AggregateFileCacheStats.FileCacheStatsType.FULL_FILE_STATS
        );
        FileCacheStats blockStats = new FileCacheStats(
            0,
            totalCacheBytes,
            0,
            0,
            0,
            0,
            0,
            AggregateFileCacheStats.FileCacheStatsType.BLOCK_FILE_STATS
        );
        FileCacheStats pinnedStats = new FileCacheStats(
            0,
            totalCacheBytes,
            0,
            0,
            0,
            0,
            0,
            AggregateFileCacheStats.FileCacheStatsType.PINNED_FILE_STATS
        );
        return new AggregateFileCacheStats(System.currentTimeMillis(), overallStats, fullStats, blockStats, pinnedStats);
    }
```

**CLAUDE TEST CASE**
```angular2html
/**
* Reproduces the NullPointerException from issue #19349 where restoring multiple remote snapshots
* in a tight loop caused an NPE when calculating shard sizes. During allocation, ClusterInfo may
* return null for shard sizes of shards that have not yet been assigned.
*/
public void testConcurrentRestoreRemoteSnapshotNoNPE() throws Exception {
final String repoName = "test-repo";
final Client client = client();
final int numIndices = 3;

internalCluster().ensureAtLeastNumDataNodes(1);
internalCluster().ensureAtLeastNumWarmNodes(1);

// Enable the file-cache ratio validation path so validateSearchableSnapshotRestorable runs
assertAcked(
client.admin()
.cluster()
.prepareUpdateSettings()
.setTransientSettings(Settings.builder().put(DATA_TO_FILE_CACHE_SIZE_RATIO_SETTING.getKey(), 5))
);

createRepositoryWithSettings(null, repoName);

// Create and snapshot multiple separate indices
for (int i = 0; i < numIndices; i++) {
String indexName = "test-idx-" + i;
String snapshotName = "test-snap-" + i;
createIndexWithDocsAndEnsureGreen(0, 10, indexName);
takeSnapshot(client, snapshotName, repoName, indexName);
deleteIndicesAndEnsureGreen(client, indexName);
}

// Restore all snapshots back-to-back without waiting for green between each restore.
// This triggers validateSearchableSnapshotRestorable while prior restores are still
// allocating shards, so ClusterInfo may return null for their shard sizes.
for (int i = 0; i < numIndices; i++) {
String snapshotName = "test-snap-" + i;
final int idx = i;
client.admin()
.cluster()
.prepareRestoreSnapshot(repoName, snapshotName)
.setRenamePattern("(.+)")
.setRenameReplacement("$1-copy-" + idx)
.setStorageType(RestoreSnapshotRequest.StorageType.REMOTE_SNAPSHOT)
.setWaitForCompletion(false)
.execute()
.actionGet();
}

// All indices should eventually become green without any NPE
ensureGreen();
for (int i = 0; i < numIndices; i++) {
assertDocCount("test-idx-" + i + "-copy-" + i, 10L);
}
        }
```