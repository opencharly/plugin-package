# plugin-package

The `package` check verb: whether a package of the operating system is installed where the check runs, and in
which version.

## What it provides

- `verb:package` — takes the `name` of a package, and `present`, which is `true` unless the check writes `false`.
  The check passes when the package is installed and its `version` holds, or, with `present: false` alone, when it
  is not installed.
- `version` compares the whole version as the system writes it, such as `5.3.15-2.fc45` or `4:14.2.0-1`. When
  several versions are installed side by side, one of them must hold, and a `not` must hold for all.
- `package_map` gives the package its name on other systems, by the system or its family, such as `fedora`. The
  most specific one counts.

The verb asks `rpm`, `dpkg` and `pacman`, whichever the place has, and needs only a shell and `sed` beside them.
The name must be the package's own: `sh` is no package where `bash` provides it. When no tool lists a package, the
check ends with an error; that never counts as "not installed".

A package of another manager, such as `npm:typescript`, cannot be checked: the check ends with an error that says so.

## Use it

The verb is built into charly, so a check in a candy or a deployment names only the package:

```yaml
- check: the database is installed, in a version the application knows
  package: {name: redis, version: {matches: "(^|:)[89]\\."}, package_map: {fedora: valkey}}

- check: no compiler is left in the box
  package: {name: gcc, present: false}
```

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-package/plugin-package/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
