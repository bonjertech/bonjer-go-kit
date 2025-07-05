# Bonjer GoKit

[![Go Reference](https://pkg.go.dev/badge/github.com/bonjertech/bonjer-gokit.svg)](https://pkg.go.dev/github.com/bonjertech/bonjer-gokit)
[![CI](https://github.com/bonjertech/bonjer-gokit/actions/workflows/go.yml/badge.svg)](https://github.com/bonjertech/bonjer-gokit/actions/workflows/go.yml)
[![Coverage](https://img.shields.io/codecov/c/github/bonjertech/bonjer-gokit)](https://codecov.io/gh/bonjertech/bonjer-gokit)
[![Release](https://img.shields.io/github/v/release/bonjertech/bonjer-gokit)](https://github.com/bonjertech/bonjer-gokit/releases)
![Test](https://github.com/yourorg/bonjer-gokit/workflows/CI/badge.svg)
![Release](https://github.com/yourorg/bonjer-gokit/workflows/Release/badge.svg)

Reusable Go utilities and libraries for Bonjer projects.

## Features

- **Utilities**: String manipulation, time formatting, etc.
- **HTTP Middleware**: Auth, logging, metrics
- **GRPC Helpers**: Interceptors, error handling
- **Structured Logging**: Pre-configured loggers

## Installation

```bash
go get github.com/bonjertech/bonjer-gokit@latest
```

## Usage

### Basic Example

```go
import (
  "github.com/bonjertech/bonjer-gokit/pkg/utils"
  "github.com/bonjertech/bonjer-gokit/pkg/logging"
)

func main() {
  logger := logging.NewLogger()
  logger.Info("Application started")

  reversed := utils.ReverseString("hello")
  logger.Info("Reversed string", "result", reversed)
}
```

### HTTP Middleware

```go
import "github.com/bonjertech/bonjer-gokit/pkg/middleware/http"

router := chi.NewRouter()
router.Use(http.RequestLogger())
```

## Documentation

Full API documentation:  
[https://pkg.go.dev/github.com/bonjertech/bonjer-gokit](https://pkg.go.dev/github.com/bonjertech/bonjer-gokit)

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md)

## License

MIT - See [LICENSE](LICENSE)

````

---

### **CHANGELOG.md**
```markdown
# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- New utility functions for string manipulation

## [1.1.0] - 2025-11-15

### Added
- GRPC interceptors for tracing
- HTTP middleware for request metrics

### Changed
- Improved logging format

## [1.0.0] - 2025-10-01

### Added
- Initial release with core utilities
- Basic HTTP middleware
- Structured logging package
````

---

### **LICENSE** (MIT)

```text
MIT License

Copyright (c) 2025 Your Organization

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
