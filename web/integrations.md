# Integrations

The `git-meta` CLI and backend cascade merges work completely fine on their own. Every integration below is optional, and IDE extensions stay completely out of the way in plain Git repos where MetaStackr isn't enabled.

## Chrome Extension {#chrome}

Optional, though highly recommended if you review PRs and MRs in the browser. It plugs right into **GitHub Pull Requests** and **GitLab Merge Requests** so you don't have to click between 5 separate tabs to work out what's ready.

What you get:
- A dedicated **MetaStackr** tab on the root PR/MR showing the live submodule PR matrix, review approvals, and CI status.
- Interactive **Auto-Merge Policy** toggles right inside the PR/MR view (such as auto-merging when all child PRs pass, and requiring child PRs only when submodules changed).
- Quick parent/child navigation banners so jumping between the meta-repo PR and any child submodule PR takes one click.

{{include:snippets/getting-started-chrome.html}}

## IDE & Agent Extensions {#ide}

All of our editor integrations stick to three simple jobs, and only wake up inside repositories initialized with MetaStackr:

1. **Hide submodules completely:** Flatten every modified file across the root repo and all submodules into a single change list (no raw submodule pointer diffs), and route commit, push, checkout, and sync through `git meta`.
2. **Guide AI coding agents:** Feed `git meta` tools and submodule rules into agentic workflows so AI assistants don't break pointers with raw `git checkout` or `git commit` inside submodules.
3. **Optional status pane:** Check your current branch, local drift, Meta PR, and child PR state via `git meta status` without leaving the editor.

**Prerequisite:** Install [git-meta](getting-started.html#cli-install) and make sure it's on your `PATH`.

<h3 id="vscode">VS Code</h3>

- Disables VS Code's built-in Git UI in initialized MetaStackr workspaces so you only see one clean Source Control list (no duplicate Git views, no submodule pointer rows).
- Registers 5 VS Code Language Model Tools (`metastackr_status`, `metastackr_commit`, `metastackr_push`, `metastackr_checkout`, and `metastackr_sync`) for Copilot Agent mode and compatible assistants.
- Adds a collapsible **MetaStackr Status** view in the Source Control sidebar powered by `git meta status --json`.

{{include:snippets/integrations-vscode-cta.html}}

Install after downloading:

```bash
code --install-extension metastackr-vscode.vsix
```

<h3 id="jetbrains">JetBrains IDEs</h3>

- Works across IntelliJ IDEA, PyCharm, WebStorm, GoLand, and other JetBrains IDEs.
- Switches the project VCS mapping to **MetaStackr** in initialized repos, intercepts accidental uncoordinated commits, hides raw submodule pointer noise, and routes commits, pushes, checkouts, and syncs through `git meta`.
- Adds an optional bottom **MetaStackr** tool window showing active branch, Meta PR, and submodule status from `git meta status --json`.
- For AI assistants in JetBrains IDEs, initialize your repo with `git meta init` so `AGENTS.md` sits in the project root.

{{include:snippets/integrations-jetbrains-cta.html}}

Install after downloading via **Settings/Preferences > Plugins > Gear icon > Install Plugin from Disk...** and pick the downloaded `.zip`.

<h3 id="opencode">OpenCode</h3>

- Lightweight, zero-build server-side plugin that works across OpenCode TUI, Desktop, Web, and editor sidebars with no extra UI clutter.
- Blocks raw mutating `git` commands (`checkout`, `switch`, `commit`, `push`, `rebase`, `merge`) inside submodule directories via `tool.execute.before`, while leaving read-only `git status`/`git diff` and `git meta` untouched.
- Reads `.gitmodules` and injects your submodule map plus MetaStackr workflow rules into the system prompt automatically, and exposes `metastackr_*` tools wrapping `git-meta --json`.

{{include:snippets/integrations-opencode-cta.html}}

Unzip `metastackr-opencode.zip` into `.opencode/plugins/metastackr` (or `~/.config/opencode/plugins/metastackr`) and register it in `opencode.json`:

```json
{
  "$schema": "https://opencode.ai/config.json",
  "plugin": ["./.opencode/plugins/metastackr"]
}
```
