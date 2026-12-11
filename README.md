# 9vcs

A version control system built on [9P](https://en.wikipedia.org/wiki/9P_(protocol))
(via [`github.com/sandgorgon/9p`](https://github.com/sandgorgon/9p)), for a
small trusted team that wants real version control without a hosting
platform. History is a set of content-addressed **patches**, not
snapshots — see [PLAN.md](PLAN.md) if you want the full design rationale.
This document is the practical "how do I actually use it" guide.

No GitHub-shaped vocabulary here: there's no clone/push/pull/fork/PR.
See [Vocabulary](#vocabulary-cheat-sheet) below for the equivalents.

New to 9vcs? Start with [Quickstart: working alone](#quickstart-working-alone),
then [Working with a team](#working-with-a-team). Every command and
flag is in [docs/COMMANDS.md](docs/COMMANDS.md) (or `9vcs help`), and
[PLAN.md](PLAN.md) has the design. Changes are in the
[CHANGELOG](CHANGELOG.md); to work on 9vcs itself, read
[CONTRIBUTING.md](CONTRIBUTING.md).

## Requirements

- Go 1.26.5 or later.
- That's it — `9vcs` and the `9p` library it's built on are pure Go,
  stdlib-only. No daemon, no database, no external services.

## Install

Grab a prebuilt binary from the
[Releases page](https://github.com/sandgorgon/9vcs/releases) — each
release has `.tar.gz`s for `linux/amd64`, `linux/arm64`,
`darwin/arm64`, and `darwin/amd64`, plus a `.sha256` to verify against:

```
curl -LO https://github.com/sandgorgon/9vcs/releases/download/<tag>/9vcs_<tag>_linux_amd64.tar.gz
tar xzf 9vcs_<tag>_linux_amd64.tar.gz
```

That unpacks a directory with the `9vcs` binary, `LICENSE`, and this
`README.md`. Put the binary somewhere on your `PATH`.

Or build from source:

```
go build -o 9vcs ./cmd/9vcs
```

Either way, every command below assumes the binary is just called
`9vcs`.

## Quickstart: working alone

```
mkdir myproject && cd myproject
9vcs init
echo "hello" > main.go
9vcs status                    # A  main.go
9vcs record -m "initial commit"
9vcs status                    # nothing to record, working tree clean
```

- `9vcs status` — one line per changed path: `A` (new), `M` (modified),
  `D` (deleted), `U` (unresolved conflict). Doesn't show the diff itself,
  just what's dirty. A file moved with `mv` shows as a plain `D` plus
  `A` — there's no rename tracking, matching how the underlying patch is
  actually stored (a delete plus a fresh insert).
- `9vcs diff` — the actual line-level diff of uncommitted changes.
  `9vcs diff <ref>` diffs against some other point; `9vcs diff <ref>
  <ref>` diffs two points directly, no working tree involved.
- `9vcs log [<ref>]` — recorded patches, most recent first, each with its
  author, fingerprint/signature status, and the paths it touched.

There's no separate staging/index step (no `git add`) — the working tree
itself *is* the staging area. `record` diffs it against the current head
and builds a patch from whatever's different.

### Branches

```
9vcs branch                    # list
9vcs branch feature-x          # create, starting from HEAD
9vcs branch feature-z main     # create, starting from another branch/hash
9vcs checkout feature-x        # switch
9vcs checkout -b feature-y     # create and switch in one step
```

### Merging

```
9vcs merge feature-x
```

Conflicts are real patch-graph conflicts (line-level forks, binary
conflicts with a comparison sidecar file, modify/delete races) — not a
shallow three-way text diff. A clean merge just needs `9vcs record` to
finish. A conflicted one leaves inline `<<<<<<<`/`=======`/`>>>>>>>`
markers in the affected files (binary conflicts get a
`path.<short-hash>` sidecar instead, for comparison) — edit them, then
`9vcs record` to finish.

Changed your mind mid-merge?

```
9vcs merge -abort
```

Restores the working tree to exactly what it was before the merge
started (discarding any hand-editing you'd done on the conflict
markers) and clears the merge state. Works the same whether `merge` or
`9vcs apply` (see below) started it.

## Ignoring files

Create `.9vcsignore` at the repo root — same idea as `.gitignore`, and
(unlike your identity or peer files) it's meant to be recorded and
shared with the team:

```
# build artifacts and editor junk
*.log
node_modules/
/build
```

One pattern per line; blank lines and `#` comments are skipped. A
pattern with no `/` matches at any depth (`*.log` matches
`nested/dir/debug.log`); a pattern containing `/` is anchored to the
repo root; a trailing `/` restricts a match to a real directory (so
`node_modules/` won't accidentally hide a plain file literally named
`node_modules`). Not supported: `!`-negation and `**` — see
[PLAN.md](PLAN.md) if you want the reasoning.

Ignore patterns only ever keep a **new** file out of `record`/`diff` —
adding a pattern later never makes an already-recorded file look
deleted.

## Working with a team

Every install has its own long-lived identity (an Ed25519 keypair),
generated automatically on first use:

```
9vcs identity show
# 41e05085b9336336daf8f706de278d653c65a8028127e8e3d19070c9bfd87377
```

That fingerprint is what you hand a teammate (or they hand you) out of
band — however your team already talks — so they can authorize you, or
you them.

### Serving a repo

Whoever's hosting the shared history for now runs:

```
9vcs serve :4921
```

This reads `.9vcs/authorized-peers` in the current repo — one
`<fingerprint> <permission>` line per authorized teammate, permission
being `read`, `propose`, or `write`:

```
41e05085b9336336daf8f706de278d653c65a8028127e8e3d19070c9bfd87377 write
dc611bf0985a7df6680f83479f15244d91025f4392575b392d754f32cec5fdba propose
```

- `read` — pull history, nothing else.
- `propose` — `read`, plus post a signed bundle to `/offers` (see
  [Proposing a change without write access](#proposing-a-change-without-write-access)).
- `write` — everything, including moving a branch ref directly.

There's no separate "add a collaborator" command — it's just editing
this file. `serve` only reads it once, at startup, though — a change
(adding, removing, or re-permissioning a peer) doesn't take effect on
an already-running `serve`; restart it to pick up the new file. If
you're revoking someone because their key may be compromised, restart
right away, not "whenever convenient" — until you do, they still have
their old access.

If you plan to use `offer list`/`offer apply`/`offer remove` against
your own `serve` (see
[Proposing a change without write access](#proposing-a-change-without-write-access)),
add your *own* fingerprint to this same file too — those commands
connect to your server just like any other peer would, and without an
entry here for yourself, the connection is refused.

`serve` runs in the foreground, for as long as you want it reachable —
there's no background daemon. For a small team this usually means
running it in a terminal (or `tmux`/tmux-like session) whenever people
need to sync, not something that has to run 24/7.

One thing to plan around: a network push refuses to move whatever
branch is currently checked out on the machine running `serve` (it
would desync that working tree from the ref otherwise). If the same
branch name (e.g. `main`) is both served and actively worked on
locally by whoever's hosting, either keep a different branch checked
out there (`9vcs checkout -b parking` once, and leave it) or use a
dedicated directory just for serving that nobody works in directly.

### Onboarding a new teammate

They start from nothing:

```
mkdir myproject && cd myproject
9vcs init
9vcs import -peer-fingerprint <your-fingerprint> your-host:4921 main
```

That pulls the `main` branch and every patch/blob it transitively
depends on, and — since `main` is the branch a fresh `init` already has
checked out — writes the actual files to disk. `import` is
fast-forward-only; if their local branch has already diverged, it tells
you to use `reconcile` or a local `merge` instead.

### Staying in sync

```
9vcs reconcile your-host:4921 main
```

Pulls if the peer's ahead, pushes if you are, or — on genuine
divergence — fetches what's missing and tells you to `checkout` +
`merge` locally rather than trying to resolve anything over the wire.

Both `import` and `reconcile` take `-peer-fingerprint <hex>` to pin a
peer explicitly. Omit it and they fall back to a local trust-on-first-use
store (`~/.config/9/known-peers`): a genuinely new address prompts you
to confirm its fingerprint once; a known address is checked silently
after that, and a fingerprint that suddenly changes is a loud refusal,
never a silent reconnect — that's what catches a real impersonation
attempt versus a peer that legitimately regenerated its identity.

### Offline change exchange (bundles)

No server needs to be running for this — hand a file over email, chat,
USB, whatever:

```
# sender
9vcs bundle export -m "fix the parser" -o fix.9vp mybranch

# recipient
9vcs bundle show fix.9vp        # inspect first — signer, message, patches
9vcs bundle import fix.9vp      # verify signature, store locally — touches no ref
9vcs diff <patch-hash>          # review
9vcs apply <patch-hash>         # actually bring it in, then `9vcs record`
```

`bundle import` never moves a ref by itself — nothing lands until you
explicitly review and `apply`.

### Proposing a change without write access

If you only have `propose` permission on a peer's served repo, you can
still submit something directly to them without a side channel:

```
9vcs offer -m "please take this" their-host:4921 mybranch
```

The maintainer checks what's pending, pulls one in to review, and clears
it once handled:

```
9vcs offer list their-own-served-addr        # what's pending
9vcs offer apply their-own-served-addr <id>   # fetch + verify + store locally
9vcs apply <patch-hash>                        # actually integrate it, same as a bundle
9vcs offer remove their-own-served-addr <id>  # clear it from the queue
```

Note the maintainer runs `offer list`/`apply`/`remove` *against their own
running `serve`* — offers only exist inside that live namespace, there's
no local-disk shortcut to inspect them directly. That means the
maintainer's own fingerprint needs an entry in their own
`authorized-peers` too (see [Serving a repo](#serving-a-repo)) — these
commands connect exactly like any other peer would, and without one,
the connection is refused.

## Running under 9sh

Every command normally resolves its repo by walking up from the
current directory, same as `git`. If you're running inside
[9sh](https://github.com/sandgorgon/9sh) (a Plan-9-style shell), `-C
<path>` gives you a second way in: it tries `<path>` against 9sh's own
namespace first — a relative path under `local` (9sh's real launch
directory, reachable this way even from a job whose own working
directory hasn't caught up to a `cd`), an absolute one as given, which
may resolve to anything else 9sh has bound — before falling back to a
literal OS path exactly like the no-flag case. `-C` comes before the
command name:

```
9vcs -C myrepo log
9vcs -C myrepo record -m "..."
```

Everything works the same way through this path — reading, recording,
checking out branches, symlinks included. Outside a 9sh session (no
`$_9SH_UNIX_SOCK` set), `-C <path>` is just a plain "run as if started
in `<path>`", the same idea as `git -C`.

## Recovering from a mistake

- **Merge/apply went sideways**: `9vcs merge -abort`.
- **Uncommitted changes are in the way** of a `checkout`/`merge`/`apply`
  you wanted to run: `9vcs record` them, or discard by hand
  (`9vcs diff` to see exactly what would be lost first).
- **Only some paths need discarding**, not the whole tree (`checkout`
  refuses outright while anything is dirty): `9vcs restore <path>...`
  rewrites each named path back to its recorded state at head. A path
  with no recorded state (an uncommitted addition, or one half of an
  uncommitted rename) is removed rather than erroring, so reverting a
  rename is just naming both paths: `9vcs restore old.txt new.txt`.
- **A peer's fingerprint suddenly doesn't match**: don't blindly trust
  it. If you're sure the change is legitimate (they reinstalled, lost
  their key, etc.), re-pin with `-peer-fingerprint <new-hex>` on your
  next `import`/`reconcile` call.

## Vocabulary cheat sheet

| Instead of | Use |
|---|---|
| `git clone` | `9vcs import` |
| remote / origin | peer (a `host:port` you connect to directly) |
| `git push` / `git pull` | `9vcs reconcile` (or `import` for one-directional) |
| fork (GitHub sense) | branch + `import` against a diverged history |
| pull request | `9vcs bundle`/`9vcs offer` — see above |
| staging / `git add` | doesn't exist — the working tree is the staging area |
| `git commit` | `9vcs record` |

## Full command reference

[docs/COMMANDS.md](docs/COMMANDS.md) lists every command and flag. It is
generated from `9vcs help`, so the two always match; this document
sticks to walkthroughs.

## Contributing to 9vcs itself

Developing the `9vcs` codebase, as opposed to using the tool: see
[CONTRIBUTING.md](CONTRIBUTING.md).

## Versioning and compatibility

9vcs follows [semver](https://semver.org/) for its own releases
(`v0.x.y` for now). Below `v1.0.0`, there's no compatibility promise on
the on-disk patch/bundle format between releases — it may change in
place, without a migration path, the same way it did a couple of times
before this project's first tag. `v1.0.0` is when that changes: from
then on, any patch or bundle recorded under a released format stays
decodable, and a future incompatible change gets real version-dispatch
handling plus its own migration tooling shipped alongside it, not a
silent in-place swap. See [PLAN.md](PLAN.md)'s "Release versioning"
write-up for the full reasoning, and [CHANGELOG.md](CHANGELOG.md) for
what's actually shipped in each release.

## Learn more

[PLAN.md](PLAN.md) has the full design: why patches instead of
snapshots, the union-filesystem workspace model, the peer-to-peer trust
model, and the reasoning behind every scope decision (including what was
deliberately left out and why).

<!-- 9-family:start (the same text is in every 9-family README; edit all of them together) -->
## The 9 family

This repository is one of a set of programs and libraries that bring
Plan 9's ideas (everything is a file, a per-process namespace built
with `bind`, and the 9P protocol between programs and machines) to an
ordinary Linux or macOS terminal. Each one is useful alone.

| Repository | What it is |
|---|---|
| [9sh](https://github.com/sandgorgon/9sh) | A login shell with a per-process namespace and the kyu scripting language. The others meet in its namespace. **Start here.** |
| [9mux](https://github.com/sandgorgon/9mux) | A terminal multiplexer whose panes can also browse a 9P server: files, 9sh's jobs, its history. |
| [9ed](https://github.com/sandgorgon/9ed) | A text editor that shows a file as cards (functions, sections) and reads and writes through 9sh's namespace. |
| [9vcs](https://github.com/sandgorgon/9vcs) | Version control for a small team, built on 9P, with no hosting platform. |
| [9ramfs](https://github.com/sandgorgon/9ramfs) | An in-memory 9P file server: scratch space to bind into 9sh or share with another machine. |
| [9p](https://github.com/sandgorgon/9p) | The Go library for the 9P protocol that all of them use (client, server, namespaces), plus the small `9pc` and `9ps` tools. |
| [9auth](https://github.com/sandgorgon/9auth) | The Go library for the identity and peer trust they share for mutual TLS between machines. |
| [tui](https://github.com/sandgorgon/tui) | The Go terminal-UI library that 9sh, 9mux and 9ed are drawn with. |

**Getting started:** install 9sh first and read its
[guide](https://github.com/sandgorgon/9sh/blob/master/docs/guide.md),
then add the others as you need them.

**Versions that work together.** They talk to each other over 9P, and
not every mix of old and new releases works (9vcs v0.2, for example,
needs 9sh v0.24.0 or later to find a repository through 9sh's
namespace). This set is tested together: 9ramfs's end-to-end tests
run 9sh, 9ed, `9pc` and 9vcs's storage against 9ramfs at exactly these
versions. 9mux, which runs without the others, is tested on its own.

| 9sh | 9ed | 9mux | 9vcs | 9ramfs | 9p (`9pc`, `9ps`) | 9auth | tui |
|---|---|---|---|---|---|---|---|
| v0.26.1 | v0.19.0 | v0.6.4 | v0.2.2 | v0.1.2 | v0.12.3 | v0.2.1 | v0.20.0 |
<!-- 9-family:end -->
