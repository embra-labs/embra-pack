# Working on the fork

- `main` follows `railwayapp/railpack` and holds no Embra change. `embra` is the default branch.
- To take a new Railpack version: merge its tag into `embra` (`git merge v0.47.0`), run the tests, update the list in the README. Railway's workflows were removed here because they publish to Railway's registries, so keep them deleted when a merge conflicts on them.
- Keep patches few, and send to Railpack whatever is useful to everyone.
- To release: tag `v<railpack version>-embra.<n>` on `embra` and push the tag. The workflow publishes the Linux CLIs, `SHA256SUMS` and `ghcr.io/embra-labs/embra-pack-frontend`.
- The CLI and the frontend image must come from the same release. The mise version in `core/mise/version.txt` must match the `railpack-builder` and `railpack-runtime` images.
- Integration tests are run by hand: start BuildKit, set `BUILDKIT_HOST`, then `go test ./integration_tests -run 'TestExamplesIntegration/^node-npm$'`.
