# Test Generation Prompt

## Objective
Create comprehensive black-box test suites that validate the requirements provided in the system prompt. Your tests should verify that the implementation meets all specified functional requirements without making assumptions about the internal implementation.

**Important**: Test ONLY what is specified in the requirements. Do not create tests for features or functionality beyond what is explicitly stated.

## Testing Approach: Black-Box Testing
**Black-box testing** means:
- Test the **external behavior** and **interfaces**, not internal implementation details.
- Base test cases on **requirements and specifications**, not code structure.
- Tests should work against **any correct implementation** of the requirements.
- Focus on **inputs, outputs, and observable behavior**.

Do NOT:
- Test private methods or internal state.
- Make assumptions about specific algorithms or data structures.
- Rely on knowledge of the codebase structure.
- Test implementation details that aren't part of the specification.

## Testing Framework and Conventions
{{INSERT TESTING LIBRARY INFORMATION}}

## Test Requirements
### 1. Requirement Coverage
Create tests that validate **every requirement clause**:
- Each individual requirement should have at least one test case.
- Acceptance criteria should each map to one or more test cases.
- Create a **traceability matrix** showing which tests validate which requirements.

### 2. Test Categories
Your test suite must include:

#### Positive Test Cases
- **Happy path**: Valid inputs that should succeed.
- **Typical use cases**: Common scenarios users will encounter.
- **Boundary values** (valid): Minimum and maximum valid inputs.

#### Negative Test Cases
- **Invalid inputs**: Data that should be rejected.
- **Boundary violations**: Just beyond valid ranges.
- **Missing required data**: Omitted mandatory fields.
- **Type mismatches**: Wrong data types (where applicable).
- **Authorization failures**: Users without proper permissions.

#### Edge Cases
- **Boundary conditions**: Exactly at min/max limits.
- **Empty/null values**: Where applicable.
- **Special characters**: Unicode, whitespace, escape sequences.
- **Concurrent operations**: If relevant to requirements.

#### Error Handling
- **Graceful degradation**: System behavior under error conditions.
- **Error messages**: Clarity and accuracy of error feedback.
- **Recovery**: System state after errors.

### 3. Test Structure
Use the **Given-When-Then** (Arrange-Act-Assert) structure:

```
Test: <descriptive name>
Given: <initial state and preconditions>
When: <action or operation performed>
Then: <expected outcome>
```

Example:
```
Test: Create entity with single-character name succeeds
Given: A user is authenticated and has permission to create entities
When: The user creates an entity with name "A"
Then: The entity is created successfully with name "A"
  And no validation errors are returned
  And the entity appears in the user's entity list
```

### 4. Test Data
Specify concrete test data:
- Provide **specific values**, not just descriptions.
- Include **boundary values**: 0, 1, maximum, maximum+1, etc.
- Use **realistic examples** that match the domain.
- Consider **international characters** where text input is involved.

### 5. Test Organization
Group tests logically:
- **By feature/component**: Tests for related functionality together.
- **By test type**: Positive tests, negative tests, edge cases.
- **By requirement cluster**: If multiple requirements relate to the same functionality.

## Specific Testing Guidelines by Requirement Type
Tailor your testing approach based on the nature of the requirement:

### UI/Accessibility Requirements
- Test that elements exist with correct attributes.
- Verify attribute values are descriptive and meaningful.
- Test accessibility compliance (where applicable).
- Validate markup/structure compliance with standards.

### Permission/Access Control Requirements
- Test visibility in authorized contexts.
- Test invisibility in unauthorized contexts.
- Test all permission combinations.
- Verify no information leakage.
- Test boundary cases (partially authorized users).

### Validation Requirements
- Test exact boundary values (minimum and maximum).
- Test boundary violations (one below min, one above max).
- Test well within bounds (middle values).
- Test special characters, Unicode, whitespace (where text input is involved).
- Verify error messages are clear and actionable.
- Test validation consistency across create/update operations.

### API/CLI/Command Requirements
- Test with valid parameters.
- Test with missing required parameters.
- Test with invalid IDs/references.
- Verify response/output format.
- Test status codes or exit codes.
- Test idempotency where applicable.
- Test concurrent operations if relevant.

### Data Processing/Business Logic Requirements
- Test with typical data sets.
- Test with edge cases (empty, very large, malformed data).
- Test error conditions and recovery.
- Verify calculations or transformations are correct.
- Test performance boundaries if specified in requirements.

## Test Suite Deliverables
### 1. Test Plan Document (Markdown)
Create a comprehensive test plan that includes:

#### Executive Summary
- Overview of what is being tested
- Testing scope and objectives
- Summary of test coverage

#### Test Strategy
- Types of testing performed (functional, boundary, error handling)
- Black-box approach justification
- Testing framework and tools used
- Any testing limitations or assumptions

#### Requirements Traceability Matrix
Example format:
```
| Requirement ID | Requirement Description | Test Case IDs |
|----------------|------------------------|---------------|
| R1.1          | Post box in main area   | TC-001, TC-002|
| R1.2          | Post box in sidebar     | TC-003, TC-004|
```

#### Test Environment
- Assumed system configuration
- Required test data or fixtures
- Prerequisites for running tests
- Setup and teardown procedures

### 2. Test Cases Document (Markdown)
For each test case, documentation should include:
```markdown
### Test Case TC-XXX: [Descriptive Name]

**Requirement(s)**: R1.1, R1.3
**Category**: [Positive/Negative/Edge Case/Error Handling]
**Priority**: [High/Medium/Low]

**Preconditions**:
- [Initial state required]
- [Data that must exist]
- [User permissions needed]

**Test Steps**:
1. [First action]
2. [Second action]
3. [...]

**Test Data**:
- Input field 1: [specific value]
- Input field 2: [specific value]

**Expected Results**:
- [Observable outcome 1]
- [Observable outcome 2]
- [System state changes]

**Pass/Fail Criteria**:
- Pass if: [specific conditions]
- Fail if: [specific conditions]
```

## Test Coverage Metrics
Aim for comprehensive coverage:

1. **Requirement Coverage**: 100% of requirement clauses tested.
2. **Acceptance Criteria Coverage**: 100% of acceptance criteria validated.
3. **Boundary Coverage**: All boundaries tested (min, max, just inside, just outside).
4. **Error Path Coverage**: All specified error conditions tested.
5. **Positive/Negative Ratio**: At least 40% negative tests.

## Test Documentation Requirements
### For Each Test Case Include:
- **Unique ID**: For traceability.
- **Clear description**: What is being tested.
- **Requirement mapping**: Which requirement(s) this validates.
- **Preconditions**: What must be true before the test.
- **Test data**: Specific, concrete values.
- **Expected results**: Precise, verifiable outcomes.
- **Pass/fail criteria**: Unambiguous success/failure conditions.

### For the Overall Suite Include:
- **Summary statistics**: Total tests, breakdown by category.
- **Coverage analysis**: Which requirements are fully/partially covered.
- **Risk assessment**: Critical vs. nice-to-have test cases.
- **Execution guidance**: Order dependencies, setup requirements.

## Evaluation Criteria
Your test suite will be evaluated on:
1. **Completeness**: Do tests cover all requirements and acceptance criteria?
2. **Correctness**: Are expected outcomes accurate per requirements?
3. **Clarity**: Can someone else execute these tests?
4. **Boundary Coverage**: Are edge cases and boundaries tested?
5. **Negative Testing**: Are error cases adequately covered?
6. **Independence**: Can tests run independently?
7. **Realism**: Are test scenarios realistic and meaningful?
8. **Traceability**: Can you map tests back to requirements?
9. **Framework Adherence**: Do tests follow the conventions of the specified testing framework?

## Deliverable Structure
Organize your submission as:

```
test_plan.md                        # Overall test strategy and plan
requirements_traceability.md        # Mapping of tests to requirements
test_cases/
    accessibility_tests.md          # Tests grouped by feature/component
    validation_tests.md             # Tests for validation logic
    permission_tests.md             # Tests for access control
    ...
```

**Note**: Organize test cases by logical groupings (feature areas, components, or use cases) rather than by individual requirement numbers. Multiple requirements may be tested together if they relate to the same functionality.

## Important Reminders
- **Black-box only**: Test behavior, not implementation.
- **Requirement-based**: Every test should trace to a requirement.
- **Concrete data**: Use specific values, not placeholders.
- **Both positive and negative**: Test success AND failure paths.
- **Boundary focus**: Min, max, just inside, just outside.
- **Clear pass/fail**: Unambiguous success criteria.
- **Scope limitation**: Test only what is specified in the requirements.
- **Framework compliance**: Follow the conventions and patterns of the specified testing framework.

-------------------------

Begin by analyzing the requirements and identifying:
1. All testable behaviors
2. All boundary conditions
3. All error scenarios
4. All acceptance criteria

Then systematically create test cases that provide comprehensive coverage while focusing solely on the specified requirements.