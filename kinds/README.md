# Kind registry

Kinds Fitout fetches on demand. A manifest that uses a kind that isn't built
in and isn't listed under its own `kinds:` gets it from here, at the tag of
the running Fitout release (`main` for dev builds; `FITOUT_KINDS` points
elsewhere, such as a local checkout). The layer's record keeps a copy, so
down always runs the version that went up.

Each folder is a custom kind: `kind.yaml`, `up.sh`, `down.sh`, optional
`status.sh` and extra `files:`. See the spec's "Custom kinds" section.

| Kind | Does |
|---|---|
| `package` | dnf packages |
| `package-repo` | turns on a dnf repository that's switched off |
| `copr` | a Copr repository (dnf copr enable) |
| `rpm` | an rpm from a vendor URL, a download or a GitHub release, verified |
| `appimage` | an AppImage, extracted, with a launcher |
| `file` | a file or folder from beside the manifest, kept up to date |
| `system-file` | the same, for system paths (sudo) |
| `gsettings` | GNOME settings; down restores the old values |
| `git-config` | global git settings |
| `hostname` | the device name (hostnamectl); down restores the old one |
| `mise` | mise itself |
| `mise-tool` | one tool or runtime via mise (`mise:` shorthand) |
| `npm-prefix` | one global npm prefix for every Node version |
| `npm` | one global npm CLI (`npm:` shorthand) |
| `skills` | agent skills via the `skills` CLI |
| `forum-skills` | a skills pack from a Forum store via `fm skills` |
| `claude-plugin` | a Claude Code plugin |
