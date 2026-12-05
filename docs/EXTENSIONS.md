# MetaStackr Extensions

MetaStackr extensions stay out of your way. In normal Git repositories without MetaStackr enabled, the IDE extensions do nothing at all.

When a repository is initialized with MetaStackr, the IDE extensions focus on three simple jobs:

1. **Hide submodules completely:** Flatten all changed files across the root repo and every submodule into one change list (without raw submodule pointer diffs), and route commit, push, checkout, and sync through `git meta`.
2. **Guide AI coding agents:** Inject `git meta` tools and instructions into agentic workflows so agents don't run raw `git` inside submodules.
3. **Optional status pane:** Show the current branch, local drift, Meta PR, and child PR statuses from `git meta status --json` when you want to glance at PR state without leaving your editor.

Anything beyond those three things belongs in the CLI (`git-meta`) or the browser extension.

## Extension Comparison

| Extension | Unified SCM (hides submodules) | Agentic `git meta` injection | Optional status pane | Install / Download |
| :--- | :--- | :--- | :--- | :--- |
| **VS Code** | Yes (disables built-in Git, flattens changes, uses `git meta`) | Yes (Language Model Tools + `AGENTS.md`) | Yes (SCM sidebar `MetaStackr Status` view) | [GitHub Releases (`vscode-v*`)](https://github.com/eliotstocker/MetaStackr/releases?q=vscode-v) |
| **JetBrains** | Yes (registers MetaStackr VCS + `git meta` actions/checkin) | `AGENTS.md` / repo instructions | Yes (`MetaStackr` tool window powered by `git meta status`) | [GitHub Releases (`jetbrains-v*`)](https://github.com/eliotstocker/MetaStackr/releases?q=jetbrains-v) |
| **OpenCode** | Agent tool wrappers | Yes (system prompt + submodule git guard + `metastackr_*` tools) | Headless / agent-focused (no TUI pane; use `metastackr_status` tool) | [GitHub Releases (`opencode-v*`)](https://github.com/eliotstocker/MetaStackr/releases?q=opencode-v) |
| **Chrome** | Browser PR/MR integration (GitHub & GitLab) | N/A | Shows live submodule PR matrix & cascade auto-merge status on PR/MR pages | [Chrome Web Store](https://chromewebstore.google.com/detail/metastackr/pnogdmdcnojkbckkioohoalmjmnielkj) / [GitHub Releases (`chrome-v*`)](https://github.com/eliotstocker/MetaStackR/releases?q=chrome-v) |

## Prerequisites

- The IDE and OpenCode extensions wrap [`git-meta`](https://metastac.kr/getting-started.html) and expect `git-meta` (and `git`) on your `PATH`.
- Your workspace needs to be initialized for MetaStackr (`git meta init`, `AGENTS.md` with MetaStackr instructions, `git config metastackr.initialized true`, or MetaStackr hooks) for IDE features to activate.

## Detailed Docs

- [VS Code Extension README](../extensions/vscode/README.md)
- [JetBrains Plugin README](../extensions/jetbrains/README.md)
- [OpenCode Plugin README](../extensions/opencode/README.md)
- [Chrome Extension Web Store Notes](../extensions/chrome/CHROMEWEBSTORE.md)
