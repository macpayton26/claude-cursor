`RangeQueryBuilderTests.java`

```
public void testParseRejectsConflictingBounds() {
        String conflictingLower = "{\n"
            + "    \"range\": {\n"
            + "      \"age\": {\n"
            + "        \"gte\": 30,\n"
            + "        \"gt\": \"31\"\n"
            + "      }\n"
            + "    }\n"
            + "  }";
        ParsingException e1 = expectThrows(ParsingException.class, () -> parseQuery(conflictingLower));
        assertThat(e1.getMessage(), equalTo("invalid lower bound for [range] query, found both [gt] and [gte]"));

        String conflictingUpper = "{\n"
            + "    \"range\": {\n"
            + "      \"age\": {\n"
            + "        \"lte\": 40,\n"
            + "        \"lt\": \"39\"\n"
            + "      }\n"
            + "    }\n"
            + "  }";
        ParsingException e2 = expectThrows(ParsingException.class, () -> parseQuery(conflictingUpper));
        assertThat(e2.getMessage(), equalTo("invalid upper bound for [range] query, found both [lt] and [lte]"));
    }
```

`RangeFieldMapperTests.java`

```
 public void testRejectsConflictingBounds() throws Exception {
        DocumentMapper mapper = createDocumentMapper(rangeFieldMapping("long_range", b -> {}));

        MapperParsingException lower = expectThrows(
            MapperParsingException.class,
            () -> mapper.parse(
                source(
                    b -> b.startObject("field")
                        .field("gte", 100)
                        .field("gt", "102")
                        .field("lte", 145)
                        .endObject()
                )
            )
        );
        assertThat(lower.getCause().getMessage(), containsString("conflicting lower bounds"));

        MapperParsingException upper = expectThrows(
            MapperParsingException.class,
            () -> mapper.parse(
                source(
                    b -> b.startObject("field")
                        .field("gte", 100)
                        .field("lte", 145)
                        .field("lt", "150")
                        .field("lte", 151)
                        .endObject()
                )
            )
        );
        assertThat(upper.getCause().getMessage(), containsString("conflicting upper bounds"));
    }
```