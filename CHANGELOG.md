# Changelog

## [1.1.1](https://github.com/andireuter/boundedkit/compare/1.1.0...1.1.1) (2027-01-02)


### Go

* Move the implementation and tests to `go/` while keeping the public import `github.com/andireuter/boundedkit` unchanged.
* Create a Go version tag alongside the SwiftPM tag at the same release commit ([#10](https://github.com/andireuter/boundedkit/pull/10)).

## [1.1.0](https://github.com/andireuter/boundedkit/compare/1.0.2...1.1.0) (2027-01-02)


### Features

* **go:** implement BoundedKit and add the Go consumer skill ([#8](https://github.com/andireuter/boundedkit/issues/8)) ([1a02478](https://github.com/andireuter/boundedkit/commit/1a02478de454a690539226ce619cb98702c0303c))

## [1.0.2](https://github.com/andireuter/boundedkit/compare/1.0.1...1.0.2) (2027-01-01)


### Bug Fixes

* **bun:** align npm metadata and default to anonymous installs in docs and skills ([#6](https://github.com/andireuter/boundedkit/issues/6)) ([e45f4d6](https://github.com/andireuter/boundedkit/commit/e45f4d60b10ebd31ac4ab5b91c56a2f38327ea3f))

## [1.0.1](https://github.com/andireuter/boundedkit/compare/1.0.0...1.0.1) (2027-01-01)


### Bug Fixes

* **bun:** support anonymous installs from npm alongside GitHub Packages ([#4](https://github.com/andireuter/boundedkit/issues/4)) ([222b1bc](https://github.com/andireuter/boundedkit/commit/222b1bc0bf6cdaaac253d456d227281c8c293348))

## 1.0.0 (2027-01-01)


### Features

* introduce BoundedKit for Swift and Bun ([#1](https://github.com/andireuter/boundedkit/issues/1)) ([5206598](https://github.com/andireuter/boundedkit/commit/520659884a90e4f210ad85d03f615ca7984d2bb4))

## Initial release overview

- Added a Swift 6 package and a TypeScript ESM package with declarations.
  Both libraries have zero production dependencies.
- Added immutable string and safe integer identifiers, entity equality by
  concrete type and ID, aggregate roots and typed value comparisons.
- Added result factories for typed success, void completion and failure.
- Added asynchronous use cases, application errors, ordered validation
  and bidirectional mapping contracts.
- Specified repository and domain service roles for individual contexts.
- Fixed the TypeScript result factories' handling of plain records with
  `name` and `message` fields. Kept each mutable validation decorator's
  input and error types fixed across references.
- Added 77 shared cases, native test suites, parity checks and four CI
  workflows. Package checks exercise independent consumers.
- Configured Release Please to manage one changelog, version and Git tag
  for the Swift and TypeScript packages. Each new release publishes
  `@andireuter/boundedkit` to GitHub Packages and checks public visibility.
- Added three Codex skills, two runnable example projects, DocC documentation
  and a [Swift and TypeScript API guide](docs/api.md).
