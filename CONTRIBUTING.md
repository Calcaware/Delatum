# Contributing

## Local checks

Run these from the repository root before opening a pull request:

```bash
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

CI also runs a formatting check on Linux. If `gofmt -l .` reports files, format them before pushing.

## Notes

- Keep behavior changes covered by tests when practical.
- Update `README.md`, `delatum-spec.md`, or `doc.go` when user-facing behavior changes.
- The module currently targets the Go version declared in `go.mod`.
