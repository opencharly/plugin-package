# plugin-package — agent rules

> The org rulebook is the umbrella [`AGENTS.md`](https://github.com/opencharly/opencharly/blob/main/AGENTS.md)
> (opencharly/opencharly). It governs this repo. This file adds the rules only this repo has; read
> the org rulebook first. The D-numbers are rows of the umbrella's
> [`DESIGN.md`](https://github.com/opencharly/opencharly/blob/main/DESIGN.md), and the `package` word's of this repository's
> [`DESIGN.md`](DESIGN.md).

## C0 for this repo

- `/charly-internals:plugin` — before any change to the verb or its manifest.
- `/charly-internals:go` — before any change to Go code or to `schema/package.cue`.
- `/charly-check:check` — before a check is written or run.

## The package list is read whole

*Enforces: C3 (D-PACKAGE-4).* **When:** you change how the verb looks at packages. **Do:** read the list
of every tool that is there and look for the exact name in it. `pacman -Q` answers for a name that another package
only provides, and the tool of another system fails on a database that is not there. No package in any list is an
error, never "not installed". **Done when:** `TestThePackagesOfEachSystemAreSeen` and
`TestThePluginAnswersAnErrorWhenNothingWasSeen` pass. *Detail:* `/charly-internals:plugin`.

## The schema is the one source of the input

*Enforces: C4 (D-PACKAGE-1, D-PACKAGE-2).* **When:** you change what a check may write under `package`.
**Do:** edit `#PackageCheck` in `schema/package.cue` and run `go test ./params -update`, which writes
`params/cue_types_gen.go`. `#PackageCheck` describes the value under the word, never the word as a key, and
none of the check's own fields, such as `run_as`, `timeout` and `retry`: they are `spec`'s, the same for
every verb. **Done when:** `TestTheSchemaTakesAPackageAndItsVersion` has a case for the change, and
`go test ./...` passes without `-update`. *Detail:* `/charly-internals:go`, `/charly-check:check`.

## The gate

Before a push, run the commands of every class the change has, in this repository's root.

| Change class | Command |
|---|---|
| Go code or the schema | `go vet ./...`, `golangci-lint run ./...`, `go test -race ./...` |
| A `charly.yml` | `charly box validate` |

## Where things are documented

- `README.md` — what the verb does and how a check uses it.
- `schema/package.cue` — the input the verb takes.
