# MetaStackr OpenIDEA Plugin

Coordinates multi-repo Git submodule work inside OpenIDEA using `git-meta`. Only activates in repositories where MetaStackr is initialized.

## What It Does
1. **Submodule Commit Guard & `git meta` Commands:** Before-commit check (`submodule-guard`) warns against uncoordinated raw submodule commits and exposes `MetaStackr: Commit`, `MetaStackr: Push (Bottom-Up)`, and `MetaStackr: Sync Submodules` (including a commit-box toolbar button).
2. **Built-In MCP Tools:** Exposes `status`, `commit`, `push`, `checkout`, and `sync` via OpenIDEA's built-in MCP server wrapping `git-meta --json`.
3. **Optional `MetaStackr` Status Tool Window:** Bottom panel displaying the active branch, local drift, Meta PR, and child PR statuses from `git meta status --json`.

## Prerequisites
- Install the [`git-meta` CLI](https://metastac.kr/getting-started.html) and make sure `git-meta` is on your `PATH`.

## Install
1. Download `metastackr-openidea.oiplugin` from [GitHub Releases](https://github.com/eliotstocker/MetaStackR/releases/latest) (look for tag `openidea-v*`).
2. In OpenIDEA, go to **Settings > Plugins > Gear icon > Install Plugin from Package File...** and pick `metastackr-openidea.oiplugin`.

## Build from Source
```bash
rustup target add wasm32-wasip2
make build-openidea
# Output: metastackr-openidea.oiplugin
```
