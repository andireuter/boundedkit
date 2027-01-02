# Releasing BoundedKit

SwiftPM, Bun and Go share one semantic version. Release Please uses a
bare tag such as `1.1.0` for SwiftPM and the GitHub release. The same
version appears in [bun/package.json](../bun/package.json) and the
[changelog](../CHANGELOG.md). The Swift tools version in
[Package.swift](../Package.swift) describes the compiler requirement.

Starting with 1.1.0, a second tag such as `v1.1.0` identifies the same
commit for the [root Go module](../go.mod). Keep `include-v-in-tag` set
to `false` in Release Please. Only the Go tag has the prefix.

## Contributing changes

Use [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/)
for commits that land on `main`. When squash merging, check the resulting
commit title. Changes in any language can trigger a shared release.

| Example commit | Effect after 1.0.0 |
| --- | --- |
| `fix(swift): preserve child identifiers` | Patch, 1.0.1 |
| `feat(bun): add a validator` | Minor, 1.1.0 |
| `feat!: change the mapper contract` | Major, 2.0.0 |
| `chore: tidy build scripts` | No release on its own |

The [configuration](../release-please-config.json) treats the repository
root as one package. Release Please maintains the
[manifest](../.release-please-manifest.json) and the version in
`bun/package.json` together.

## Reviewing and releasing

1. Pull requests run Bun, Swift, Go, parity and package consumer checks.
   The [Release Please workflow](../.github/workflows/release-please.yml)
   calls the same read-only checks on pushes to `main`. The release job
   skips superseded runs when a newer commit has reached `main`.
2. After verification, [Release Please](https://github.com/googleapis/release-please-action)
   opens or updates a release PR. Check the version, release notes, manifest
   and Bun metadata.
3. If GitHub shows **Approve workflows to run** on the automated PR, a
   maintainer with write access can start the checks. Review the actual
   changes and merge the PR only when ready to release.
4. The merge triggers verification on `main` again. Once it passes, the
   workflow creates the SwiftPM tag and GitHub release at the release
   merge commit. The workflow never approves or merges a PR.
5. The [Go tag job](../scripts/create-go-tag.sh) verifies the released
   commit, manifest, module path and remote SwiftPM tag, then pushes
   the corresponding Go tag. There is only one GitHub release.
6. In parallel, a read-only job checks out the released commit and verifies the name,
   source repository, public access, tag, manifest and package version.
   Bun builds and packs the library once. Two independent jobs publish
   the same archive as `@andireuter/boundedkit` with `--access public`.
7. The workflow checks GitHub Packages visibility and compares npm's
   published integrity value with the archive. A fresh Bun project
   installs the exact version from npm without credentials and imports it.

The Go tag job and archive build run only in `andireuter/boundedkit` when
[`release_created`](https://github.com/googleapis/release-please-action#outputs)
is true. Opening or updating a release PR skips publication. Keeping these
jobs in one workflow avoids relying on a second run from a
[token-created release](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow#triggering-a-workflow-from-a-workflow).

## Verifying Go and SwiftPM

Compare both tags with the released commit. For example, to check 1.1.0,
run `git ls-remote --tags origin refs/tags/1.1.0 refs/tags/v1.1.0`.
In a fresh Go module without a local replacement, follow the
[Go installation instructions](../README.md#go-126) with the released
version and run `go mod verify`. Check that SwiftPM resolves the bare
version to the same revision in `Package.resolved`.

Before a major release from v2 onward, update the Go module and import
paths to include the major suffix (for example, `/v2`). The tag job
checks the root module path before pushing.

## Publishing to both registries

### npmjs.com

Bun users install from [npmjs.com](https://www.npmjs.com/package/@andireuter/boundedkit)
by default. Verify the [installation instructions](../bun/README.md#install-from-npm)
in a fresh project with `bun add @andireuter/boundedkit` and no credentials.
Check the published README, description and keywords against
[`bun/README.md`](../bun/README.md) and [`bun/package.json`](../bun/package.json).
[npm updates the README](https://docs.npmjs.com/about-package-readme-files/#updating-an-existing-package-readmemd-file)
when a new version is published.

The npm job uses [trusted publishing](https://docs.npmjs.com/trusted-publishers/)
on a GitHub-hosted runner. Only this job has `id-token: write`. It uses
the `npm` environment, restricted to the `main` branch in GitHub Settings.
Keep the environment restriction in place so other branches cannot
publish using the same workflow filename.

The npm organization is `andireuter`. Configure the trusted publisher on
the [package](https://www.npmjs.com/package/@andireuter/boundedkit) for
GitHub Actions with repository `andireuter/boundedkit`, workflow filename
`release-please.yml`, environment `npm` and direct publishing enabled.
No npm secret is stored in GitHub. npm generates provenance automatically.

The first version of a new package requires an authenticated maintainer
publish before npm accepts a trusted publisher. A new trust configuration
must complete a successful publish within two days. If it expires, the
maintainer must recreate it before retrying the npm job.

### GitHub Packages

Only the GitHub Packages publishing job has `packages: write`. It passes
the built-in `GITHUB_TOKEN` to npm as `NODE_AUTH_TOKEN` for this upload.
A separate job uses `packages: read` to check
[GitHub's package metadata](https://docs.github.com/en/rest/packages/packages#get-a-package-for-a-user).

GitHub defaults new personal packages to private and manages
[package visibility](https://docs.github.com/en/packages/learn-github-packages/configuring-a-packages-access-control-and-visibility#configuring-visibility-of-packages-for-your-personal-account)
separately from repository visibility. npm requests public access, but
GitHub may still require a one-time change after the first upload.

If GitHub reports a private package, open `@andireuter/boundedkit` under
[Packages](https://github.com/andireuter?tab=packages). Choose **Package
settings → Change visibility → Public** and confirm the package name.
GitHub makes this change permanent. Select **Re-run failed jobs** on
the original workflow run to repeat the visibility check without
uploading the archive again.

#### Optional installation from GitHub Packages

Only configure this registry for consumers that explicitly need GitHub
Packages. [GitHub requires authentication](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-npm-registry#authenticating-to-github-packages)
even for public packages. In the consumer's [`.npmrc`](https://bun.com/docs/pm/npmrc),
map the scope and reference a token from the environment.

```ini
@andireuter:registry=https://npm.pkg.github.com
//npm.pkg.github.com/:_authToken=${NODE_AUTH_TOKEN}
```

Set `NODE_AUTH_TOKEN` to a GitHub personal access token (classic) with
`read:packages` in the shell or secret manager. Keep the token out of Git.
The scope mapping redirects `bun add @andireuter/boundedkit` to GitHub
Packages. Remove the mapping to return to anonymous installs from npmjs.com.

## Repository setup and recovery

The workflow uses the built-in `GITHUB_TOKEN`. Under **Settings → Actions
→ General → Workflow permissions**, keep the default token read-only and
enable **Allow GitHub Actions to create and approve pull requests**.
GitHub combines both capabilities in this [repository setting](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository#preventing-github-actions-from-creating-or-approving-pull-requests).

- **Before release creation**, fix the failed check or permission and run
  **Actions → Release Please → Run workflow** on `main`. This live run
  repeats verification and can create a release and publish the package.
  Keep the bot's release PR title, body and tracking labels intact.
- **If Go tagging fails**, check both remote tags against the release
  commit. Fix any access problem and re-run the failed job on the original
  run. A matching tag is safe to retry. Never move or delete an existing
  tag to resolve a conflict. Correct the problem in a new release.
- **If one registry upload fails**, check that registry for the version.
  If missing, fix the failure and select **Re-run failed jobs** on the
  original run. This preserves the successful upload to the other registry.
  A new workflow run skips publication for an existing release.
- **If anonymous installation fails**, compare the npm version and
  integrity value with the original archive. Retry the verification
  job after registry propagation. Never overwrite a published version.
- **If the visibility check cannot read the package**, verify that the
  workflow has read access to the package and retry just that job.
