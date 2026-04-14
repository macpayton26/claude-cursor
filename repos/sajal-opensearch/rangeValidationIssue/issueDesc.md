### Describe the bug

`Range` fields currently do **not** validate inclusivity/exclusivity.

For example, the following document is created successfully, even though it specifies **conflicting** bounds:

```
POST my-index/_doc
{
    "name": "My wonderful document",
    "my_long_range_field" : {
      "gte": 100,
      "gt": "102", // yes, this one is in quotes
      "lte": 145,
      "lt": "150" // yes, this one is in quotes too
    }
}
```

Similarly, the query builder does not validate inclusivity/exclusivity.

Good starting point for fixing the issue is [RangeQueryBuilder](https://github.com/opensearch-project/OpenSearch/blob/main/server/src/main/java/org/opensearch/index/query/RangeQueryBuilder.java#L357)

cc: @epugh @msfroh @sandeshkr419

### Related component

Indexing

### To Reproduce

Document is created with the following request:
```
POST my-index/_doc
{
    "name": "My wonderful document",
    "my_long_range_field" : {
      "gte": 100,
      "gt": "102", // yes, this one is in quotes
      "lte": 145,
      "lt": "150" // yes, this one is in quotes too
    }
}
```


### Expected behavior

We may ether the request if range is invalid.

