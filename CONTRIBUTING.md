# Contributing Guide

## 🚀 Getting Started

### Prerequisites

- Go 1.23+ ([install guide](https://go.dev/doc/install))
- Git
- GitHub account

### Setup Project

1. Fork the repository
2. Clone your fork:
   ```bash
   git clone https://github.com/your-username/bonjer-go-kit.git
   cd bonjer-go-kit
   ```
3. Install dependencies:
   ```bash
   go mod download
   ```

## 🔧 Development Workflow

### Branch Naming

Use the following conventions:

- `feat/`: New features
- `fix/`: Bug fixes
- `docs/`: Documentation changes
- `chore/`: Maintenance tasks

Example:

```bash
git checkout -b feat/add-new-validator
```

### Code Standards

1. Follow [Effective Go](https://go.dev/doc/effective_go) guidelines
2. Use `go fmt` before committing
3. Keep functions small (< 50 lines)
4. Add unit tests for new code

### Testing

Run all tests:

```bash
go test -v -race ./...
```

### Linting

We use `golangci-lint`. Check your code:

```bash
golangci-lint run
```

## 📝 Pull Request Process

1. Ensure your branch is up-to-date with `main`
   ```bash
   git pull origin main
   ```
2. Commit messages should follow [Conventional Commits](https://www.conventionalcommits.org):
   ```
   feat: add new string validator
   fix(utils): correct boundary check in ReverseString
   ```
3. Open a Pull Request against the `main` branch
4. Update CHANGELOG.md under `[Unreleased]` section
5. Wait for CI to pass and maintainers to review

## 🏷️ Release Process (Maintainers Only)

1. Bump version in code/comments if needed
2. Create version tag:
   ```bash
   git tag -a v1.0.0 -m "Release v1.0.0"
   git push origin v1.0.0
   ```
3. GitHub Actions will automatically create release

## 🆘 Need Help?

1. Check existing issues
2. Join our [Slack/Mattermost] channel
3. Email maintainers: [maintainer@email.com]

---

### Key Features:

1. **Clear Setup Instructions**: Dengan langkah fork-clone yang eksplisit
2. **Branching Strategy**: Menggunakan prefix yang terstandarisasi
3. **Quality Gates**:
   - Testing dengan race detection
   - Linting wajib
4. **Commit Standard**: Mengikuti Conventional Commits
5. **Maintainer Section**: Proses release yang terotomasi

Tambahkan bagian berikut jika diperlukan:

- **Code of Conduct** link
- **Security Reporting** procedure
- **Architectural Decision Records** (ADR) process

File ini memberikan panduan lengkap mulai dari setup hingga kontribusi pertama, sekaligus menjaga kualitas kode yang konsisten.
