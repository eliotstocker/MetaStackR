# MetaStackr VS Code Extension

Keeps multi-repo submodule workspaces simple in VS Code. Completely silent in plain Git repos where MetaStackr is not enabled.

## What It Does
1. **One flat Source Control list:** Disables built-in Git in initialized MetaStackr workspaces, hides raw submodule pointer diffs, and merges all root + submodule changes into a single SCM list backed by `git meta commit`, `git meta push`, `git meta checkout`, and `git meta sync`.
2. **Agentic tooling:** Registers `metastackr_status`, `metastackr_commit`, `metastackr_push`, `metastackr_checkout`, and `metastackr_sync` as VS Code Language Model Tools so agents use `git meta` automatically.
3. **Optional `MetaStackr Status` pane:** Adds a collapsible `MetaStackr Status` view in the Source Control sidebar displaying your current branch, local drift, Meta PR, and child PR statuses from `git meta status --json`.

## Prerequisites
- [`git-meta`](https://metastac.kr/getting-started.html) installed and available on your `PATH`.

## Install
1. Download `metastackr-vscode.vsix` from [GitHub Releases](https://github.com/eliotstocker/MetaStackr/releases?q=vscode-v).
2. Install it in VS Code:
   ```bash
   code --install-extension metastackr-vscode.vsix
   ```
   Or via **Extensions > ... > Install from VSIX...**.
