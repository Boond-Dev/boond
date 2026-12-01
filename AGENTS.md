# Agent instructions for Boond

## Release and versioning workflow

This repository ships **both** a server image and a web image from the same commit.
Follow this every time, without being asked:

1. **Version**
   - The current release line is **v0.16.x**.
   - This release must be built as **v0.16.0**.
   - Every later build increments the patch: **v0.16.1**, **v0.16.2**, **v0.16.3**, ...
   - Never reuse a version tag. Never silently fall back to `latest` only.
   - If the user asks for a new feature release, still increment the patch unless
     they explicitly ask for a minor/major bump.

2. **Test before building**
   - `go test ./...`
   - relevant integration tests (`go test -tags=integration ./internal/httpapi -run ...`)
   - build the web bundle when web overrides changed.

3. **Build both images with the same version**
   - Server: `.github/workflows/build-push.yml`
   - Web: `.github/workflows/build-web.yml`
   - Dispatch both with `tags=v0.16.0,latest` (or the next patch).
   - Wait for both workflow runs to finish successfully.
   - Verify both `v0.16.0` and `latest` manifests were pushed.

4. **Record the release**
   - Commit the source changes before dispatching.
   - Keep release notes in the final response: version, both workflow run URLs,
     image names, and deployment command.

See [docs/releases.md](docs/releases.md) for the exact commands.
