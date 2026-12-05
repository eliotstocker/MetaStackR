# MetaStackr OpenCode Plugin

Coordinates multi-repo Git submodule work inside OpenCode using `git-meta`.

## What It Does
- **Submodule Guardrails (`tool.execute.before`):** Blocks raw mutating `git` commands (`checkout`, `switch`, `commit`, `push`, `rebase`, `merge`) inside submodule directories while still allowing read-only inspection (`git status`, `git diff`, `git log`) and `git meta ...`.
- **Automatic Context (`experimental.chat.system.transform`):** Reads `.gitmodules` and injects your submodule layout plus MetaStackr workflow rules into the OpenCode system prompt.
- **Native Tools:** Exposes `metastackr_status`, `metastackr_checkout`, `metastackr_commit`, `metastackr_push`, `metastackr_create_pr`, `metastackr_sync`, and `metastackr_rebase` wrapping `git-meta --json`.

## Prerequisites
- Install the [`git-meta` CLI](https://metastac.kr/getting-started.html) and make sure `git-meta` is on your `PATH`.

## Install
1. Download `metastackr-opencode.zip` from [GitHub Releases](https://github.com/eliotstocker/MetaStackr/releases?q=opencode-v).
2. Unzip it into your OpenCode plugins folder:
   - Project-local: `.opencode/plugins/metastackr`
   - Or global: `~/.config/opencode/plugins/metastackr`
3. Register the plugin in `opencode.json`:

```json
{
  "$schema": "https://opencode.ai/config.json",
  "plugin": ["./.opencode/plugins/metastackr"]
}
```
