# Developer guide

The developer guide provides instructions for setting up and contributing to
Peep. For installing and using the binary, see the [user guide](./USER.md).

## Before you start

Before you start, please read our
[contributing guidelines](../CONTRIBUTING.md) and our
[code of conduct](../CODE_OF_CONDUCT.md).

## Prerequisites

- [Git](https://git-scm.com/)
- [mise](https://mise.jdx.dev/getting-started.html), which installs the pinned
  Go version and development tools listed in `mise.toml`

## Getting the code

```bash
git clone https://github.com/cozybadgerde/peep.git
cd peep
mise install
mise run check
```

If mise asks you to trust `mise.toml`, review it first. Installing tools requires
network access. Go commands download module dependencies as needed.
To use the repository's commit template, run:

```bash
git config commit.template .gitmessage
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

The `mise.toml` file defines the tools and tasks used locally and in CI. Use
`mise tasks ls` to list them. Checks do not edit files.

```bash
mise run check             # formatting, vet, lint, and tests
mise run test:race         # tests under the race detector
mise run build             # build the executable in bin/peep
mise run check:goreleaser  # validate the release configuration
mise run fmt               # format Go source
mise run audit:schema      # validate bundled configs
mise run vuln              # govulncheck, also run weekly in CI
go run ./cmd/peep          # run peep from source
```

Linters and their config: `.golangci.yml` (Go), `.gomarklint.json` (Markdown),
and shellcheck (defaults) for `scripts/*.sh`. The Go linter includes gosec.
CI also runs race tests, a build, and the GoReleaser configuration check.
The Go test tasks disable cached results, shuffle test order, and set a
120-second timeout per package. A failing shuffled run prints its seed.

Run `mise run audit:schema` after changing the schema. It validates bundled
configs against `schema/config.schema.json` and complements the Go drift test,
which checks the schema's field and palette sets. The audit is a separate local
check; `govulncheck` runs weekly via `.github/workflows/security.yml`.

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
mise exec -- goreleaser release --snapshot --clean  # optional local dry-run
git tag v1.0.0             # v-prefixed semver - required by the Go module system
git push origin v1.0.0     # the tag push triggers the release workflow
```

The workflow authenticates with `GITHUB_TOKEN`, the automatic repo-scoped token
GitHub mints per job - a tag push carries the write access GoReleaser needs to
create the release and upload assets, so there is no secret to configure for
peep's own release.

Prereleases use a semver suffix: `v1.0.0-alpha.0`, `v1.0.0-rc.1`.
