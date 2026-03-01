## Testing Library Information
### Frontend Requirements (React/TypeScript)
**Framework**: Jest (v24.x) with Enzyme (v3.x) for React testing

**File Conventions**: 
- Test files: `*.test.jsx` in same directory as component.
- Snapshots: Auto-stored in `__snapshots__/`.

**Test Structure**:
```javascript
import {shallow, mount} from 'enzyme';

describe('ComponentName', () => {
    test('should match snapshot', () => {
        const wrapper = shallow(<ComponentName {...props}/>);
        expect(wrapper).toMatchSnapshot();
    });
    
    test('should have aria-label', () => {
        const wrapper = mount(<ComponentName />);
        const element = wrapper.find('textarea').first();
        expect(element.prop('aria-label')).toBe('Expected text');
    });
});
```

**Key Methods**:
- `shallow()`: Render component only (preferred for unit tests).
- `mount()`: Full DOM mount with children (for interactions/lifecycle).
- `wrapper.find('tag')`: Select by tag, class (`.class`), ID (`#id`), or component.
- `wrapper.simulate('click')`: Simulate events.

**Assertions**:
- `expect(wrapper).toMatchSnapshot()`
- `expect(value).toBe(expected)`, `expect(obj).toEqual(expected)`
- `expect(fn).toHaveBeenCalled()`, `expect(fn).toHaveBeenCalledWith(args)`
- `expect(element).toBeDefined()`, `expect(array).toHaveLength(3)`

**i18n**: Use `mountWithIntl()` and `shallowWithIntl()` for localized components.

**Running**: `npm test` (all), `npm run test:watch` (watch mode), `npm test -- -u` (update snapshots).

-------------------------

### Backend Requirements (Go)
**Framework**: Go `testing` package with `testify` assertions.

**File Conventions**: `*_test.go` in same directory, same package name.

**Table-Driven Pattern** (preferred):
```go
func TestFeature(t *testing.T) {
    tests := []struct {
        name        string
        input       string
        expected    string
        expectError bool
    }{
        {"valid single char", "A", "success", false},
        {"empty fails", "", "", true},
        {"exceeds max", strings.Repeat("a", 65), "", true},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := ValidateInput(tt.input)
            if tt.expectError {
                require.Error(t, err)
            } else {
                require.NoError(t, err)
                require.Equal(t, tt.expected, result)
            }
        })
    }
}
```

**Assertions**:
- `require.*`: Stops test on failure (use for critical checks like errors).
- `assert.*`: Continues test on failure (use to see all failures).
- Common: `NoError`, `Error`, `Equal`, `Nil`, `NotNil`, `True`, `Contains`

**Patterns**:
- Table-driven tests with `t.Run()` for subtests.
- Test helpers call `t.Helper()`.
- Cleanup with `defer` or `t.Cleanup()`.
- Always test boundaries: min, max, just inside, just outside.

**CLI Testing**: Use `gomock` to mock client, verify outputs and calls.

**Running**: 
- `go test ./...` (all)
- `go test -run TestName` (specific test)
- `go test -run TestName/subtest` (specific subtest)
- `go test -v` (verbose), `go test -cover` (coverage)