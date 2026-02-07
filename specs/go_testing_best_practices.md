# Go Testing Best Practices

## Core Principles

- Tests live in `_test.go` files in the same package as the code they test
- Use standard library `testing` package - it's sufficient for most cases
- Prefer table-driven tests over repetitive test functions
- Keep tests simple, readable, and maintainable
- Test both success and error cases

## File Structure

```
mypackage/
├── user.go
└── user_test.go
```

## Naming Conventions

### Test Functions
- Format: `TestFunctionName_Scenario`
- Examples: `TestCreateUser_ValidInput`, `TestCreateUser_DuplicateEmail`

### Benchmark Functions
- Format: `BenchmarkFunctionName`
- Example: `BenchmarkParseJSON`

### Table Test Cases
- Use descriptive `name` field: `"valid email returns success"`
- Avoid generic names like `"test1"`, `"case2"`

## Table-Driven Tests Pattern

**Always prefer this pattern** - it's idiomatic Go:

```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"positive numbers", 2, 3, 5},
        {"negative numbers", -2, -3, -5},
        {"zero", 0, 5, 5},
        {"mixed signs", 10, -3, 7},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Add(tt.a, tt.b)
            if result != tt.expected {
                t.Errorf("Add(%d, %d) = %d; want %d", 
                    tt.a, tt.b, result, tt.expected)
            }
        })
    }
}
```

## Error Handling in Tests

### Use t.Error vs t.Fatal Appropriately

```go
// t.Error/Errorf - test continues execution
if err != nil {
    t.Errorf("unexpected error: %v", err)
}

// t.Fatal/Fatalf - test stops immediately (use when continuation is meaningless)
file, err := os.Open("test.txt")
if err != nil {
    t.Fatalf("failed to open file: %v", err)
}
defer file.Close()
```

### Testing Error Cases

```go
func TestValidate_InvalidEmail(t *testing.T) {
    err := Validate("invalid-email")
    if err == nil {
        t.Fatal("expected error, got nil")
    }
    
    // Check error type with errors.Is or errors.As
    if !errors.Is(err, ErrInvalidFormat) {
        t.Errorf("got error %v, want ErrInvalidFormat", err)
    }
}
```

## Mocking and Dependency Injection

### Use Interfaces for Dependencies

```go
// Define interface at usage site (consumer)
type UserRepository interface {
    GetUser(id int) (*User, error)
    SaveUser(user *User) error
}

type UserService struct {
    repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
    return &UserService{repo: repo}
}
```

### Simple Mock Implementation

**Prefer simple structs over mock frameworks when possible:**

```go
type mockUserRepo struct {
    users map[int]*User
    err   error
}

func (m *mockUserRepo) GetUser(id int) (*User, error) {
    if m.err != nil {
        return nil, m.err
    }
    user, ok := m.users[id]
    if !ok {
        return nil, ErrNotFound
    }
    return user, nil
}

func (m *mockUserRepo) SaveUser(user *User) error {
    if m.err != nil {
        return m.err
    }
    m.users[user.ID] = user
    return nil
}

// Usage in test
func TestUserService_GetUser(t *testing.T) {
    mock := &mockUserRepo{
        users: map[int]*User{
            1: {ID: 1, Name: "John"},
        },
    }
    
    service := NewUserService(mock)
    user, err := service.GetUser(1)
    
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if user.Name != "John" {
        t.Errorf("got name %q, want %q", user.Name, "John")
    }
}
```

### Mock Frameworks (when needed)

- `github.com/stretchr/testify/mock` - simple and popular
- `github.com/golang/mock` (gomock) - official mock generator
- Use only when simple mocks become too complex

## Test Helpers

### Mark Helper Functions with t.Helper()

```go
func assertEqual(t *testing.T, got, want interface{}) {
    t.Helper() // Error points to caller line, not this function
    if got != want {
        t.Errorf("got %v, want %v", got, want)
    }
}

func assertNoError(t *testing.T, err error) {
    t.Helper()
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
}

// Usage
func TestSomething(t *testing.T) {
    result := DoSomething()
    assertEqual(t, result, "expected") // Error shows this line, not assertEqual internals
}
```

## Subtests and Test Organization

### Use t.Run for Grouping

```go
func TestUserValidation(t *testing.T) {
    t.Run("email validation", func(t *testing.T) {
        tests := []struct {
            name  string
            email string
            valid bool
        }{
            {"valid email", "user@example.com", true},
            {"missing @", "userexample.com", false},
            {"empty", "", false},
        }
        
        for _, tt := range tests {
            t.Run(tt.name, func(t *testing.T) {
                err := ValidateEmail(tt.email)
                if (err == nil) != tt.valid {
                    t.Errorf("ValidateEmail(%q) valid=%v, want %v", 
                        tt.email, err == nil, tt.valid)
                }
            })
        }
    })
    
    t.Run("password validation", func(t *testing.T) {
        // password tests
    })
}
```

### Running Specific Tests

```bash
go test -run TestUserValidation                    # All subtests
go test -run TestUserValidation/email              # Email group only
go test -run TestUserValidation/email/valid        # Specific case
```

## Parallel Tests

### When to Use t.Parallel()

```go
func TestIndependentFunction(t *testing.T) {
    t.Parallel() // Safe when test has no shared state
    
    result := PureFunction(42)
    if result != 84 {
        t.Errorf("got %d, want 84", result)
    }
}

// In table-driven tests
func TestMultipleCases(t *testing.T) {
    tests := []struct {
        name string
        input int
        want int
    }{
        {"case 1", 1, 2},
        {"case 2", 5, 10},
    }
    
    for _, tt := range tests {
        tt := tt // Capture range variable
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel()
            result := Double(tt.input)
            if result != tt.want {
                t.Errorf("got %d, want %d", result, tt.want)
            }
        })
    }
}
```

### When NOT to Use t.Parallel()

- Tests that modify global state
- Tests that use shared resources (files, ports, environment variables)
- Tests with race conditions

## Benchmarks

### Basic Benchmark

```go
func BenchmarkJSONEncode(b *testing.B) {
    data := User{ID: 1, Name: "John"}
    
    b.ResetTimer() // Exclude setup time
    
    for i := 0; i < b.N; i++ {
        json.Marshal(data)
    }
}
```

### Benchmark with Setup

```go
func BenchmarkDatabaseQuery(b *testing.B) {
    db := setupTestDB(b)
    defer db.Close()
    
    b.ResetTimer() // Start timing after setup
    
    for i := 0; i < b.N; i++ {
        _, err := db.Query("SELECT * FROM users WHERE id = ?", 1)
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

### Running Benchmarks

```bash
go test -bench=.                    # All benchmarks
go test -bench=BenchmarkJSON        # Specific benchmark
go test -bench=. -benchmem          # Include memory stats
go test -bench=. -cpuprofile=cpu.prof  # CPU profiling
```

## Testing with External Dependencies

### Database Tests

```go
func TestUserRepository_Create(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test")
    }
    
    db := setupTestDB(t)
    defer cleanupTestDB(t, db)
    
    repo := NewUserRepository(db)
    user := &User{Name: "John", Email: "john@example.com"}
    
    err := repo.Create(user)
    if err != nil {
        t.Fatalf("failed to create user: %v", err)
    }
    
    if user.ID == 0 {
        t.Error("expected user ID to be set")
    }
}

func setupTestDB(t *testing.T) *sql.DB {
    t.Helper()
    db, err := sql.Open("postgres", "postgres://localhost/test?sslmode=disable")
    if err != nil {
        t.Fatalf("failed to connect to db: %v", err)
    }
    
    // Run migrations or setup schema
    return db
}

func cleanupTestDB(t *testing.T, db *sql.DB) {
    t.Helper()
    db.Exec("TRUNCATE TABLE users")
    db.Close()
}
```

### Skip Long Tests

```bash
go test -short  # Skips tests with t.Skip in testing.Short() block
```

## Test Fixtures and Golden Files

### Using Test Data Files

```go
func TestParseConfig(t *testing.T) {
    data, err := os.ReadFile("testdata/config.json")
    if err != nil {
        t.Fatalf("failed to read test file: %v", err)
    }
    
    config, err := ParseConfig(data)
    assertNoError(t, err)
    assertEqual(t, config.Port, 8080)
}
```

**Directory structure:**
```
mypackage/
├── parser.go
├── parser_test.go
└── testdata/
    ├── config.json
    └── invalid.json
```

### Golden Files Pattern

```go
func TestRender(t *testing.T) {
    result := RenderTemplate(data)
    
    goldenFile := "testdata/output.golden"
    
    if *update {
        os.WriteFile(goldenFile, []byte(result), 0644)
    }
    
    expected, err := os.ReadFile(goldenFile)
    if err != nil {
        t.Fatalf("failed to read golden file: %v", err)
    }
    
    if result != string(expected) {
        t.Errorf("output mismatch\ngot:\n%s\nwant:\n%s", result, expected)
    }
}

var update = flag.Bool("update", false, "update golden files")
```

```bash
go test -update  # Regenerate golden files
```

## Common Patterns

### Testing HTTP Handlers

```go
func TestUserHandler(t *testing.T) {
    handler := NewUserHandler()
    
    req := httptest.NewRequest("GET", "/users/1", nil)
    w := httptest.NewRecorder()
    
    handler.ServeHTTP(w, req)
    
    if w.Code != http.StatusOK {
        t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
    }
    
    var user User
    if err := json.NewDecoder(w.Body).Decode(&user); err != nil {
        t.Fatalf("failed to decode response: %v", err)
    }
    
    assertEqual(t, user.ID, 1)
}
```

### Testing with Context

```go
func TestWithTimeout(t *testing.T) {
    ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
    defer cancel()
    
    err := SlowOperation(ctx)
    
    if !errors.Is(err, context.DeadlineExceeded) {
        t.Errorf("expected timeout error, got %v", err)
    }
}
```

### Testing Concurrent Code

```go
func TestConcurrentAccess(t *testing.T) {
    cache := NewCache()
    
    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            cache.Set(id, id*2)
            val := cache.Get(id)
            if val != id*2 {
                t.Errorf("concurrent access failed for id %d", id)
            }
        }(i)
    }
    
    wg.Wait()
}
```

## Code Coverage

```bash
# Generate coverage report
go test -coverprofile=coverage.out

# View coverage in terminal
go tool cover -func=coverage.out

# View coverage in browser (HTML report)
go tool cover -html=coverage.out

# Coverage for specific packages
go test -cover ./...

# Set coverage threshold
go test -cover -coverprofile=coverage.out && \
  go tool cover -func=coverage.out | grep total | awk '{print $3}' | \
  sed 's/%//' | awk '{if ($1 < 80) exit 1}'
```

## Useful Libraries

### testify/assert (optional, but popular)

```go
import "github.com/stretchr/testify/assert"

func TestWithAssert(t *testing.T) {
    result := Calculate(2, 3)
    assert.Equal(t, 5, result)
    assert.NoError(t, err)
    assert.True(t, result > 0)
}
```

**Note:** Standard library `testing` is sufficient. Use testify only if team prefers it.

### testify/require (fails fast)

```go
import "github.com/stretchr/testify/require"

func TestWithRequire(t *testing.T) {
    file, err := os.Open("config.json")
    require.NoError(t, err) // Stops test if fails
    defer file.Close()
    
    // Continue with file operations
}
```

## Anti-Patterns to Avoid

❌ **Don't use generic test names**
```go
func TestCase1(t *testing.T) { } // Bad
func TestUserCreation_ValidInput(t *testing.T) { } // Good
```

❌ **Don't ignore errors in tests**
```go
result, _ := DoSomething() // Bad
result, err := DoSomething() // Good
if err != nil {
    t.Fatalf("unexpected error: %v", err)
}
```

❌ **Don't test implementation details**
```go
// Bad - testing private implementation
if user.internalCache != nil { }

// Good - testing public behavior
user, err := service.GetUser(1)
assert.NoError(t, err)
```

❌ **Don't use time.Sleep in tests**
```go
// Bad
go doAsync()
time.Sleep(100 * time.Millisecond)

// Good - use channels or sync primitives
done := make(chan bool)
go func() {
    doAsync()
    done <- true
}()
select {
case <-done:
case <-time.After(1 * time.Second):
    t.Fatal("timeout")
}
```

## LLM Code Generation Guidelines

When generating Go tests:

1. **Always use table-driven tests** unless there's a specific reason not to
2. **Include both success and error cases** in test tables
3. **Use descriptive test case names** in the `name` field
4. **Add t.Helper() to helper functions**
5. **Use t.Fatalf for setup errors**, t.Errorf for assertion failures
6. **Keep mocks simple** - prefer struct implementations over mock frameworks
7. **Include cleanup with defer** when needed
8. **Use subtests (t.Run)** for logical grouping
9. **Test public API**, not implementation details
10. **Add comments explaining non-obvious test logic**

### Example Template for LLM Generation

```go
func TestFunctionName(t *testing.T) {
    tests := []struct {
        name    string
        input   InputType
        want    OutputType
        wantErr bool
    }{
        {
            name:    "descriptive case name",
            input:   InputType{/* test data */},
            want:    OutputType{/* expected */},
            wantErr: false,
        },
        {
            name:    "error case description",
            input:   InputType{/* invalid data */},
            want:    OutputType{},
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := FunctionName(tt.input)
            
            if (err != nil) != tt.wantErr {
                t.Errorf("FunctionName() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            
            if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
                t.Errorf("FunctionName() = %v, want %v", got, tt.want)
            }
        })
    }
}
```
