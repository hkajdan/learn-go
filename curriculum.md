# Go Curriculum

This curriculum is designed to take you from Go beginner to proficient application
developer, leveraging your TypeScript/Python background and focusing on practical,
hands-on learning.

## Phase 1: Go Fundamentals

### Lesson 1: Getting Started with Go

- Go installation and workspace setup
- Basic syntax and structure
- Variables, constants, and data types
- Control flow (if/else, switch)
- Functions and multiple return values

### Lesson 2: Data Structures

- Arrays and slices
- Maps and structs
- Pointers and memory management
- Type system and type conversions

### Lesson 3: Error Handling

- Go's error handling philosophy
- Multiple return values for errors
- Custom error types
- Panic and recover

### Lesson 4: Packages and Modules

- Package structure and imports
- Module initialization (go.mod)
- Visibility and naming conventions
- Dependency management

## Phase 2: Intermediate Go

### Lesson 5: Concurrency Basics

- Goroutines introduction
- Channels for communication
- Select statements
- Sync package (WaitGroup, Mutex)

### Lesson 6: Interfaces and Composition

- Interface definition and implementation
- Type embedding vs inheritance
- Empty interface and type assertions
- Interface best practices

### Lesson 7: File I/O and Serialization

- Reading/writing files
- JSON encoding/decoding
- Custom marshaling/unmarshaling
- Working with CSV and other formats

### Lesson 8: Testing in Go

- Writing unit tests
- Table-driven tests
- Benchmarking
- Test coverage

## Phase 3: Advanced Topics

### Lesson 9: Web Development Basics

- HTTP server setup
- Routing and handlers
- Middleware patterns
- REST API design

### Lesson 10: Database Integration

- SQL database connections
- ORM vs raw SQL
- Connection pooling
- Transactions and error handling

### Lesson 11: Project Structure

- Organizing large Go projects
- Layered architecture patterns
- Dependency injection
- Configuration management

### Lesson 12: Deployment and Tooling

- Building and cross-compilation
- Dockerizing Go applications
- CI/CD basics for Go
- Performance profiling

## Phase 4: Capstone Projects

### Project 1: CLI Application

- Build a command-line tool
- Argument parsing with flags
- File system operations
- Error handling and user feedback

### Project 2: REST API Service

- Design a complete API
- Database integration
- Authentication basics
- API documentation

### Project 3: Concurrent Data Processor

- Multi-threaded data processing
- Channel patterns
- Error handling in concurrent code
- Performance optimization

## Learning Approach

Each lesson follows this structure:

1. **Exercise 00 (ex-00)**: Syntax reference with copyable examples
2. **Exercise 01 (ex-01)**: Main practical exercise
3. **Exercise 02+**: Additional challenges for deeper understanding

The curriculum builds progressively, with each concept reinforcing previous
knowledge while introducing new patterns common in Go development.

## 🐧 Arch Linux + 🐟 Fish Shell Setup

Since you're using Arch Linux with fish shell and LazyVim, each lesson includes:

- **Arch-specific installation** using `pacman -S go`
- **Fish shell configuration** for environment variables
- **LazyVim plugin setup** for Go development
- **Debugging integration** for seamless workflow

All setup guides are tailored for your specific development environment with fish-friendly commands and LazyVim keybindings.
