# DESIGN.md — plugin-package: the verb `package`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the `package` check verb, which this repository serves. Its rules have ids of their own, `D-PACKAGE-<n>`.

**D-PACKAGE-1 The `package` check verb observes whether a package of the operating system is installed where
the check runs, and in which version.** `name` names the package to check. `present` is `true` unless the
check writes `false`; the check passes when the package is installed and its `version` holds, or, with
`present: false` alone, when it is not installed.

**D-PACKAGE-2 `version` compares the whole version as the system writes it, such as `5.3.15-2.fc45` or
`4:14.2.0-1`.** When several versions are installed side by side, one of them must hold, and a `not` must
hold for all. `revision` and `hash` are those of a manager package.

**D-PACKAGE-3 The check input carries `os`, the observed OS words of the venue, most specific first.**
`package_map` gives the package its name on other systems, by the system or its family, such as `fedora`,
against them; the most specific one counts.

**D-PACKAGE-4 The verb asks `rpm`, `dpkg` and `pacman`, whichever the place has, and needs only a shell and
`sed` beside them.** The name must be the package's own: `sh` is no package where `bash` provides it. When
no tool lists a package, the check ends with an error; that never counts as not installed. A package of
another manager, such as `npm:typescript`, cannot be checked: the check ends with an error that says so.

## Shapes

`schema/package.cue` holds `#PackageCheck`: the name, `#PresenceFields`, `version`, `package_map`,
`revision` and `hash`.
