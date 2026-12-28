# Adding a component

[Report a bug or propose a component](https://github.com/JensonCode007/TermKit/issues/new/choose). By submitting a component you agree to distribute it under the [MIT license](LICENSE). Include credit and any required notices.

For a new configurable component, start with the [contributor tools and manifest guide](docs/contributor-sdk.md). The source-only workflow below remains available.

Run `termkit audit community/<id>` before executing local code. Run `go run ./cmd/audit` from the repository root to check every submission. The scanner parses the component and its test without importing either. It checks file types, package startup hooks, compiler directives, hidden control characters and import restrictions. See [the import list](internal/policy/source.go). Submit only `component.json`, `component.go`, `component_test.go` and optional `README.md` and `LICENSE`. A passing scan still requires human review, especially of test behavior, dependencies, workflow changes and permissions.

## Share a source package

Copy `community/confirm` to `community/<id>`. Keep the folder name and manifest slug identical. Set version, name, category, description, author and keys. Use a lowercase ASCII letter followed by lowercase letters, digits or hyphens, up to 48 characters. Choose a unique ID that is a valid folder name on Windows.

Provide a single editable `component.go` with a reusable package, a `New()` constructor and a Bubble Tea model. Keep the package name equal to the slug or document its import name. Include behavior tests in `component_test.go`. Use the existing Bubble Tea v2 and Lip Gloss v2 dependencies. Keep the package self-contained. Exclude executable entry points, network requests, additional runtime files, Go directives and startup side effects. After reviewing the source, run `npm run previews` with Go on PATH and commit `app/previews.json`. The generator audits the packages, compiles them locally and captures each initial Go view as plain text. It executes component code with your permissions. Keep the initial view deterministic and nonempty. CI regenerates and compares every capture. Hosting builds check source hashes and serve the saved data without running submitted Go code. A custom browser interaction is optional.

Run `npm ci`, `npm run build`, `go test ./...` and `go vet ./...`. Verify your ID in the generated registry and increment the component version on each release. Submit a pull request with attribution, redistribution rights and test evidence. Maintainers should inspect code, dependencies and behavior before merging. A source-only submission needs no changes to the native CLI.

## Add a built-in editor

Use the directory name as the ID across the CLI and website. Keep configuration in a package-level `defaults` literal. Register a model in `registry.go`, add controls in `internal/playground/form.go` and make sure the model returned by the editor matches the type of the defaults literal. For components with separate configuration types, follow the spinner example in `internal/playground/export.go`. The catalog integration test builds exported packages in a separate module and compares their initial views with the previews.

Copy components/spinner into components/your-name. Use a unique lowercase slug with letters, numbers and hyphens.

- Match component.json's slug to the directory. Include your author credit, name, category, description and keyboard controls.
- Provide component.go with a New function returning a Bubble Tea model. Register it in registry.go and keep global quit keys in the CLI host. Use the existing Go dependencies where possible. Explain new dependencies and include their installation commands in the docs.
- Support Esc and Ctrl+C. Test at least one meaningful state transition in component_test.go.
- Regenerate previews. If you add an optional simulation, document differences. Keep it local and predictable. Never run submitted Go code on the website.
- Run gofmt, go test ./... and npm run build. Try the demo with the keyboard in both a small and a large terminal.

Submit a pull request with a screenshot, test results, attribution and any known preview differences. Maintainers review source, dependencies, rights to redistribute, keyboard behavior and preview accuracy before merging.

