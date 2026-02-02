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
