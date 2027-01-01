# Contributing to portpulse

Thank you for considering contributing to **portpulse**! Bug reports, network edge-case fixes, and performance improvements are always welcome.

## Development Workflow

1. **Fork** the repository and create your branch from `main`:

    git checkout -b feat/your-feature-name

2. **Code Style:**
   - Format all Go files using `gofmt -s -w .`
   - Ensure `go vet ./...` reports zero warnings.
3. **Run Tests:**

    go test -v ./...

4. **Commit** using Conventional Commits (e.g., `feat:`, `fix:`, `docs:`).
5. Open a **Pull Request** with a clear summary of your changes.
