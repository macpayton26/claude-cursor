`RangeFieldMapper.java`
```
@Override
    protected void parseCreateField(ParseContext context) throws IOException {
        Range range = parseRange(context);
        if (range == null) {
            return;
        }
        context.doc().addAll(fieldType().rangeType.createFields(context, name(), range, index, hasDocValues, store));

        if (hasDocValues == false && (index || store)) {
            createFieldNamesField(context);
        }
    }

    private Range parseRange(ParseContext context) throws IOException {
        if (context.externalValueSet()) {
            return context.parseExternalValue(Range.class);
        }
        XContentParser parser = context.parser();
        final XContentParser.Token start = parser.currentToken();
        if (start == XContentParser.Token.VALUE_NULL) {
            return null;
        }
        if (fieldType().rangeType == RangeType.IP && start == XContentParser.Token.VALUE_STRING) {
            try {
                return parseIpRangeFromCidr(parser);
            } catch (IllegalArgumentException e) {
                if (ignoreMalformed().value()) {
                    context.addIgnoredField(fieldType().name());
                    return null;
                } else {
                    throw e;
                }
            }
        }
        if (start == XContentParser.Token.START_OBJECT) {
            RangeFieldType fieldType = fieldType();
            RangeType rangeType = fieldType.rangeType;
            String fieldName = null;
            Object from = null;
            Object to = null;
            boolean includeFrom = DEFAULT_INCLUDE_LOWER;
            boolean includeTo = DEFAULT_INCLUDE_UPPER;
            XContentParser.Token token;
            boolean rangeIsMalformed = false;
            while ((token = parser.nextToken()) != XContentParser.Token.END_OBJECT) {
                if (token == XContentParser.Token.FIELD_NAME) {
                    fieldName = parser.currentName();
                    continue; // only field name is required in this iteration
                }
                if (fieldName == null) {
                    throw new MapperParsingException("error parsing field [" + name() + "], parameter cannot be null");
                }
                if (parser.currentToken() == XContentParser.Token.VALUE_NULL) {
                    // null values are currently allowed, disallowing it will result in breaking changes
                    // current implementation, skips the null values, therefore 'continue'
                    continue;
                }
                try {
                    if (fieldName.equals(GT_FIELD.getPreferredName()) || fieldName.equals(GTE_FIELD.getPreferredName())) {
                        if (from != null) {
                            throw new MapperParsingException("error parsing field [" + name() + "], invalid lower bound (gt/gte)");
                        }
                        includeFrom = fieldName.equals(GTE_FIELD.getPreferredName());
                        from = rangeType.parseFrom(fieldType, parser, coerce.value(), includeFrom);
                    } else if (fieldName.equals(LT_FIELD.getPreferredName()) || fieldName.equals(LTE_FIELD.getPreferredName())) {
                        if (to != null) {
                            throw new MapperParsingException("error parsing field [" + name() + "], invalid upper bound (lt/lte)");
                        }
                        includeTo = fieldName.equals(LTE_FIELD.getPreferredName());
                        to = rangeType.parseTo(fieldType, parser, coerce.value(), includeTo);
                    } else {
                        throw new MapperParsingException(
                            "error parsing field [" + name() + "], with unknown parameter [" + fieldName + "]"
                        );
                    }
                } catch (final IllegalArgumentException e) {
                    // We have to consume the JSON object in full
                    if (ignoreMalformed().value()) {
                        rangeIsMalformed = true;
                    } else {
                        throw e;
                    }
                }
            }

            if (rangeIsMalformed) {
                context.addIgnoredField(fieldType().name());
                return null;
            }

            // default values for unset range bounds
            if (from == null) {
                from = rangeType.minValue();
            }
            if (to == null) {
                to = rangeType.maxValue();
            }

            return new Range(rangeType, from, to, includeFrom, includeTo);
        }
        // all valid options exhausted
        throw new MapperParsingException("error parsing field [" + name() + "], expected an object but got " + parser.currentName());
    }
```

`RangeQueryBuilder.java`

```
public static RangeQueryBuilder fromXContent(XContentParser parser) throws IOException {
        String fieldName = null;
        Object from = null;
        Object to = null;
        Boolean includeLower = null;
        Boolean includeUpper = null;
        String timeZone = null;
        float boost = AbstractQueryBuilder.DEFAULT_BOOST;
        String queryName = null;
        String format = null;
        String relation = null;

        String currentFieldName = null;
        XContentParser.Token token;
        while ((token = parser.nextToken()) != XContentParser.Token.END_OBJECT) {
            if (token == XContentParser.Token.FIELD_NAME) {
                currentFieldName = parser.currentName();
            } else if (token == XContentParser.Token.START_OBJECT) {
                throwParsingExceptionOnMultipleFields(NAME, parser.getTokenLocation(), fieldName, currentFieldName);
                fieldName = currentFieldName;
                while ((token = parser.nextToken()) != XContentParser.Token.END_OBJECT) {
                    if (token == XContentParser.Token.FIELD_NAME) {
                        currentFieldName = parser.currentName();
                        continue; // only field name is required in this iteration
                    }
                    DeprecationHandler depHandler = parser.getDeprecationHandler();
                    if (FROM_FIELD.match(currentFieldName, depHandler)) {
                        if (from != null) {
                            throw new ParsingException(parser.getTokenLocation(), INVALID_LOWER_BOUND_MESSAGE);
                        }
                        from = maybeConvertToBytesRef(parser.objectBytes());
                    } else if (TO_FIELD.match(currentFieldName, depHandler)) {
                        if (to != null) {
                            throw new ParsingException(parser.getTokenLocation(), INVALID_UPPER_BOUND_MESSAGE);
                        }
                        to = maybeConvertToBytesRef(parser.objectBytes());
                    } else if (INCLUDE_LOWER_FIELD.match(currentFieldName, depHandler)) {
                        if (includeLower != null) {
                            throw new ParsingException(parser.getTokenLocation(), INVALID_LOWER_BOUND_MESSAGE);
                        }
                        includeLower = parser.booleanValue();
                    } else if (INCLUDE_UPPER_FIELD.match(currentFieldName, depHandler)) {
                        if (includeUpper != null) {
                            throw new ParsingException(parser.getTokenLocation(), INVALID_UPPER_BOUND_MESSAGE);
                        }
                        includeUpper = parser.booleanValue();
                    } else if (AbstractQueryBuilder.BOOST_FIELD.match(currentFieldName, depHandler)) {
                        boost = parser.floatValue();
                    } else if (GT_FIELD.match(currentFieldName, depHandler) || GTE_FIELD.match(currentFieldName, depHandler)) {
                        if (from != null || includeLower != null) {
                            throw new ParsingException(parser.getTokenLocation(), INVALID_LOWER_BOUND_MESSAGE);
                        }
                        from = maybeConvertToBytesRef(parser.objectBytes());
                        includeLower = GTE_FIELD.match(currentFieldName, depHandler);
                    } else if (LT_FIELD.match(currentFieldName, depHandler) || LTE_FIELD.match(currentFieldName, depHandler)) {
                        if (to != null || includeUpper != null) {
                            throw new ParsingException(parser.getTokenLocation(), INVALID_UPPER_BOUND_MESSAGE);
                        }
                        to = maybeConvertToBytesRef(parser.objectBytes());
                        includeUpper = LTE_FIELD.match(currentFieldName, depHandler);
                    } else if (TIME_ZONE_FIELD.match(currentFieldName, depHandler)) {
                        timeZone = parser.text();
                    } else if (FORMAT_FIELD.match(currentFieldName, depHandler)) {
                        format = parser.text();
                    } else if (RELATION_FIELD.match(currentFieldName, depHandler)) {
                        relation = parser.text();
                    } else if (AbstractQueryBuilder.NAME_FIELD.match(currentFieldName, depHandler)) {
                        queryName = parser.text();
                    } else {
                        throw new ParsingException(parser.getTokenLocation(), "[range] query does not support [" + currentFieldName + "]");
                    }
                }
            } else if (token.isValue()) {
                throw new ParsingException(parser.getTokenLocation(), "[range] query does not support [" + currentFieldName + "]");
            }
        }

        RangeQueryBuilder rangeQuery = new RangeQueryBuilder(fieldName);
        rangeQuery.from(from);
        rangeQuery.to(to);
        if (includeLower != null) {
            rangeQuery.includeLower(includeLower);
        }
        if (includeUpper != null) {
            rangeQuery.includeUpper(includeUpper);
        }
        if (timeZone != null) {
            rangeQuery.timeZone(timeZone);
        }
        rangeQuery.boost(boost);
        rangeQuery.queryName(queryName);
        if (format != null) {
            rangeQuery.format(format);
        }
        if (relation != null) {
            rangeQuery.relation(relation);
        }
        return rangeQuery;
    }

```