# Bonjer GoKit

[![Go Reference](https://pkg.go.dev/badge/github.com/bonjertech/bonjer-gokit.svg)](https://pkg.go.dev/github.com/bonjertech/bonjer-gokit)
[![CI](https://github.com/bonjertech/bonjer-gokit/actions/workflows/go.yml/badge.svg)](https://github.com/bonjertech/bonjer-gokit/actions/workflows/go.yml)
[![Coverage](https://img.shields.io/codecov/c/github/bonjertech/bonjer-gokit)](https://codecov.io/gh/bonjertech/bonjer-gokit)
[![Release](https://img.shields.io/github/v/release/bonjertech/bonjer-gokit)](https://github.com/bonjertech/bonjer-gokit/releases)
![Test](https://github.com/yourorg/bonjer-gokit/workflows/CI/badge.svg)
![Release](https://github.com/yourorg/bonjer-gokit/workflows/Release/badge.svg)

Reusable Go utilities and libraries for Bonjer projects.

## Features

- **pkg/bgin** : Package gin-gonic
- **pkg/bot** : Package bot
- **pkg/cache** : Package cache
- **pkg/config** : Package config
- **pkg/export** : Package export
- **pkg/firebase** : Package firebase
- **pkg/jwt** : Package jwt
- **pkg/log** : Package log
- **pkg/middleware** : Package middleware
- **pkg/nosql** : Package nosql
- **pkg/options** : Package options
- **pkg/sql** : Package sql
- **pkg/storage** : Package storage
- **pkg/util** : Package util
- **pkg/validator** : Package validator

## Installation

```bash
go get github.com/bonjertech/bonjer-gokit@latest
```

## Usage

### Basic Example

```go
import (
  "github.com/bonjertech/bonjer-gokit/pkg/bgin"
  "github.com/bonjertech/bonjer-gokit/pkg/bot"
  "github.com/bonjertech/bonjer-gokit/pkg/cache"
  "github.com/bonjertech/bonjer-gokit/pkg/config"
  "github.com/bonjertech/bonjer-gokit/pkg/export"
  "github.com/bonjertech/bonjer-gokit/pkg/firebase"
  "github.com/bonjertech/bonjer-gokit/pkg/jwt"
  "github.com/bonjertech/bonjer-gokit/pkg/log"
  "github.com/bonjertech/bonjer-gokit/pkg/middleware"
  "github.com/bonjertech/bonjer-gokit/pkg/nosql"
  "github.com/bonjertech/bonjer-gokit/pkg/options"
  "github.com/bonjertech/bonjer-gokit/pkg/sql"
  "github.com/bonjertech/bonjer-gokit/pkg/storage"
  "github.com/bonjertech/bonjer-gokit/pkg/util"
  "github.com/bonjertech/bonjer-gokit/pkg/validator"
)

func main() {
}
```

## Documentation

Full API documentation:  
See [Bonjer GoKit Doc](https://pkg.go.dev/github.com/bonjertech/bonjer-gokit)

## Changelog

See [CHANGELOG.md](CHANGELOG.md)

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md)

## License (MIT)

See [LICENSE](LICENSE)
