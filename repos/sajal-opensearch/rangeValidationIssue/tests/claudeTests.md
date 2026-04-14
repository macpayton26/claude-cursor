`RangeQueryBuilderTests.java`

```
public void testParseFailsWithBothGtAndGte() {
        String json = "{\n"
            + "    \"range\": {\n"
            + "      \"age\": {\n"
            + "        \"gt\": 30,\n"
            + "        \"gte\": 25\n"
            + "      }\n"
            + "    }\n"
            + "  }";
        ParsingException e = expectThrows(ParsingException.class, () -> parseQuery(json));
        assertEquals("invalid lower bound for [range] query", e.getMessage());
    }

    public void testParseFailsWithBothLtAndLte() {
        String json = "{\n"
            + "    \"range\": {\n"
            + "      \"age\": {\n"
            + "        \"lt\": 50,\n"
            + "        \"lte\": 40\n"
            + "      }\n"
            + "    }\n"
            + "  }";
        ParsingException e = expectThrows(ParsingException.class, () -> parseQuery(json));
        assertEquals("invalid upper bound for [range] query", e.getMessage());
    }
```

`RangeFieldMapperTests.java`

```
public void testConflictingLowerBounds() throws Exception {
        DocumentMapper mapper = createDocumentMapper(rangeFieldMapping("long_range", b -> {}));
        MapperParsingException e = expectThrows(
            MapperParsingException.class,
            () -> mapper.parse(source(b -> b.startObject("field").field("gt", 5).field("gte", 10).endObject()))
        );
        assertThat(e.getMessage(), containsString("invalid lower bound"));
    }

    public void testConflictingUpperBounds() throws Exception {
        DocumentMapper mapper = createDocumentMapper(rangeFieldMapping("long_range", b -> {}));
        MapperParsingException e = expectThrows(
            MapperParsingException.class,
            () -> mapper.parse(source(b -> b.startObject("field").field("lt", 50).field("lte", 40).endObject()))
        );
        assertThat(e.getMessage(), containsString("invalid upper bound"));
    }
```