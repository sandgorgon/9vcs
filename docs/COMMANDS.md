# 9vcs commands

This is `9vcs help`, the complete list of commands and flags. The
[README](../README.md) shows how they fit together, from working alone
to working with a team.

```text
usage: 9vcs [-C <path>] <command> [arguments]

-C <path>                      resolve <path> as the repo root instead of the current directory —
                               under a 9sh session ($_9SH_UNIX_SOCK set), <path> is tried against
                               that shell's namespace first (see PLAN.md decision #9); must come
                               before the command name

commands:
  init                         initialize a repository in the current directory
  record -m MSG                record a patch from the current working tree changes
  log [<ref>]                  show recorded patches, most recent first
  status                       one line per changed path (A/M/D/U) — what's dirty, not the diff itself
  branch [<name> [<start>]]    list branches, or create one
  checkout [-b] <name-or-hash> switch the working tree to a branch or patch
  restore <path>...            discard uncommitted changes to specific paths, restoring
                               each to its recorded state (or deleting it, if it has none)
  diff [<ref>] [<ref>]         show uncommitted changes, or the difference between two points
  merge <name-or-hash>         merge a branch or patch into the current branch
  merge -abort                 abandon a merge or apply in progress, restoring the working tree to head
  identity show                print this install's fingerprint, for out-of-band exchange
  config [-global] <key> [<value>]
                               get or set user.name / user.email, used as the patch Author;
                               writes to this repo by default, or -global for every repo here
  serve <addr>                 serve this repo over 9P+TLS to peers in .9vcs/authorized-peers
  import [-peer-fingerprint <hex>] <addr> <ref-name> [<local-name>]
                               pull a ref and its missing patches/blobs from a peer (fast-forward only)
  reconcile [-peer-fingerprint <hex>] <addr> <ref-name> [<local-name>]
                               sync a ref with a peer: pull if they're ahead, push if you are,
                               or fetch and defer to merge on real divergence
  bundle export [-m MSG] -o FILE <ref-or-hash>...
                               export patches (and their full dependency closure) to a signed,
                               offline .9vp file — flags before the ref/hash arguments
  bundle show <file>           inspect a bundle's signer, message, and patches without storing anything
  bundle import <file>         verify a bundle's signature and add its patches/blobs locally;
                               touches no ref — review with diff/merge before it's integrated
  apply <patch-hash-or-ref>... integrate one or more specific patches into the current branch
                               in a single merge (merge's N-way sibling) — run record to finish
  offer [-m MSG] <addr> <ref-or-hash>...
                               post a signed bundle to a live peer's /offers (needs propose
                               permission there) — flags before the addr/ref-or-hash arguments
  offer list <addr>            show a peer's pending offers: signer, message, patch count
  offer apply <addr> <id>      fetch + verify + store one offer locally (needs write permission
                               on the peer); touches no ref — review, then run 9vcs apply <hash>
  offer remove <addr> <id>     clear a handled offer from a peer's queue (needs write permission)
  version                      print the 9vcs version
  help                         show this message

-peer-fingerprint pins the expected peer explicitly for one call; omit it to use
this install's known-peers store instead (~/.config/9/known-peers on Linux),
which prompts to trust a peer the first time and refuses silently thereafter if
its fingerprint ever changes. Either path remembers the peer for next time.
```

This file is generated from the help text: change the text in
`cmd/9vcs/main.go` and run

```
go test ./cmd/9vcs -run TestCommandsDocIsCurrent -update
```
