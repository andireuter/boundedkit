# Releasing

Follow the [release guide](../docs/releases.md). Treat the repository as
one release unit. Keep the root Release Please config, manifest, Bun
package version, changelog and unprefixed SwiftPM tag aligned. The Go
tag adds a leading `v` and points to the same commit. Let the release PR
update the manifest. Do not set a standing version override.

A breaking change to any public API or shared contract requires a
major release. Additive behavior is minor and compatible fixes are patches.
Preserve existing versioned specifications when introducing a breaking one.
Use Conventional Commits for the final commit messages on main.

Review the parity matrix, API documentation, supported platforms, MIT
notices, dependency lists and changelog. Verify a clean checkout, the Bun
archive, the independent SwiftPM and Go consumers and the installed skill
templates. After a release, verify both remote tags and install the
versioned Go module in a fresh consumer without a local replacement.
The four read-only workflows run on PRs and are called by Release Please
on main. The Bun job checks version consistency. Use Bun to reconcile
the lockfile if dependencies changed.

Merging a release PR authorizes automation to create both tags and one
GitHub release after verification. When Release Please creates a release,
the Go job checks the root module path and mirrors the SwiftPM tag without
overwriting any existing tag. An independent job builds a single archive
from the released commit.
Keep public access in the Bun manifest and select each registry explicitly
in its publish job. Only the GitHub Packages job gets package write
access. Only the npmjs.com job gets an OIDC token, through the `npm`
environment restricted to main. Keep credentials out of builds.

Check GitHub Packages visibility and verify the npm integrity value
and anonymous Bun installation. Retry a failed job independently so a
successful registry upload is never repeated.

A manual run on main also performs live release actions. Get explicit
authorization before pushing changes, merging a release PR, starting live
release automation or publishing a package. Record the released artifacts
and the post-release consumer checks once a release is authorized.
