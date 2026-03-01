# Test Generation Prompt
## Objective
Create comprehensive black-box test suites validating the requirements. Test only what is specified—no additional features.

## Black-Box Testing Approach
Test external behavior and interfaces, not internal implementation:
- Base tests on requirements and specifications.
- Focus on inputs, outputs, and observable behavior.
- Tests should work against any correct implementation.
- Do not test private methods, internal state, or implementation details.

## Testing Framework
{{INSERT TESTING LIBRARY INFORMATION}}

## Test Requirements
### 1. Coverage
- Test every requirement clause and acceptance criterion.
- Create a traceability matrix mapping tests to requirements.
- Aim for 100% requirement coverage and 100% acceptance criteria coverage.

### 2. Test Categories
- **Positive Tests**: Valid inputs, typical use cases, boundary values (valid).
- **Negative Tests**: Invalid inputs, boundary violations, missing data, type mismatches, authorization failures (≥40% of test suite).
- **Edge Cases**: Exact boundaries (min/max), empty/null values, special characters, concurrent operations.
- **Error Handling**: Graceful degradation, error message accuracy, recovery behavior

### 3. Test Structure
Use Given-When-Then format:
```
Test: <descriptive name>
Given: <preconditions and initial state>
When: <action performed>
Then: <expected outcome>
```

### 4. Test Data
Provide specific values, not descriptions. Include boundary values (0, 1, max, max+1) and realistic domain examples.

### 5. Organization
Group tests by feature/component, not by requirement numbers. Related requirements can be tested together.

## Testing Guidelines by Requirement Type
- **UI/Accessibility**: Test element existence, attribute values, markup compliance.
- **Permissions**: Test visibility in authorized/unauthorized contexts, all permission combinations, no information leakage.
- **Validation**: Test exact boundaries, violations (±1 from boundary), mid-range values, special characters. Verify clear error messages.
- **API/CLI**: Test valid/invalid parameters, missing parameters, response format, status codes, idempotency, concurrency.
- **Business Logic**: Test typical data, edge cases (empty, large, malformed), error recovery, correctness of calculations.

## Deliverables
### 1. test_plan.md
- Executive summary: What is tested, scope, objectives.
- Test strategy: Types of testing, black-box justification, framework used.
- Requirements traceability matrix.
- Test environment: Configuration, test data, setup/teardown.

### 2. Test cases (organized by feature/component)
For each test case:
```markdown
### TC-XXX: [Name]
**Requirements**: [Req. #], [Req. #], ...
**Category**: Positive/Negative/Edge/Error
**Priority**: High/Medium/Low

**Preconditions**: [Initial state, required data, permissions]
**Test Steps**: [Numbered actions]
**Test Data**: [Specific values]
**Expected Results**: [Observable outcomes]
**Pass/Fail Criteria**: [Specific conditions]
```

### 3. requirements_traceability.md
Map requirements to test case IDs.

## Coverage Metrics
- Requirement coverage: 100%
- Acceptance criteria coverage: 100%
- Boundary coverage: All boundaries tested (min, max, just inside, just outside).
- Positive/negative ratio: ≥40% negative tests.

## Evaluation Criteria
1. Completeness: All requirements and acceptance criteria covered.
2. Correctness: Expected outcomes match requirements.
3. Clarity: Tests are executable by others.
4. Boundary coverage: Edge cases thoroughly tested.
5. Negative testing: Error cases adequately covered.
6. Traceability: Tests map to requirements.
7. Framework adherence: Follow specified testing conventions.

---

Begin by identifying all testable behaviors, boundary conditions, error scenarios, and acceptance criteria. Then create comprehensive test cases with specific data and clear pass/fail criteria.