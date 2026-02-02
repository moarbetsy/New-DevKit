# DevKit

**One tool to bootstrap machines and govern repos.** Plan-first, apply when you’re ready.

DevKit helps you:

- **Bootstrap** a new machine (Cursor defaults, global rules, optional toolchain installs)
- **Govern** repos with templates (e.g. governance-lite: justfile, .gitignore, README)
- **Doctor** repos: inspect and fix drift (idempotent)
- **Rules**: build `rules-src` → generated rules (`.mdc`) and sync global + project rules
- **Toolchain**: install packages via platform package managers (winget, etc.) behind an explicit opt-in

Everything is **plan by default**; changes only happen when you pass `--apply` (and, for toolchain installs, when `DEVKIT_ALLOW_INSTALL=1` is set).

---

## Requirements

- **Go 1.22+** (to build from source)
- **Windows**: PowerShell for install script; winget for toolchain (when used)
- **macOS/Linux**: Bash for install script

---

## Install

### From source

```bash
git clone https://github.com/moarbetsy/New-DevKit.git
cd New-DevKit
go build -o devkit ./cmd/devkit
# Or: go install ./cmd/devkit
```

### Scripts (recommended)

**macOS / Linux**

```bash
./scripts/install.sh
```

**Windows (PowerShell)**

```powershell
.\scripts\install.ps1
```

---

## Quick start

```bash
devkit version

# See what would change (no writes)
devkit doctor --plan --repo=.
devkit bootstrap --plan

# Apply changes
devkit doctor --apply --repo=.
devkit bootstrap --apply
```

---

## Commands

| Command | Description |
|--------|-------------|
| `bootstrap` | New machine: Cursor settings, global rules; plan-first |
| `setup` | Idempotent machine setup (bring to desired state) |
| `doctor` | Inspect repo, fix drift (plan / apply) |
| `scan` | Report-only repo scan (no writes) |
| `verify` | Run repo contract checks (CI-style) |
| `rules build` | Build `rules-src` → generated rules (`.mdc`) |
| `rules sync` | Sync global + project rules |
| `new <template> <dir>` | Create a new repo from a template |
| `apply <template>` | Apply a template to an existing repo |
| `rollback` | Roll back last apply (plan / apply) |
| `runs` | List apply runs; `runs show --run=<id>` for details |
| `toolchain` | Install toolchains (gated; see below) |
| `update` | Self-update (placeholder) |
| `version` | Print version and runtime info |

### Safety flags

- **`--plan`** — Show what would change (default for mutating commands)
- **`--apply`** — Actually perform changes
- **`--rollback`** — Revert last apply where supported
- **`--scope=`** — `machine` \| `repo` \| `rules` \| `governance`
- **`--profile=`** — `workstation` \| `team` \| `ci` (default: workstation)
- **`--json`** — Emit JSON logs (for CI)

---

## Toolchain (gated installs)

DevKit can install toolchain packages (e.g. Git, Go) via your platform package manager, **only when explicitly allowed**.

- **Plan** is default; **apply** requires `DEVKIT_ALLOW_INSTALL=1`.
- Plan skips packages that are already installed when possible.

### Config: `.devkit/toolchain.json`

```json
{
  "provider": "winget",
  "packages": [
    { "id": "Git.Git" },
    { "id": "GoLang.Go", "version": "1.22.6" }
  ]
}
```

- **Mode**: `ensure` (default) — install if missing, respect version; `latest` — install or upgrade to latest.
- **Winget options**: `uninstall_previous`, `scope` (`user` \| `machine`), `source`.
- **Profiles**: `workstation` (versions optional), `team` / `ci` (versions required).

### Commands

```bash
devkit toolchain install --plan --repo=.
DEVKIT_ALLOW_INSTALL=1 devkit toolchain install --apply --repo=.
```

---

## Templates

Templates are **embedded** in the binary. Use them to create or update repos.

| Template | Description |
|----------|-------------|
| `governance-lite` | Minimal governance: justfile, .gitignore, README |

**Create a new repo from a template**

```bash
devkit new governance-lite ./myrepo --apply
```

**Apply a template to an existing repo**

```bash
devkit apply governance-lite --repo=. --apply
```

---

## Environment

| Variable | Purpose |
|----------|---------|
| `DEVKIT_ALLOW_INSTALL` | Set to `1` to allow toolchain installs on `--apply` |
| `DEVKIT_CURSOR_SETTINGS` | Override Cursor `settings.json` path |
| `DEVKIT_TEMPLATES` | Override template root (for developing templates) |

---

## Rollback

```bash
# Show what would be rolled back
devkit rollback --plan

# Perform rollback of last apply
devkit rollback --apply
```

---

## Example workflow

```bash
# Repo health
devkit doctor --plan --repo=.
devkit doctor --apply --repo=.

# Rules
devkit rules build --apply --repo=.
devkit rules sync --apply --repo=.

# New repo from template
devkit new governance-lite ./myrepo --apply
devkit apply governance-lite --repo=. --apply

# Inspect apply history
devkit runs --limit=10
devkit runs show --run=<id>
```

---

## Limitations (v0)

- Rollback is wired but the action registry is not fully implemented; rollback may be limited.
- Machine module is conservative: Cursor settings merge + global rules; toolchain installers are behind `DEVKIT_ALLOW_INSTALL`.
- Windows toolchain: winget supported; other providers (uv, bun, etc.) may be added later.

---

## Roadmap

- Full rollback registry (action constructor registry per domain)
- Richer governance apply (merge policies per file, patch strategies)
- Windows toolchain: winget + uv + bun + Git behind `--scope=machine --apply`
- Optional MCP server module

---

## License

See [LICENSE](LICENSE).
