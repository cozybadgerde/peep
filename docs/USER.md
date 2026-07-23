# User guide

This guide covers configuring and using Peep. Peep prints minimalist system info
for cozy shells, on a single, decorated line.

## Before you start

To install Peep, see [getting started](../README.md#getting-started) in the
README for a quick install, or the [operator guide](OPERATOR.md) to set it up
host-wide as a login banner or MOTD.

## Usage

```sh
peep                          # render the line (default config)
peep --config ./peep.toml     # use a specific file
peep --no-color
peep version                  # also: peep --version
peep about                     # license and contact information
peep config show              # print the effective, merged config
peep config generate          # print a config to start from
```

Flags on the default (render) command:

| Flag | Description |
| --- | --- |
| `--config <path>` | Use this config file, bypassing discovery |
| `--no-color` | Disable colored output |
| `--version` | Print version and exit |

Commands:

| Command | Description |
| --- | --- |
| `peep` | Render the line (default) |
| `peep version` | Print version |
| `peep about` | License and contact information |
| `peep config show [--config <path>]` | Print the effective, merged config |
| `peep config generate [--preset <name>] [--output <file>] [--force]` | Emit a config to start from |
| `peep config validate [--config <path>]` | Check a config without rendering (alias `check`) |
| `peep palette list` | List palette names |
| `peep palette show <name>` | Show a palette's colors |
| `peep completion <bash\|zsh\|fish>` | Emit a shell completion script |

## Run peep in your shell

Call `peep` from your shell startup file to print the line at the top of each
new session:

```sh
# ~/.bashrc or ~/.zshrc
peep
```

For a login banner shown to everyone on a host, see the [operator
guide](OPERATOR.md).

## Configuration

TOML, discovered in order: `--config` flag → `$XDG_CONFIG_HOME/peep/peep.toml` →
`/etc/peep/peep.toml` → built-in default. The first file found is used in full
(merged over the built-in default), so your own config wins over the
system-wide one. Any option you omit keeps its default, so a partial file is
fine.

A system-wide `/etc/peep/peep.toml` lets an admin set a host default for every
login (owner, stage, a house palette); a user with their own config overrides it
entirely. Peep does not read a `peep.toml` from the current directory - that
would let an untrusted working directory change a login banner or prompt; point
`--config` at a project-local file if you want one.

```toml
separator = " | "
palette   = "catppuccin-mocha"          # catppuccin-{mocha,latte,frappe,macchiato} | dracula | none
fields    = ["os", "memory", "disk"]    # what shows, in order
margin_top    = 0                       # blank lines above the line (default 0)
margin_bottom = 0                       # blank lines below the line (default 0)

[memory]
icon   = "🧠"                            # free text
style  = "bold pink"                    # attributes + a palette/ANSI/#hex color
format = "{icon} {used}/{total}"        # variables: {used} {free} {total} {percent}

[disk]
mount  = "/"
style  = "teal"
format = "{icon} {free} free"
```

`fields` sets which fields render and in what order; drop a name to hide it, use
`[]` to render nothing. Each `[<name>]` table tweaks one field's `icon`,
`style`, and `format` - only the keys you set change, the rest keep their
defaults.

`margin_top` and `margin_bottom` add blank lines above and below the rendered
line, for breathing room in a login banner or MOTD. Both default to 0 and are
set independently, so "1 above, 3 below" is fine.

### Style

`style` is a space-separated list, like Starship. Attributes: `bold`, `italic`,
`underline`, `dimmed`, `strikethrough`. A color resolves as a palette name (e.g.
`mauve`, `pink`) first, then a standard ANSI name (`blue`, `green`), then a
literal `#hex` or `0-255`. Prefix a color with `bg:` for the background.

Colors come from a named palette - all four
[Catppuccin](https://catppuccin.com) flavors, or
[Dracula](https://draculatheme.com) - and degrade gracefully on terminals
without truecolor. For monochrome, set `palette = "none"` or pass `--no-color`
(and `NO_COLOR` is honored).

To see which colors a palette offers, run `peep palette list` for the names and
`peep palette show <name>` for each color's swatch and hex - the color names are
exactly the tokens `style` accepts.

To follow the terminal's light/dark background, set `palette = "adaptive"` and
name the two palettes to switch between:

```toml
palette       = "adaptive"
palette_dark  = "catppuccin-mocha"
palette_light = "catppuccin-latte"
```

Background detection runs only in `adaptive` mode and only on a color-capable
terminal; a concrete palette never queries the terminal. When the terminal does
not report its background (e.g. under tmux, or macOS Terminal.app), Peep falls
back to the dark palette.

Peep probes the background on every run, a fast standard escape-sequence query,
so adaptive mode follows a terminal that switches between light and dark themes
during the day. For a fixed look, or to avoid the per-run probe, name a concrete
palette instead.

### Format

`format` is the field's layout. `{icon}` and the field's variables are
substituted, then leading and trailing whitespace is trimmed, so an empty icon
leaves no gap. Spacing inside the format is kept, so you can pad with extra
spaces.

### Icons

`icon` is any string you choose - a Nerd Font glyph, an emoji, or plain text -
inserted wherever `{icon}` appears in the format. The built-in default sets no
icons, so it renders on any terminal and font; add your own, or start from the
`nerd` preset for Nerd Font glyphs (which need a patched font) or `dracula` for
plain-text kaomoji faces.

Peep does not auto-detect an OS logo. A config is per host, so set the matching
logo in the `[os]` table on each machine:

```toml
[os]
icon = "🐧"        # an emoji, a Nerd Font OS logo, or any text
```

For OS and distro logos in a Nerd Font, search the
[Nerd Fonts cheat sheet](https://www.nerdfonts.com/cheat-sheet) for "apple",
"linux", "ubuntu", "arch", and so on, then paste the glyph as the icon.

### Fields

| Field | Value | Variables |
| --- | --- | --- |
| `os` | OS name and version | `{name}` `{version}` |
| `host` | Hostname (`form`: `short`/`full`, default `short`) | `{value}` |
| `uptime` | Time since boot (e.g. `3d 4h`) | `{value}` |
| `load` | 1/5/15-minute load averages | `{load1}` `{load5}` `{load15}` |
| `memory` | RAM usage | `{used}` `{free}` `{total}` `{percent}` |
| `disk` | Disk usage for a mount (`mount`, default `/`) | `{used}` `{free}` `{total}` `{percent}` `{mount}` |
| `ip` | Primary non-loopback IPv4 address | `{value}` |
| `shell` | Basename of `$SHELL` (e.g. `zsh`) | `{value}` |

`ip` and `shell` are not in the default line; add them to `fields` to show them.

### Static fields

Static fields carry a value you set, not one probed from the system - machine
context that anyone logging in sees at a glance: owner, stage, location, and so
on. List the name in `fields` and give it a `value`:

```toml
fields = ["os", "stage", "owner"]

[stage]
icon  = "🏷"
style = "bold red"
value = "production"

[owner]
value = "platform-team"
```

| Field | Use | Variables |
| --- | --- | --- |
| `stage` | Deployment stage (e.g. `production`) | `{value}` |
| `owner` | Owning person or team | `{value}` |
| `role` | Machine role (e.g. `web`, `db`) | `{value}` |
| `location` | Datacenter, region, or rack | `{value}` |
| `note` | Free-form annotation | `{value}` |

They take the same `icon`, `style`, and `format` as any field; the default
format is `{icon} {value}`. A static field listed with no `value` warns on
stderr and is skipped, so a typo still surfaces.

### Starting from a config or preset

A fully-commented reference config and ready-made presets ship inside the
binary. `peep config generate` prints one so you can save and edit it:

```sh
peep config generate                       # the commented default, to stdout
peep config generate --preset minimal      # a named preset, to stdout
peep config generate -o ~/.config/peep/peep.toml          # write to a file
peep config generate --preset dracula -o ./peep.toml      # preset to a file
```

`--output` (`-o`) refuses to overwrite an existing file unless you pass
`--force`. Presets:

| Preset | Style |
| --- | --- |
| `minimal` | plain text labels, no color, just the essentials |
| `nerd` | Nerd Font glyphs + adaptive light/dark palette (needs a Nerd Font) |
| `dracula` | Dracula palette with plain-text kaomoji faces (no special font) |

To see the config Peep actually resolves for the current environment - defaults
with any discovered or `--config` file merged in - use `peep config show`. It
prints the same merged config Peep renders with.

### Checking a config

`peep config validate` (alias `check`) reports problems without rendering, so a
mistake surfaces before it reaches a login banner. It lists every problem at
once and exits non-zero if any are found:

```sh
peep config validate                 # check the discovered config
peep config validate --config ./peep.toml
```

It catches the things Peep can know from the file alone - a malformed file, an
unknown field or palette, a field listed twice, a mistyped key (`iocn`), a
wrong-typed value (`icon = 5`), or a static field with no `value`. Peep is
strict about these everywhere: a config with such a mistake makes `peep` itself
stop with the same error, rather than rendering a broken line.

It does **not** probe the system, so a config written for another machine still
validates here - whether a `disk` mount actually exists is checked at render
time, not by `validate`.

## Shell completion

Peep ships completion for bash, zsh, and fish. `peep completion <shell>` prints
the script; source it from your shell's startup file, or install it where your
shell looks for completions:

```sh
# bash - in ~/.bashrc
source <(peep completion bash)

# zsh - in ~/.zshrc
source <(peep completion zsh)

# fish
peep completion fish > ~/.config/fish/completions/peep.fish
```

Completion covers the subcommands and flags, and the palette name for
`peep palette show`.
