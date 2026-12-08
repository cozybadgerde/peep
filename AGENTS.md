# Working on peep

Project-specific guidance for AI-assisted work on peep. See the
[developer guide](docs/DEVELOPER.md) for setup, testing, and the project
workflow.

## Issue tracking

The [GitHub issue tracker](https://github.com/cozybadgerde/peep/issues) is the
source of truth for planned work, bugs, and feature requests. Track new issues
there, not in a file.

- `docs/TODO.md` is **not** a backlog. It holds only outreach work that does not
  fit the tracker (currently the 1.0.0 blog article). Do not add code or repo
  tasks to it - open an issue instead.
- Use the `gh` CLI (GitHub) for issue operations; it authenticates against the
  signed-in GitHub account and infers the repo from the git remote. Check
  `gh issue <verb> --help` when unsure; `gh --version` prints the build.

### Reading issues

```sh
gh issue list                   # open issues (the default state)
gh issue list -s all            # -s open|closed|all
gh issue list -l enhancement    # filter by label
gh issue view <n>               # title and body
gh issue view <n> --comments    # its comments
```

### Closing issues

GitHub auto-closes an issue when a commit or merged PR that lands on the default
branch carries a closing reference. Use the commit footer for this:

```text
- resolves: #7
```

Once that lands on the default branch, the issue closes on its own. Do not run
`gh issue close` for work resolved this way. For a non-code closure (wontfix,
duplicate), close manually with a reason and comment:

```sh
gh issue close <n> -r "not planned" -c "<reason>"
```

### Labels

On GitHub, labels are **repo-scoped** (unlike Codeberg's org-level set), so this
repo owns its own. List the current labels before tagging:

```sh
gh label list
```

Reuse the standard set where it exists: `bug`, `enhancement`, `question`,
`duplicate`, `invalid`, `good first issue`, `help wanted`, and the
project-specific `contribution welcome` and `upstream`. Create a missing one
with `gh label create "<name>"` rather than inventing near-duplicates.

### Creating an issue with `gh`

`gh issue create` takes `--label` directly; pass the body from a file or inline,
and `--template <name>` fills from a `.github/ISSUE_TEMPLATE` form:

```sh
gh issue create --title "<title>" --body-file <file> --label enhancement
gh issue comment <n> --body-file <file>       # add a comment
```

Issue templates are inherited from the org-wide defaults in
[`cozybadgerde/.github`](https://github.com/cozybadgerde/.github/tree/trunk/.github/ISSUE_TEMPLATE),
not kept in this repo. For an enhancement, mirror that template: a
`### Problem or motivation`, `### Proposed solution`, and `### Alternatives
considered` section. Footer the body with where the idea came from when it helps
traceability.
