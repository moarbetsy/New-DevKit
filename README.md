# devkit

One tool to bootstrap machines and govern repos, with a plan/apply core.

This is a **v0 scaffold**:
- The CLI and plan engine exist
- Modules exist (machine, rules, repo-doctor, governance templates)
- Templates are **embedded** in the binary
- Actions are safe by default: plan-first, conservative writes, minimal assumptions

## Build

```bash
go build ./cmd/devkit
```

## Install

### macOS/Linux
```bash
./scripts/install.sh
```

### Windows (PowerShell)
```powershell
./scripts/install.ps1
```

## Rollback

```bash
# show what would be rolled back
 devkit rollback --plan

# actually rollback last apply
 devkit rollback --apply
```


## Toolchain installers (gated)

`devkit` can install toolchain packages via your platform package manager, but **only** when explicitly allowed.

- Plan is default
- Apply requires `DEVKIT_ALLOW_INSTALL=1`
- Plan tries to detect already-installed packages and will skip them when possible

### Config

Prefer `.devkit/toolchain.json`:

```json
{
  "provider": "winget",
  "packages": [
    { "id": "Git.Git" },
    { "id": "GoLang.Go", "version": "1.22.6" }
  ]
}
```

Mode:
- `ensure` (default): install if missing; if a version is specified and differs, attempt to move to that version; otherwise skip
- `latest`: install if missing; otherwise upgrade to latest available

Winget options:
- `uninstall_previous`: when upgrading, ask winget to remove the previous version when supported
- `scope`: `user` or `machine`
- `source`: optional winget source name

Profiles:
- `workstation`: versions optional
- `team` / `ci`: versions **required**

### Commands

```bash
devkit toolchain install --plan --repo=.
DEVKIT_ALLOW_INSTALL=1 devkit toolchain install --apply --repo=.
```

## Run (examples)

```bash
devkit version

# Machine (safe defaults; does NOT install toolchains yet)
devkit bootstrap --plan
devkit bootstrap --apply

# Repo
devkit doctor --plan --repo=.
devkit doctor --apply --repo=.

# Rules
devkit rules build --apply --repo=.
devkit rules sync --apply --repo=.

# Templates
devkit new governance-lite ./myrepo --apply
devkit apply governance-lite --repo=. --apply
```

## Environment overrides

- `DEVKIT_CURSOR_SETTINGS` — override Cursor `settings.json` path
- `DEVKIT_TEMPLATES` — override template root dir (useful for developing templates)

## Known limitations (v0)

- `--rollback` is wired but the action registry is not implemented yet (so rollback is not functional in this scaffold).
- Machine module is conservative: it only merges Cursor settings and creates global rules dir; toolchain installers are stubbed for later.

## Roadmap (short)

- Real rollback registry (action constructor registry per domain)
- Better governance apply (merge policies per file, patch strategies)
- Windows toolchain install module (winget + uv + bun + git) behind explicit `--scope=machine --apply`
- MCP server module (optional)
