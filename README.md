# Bonjer GoKit

[![Go Reference](https://pkg.go.dev/badge/github.com/bonjertech/bonjer-gokit.svg)](https://pkg.go.dev/github.com/bonjertech/bonjer-gokit)
[![CI](https://github.com/bonjertech/bonjer-gokit/actions/workflows/go.yml/badge.svg)](https://github.com/bonjertech/bonjer-gokit/actions/workflows/go.yml)
[![Release](https://img.shields.io/github/v/release/bonjertech/bonjer-gokit)](https://github.com/bonjertech/bonjer-gokit/releases)

Reusable Go utilities and libraries for Bonjer projects.

## Features

- **bgin** : Package gin-gonic
- **bot** : Package bot
- **cache** : Package cache
- **config** : Package config
- **export** : Package export
- **firebase** : Package firebase
- **jwt** : Package jwt
- **log** : Package log
- **middleware** : Package middleware
- **nosql** : Package nosql
- **options** : Package options
- **sql** : Package sql
- **storage** : Package storage
- **util** : Package util
- **validator** : Package validator

## Installation

```bash
export GOPRIVATE=github.com/bonjertech/*
git config --global url."https://${GITHUB_TOKEN}:x-oauth-basic@github.com".insteadOf "https://github.com"

go get github.com/bonjertech/bonjer-gokit@latest
```

## Development

```sh
replace github.com/bonjertech/bonjer-gokit => ../bonjer-gokit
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
