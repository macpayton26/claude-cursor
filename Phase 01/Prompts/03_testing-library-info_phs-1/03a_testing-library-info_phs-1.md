## Testing Library Information Template

Fill in the following for {{INSERT TESTING LIBRARY INFORMATION}}:

**1. Framework & Version:**
- Name: [e.g., "Go testing package", "Jest", "pytest"]
- Version: [e.g., "Go 1.21", "Jest 29.5", "pytest 7.4"]
- **IMPORTANT**: Check the testing library versions used at the time the issues were resolved, so that tests are being written in the same library.

**2. File Conventions:**
- Test file naming: [e.g., "\*\_test.go", "\*.test.tsx", "test_*.py"]
- Test file location: [e.g., "same directory as source", "tests/ subdirectory"]

**3. Test Structure:**
- How to define a test: [e.g., "func TestXxx(t *testing.T)", "describe/it blocks", "def test_xxx()"]
- Setup/teardown: [e.g., "defer cleanup()", "beforeEach/afterEach", "fixtures"]

**4. Assertions:**
- Primary assertion methods: [e.g., "if got != want { t.Errorf() }", "expect().toBe()", "assert.equal()"]
- Error assertions: [e.g., "if err == nil { t.Fatal() }", "expect().toThrow()", "with pytest.raises()"]

**5. Project-Specific Patterns:**
- Common patterns used: [e.g., "table-driven tests", "snapshot testing", "parametrized tests"]
- Available test helpers: [e.g., "testutils package", "factory functions", "fixtures"]

**6. Running Tests:**
- Command: [e.g., "go test ./...", "npm test", "pytest"]
- Run specific test: [e.g., "go test -run TestName", "npm test -- TestName", "pytest test_file.py::test_name"]

## Mattermost - Mac
## For Frontend Requirements (Requirements involving React/TypeScript web components)

### Testing Framework and Conventions

**Framework**: Jest with Enzyme for React component testing

**Test Libraries**:
- `jest` (v24.x) - JavaScript testing framework with built-in assertion library and snapshot testing
- `enzyme` (v3.x) - React component testing utility 
- `enzyme-adapter-react-16` - Adapter for React 16

**File Conventions**: 
- Test files named with `.test.js` or `.test.jsx` suffix (e.g., `email_notification.test.jsx`)
- Test files located in the same directory as the component being tested
- Snapshots automatically stored in adjacent `__snapshots__/` directory

**Test Structure**:
```javascript
import {shallow, mount} from 'enzyme';

describe('ComponentName', () => {
    test('should match snapshot', () => {
        const wrapper = shallow(<ComponentName {...props}/>);
        expect(wrapper).toMatchSnapshot();
    });
    
    test('should have required aria-label attribute', () => {
        const wrapper = mount(<ComponentName />);
        const textarea = wrapper.find('textarea').first();
        
        expect(textarea).toHaveLength(1);
        expect(textarea.prop('aria-label')).toBeDefined();
        expect(textarea.prop('aria-label')).toBe('Expected label text');
    });
    
    test('should call handler on user interaction', () => {
        const mockHandler = jest.fn();
        const wrapper = shallow(<ComponentName onEvent={mockHandler}/>);
        
        wrapper.find('button').simulate('click');
        
        expect(mockHandler).toHaveBeenCalled();
        expect(mockHandler).toHaveBeenCalledTimes(1);
    });
});
```

**Rendering Methods**:
- **`shallow(component)`** - Shallow render (component only, not children) - preferred for unit tests
- **`mount(component)`** - Full DOM mount (includes all children) - use when testing interactions or lifecycle
- **`render(component)`** - Static HTML render

**Enzyme Selectors**:
- `wrapper.find('textarea')` - Find by HTML tag
- `wrapper.find('.className')` - Find by CSS class  
- `wrapper.find('#elementId')` - Find by ID
- `wrapper.find(ChildComponent)` - Find by React component type
- Chain with `.first()`, `.at(index)` to select specific matches

**Assertions**:
- **Snapshot testing**: `expect(wrapper).toMatchSnapshot()`
- **Equality**: `expect(value).toBe(expected)`, `expect(obj).toEqual(expected)`
- **Existence**: `expect(element).toBeDefined()`, `expect(element).toBeNull()`
- **Collections**: `expect(array).toHaveLength(3)`, `expect(array).toContain(item)`
- **Function calls**: `expect(fn).toHaveBeenCalled()`, `expect(fn).toHaveBeenCalledWith(args)`

**Simulating Events**:
```javascript
wrapper.find('button').simulate('click');
wrapper.find('input').simulate('change', {target: {value: 'new value'}});
wrapper.find('form').simulate('submit');
```

**Internationalization Support**:
- For components with localized strings, use wrapper utilities that inject i18n props
- Function names typically: `mountWithIntl()`, `shallowWithIntl()`
- These ensure React Intl components render properly in tests

**Common Patterns**:
- **Snapshot testing** is the primary verification method for component rendering
- **Test component props** by passing different values and asserting on rendered output
- **Mock functions** using `jest.fn()` to verify callbacks are invoked
- **Test both positive and negative cases** (element exists vs doesn't exist)

**Running Tests**:
- Run all tests: `npm test`
- Watch mode: `npm run test:watch` (auto-runs tests on file changes)
- Update snapshots: Press `u` in watch mode, or `npm test -- -u`
- Filter tests: Press `p` (file pattern) or `t` (test name pattern) in watch mode

---

## For Backend Requirements (Requirements involving Go server code, APIs, or CLI commands)

### Testing Framework and Conventions

**Framework**: Go's built-in testing package with testify assertion library

**Test Libraries**:
- `testing` - Go standard library (no installation needed)
- `github.com/stretchr/testify/require` - Assertions that stop test execution on failure
- `github.com/stretchr/testify/assert` - Assertions that allow test to continue on failure
- `github.com/stretchr/testify/mock` - Mocking framework for interfaces
- `github.com/golang/mock/gomock` - Alternative mocking library (used for CLI command testing)

**File Conventions**: 
- Test files named with `_test.go` suffix (e.g., `webhook_test.go` for `webhook.go`)
- Test files located in the same directory as the code being tested
- Use same package name as source (or `package_test` for black-box testing)

**Test Structure** (Table-Driven Pattern - Preferred):
```go
func TestFeatureName(t *testing.T) {
    tests := []struct {
        name        string
        input       string
        expected    string
        expectError bool
    }{
        {
            name:        "valid single character",
            input:       "A",
            expected:    "success",
            expectError: false,
        },
        {
            name:        "empty string should fail",
            input:       "",
            expected:    "",
            expectError: true,
        },
        {
            name:        "65 characters exceeds maximum",
            input:       strings.Repeat("a", 65),
            expected:    "",
            expectError: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := ValidateInput(tt.input)
            
            if tt.expectError {
                require.Error(t, err)
                require.Empty(t, result)
            } else {
                require.NoError(t, err)
                require.Equal(t, tt.expected, result)
            }
        })
    }
}
```

**Assertions - Use `require` for Critical Checks**:
```go
require.NoError(t, err)           // Test stops if error exists
require.Error(t, err)             // Test stops if no error
require.Nil(t, value)             // Test stops if not nil
require.NotNil(t, value)          // Test stops if nil
require.Equal(t, expected, actual) // Test stops if not equal
require.True(t, condition)        // Test stops if false
require.Contains(t, slice, item)  // Test stops if not contained
```

**Assertions - Use `assert` for Non-Critical Checks**:
```go
assert.Equal(t, expected, actual) // Test continues if not equal
assert.Nil(t, value)              // Test continues if not nil
assert.True(t, condition)         // Test continues if false
assert.Contains(t, slice, item)   // Test continues if not contained
```

**When to Use require vs assert**:
- **Use `require`**: When failure means subsequent assertions are meaningless (e.g., checking error before using result)
- **Use `assert`**: When you want to see all failures in a test (e.g., checking multiple fields of a struct)

**Error Handling Patterns**:
- Standard errors: `require.NoError(t, err)` or `require.Error(t, err)`
- Custom error types: `require.NotNil(t, appErr)` or `require.Nil(t, appErr)`
- Error messages: `require.EqualError(t, err, "expected message")`
- Use variable name `err` for standard errors, `appErr` for application-specific error types

**CLI Command Testing**:
- Use `gomock` to create mock client that simulates server responses
- Structure: Setup mock → Execute command → Assert outputs and calls
- Verify both command return values and printed output

**Common Patterns**:
- **Table-driven tests**: Use slice of test cases with `t.Run()` for each
- **Subtests**: Group related tests using `t.Run(name, func(t *testing.T) {...})`
- **Setup/Teardown**: Use `defer` for cleanup, or `t.Cleanup(func() {...})`
- **Test helpers**: Create helper functions that call `t.Helper()` to improve error reporting
- **Boundary testing**: Always test min, max, just-inside, and just-outside boundary values

**Running Tests**:
- All tests in module: `go test ./...`
- Specific package: `go test ./app` or `go test ./cmd/commands`
- Specific test function: `go test -run TestWebhookMove`
- Specific subtest: `go test -run TestValidation/empty_string`
- Verbose output: `go test -v`
- With coverage: `go test -cover`

**Project-Specific Conventions**:
- Prefer table-driven tests for testing multiple scenarios
- Test file should be in same package as code being tested
- Each public function should have corresponding test function named `TestFunctionName`
- Use descriptive test case names in table-driven tests
- Test both success and failure paths