# Technical Context: Go TechHub MockServer

## Technology Stack
- **Runtime**: Go 1.21+ (currently running Go 1.24.2)
- **HTTP Framework**: Fiber v2.52.0
- **Platform**: Cross-platform (built on macOS ARM64)

## Dependencies
- `github.com/gofiber/fiber/v2` - Main HTTP framework
- CORS middleware for cross-origin support
- Standard library packages for validation and randomization

## Architecture
- Single binary application
- RESTful API design
- In-memory data processing
- Stateless request handling

## Development Setup
```bash
# Build the application
go build

# Run the server
./go-techhub-mockserver

# Server runs on port 2222
```

## Key Technical Features
- **Deterministic Randomization**: Uses seed-based random generation for consistent results
- **Input Validation**: Manual validation with detailed error responses
- **CORS Support**: Configured for cross-origin requests
- **Error Handling**: Comprehensive error responses matching API standards

## Performance Characteristics
- Lightweight binary (~9.8MB)
- Fast startup time
- Low memory footprint
- Stateless processing

## Deployment
- Single binary deployment
- No external dependencies at runtime
- Configurable via environment or command line (future enhancement)
