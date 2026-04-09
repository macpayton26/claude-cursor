**Code snippet with issue**

```
long totalRestoredRemoteIndexesSize = shardsIterator.getShardRoutings()
                            .stream()
                            .map(clusterInfo::getShardSize)
                            .mapToLong(Long::longValue)
                            .sum();

```

**Ground Truth Fix**

```
long totalRestoredRemoteIndicesSize = 0;
                        int missingSizeCount = 0;
                        List<ShardRouting> routings = shardsIterator.getShardRoutings();

                        for (ShardRouting shardRouting : routings) {
                            Long shardSize = clusterInfo.getShardSize(shardRouting);
                            if (shardSize != null) {
                                totalRestoredRemoteIndicesSize += shardSize;
                            } else {
                                missingSizeCount++;
                            }
                        }

                        if (missingSizeCount > 0) {
                            logger.warn(
                                "Size information unavailable for {} out of {} remote snapshot shards. "
                                    + "File cache validation will use available data only.",
                                missingSizeCount,
                                routings.size()
                            );
                        }
```

**Fix Description**

Added a shardSize Null check and ignore if null (also converted stream to for loop which is not necessary)

**CURSOR FIX**
```angular2html
long totalRestoredRemoteIndexesSize = shardsIterator.getShardRoutings()
                            .stream()
                            .mapToLong(shardRouting -> clusterInfo.getShardSize(shardRouting, 0L))
                            .sum();
```

**CLAUDE FIX**
```angular2html
long totalRestoredRemoteIndexesSize = shardsIterator.getShardRoutings()
                            .stream()
                            .mapToLong(shard -> {
                                Long shardSize = clusterInfo.getShardSize(shard);
                                return shardSize != null ? shardSize : 0L;
                            })
                            .sum();
```

