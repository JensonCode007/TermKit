## What changed?

Describe the component or fix. For a component, include its ID, version, authorship, redistribution rights and a screenshot or recording.

## Checks

- [ ] I reviewed component code before running `npm run previews` and committed any changed snapshots.

- [ ] I ran `go run ./cmd/audit` and reviewed all changes to the component, tests and build scripts.

- [ ] I tested the keyboard controls and a narrow terminal.
- [ ] I reviewed the source and dependencies and included a behavior test.
- [ ] I ran `npm run build`, `go test ./...` and `go vet ./...`.
- [ ] I documented preview differences and any compatibility changes.
