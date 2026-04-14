`RangeFieldMapper.java`

```
@Override
    protected void parseCreateField(ParseContext context) throws IOException {
        Range range;
        if (context.externalValueSet()) {
            range = context.parseExternalValue(Range.class);
        } else {
            XContentParser parser = context.parser();
            final XContentParser.Token start = parser.currentToken();
            if (start == XContentParser.Token.VALUE_NULL) {
                return;
            } else if (start == XContentParser.Token.START_OBJECT) {
                RangeFieldType fieldType = fieldType();
                RangeType rangeType = fieldType.rangeType;
                String fieldName = null;
                Object from = rangeType.minValue();
                Object to = rangeType.maxValue();
                boolean includeFrom = DEFAULT_INCLUDE_LOWER;
                boolean includeTo = DEFAULT_INCLUDE_UPPER;
                boolean sawGt = false;
                boolean sawGte = false;
                boolean sawLt = false;
                boolean sawLte = false;
                XContentParser.Token token;
                boolean rangeIsMalformed = false;
                while ((token = parser.nextToken()) != XContentParser.Token.END_OBJECT) {
                    if (token == XContentParser.Token.FIELD_NAME) {
                        fieldName = parser.currentName();
                    } else {
                        try {
                            if (fieldName.equals(GT_FIELD.getPreferredName())) {
                                if (sawGte) {
                                    throw new IllegalArgumentException(
                                        "conflicting lower bounds for range field [" + name() + "], found both [gt] and [gte]"
                                    );
                                }
                                sawGt = true;
                                includeFrom = false;
                                if (parser.currentToken() != XContentParser.Token.VALUE_NULL) {
                                    from = rangeType.parseFrom(fieldType, parser, coerce.value(), includeFrom);
                                }
                            } else if (fieldName.equals(GTE_FIELD.getPreferredName())) {
                                if (sawGt) {
                                    throw new IllegalArgumentException(
                                        "conflicting lower bounds for range field [" + name() + "], found both [gt] and [gte]"
                                    );
                                }
                                sawGte = true;
                                includeFrom = true;
                                if (parser.currentToken() != XContentParser.Token.VALUE_NULL) {
                                    from = rangeType.parseFrom(fieldType, parser, coerce.value(), includeFrom);
                                }
                            } else if (fieldName.equals(LT_FIELD.getPreferredName())) {
                                if (sawLte) {
                                    throw new IllegalArgumentException(
                                        "conflicting upper bounds for range field [" + name() + "], found both [lt] and [lte]"
                                    );
                                }
                                sawLt = true;
                                includeTo = false;
                                if (parser.currentToken() != XContentParser.Token.VALUE_NULL) {
                                    to = rangeType.parseTo(fieldType, parser, coerce.value(), includeTo);
                                }
                            } else if (fieldName.equals(LTE_FIELD.getPreferredName())) {
                                if (sawLt) {
                                    throw new IllegalArgumentException(
                                        "conflicting upper bounds for range field [" + name() + "], found both [lt] and [lte]"
                                    );
                                }
                                sawLte = true;
                                includeTo = true;
                                if (parser.currentToken() != XContentParser.Token.VALUE_NULL) {
                                    to = rangeType.parseTo(fieldType, parser, coerce.value(), includeTo);
                                }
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
                }

                if (rangeIsMalformed) {
                    context.addIgnoredField(fieldType().name());
                    return;
                }

                range = new Range(rangeType, from, to, includeFrom, includeTo);
            } else if (fieldType().rangeType == RangeType.IP && start == XContentParser.Token.VALUE_STRING) {
                try {
                    range = parseIpRangeFromCidr(parser);
                } catch (IllegalArgumentException e) {
                    if (ignoreMalformed().value()) {
                        context.addIgnoredField(fieldType().name());
                        return;
                    } else {
                        throw e;
                    }
                }
            } else {
                throw new MapperParsingException(
                    "error parsing field [" + name() + "], expected an object but got " + parser.currentName()
                );
            }
        }
        context.doc().addAll(fieldType().rangeType.createFields(context, name(), range, index, hasDocValues, store));

        if (hasDocValues == false && (index || store)) {
            createFieldNamesField(context);
        }
    }

```

`RangeQueryBuilder.java`

```
public static RangeQueryBuilder fromXContent(XContentParser parser) throws IOException {
        String fieldName = null;
        Object from = null;
        Object to = null;
        boolean includeLower = RangeQueryBuilder.DEFAULT_INCLUDE_LOWER;
        boolean includeUpper = RangeQueryBuilder.DEFAULT_INCLUDE_UPPER;
        boolean sawGt = false;
        boolean sawGte = false;
        boolean sawLt = false;
        boolean sawLte = false;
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
                    } else {
                        if (FROM_FIELD.match(currentFieldName, parser.getDeprecationHandler())) {
                            from = maybeConvertToBytesRef(parser.objectBytes());
                        } else if (TO_FIELD.match(currentFieldName, parser.getDeprecationHandler())) {
                            to = maybeConvertToBytesRef(parser.objectBytes());
                        } else if (INCLUDE_LOWER_FIELD.match(currentFieldName, parser.getDeprecationHandler())) {
                            includeLower = parser.booleanValue();
                        } else if (INCLUDE_UPPER_FIELD.match(currentFieldName, parser.getDeprecationHandler())) {
                            includeUpper = parser.booleanValue();
                        } else if (AbstractQueryBuilder.BOOST_FIELD.match(currentFieldName, parser.getDeprecationHandler())) {
                            boost = parser.floatValue();
                        } else if (GT_FIELD.match(currentFieldName, parser.getDeprecationHandler())) {
                            if (sawGte) {
                                throw new ParsingException(
                                    parser.getTokenLocation(),
                                    INVALID_LOWER_BOUND_MESSAGE + ", found both [gt] and [gte]"
                                );
                            }
                            sawGt = true;
                            from = maybeConvertToBytesRef(parser.objectBytes());
                            includeLower = false;
                        } else if (GTE_FIELD.match(currentFieldName, parser.getDeprecationHandler())) {
                            if (sawGt) {
                                throw new ParsingException(
                                    parser.getTokenLocation(),
                                    INVALID_LOWER_BOUND_MESSAGE + ", found both [gt] and [gte]"
                                );
                            }
                            sawGte = true;
                            from = maybeConvertToBytesRef(parser.objectBytes());
                            includeLower = true;
                        } else if (LT_FIELD.match(currentFieldName, parser.getDeprecationHandler())) {
                            if (sawLte) {
                                throw new ParsingException(
                                    parser.getTokenLocation(),
                                    INVALID_UPPER_BOUND_MESSAGE + ", found both [lt] and [lte]"
                                );
                            }
                            sawLt = true;
                            to = maybeConvertToBytesRef(parser.objectBytes());
                            includeUpper = false;
                        } else if (LTE_FIELD.match(currentFieldName, parser.getDeprecationHandler())) {
                            if (sawLt) {
                                throw new ParsingException(
                                    parser.getTokenLocation(),
                                    INVALID_UPPER_BOUND_MESSAGE + ", found both [lt] and [lte]"
                                );
                            }
                            sawLte = true;
                            to = maybeConvertToBytesRef(parser.objectBytes());
                            includeUpper = true;
                        } else if (TIME_ZONE_FIELD.match(currentFieldName, parser.getDeprecationHandler())) {
                            timeZone = parser.text();
                        } else if (FORMAT_FIELD.match(currentFieldName, parser.getDeprecationHandler())) {
                            format = parser.text();
                        } else if (RELATION_FIELD.match(currentFieldName, parser.getDeprecationHandler())) {
                            relation = parser.text();
                        } else if (AbstractQueryBuilder.NAME_FIELD.match(currentFieldName, parser.getDeprecationHandler())) {
                            queryName = parser.text();
                        } else {
                            throw new ParsingException(
                                parser.getTokenLocation(),
                                "[range] query does not support [" + currentFieldName + "]"
                            );
                        }
                    }
                }
            } else if (token.isValue()) {
                throw new ParsingException(parser.getTokenLocation(), "[range] query does not support [" + currentFieldName + "]");
            }
        }

        RangeQueryBuilder rangeQuery = new RangeQueryBuilder(fieldName);
        rangeQuery.from(from);
        rangeQuery.to(to);
        rangeQuery.includeLower(includeLower);
        rangeQuery.includeUpper(includeUpper);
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