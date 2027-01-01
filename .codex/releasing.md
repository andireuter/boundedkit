# Releasing

Follow the [release guide](../docs/releases.md). Treat the repository as
one release unit. Keep the root Release Please config, manifest, Bun
package version, changelog and unprefixed SwiftPM tag aligned. Let the
release PR update the manifest. Do not set a standing version override.

A breaking change to either public API or shared contract requires a
major release. Additive behavior is minor and compatible fixes are patches.
Preserve existing versioned specifications when introducing a breaking one.
Use Conventional Commits for the final commit messages on main.

Review the parity matrix, API documentation, supported platforms, MIT
notices, dependency lists and changelog. Verify a clean checkout, the Bun
archive, an external SwiftPM consumer and the installed skill templates.
The four read-only workflows run on PRs and are called by Release Please
on main. The Bun job checks version consistency. Use Bun to reconcile
the lockfile if dependencies changed.

Merging a release PR authorizes automation to create the tag and GitHub
release after verification. When Release Please creates a release, the
same workflow builds the released commit and publishes the Bun archive to
GitHub Packages. Keep package write access in the publishing job and
supply the built-in token to npm only in the publish step.

Request public access in both the Bun manifest and npm publish command.
The separate read-only visibility job must confirm GitHub reports the
package as public. If GitHub makes the first upload private, follow the
release guide to change visibility once and retry only the failed check.

A manual run on main also performs live release actions. Get explicit
authorization before pushing changes, merging a release PR, starting live
release automation or publishing a package. Record the released artifacts
and the post-release consumer checks once a release is authorized.
