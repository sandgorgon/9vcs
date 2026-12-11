# Contributing to 9vcs

Thanks for helping. This is about developing the `9vcs` codebase on
GitHub, a separate thing from using the `9vcs` tool with your own team,
which the [README](README.md) describes.

## Getting started

```
git clone https://github.com/sandgorgon/9vcs
cd 9vcs
go build ./cmd/9vcs
go test ./...
```

You need Go 1.26.5 or later.

## Branches and releases

Trunk-based, short-lived branches:

- `master` is always releasable. Nobody pushes to it directly; even
  repository admins are blocked, by branch protection, not just
  convention.
- Branch, make a focused change, and open a pull request. Keep it small
  and short-lived rather than letting it drift from `master`.
- CI has to pass before a pull request can merge.
- Merging is squash-only, and the branch is deleted once it lands, so
  `master`'s history is one commit per pull request.
- A release dates the CHANGELOG's `[Unreleased]` section in its own
  pull request, then a tag `vX.Y.Z` on `master` builds the binaries and
  publishes the release.

## Before you send a pull request

```
gofmt -l .                # prints nothing
go vet ./...
go test -race ./...
```

CI runs the same; see [.github/workflows/ci.yml](.github/workflows/ci.yml).

## Where things live

| Directory | What |
|---|---|
| `cmd/9vcs` | The commands. |
| `repo/` | A repository: refs, the working tree and its differences, recording, merging. |
| `objstore/patches` | Content-addressed patches and blobs, and replaying patches into a tree. |
| `synth/` | A cache of trees rebuilt from patches. |
| `bundle/` | Signed offline bundles (`.9vp`). |
| `vcsfs/` | A repository's storage served over 9P to peers, including `/offers`. |
| `fsx/` | The file-system layer under `repo` and `objstore`: an OS directory, or a path in a 9sh namespace. |

[PLAN.md](PLAN.md) is the design, with the reasoning behind each
decision. Read the relevant part before changing how 9vcs works.

## Documentation

Every user-visible change belongs in the docs as well as the code:

- **A command or flag**: the help text in `cmd/9vcs/main.go`.
  [docs/COMMANDS.md](docs/COMMANDS.md) is generated from it; after
  changing it, run

  ```
  go test ./cmd/9vcs -run TestCommandsDocIsCurrent -update
  ```

  and commit the result. A test fails if the two differ.
- **A workflow**: the walkthroughs in the [README](README.md).
- **A design decision**: [PLAN.md](PLAN.md).
- **The [CHANGELOG](CHANGELOG.md)**, under `[Unreleased]`: what changed
  for the user, and why.
- The "The 9 family" section of the README is the same in every
  9-family repository, between `9-family:start` and `9-family:end`
  markers. Change it in all of them at once.

## Reporting a problem

Open an issue with `9vcs version`, what you ran, what you expected and
what happened. For a sync problem, say which side ran which command.
