# MetaStackr JetBrains Plugin

Keeps multi-repo submodule workspaces simple in JetBrains IDEs (IntelliJ IDEA, PyCharm, WebStorm, GoLand, etc.). Inactive outside initialized MetaStackr repos.

## What It Does
1. **Unified VCS view:** Switches the project VCS mapping to MetaStackr, hides raw submodule pointer entries from the change list, and routes commits, pushes, checkouts, and syncs through `git meta`.
2. **Optional `MetaStackr` status pane:** Adds a bottom `MetaStackr` tool window showing the active branch, Meta PR state, and per-submodule drift/PR status from `git meta status --json`.

For AI coding assistants inside JetBrains IDEs, initialize your repo with `git meta init` so `AGENTS.md` is present in the project root.

## Prerequisites
- [`git-meta`](https://metastac.kr/getting-started.html) installed and available on your `PATH`.

## Install
1. Download `jetbrains-*.zip` from [GitHub Releases](https://github.com/eliotstocker/MetaStackr/releases?q=jetbrains-v).
2. In your JetBrains IDE, go to **Settings/Preferences > Plugins > Gear icon > Install Plugin from Disk...** and select the downloaded `.zip`.
