# Releasing BoundedKit

SwiftPM and Bun share one semantic version. The Git tag is a bare version
such as `1.0.0`. The same version appears in [bun/package.json](../bun/package.json)
and the [changelog](../CHANGELOG.md). The Swift tools version in
[Package.swift](../Package.swift) describes the compiler requirement.

## Contributing changes

Use [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/)
for commits that land on `main`. When squash merging, check the resulting
commit title. A change to either language can release both packages.

| Example commit | Effect after 1.0.0 |
| --- | --- |
| `fix(swift): preserve child identifiers` | Patch, 1.0.1 |
| `feat(bun): add a validator` | Minor, 1.1.0 |
| `feat!: change the mapper contract` | Major, 2.0.0 |
| `chore: tidy build scripts` | No release on its own |

The [configuration](../release-please-config.json) treats the repository
root as one package. The [manifest](../.release-please-manifest.json)
starts empty because there is no previous release. The first releasable
commit, for example `feat: introduce BoundedKit for Swift and Bun`, targets
`1.0.0`. Release Please maintains the manifest from then on.

## Reviewing and releasing

1. Pull requests run Bun, Swift, parity and package consumer checks.
   The [Release Please workflow](../.github/workflows/release-please.yml)
   calls the same read-only checks on pushes to `main`. The release job
   skips superseded runs when a newer commit has reached `main`.
2. After verification, [Release Please](https://github.com/googleapis/release-please-action)
   opens or updates a release PR. Check the version, release notes, manifest
   and Bun metadata. The first PR can leave the Bun version unchanged
   because the local package already targets `1.0.0`.
3. If GitHub shows **Approve workflows to run** on the automated PR, a
   maintainer with write access can start the checks. Review the actual
   changes and merge the PR only when ready to release.
4. The merge triggers verification on `main` again. Once it passes, the
   workflow creates the SwiftPM tag and GitHub release at the release
   merge commit. The workflow never approves or merges a PR.
5. When Release Please reports a new release, the **Publish to GitHub
   Packages** job checks out its exact commit. It verifies the package
   name and registry, then checks that the tag, manifest and Bun version match.
   Bun builds and packs the library. npm publishes the archive as
   `@andireuter/boundedkit` to `https://npm.pkg.github.com` with
   `--access public`.
6. **Verify public package visibility** uses `packages: read` to check
   [GitHub's package metadata](https://docs.github.com/en/rest/packages/packages#get-a-package-for-a-user).
   The workflow succeeds only when GitHub reports `public` for the package.

## GitHub Packages

The publishing job runs only in `andireuter/boundedkit` when
[`release_created`](https://github.com/googleapis/release-please-action#outputs)
is true. Opening or updating a release PR skips publication. Keeping both
jobs in one workflow avoids relying on a second run from a
[token-created release](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow#triggering-a-workflow-from-a-workflow).

Only the release job can write repository contents, issues and pull
requests. Only the publishing job has `packages: write`. It passes the
built-in `GITHUB_TOKEN` to npm as `NODE_AUTH_TOKEN` for the publish step.
No npm access token or personal access token is required for publishing.

### First public release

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

Verify installation in a fresh project using the
[Bun installation instructions](../bun/README.md#install-from-github-packages).

## Repository setup and recovery

The workflow uses the built-in `GITHUB_TOKEN`. Under **Settings → Actions
→ General → Workflow permissions**, keep the default token read-only and
enable **Allow GitHub Actions to create and approve pull requests**.
GitHub combines both capabilities in this [repository setting](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository#preventing-github-actions-from-creating-or-approving-pull-requests).

- **Before release creation**, fix the failed check or permission and run
  **Actions → Release Please → Run workflow** on `main`. This live run
  repeats verification and can create a release and publish the package.
  Keep the bot's release PR title, body and tracking labels intact.
- **If publishing fails after release creation**, check whether that
  version already exists in GitHub Packages. If it is missing, resolve
  the failure and select **Re-run failed jobs** on the original run.
  A new workflow run skips publication for an existing release.
- **If the visibility check cannot read the package**, verify that the
  workflow has read access to the package and retry just that job.
