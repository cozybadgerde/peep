# Peep

[![CI](https://github.com/cozybadgerde/peep/actions/workflows/ci.yml/badge.svg?branch=trunk)](https://github.com/cozybadgerde/peep/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/cozybadgerde/peep?include_prereleases&label=release)](https://github.com/cozybadgerde/peep/releases)
[![Open issues](https://img.shields.io/github/issues/cozybadgerde/peep?label=issues)](https://github.com/cozybadgerde/peep/issues)
![Languages](https://img.shields.io/github/languages/count/cozybadgerde/peep)

Single-line system information for terminal prompts.

![Peep](docs/assets/logo/logo.png)

## Motivation

Most system information tools are either highly stylized or limited to a few
values. Peep prints a configurable set of OS, host, resource, network, and shell
values on one line.

## Getting started

Install the latest release and run it:

```sh
curl -sSfL https://raw.githubusercontent.com/cozybadgerde/peep/trunk/scripts/install.sh \
  | sh -s -- -b "$HOME/.local/bin"
peep
```

For host-wide setup and login banners, see the
[operator guide](docs/OPERATOR.md).

## Description

Peep is a system information tool that prints one configurable line. It reads
the values when it runs, formats them in TOML, and returns one compact summary
for a terminal prompt or login banner.

![Peep's single-line system summary rendered in a terminal with the Catppuccin Frappé palette](docs/assets/screenshots/peep-frappe.png)

## Features

- **One line.** Combine OS, host, uptime, load, memory, disk, IP, and shell
  fields in the order you choose.
- **Static annotations.** Add owner, stage, role, location, or a free-form note
  alongside live values.
- **TOML configuration.** Start with the `minimal`, `nerd`, or `dracula` preset,
  then change icons, colors, formats, and spacing.
- **Config commands.** Generate a starter config, show the resolved config, and
  validate it before use.
- **Prompt and login output.** Run Peep from shell startup or `/etc/profile.d`.
  The binary has no runtime dependencies or daemon.

## Documentation

The documentation lives in the `docs/` directory:

- [User guide](docs/USER.md) - configure and use Peep
- [Operator guide](docs/OPERATOR.md) - install, deploy, and run Peep host-wide
- [Developer guide](docs/DEVELOPER.md) - build the project and add fields

## Contributing

Read the
[contributing guidelines](https://github.com/cozybadgerde/.github/blob/trunk/.github/CONTRIBUTING.md)
and [code of conduct](https://github.com/cozybadgerde/.github/blob/trunk/.github/CODE_OF_CONDUCT.md)
before raising issues or submitting pull requests.

## Contact

For questions or feedback, use:

- website: [cozybadger.de](https://cozybadger.de)
- LinkedIn: [@cozybadgerde](https://www.linkedin.com/company/cozybadgerde/)
- e-mail: [hello@cozybadger.de](mailto:hello@cozybadger.de)

## License

[BSD 3-Clause](LICENSE) © Daniel Schier
