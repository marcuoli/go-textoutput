# Changelog

## Unreleased

- Update the v0.1.3 installation example and clarify the Go version required by the published module.

## 0.1.3

- Update go-runewidth to v0.0.33.

## 0.1.2

- Build and validate with Go 1.27.5 and govulncheck v1.11.0.
- Update go-runewidth to v0.0.32 and its Unicode segmentation dependency to v2.7.0.

- Document previewing, applying, and verifying public mirror updates through the local HTTPS helper.

- Retire the superseded Gitea GitHub mirror workflow. Public mirrors use the authenticated local sync helper.

## 0.1.1

- PR #4: Organize implementation and tests into table, display and stream packages and preserve published root APIs through thin aliases.
- Add functional-package examples and directory-based contribution guidance; preserve behavior and typed errors.

## 0.1.0

- PR #2: Introduce the public library API, compatibility tests and generic consumer examples.
- Document API guarantees, limitations, code-comment conventions and contribution/release workflow.
- Add repeatable validation and publication checks for the source repository and public copy.
