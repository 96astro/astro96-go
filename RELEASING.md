# Releasing the Go client

The module is `github.com/96astro/astro96-go`, published from the public repository `96astro/astro96-go`. The website repository is private, so
the module proxy cannot read the folder there; instead this folder (generated in the website repository) is copied to the mirror as its root
and released as the mirror's tag `vX.Y.Z`. There is no registry to upload to: `proxy.golang.org` fetches the tag from GitHub on first request
and pkg.go.dev lists it after that.

## Steps (website repository root, generated folder committed and clean)

1. Regenerate and check:
   ```sh
   python tools/sdk/generate_go.py        # no diff expected
   (cd packages/sdk-go && go vet ./... && go build ./... && go test ./...)
   ```
2. Check `Version` in `astro96.go` is the version you are releasing (from `VERSION` in `generate_go.py`, the same as every SDK).
3. Publish to the mirror without force-pushing: a commit whose tree is this folder on top of the mirror's `main`, then the tag. The deploy
   key `go_deploy` (write access) is in the owner's signing folder.
   ```sh
   export GIT_SSH_COMMAND="ssh -i <signing folder>/go_deploy -o IdentitiesOnly=yes"
   R=git@github.com:96astro/astro96-go.git
   git fetch $R main                                   # skip on the first release (empty mirror)
   C=$(git commit-tree $(git rev-parse HEAD:packages/sdk-go) -p FETCH_HEAD -m "astro96-go vX.Y.Z")   # no -p on the first release
   git push $R $C:refs/heads/main && git push $R $C:refs/tags/vX.Y.Z
   ```
4. Ask the proxy for it once, so it is cached and listed: `GOPROXY=https://proxy.golang.org go list -m github.com/96astro/astro96-go@vX.Y.Z`.
5. Prove it from a clean directory: `mkdir /tmp/try && cd /tmp/try && go mod init try && go get github.com/96astro/astro96-go@vX.Y.Z`.

## Rules to remember

- A tag cannot be changed once the proxy has seen it. If a release is wrong, tag the next patch version; never move a tag.
- While the version is `v0.x`, the module path has no `/v2` suffix. A `v2` or later needs the path to end in `/v2`.
- Release all SDKs at one version: bump `VERSION` in the generators first, regenerate, then publish.
