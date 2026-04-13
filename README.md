# Mole

Deep clean and optimize your system. A cross-platform (Linux + Windows) system maintenance CLI inspired by [tw93/Mole](https://github.com/tw93/Mole).

Single binary. No runtime dependencies.

## Install

```bash
# Build from source
go install github.com/ArvindCar/mole@latest

# Or clone and build
git clone https://github.com/ArvindCar/mole.git
cd mole && go build -o mo .
sudo cp mo /usr/local/bin/
```

## Commands

| Command | Description |
|---------|-------------|
| `mo clean` | Remove caches, browser data, dev tool artifacts, logs, trash |
| `mo purge` | Remove project build artifacts (node_modules, target, dist, venv, etc.) |
| `mo optimize` | Flush DNS, TRIM SSDs, vacuum journal, rebuild font cache |
| `mo analyze` | Interactive disk space explorer with drill-down navigation |
| `mo status` | Live system health dashboard (CPU, memory, disk, network) |
| `mo installer` | Find and remove large installer files (.deb, .rpm, .iso, .zip, etc.) |

All destructive commands support `--dry-run` / `-n` to preview changes without deleting.

## Usage

```bash
# Preview what would be cleaned
mo clean --dry-run

# Actually clean
mo clean

# Find build artifacts in specific paths
mo purge ~/projects ~/work

# Interactive disk explorer
mo analyze /home

# Live system dashboard (TUI)
mo status

# Find installers taking up space
mo installer --dry-run

# System optimization (requires sudo for some tasks)
mo optimize
```

## What it cleans

**User Cache** - `~/.cache/*` (excluding browser/dev caches counted separately)

**Browser Cache** - Chrome, Chromium, Firefox, Brave, Edge, Vivaldi, Opera

**Dev Tools** - npm, pnpm, yarn, bun, pip, uv, cargo, go, gradle, maven, composer, nuget, VS Code, JetBrains, bazel, deno, zig, kubernetes, AWS/GCloud CLI

**System Logs** - systemd journal, rotated logs, crash reports, coredumps

**Package Manager** - apt, dnf, pacman, zypper, snap, flatpak (Linux) / winget, choco, scoop (Windows)

**Build Artifacts** - node_modules, target, build, dist, .next, .nuxt, venv, __pycache__, .gradle, coverage, DerivedData, Pods, and 30+ more patterns

## Platform Support

- **Linux**: Fedora, Ubuntu, Arch, openSUSE, and derivatives
- **Windows**: 10/11 with winget, chocolatey, or scoop

## Cross-compile

```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o mo.exe .

# Linux
GOOS=linux GOARCH=amd64 go build -o mo .
```

## License

MIT
