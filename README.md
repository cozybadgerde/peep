# Peep

[![CI](https://github.com/cozybadgerde/peep/actions/workflows/ci.yml/badge.svg?branch=trunk)](https://github.com/cozybadgerde/peep/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/cozybadgerde/peep?include_prereleases&label=release)](https://github.com/cozybadgerde/peep/releases)
[![Open issues](https://img.shields.io/github/issues/cozybadgerde/peep?label=issues)](https://github.com/cozybadgerde/peep/issues)
![Languages](https://img.shields.io/github/languages/count/cozybadgerde/peep)

Minimalist system info for cozy shells.

![Peep](docs/assets/logo/logo.png)

## Motivation

There are plenty of tools like Neofetch, but they feel like a bazooka: too
flashy, too retro, or just not helpful day to day. Others are so minimal they
miss the point, or look like they have not been touched in a decade.

Peep aims for the middle: enough to read your system at a glance, calm enough to
live in your shell.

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

Peep is a minimalist system information tool. It shows the essentials about your
system on a single, clean line, in a format that feels at home in a cozy shell.
It fits anyone who wants a lightweight alternative to tools like Neofetch,
without the flash or the complexity.

![Peep's single-line system summary rendered in a terminal with the Catppuccin Frappé palette](docs/assets/screenshots/peep-frappe.png)

## Features

- **One clean line.** The essentials about your system, on a single readable
  line that feels at home in your shell.
- **The fields you care about.** OS, host, uptime, load, memory, disk, IP, and
  shell, read fresh each time you look.
- **Your own notes, too.** Pin machine context like owner, stage, role,
  location, or a free-form note right alongside the live values.
- **Cozy by default, yours to tweak.** Start from the `minimal`, `nerd`, or
  `dracula` preset, then shape icons, colors, and layout in plain TOML.
- **Friendly config tooling.** `generate` a starter config, `show` the one Peep
  resolves, and `validate` it before it ever reaches a login banner.
- **Ready for your prompt.** Print it on login or tuck it into your prompt. It
  ships as a single rootless binary, so setup stays simple.

## Documentation

The documentation lives in the `docs/` directory:

- [User guide](docs/USER.md) - configure and use Peep
- [Operator guide](docs/OPERATOR.md) - install, deploy, and run Peep host-wide
- [Developer guide](docs/DEVELOPER.md) - build the project and add fields

## Contributing

First off, thank you for considering contributing to this project. This
document assumes that you read it to understand how to contribute, raise issues,
and submit pull requests.

Please read our
[contributing guidelines](https://github.com/cozybadgerde/.github/blob/trunk/.github/CONTRIBUTING.md)
and [code of conduct](https://github.com/cozybadgerde/.github/blob/trunk/.github/CODE_OF_CONDUCT.md)
for more information.

## Contact

In case of any questions or feedback, please contact the project maintainers or
network with us via:

- website: [cozybadger.de](https://cozybadger.de)
- LinkedIn: [@cozybadgerde](https://www.linkedin.com/company/cozybadgerde/)
- e-mail: [hello@cozybadger.de](mailto:hello@cozybadger.de)

## License

[BSD 3-Clause](LICENSE) © Daniel Schier
