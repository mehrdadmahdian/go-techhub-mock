# System Patterns: Go TechHub MockServer

## Application Structure
```
main.go      - HTTP server setup, route handlers, business logic
models.go    - Data structures and type definitions
go.mod       - Module dependencies
openapi.json - API specification
```

## Design Patterns

### Request/Response Pattern
- Clear separation between request models and response models
- Consistent JSON serialization tags
- Optional fields properly handled with pointers

### Validation Pattern
```go
// Manual validation with detailed error reporting
func validateRequest(req PersonalizeRequestModel) error {
    if req.Common.UserID == "" {
        return errors.New("userid is required")
    }
    // ... more validations
}
```

### Deterministic Randomization Pattern
```go
// Seed-based randomization for consistent results
func shuffleRanking(original []int, seed string) []int {
    hash := simpleHash(seed)
    rng := rand.New(rand.NewSource(int64(hash)))
    // Fisher-Yates shuffle
}
```

### Error Handling Pattern
- Standardized error responses using `HTTPValidationError`
- Detailed validation error messages with field locations
- Consistent HTTP status codes

## Key Components

### Router Configuration
- Fiber app with custom error handler
- CORS middleware with specific origins and headers
- Version-based routing (`/:version/personalize/`)

### Data Models
- `PersonalizeRequestModel` - Complete request structure
- `PersonalizeResponseModel` - Response with multiple ranking types
- `ValidationError` - Detailed error reporting structure

### Business Logic
- History-based conditional ranking
- Deterministic user classification
- Array length validation for consistency

## Architectural Decisions
1. **Single Binary**: Simplifies deployment and reduces dependencies
2. **Manual Validation**: Provides detailed error messages vs. automatic validation
3. **Deterministic Logic**: Ensures consistent testing scenarios
4. **Stateless Design**: Simplifies scaling and testing
