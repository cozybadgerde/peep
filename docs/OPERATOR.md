# Operator guide

This guide covers installing Peep on a host, wiring it into the login flow, and
maintaining it. Peep prints minimalist system info for cozy shells, on a single,
decorated line, which suits a login banner or message of the day (MOTD).

## Before you start

Peep is a single, self-contained binary with no runtime dependencies and no
daemon. It runs once per invocation and exits. For the full configuration
reference (fields, styles, palettes, and presets), see the [user
guide](USER.md).

## Prerequisites

The host needs:

- Linux or macOS on amd64 or arm64.
- A POSIX shell to run the install script.
- `curl` or `wget` to download the release.

Optional:

- A patched Nerd Font on the client terminal if you use glyph icons or the
  `nerd` preset. Without it, glyphs render as missing-character boxes.

## Requirements

Peep has no service requirements. It is a short-lived command, not a daemon, so
it needs no open ports, no persistent process, and negligible CPU, memory, and
disk. A probe runs only when Peep is invoked, such as on a login or a new shell.

### Supported platforms

Peep ships prebuilt binaries for Linux and macOS on `amd64` and `arm64`, the
platforms it is tested on. Other Unix-likes (the BSDs) may build from source but
are not tested or released; Windows is not supported. Support is demand-driven -
if you need a platform Peep does not ship, open an issue and say so.

## Deployment

### Install the binary

Install the latest release system-wide into `/usr/local/bin`:

```sh
curl -sSfL https://raw.githubusercontent.com/cozybadgerde/peep/trunk/scripts/install.sh \
  | sudo sh
```

Pin a version instead of taking the latest:

```sh
curl -sSfL https://raw.githubusercontent.com/cozybadgerde/peep/trunk/scripts/install.sh \
  | sudo sh -s -- -t v1.0.0
```

The script detects the OS and architecture, verifies the download against the
release `checksums.txt`, and installs the `peep` binary. Confirm it:

```sh
peep version
```

### Show the line on login

Pick the approach that matches how the host greets users.

Interactive login shells (bash, zsh, sh) source `/etc/profile.d`. Add a drop-in:

```sh
# /etc/profile.d/peep.sh
[ -t 1 ] && command -v peep >/dev/null && peep
```

The `[ -t 1 ]` guard runs Peep only when output is a terminal, so it stays out
of scripts and pipes.

For a dynamic MOTD on `pam_motd` systems (Debian, Ubuntu, and others), add an
executable update-motd script:

```sh
# /etc/update-motd.d/01-peep
#!/bin/sh
peep
```

Make it executable:

```sh
sudo chmod 0755 /etc/update-motd.d/01-peep
```

pam_motd runs the script and shows its output on console and SSH logins.

## Configuration

Peep discovers its config in this order, first match wins:

```text
--config FILE  ->  $XDG_CONFIG_HOME/peep/peep.toml  ->  /etc/peep/peep.toml
               ->  built-in default
```

For a host default that applies to every login, write `/etc/peep/peep.toml`. A
user with their own `~/.config/peep/peep.toml` overrides it in full. Peep never
reads a config from the current directory, so an untrusted working directory
cannot change a login banner.

Generate a starting config from the built-in default or a preset, then edit it:

```sh
peep config generate -o /etc/peep/peep.toml
peep config generate --preset minimal -o /etc/peep/peep.toml
```

A system-wide config typically sets host context (owner, stage, location) and a
house palette:

```toml
fields = ["os", "host", "stage", "owner"]

[stage]
style = "bold red"
value = "production"

[owner]
value = "platform-team"
```

Validate the config before relying on it. Peep is strict: an invalid config
makes `peep` stop with the error instead of rendering, which would disrupt the
login banner.

```sh
peep config validate --config /etc/peep/peep.toml
```

See the [user guide](USER.md) for the full field, style, and palette reference.

## Maintenance

Upgrade by re-running the install script with the new version:

```sh
curl -sSfL https://raw.githubusercontent.com/cozybadgerde/peep/trunk/scripts/install.sh \
  | sudo sh -s -- -t v1.1.0
```

After any change to `/etc/peep/peep.toml`, re-run `peep config validate` so a
mistake surfaces before the next login rather than during it.

## Troubleshooting

- **Icons show as boxes or question marks.** The terminal font has no glyph for
  the icon. The built-in default ships no glyphs; they come from the `nerd`
  preset or a custom `icon` and need a patched Nerd Font on the client terminal.
  Switch to plain text or the `minimal` preset.
- **No color.** Peep prints plain when output is not a terminal (a pipe or a
  file), when `NO_COLOR` is set, or with `--no-color`. On terminals without
  truecolor, palette colors degrade to the nearest supported color.
- **Adaptive palette stays dark.** With `palette = "adaptive"`, Peep queries the
  terminal background. Some terminals do not answer (tmux, macOS Terminal.app),
  and Peep then falls back to the dark palette. Set a concrete `palette` to
  avoid the query.
- **A disk field is missing.** A `disk` field for a mount that does not exist on
  the host is skipped at render time. `peep config validate` does not catch
  this, because it does not probe the system. Point `mount` at a path that
  exists on the host.
- **macOS blocks the binary.** A binary downloaded through a browser is
  quarantined by Gatekeeper. Install with the script above, which is not
  quarantined, or clear the flag with
  `xattr -d com.apple.quarantine /usr/local/bin/peep`.
- **The banner shows an error instead of the line.** The config is invalid and
  Peep refuses to render a broken line. Run `peep config validate` to list the
  problems.
