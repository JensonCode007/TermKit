# Distribution

## Local registry

Run `npm run registry` to generate `public/registry/v1/index.json` and `index.sha256`. Both website commands, `npm run dev` and `npm run build`, generate the snapshot first. Rerun after changing a component. For the static deployment, serve the exported `out/` directory at the site root.

The schema 1 snapshot contains a Bubble Tea v2 framework identifier and a list of versioned, single-file Go packages. Each entry includes a slug, package name, version, attribution, category, description, LF-normalized source and its SHA-256 digest. The index is limited to 8 MiB, 1,000 entries and 256 KiB per source file. IDs must be unique. Keep older snapshots in release assets.

Test locally with a second shell running `python -m http.server 4173 --bind 127.0.0.1 --directory out`. In PowerShell from this checkout, verify a sync against the freshly built snapshot.

```powershell
$digest = (Get-FileHash out/registry/v1/index.json).Hash
termkit sync http://127.0.0.1:4173/registry/v1/index.json --sha256 $digest
termkit list --remote
```

The CLI remembers one registry and replaces the cached snapshot only after validation. The file lives in the OS user config directory under `termkit/registry-v1.json`. Use `TERMKIT_HOME` to choose a separate directory. A failed sync preserves the previous snapshot. Sync never updates project files or the CLI itself. An unpinned sync trusts the configured origin for new content. The hashes detect mismatches. They do not authenticate a publisher. Verify release digests through an independent trusted channel when provenance matters.

The CLI requires a direct HTTPS index URL outside loopback, rejects redirects and URLs containing credentials or query strings, and never executes remote previews. Source checks do not establish that code is safe. Review it before building. Existing project files are preserved. If a new published version conflicts with edits, export to another directory and merge manually.

## Hosting

Keep the ignored local `ui/` exports, toolchains, cache and binaries out of version control.

- **Website and registry** • Deploy the Next.js static export from `npm run build` to a root-domain host. The CLI endpoint is `https://YOUR-DOMAIN/registry/v1/index.json`.
- **Registry only** • The included GitHub workflow can serve the registry under a repository's Pages site. Set Pages to use GitHub Actions and set the repository variable `PUBLISH_REGISTRY` to `true`. Merges on main then deploy the verified registry under the Pages base URL at `registry/v1/index.json`. Use a dedicated Pages site because deployment replaces that site's previous contents.
- **CLI default** • Set repository variable `TERMKIT_REGISTRY_URL` to that exact public HTTPS endpoint before tagging. Release builds use it for a first bare `termkit sync`. Developers can always pass an explicit URL. The default is https://termkit-five.vercel.app/registry/v1/index.json.

## Releases

### Inspect a component

After syncing, run `termkit origin spinner` to inspect the cached source digest, registry address and reported origin. Older indexes can lack origin information. Hosting builds with Git metadata link to the build revision. The GitHub distribution workflow on main and release tags checks the exact source against Git history and records the latest commit affecting each source file. When GitHub associates an account with the commit author, the workflow includes its login and numeric ID. This account can differ from both the original contributor and the manifest author. Treat registry metadata as a claim until you verify the snapshot.

### Verify a tagged build

For releases produced by the updated workflow, verify the downloaded registry with `gh attestation verify index.json --repo JensonCode007/TermKit`. Repeat for the downloaded executable. Verify the workflow and revision in the result before using the release. Use the verified index file's SHA-256 as the pin when syncing the same snapshot. A live deployment can differ from the tagged snapshot.

### Build a release

Run `npm ci`, `npm run build`, `go test ./...` and `go vet ./...` with Node 22 and Go 1.27.5. Then run `node scripts/release.mjs v0.5.0` with Go on PATH, changing the version as needed. It stages Windows, Linux and macOS executables for AMD64 and ARM64, the exact registry index, and SHA256SUMS in `dist/<tag>/`.

On GitHub, pull requests run the verification job without publishing. A pushed tag matching vMAJOR.MINOR.PATCH builds and checks the files and creates a draft GitHub Release after native startup checks and attestation. The approved v0.5.0 launch publishes automatically. Later releases remain drafts. Review the tag, source, licenses, checksums and platform tests before publishing. The GitHub workflow requires GitHub Actions and repository write permission for the release job only.

To install a published binary, download the executable matching your OS and processor, compare the SHA-256 to the release digest, rename it to `termkit` (Windows uses `termkit.exe`) and place it in a directory on PATH. On Unix, give it executable permission. Run `termkit version` to verify. These builds are unsigned. No signing credentials are included.
