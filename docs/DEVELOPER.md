# Developer guide

The developer guide provides instructions for setting up and contributing to
Peep. For installing and using the binary, see the [user guide](./USER.md).

## Before you start

Before you start, please read our
[contributing guidelines](../CONTRIBUTING.md) and our
[code of conduct](../CODE_OF_CONDUCT.md).

## Prerequisites

- [Go](https://go.dev) 1.26 or newer
- [Task](https://taskfile.dev) for the build and check targets

The remaining tools - golangci-lint, gosec, govulncheck, gomarklint, and
shellcheck - are installed at pinned versions by `task tools`, the same set and
versions CI uses (so local and CI agree). The versions live in the Taskfile
`vars`. golangci-lint is installed via its official script rather than `go
install`, which its maintainers warn produces broken builds.

Go installs the binaries into `$(go env GOPATH)/bin`; make sure that directory
is on your `PATH`.

[GoReleaser](https://goreleaser.com) is optional, for local release snapshots
(`task snapshot`).

## Getting the code

```bash
git clone https://github.com/cozybadgerde/peep.git
cd peep
task setup   # configure the commit template and fetch dependencies
task tools   # install the pinned dev tools (linters, scanners)
```

## Project layout

```text
cmd/peep/          entrypoint: CLI commands and wiring (one file per command)
internal/
  config/          TOML load + defaults + discovery + validation
    builtin/       embedded default.toml + presets (go:embed)
  field/           Field interface, registry, one file per field
  palette/         named color palettes
    builtin/       embedded palette .toml files (go:embed)
  style/           parse style tokens into a Lip Gloss style
  render/          substitute, style, and join into one line
```

Peep is built on [gopsutil](https://github.com/shirou/gopsutil) for metrics,
[Lip Gloss](https://github.com/charmbracelet/lipgloss) for color,
[BurntSushi/toml](https://github.com/BurntSushi/toml) for config, and
[urfave/cli](https://github.com/urfave/cli) for the command-line interface.

## Adding a field

Each field is one file in `internal/field/` that calls `Register` in its
`init()` and implements `Key`, `DefaultFormat`, and `Vars`. Nothing else
changes - the registry and renderer pick it up automatically. `host.go` is the
smallest template to copy. Add the field name (and any new table key) to
`schema/config.schema.json`; a drift test pins the schema's field set to
`field.Available()`, so a forgotten entry fails the build.

`static.go` is the exception to one-file-per-field: a single `staticField` type
is registered under several names (the admin-set annotation fields), since they
share one behaviour and differ only by the name the config refers to them by.

## Adding a palette

Drop a `internal/palette/builtin/<name>.toml` file: a flat table of
`color-name = "#hex"` entries, with the filename as the palette name. It is
parsed and registered at startup, so no Go change is needed. Color order in the
file is preserved (for the planned `palette show`), so write the colors in a
sensible ramp. A malformed file fails the build via the package's `init`. Add
the palette name to `schema/config.schema.json` (the `palette` enum and the
`concretePalette` `$defs`); a drift test pins it to `palette.Available()`.

A field that reads its own table keys (beyond the universal `icon`/`style`/
`format`) should implement the optional `Keyed` interface so `config.Load` can
flag mistyped keys - `disk` declares `mount`, `static` declares `value`. A field
with a config rule that can be checked without probing (a required key, say)
implements the optional `Validator` interface; `config.Load` calls it and turns
any error into a validation problem. This is how validation stays correct as
fields grow: each field owns the keys and rules it accepts.

## Validation

`config.Load` is strict: it returns a `ValidationError` (listing every problem)
for an unknown field or palette, a duplicate or mistyped key, a wrong-typed
value, or a failed `Validator`. The renderer therefore trusts what `Load`
returns and carries no fallback for bad config - it only degrades on runtime
*probe* failures, which validation deliberately does not check. `peep config
validate` is a thin wrapper over `Load` that reports the result without
rendering.

## Useful commands

```bash
task            # list available tasks
task setup      # configure the commit template and fetch dependencies
task tools      # install the pinned dev tools - matches CI
task build      # build the peep binary -> build/peep
task run        # build and run
task fmt        # format Go source (writes)
task lint       # run all linters: lint:go, lint:md, lint:sh
task sec        # gosec security scan
task vuln       # govulncheck (also runs weekly in CI)
task test:cover # run unit tests with a coverage summary
task check      # the full gate: fmt:check + vet + lint + sec + test + test:race
task audit:complexity # report functions over the complexity budget (local)
task audit:schema # validate the bundled configs against the JSON Schema (local)
task snapshot   # local GoReleaser build (no publish)
```

Linters and their config: `.golangci.yml` (Go), `.gomarklint.json` (Markdown),
and shellcheck (defaults) for `scripts/*.sh`. The full gate is single-sourced in
the Taskfile as `task check`, which CI runs verbatim; `govulncheck` is excluded
from it and runs weekly via `.github/workflows/security.yml` instead.

Complexity is a local audit, not a gate: `task audit:complexity` runs the
standalone `gocyclo` and `gocognit` CLIs at `> 15`. gocognit (which penalizes
nesting, not branch count) is the meaningful budget; gocyclo is run at the same
lenient bound because it over-counts the flat `switch`/`if` dispatch this
codebase favors. It is deliberately out of `task check` so day-to-day commits
are not gated on it.

Schema validation is the other local audit: `task audit:schema` runs `taplo`
against the bundled configs to confirm `schema/config.schema.json` accepts what
Peep ships and rejects typos. It complements the Go drift test - the test pins
the schema's *enums and key set* to `field.Available()` / `palette.Available()`,
while taplo checks the schema's *semantics* hold against real files (the test
cannot, since it only reads the JSON, it does not evaluate it). Run it after
touching the schema. Like complexity, it stays out of `task check` to avoid
another curl-installed tool on the CI runner for a gap the drift test mostly
covers; `task tools` installs `taplo` for local use.

## Compatibility and versioning

From 1.0 on, Peep follows [semantic versioning](https://semver.org). The stable
public surface is:

- the config schema - top-level keys and per-field table keys, captured in
  `schema/config.schema.json`;
- built-in field names and their `{variable}` names (documented per field in
  `docs/USER.md`);
- palette names and preset names;
- CLI subcommands and flags, and the default rendered output.

A change is **breaking** (major bump) if it removes or renames a config key,
field, `{variable}`, palette, or preset, drops or renames a CLI subcommand or
flag, or changes the default output of bare `peep`. A change is **additive**
(minor bump) if it adds any of those without altering existing behavior. Bug
fixes that do not change the surface are patches.

The schema is the machine-readable half of this contract: editors that
understand the `#:schema` directive (e.g. taplo / Even Better TOML) validate a
`peep.toml` against it, and the configs `peep config generate` emits carry the
directive. A drift test keeps the schema in lockstep with Peep's own validator,
so the two cannot disagree.

## Releasing

Releases are cut by GoReleaser on a version tag, via
`.github/workflows/release.yml`. To publish `vX.Y.Z`:

```bash
task snapshot              # optional: local dry-run, builds dist/ without publishing
git tag v1.0.0             # v-prefixed semver - required by the Go module system
git push origin v1.0.0     # the tag push triggers the release workflow
```

The workflow authenticates with `GITHUB_TOKEN`, the automatic repo-scoped token
GitHub mints per job - a tag push carries the write access GoReleaser needs to
create the release and upload assets, so there is no secret to configure for
peep's own release.

Prereleases use a semver suffix: `v1.0.0-alpha.0`, `v1.0.0-rc.1`.
