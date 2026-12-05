# Multi-Repo Simplicity. Zero Submodule Friction.

**Coordinate multi-repository features across Git submodules effortlessly.** MetaStackr automates cross-repo synchronization from local branches to production merges—enforcing bottom-up atomic pushes, preventing broken pointer drift, and cascading PR merges topologically.

*Mono-repo coordination with multi-repo independence—built for developer teams and AI coding agents.*

:::cta
- `curl -fsSL https://metastac.kr/install.sh | bash`
- [Getting Started](getting-started.html){.btn-primary}
:::

{{include:snippets/hero-install.html}}

{{include:snippets/demo.html}}

## How MetaStackr Works {#flow}

An end-to-end automated workflow from local branches to production merge.

:::flow
### Push & Open Stacked PRs
- **Atomic Commits**: Modify child submodules and parent meta-repo simultaneously. Commit pointers align automatically.
- **Unified Push & PRs**: Push branches and open Pull Requests across all modified repositories with a single `git meta create-pr` command.

### Automatic Dependency Locking
- **Webhook Ingestion**: MetaStackr detects PR creation and links root meta PRs with their child submodule PRs.
- **Prevent Premature Merges**: Attaches a status check (`meta-repo/sync`) to block parent merges while child PRs remain open.

### Real-Time Pointer Synchronization
- **Track Submodule Merges**: When child PRs are merged, MetaStackr captures the new target commit SHAs.
- **Auto-Update Parent**: MetaStackr automatically bumps root submodule pointers to the new SHAs, eliminating detached HEADs.

### Safe, Autonomous Root Merge
- **Topological Merge**: As dependencies clear, MetaStackr cascades merges across the tree in topological order.
- **Zero-Touch Completion**: Auto-merges the parent meta PR once all children are merged, or removes the blocker check for final review.
:::

## Why tho? {#comparison}

The difference between traditional manual Git submodule pain and MetaStackr automation.

| Problem | Without MetaStackr | With MetaStackr |
| :--- | :--- | :--- |
| **Submodule Drift** | Detached HEAD states and forgotten pointer updates | Coordinated multi-repo checkouts and automated pointer bumping |
| **Merge Order & Safety** | Root PR merged before dependencies -> broken CI | Topologically locked status checks & automated cascade merging |
| **Context Switching** | Manually opening, tracking & merging 4+ separate PRs | Single-command PR creation and unified multi-repo tracking |
| **AI Agent Friction** | Coding agents break submodule pointers with raw Git commands | Machine-readable agent rules (`git meta agents`) and deterministic `--json` CLI |

## Features {#features}

The boring plumbing that makes submodules stop hurting.

:::features
### No Race Conditions
Webhooks show up out of order and in bursts. MetaStackr tracks versions properly so parallel merges don't step on each other.

### Merges in the Right Order
Works out which submodules depend on which, merges them bottom-up, and stops straight away if you've accidentally made a loop.

### Fails Cleanly on Conflicts
If one repo hits a merge conflict mid-cascade, everything pauses where it is. No mystery force-pushes, no half-reverted `main` branches.

### One Check to Watch
Bundles all your submodule approvals, pointer updates, and CI results into a single `meta-repo/sync` check on the root PR.

### Local Guardrails
Drops `post-checkout` and `pre-commit` hooks into `.git/hooks` to warn you when branches drift or a submodule ends up in detached HEAD.

### Doesn't Touch Your Code
Only looks at branch names, PR states, and commit SHAs by default. Your actual source code never gets pulled onto our servers.
:::

## IDE, Browser & Agent Extensions {#extensions}

Integrate MetaStackr directly into Chrome, VS Code, JetBrains IDEs, and OpenCode.

:::features
### Chrome Extension
Native PR matrix tab, real-time submodule synchronization status, and check run overlays directly on GitHub and GitLab.

<div class="recommended-cta"><a class="btn btn-primary" href="https://chromewebstore.google.com/detail/metastackr/pnogdmdcnojkbckkioohoalmjmnielkj" target="_blank" rel="noopener">Install from Chrome Web Store</a></div>
<a class="alt-link" href="https://github.com/eliotstocker/MetaStackr/releases?q=chrome-v" target="_blank" rel="noopener">Or download latest ZIP from GitHub Releases</a>

### VS Code Extension
Unified Source Control panel showing multi-repo worktree changes, staging with atomic coordinated commits, and automatic pointer alignment.

<div class="recommended-cta"><a class="btn btn-primary" href="https://github.com/eliotstocker/MetaStackr/releases?q=vscode-v" target="_blank" rel="noopener">Download Latest .vsix</a></div>
<a class="alt-link" href="https://github.com/eliotstocker/MetaStackr/tree/main/extensions/vscode" target="_blank" rel="noopener">View source on GitHub</a>

### JetBrains Plugin
Dedicated MetaStackr Tool Window for IntelliJ IDEA, PyCharm, WebStorm, and GoLand with multi-repo drift tracking, atomic commits, and VCS checkin interception.

<div class="recommended-cta"><a class="btn btn-primary" href="https://github.com/eliotstocker/MetaStackr/releases?q=jetbrains-v" target="_blank" rel="noopener">Download Latest Plugin .zip</a></div>
<a class="alt-link" href="https://github.com/eliotstocker/MetaStackr/tree/main/extensions/jetbrains" target="_blank" rel="noopener">View source on GitHub</a>

### OpenCode Plugin
Blocks raw git commands inside submodules, injects MetaStackr rules into system prompts, and exposes `metastackr_*` tools directly to OpenCode agents.

<div class="recommended-cta"><a class="btn btn-primary" href="https://github.com/eliotstocker/MetaStackr/releases?q=opencode-v" target="_blank" rel="noopener">Download Latest Plugin .zip</a></div>
<a class="alt-link" href="https://github.com/eliotstocker/MetaStackr/tree/main/extensions/opencode" target="_blank" rel="noopener">Setup guide &amp; source</a>
:::

## `git meta` Interactive Terminal {#cli}

Operate natively using standard Git commands. `git meta` coordinates your multi-repo workspace, keeping branches aligned, enforcing bottom-up pushes, and preventing dangling pointers.

:::cli
- `git meta status`: Inspect local submodule drift alongside remote PR and cascade merge status.
- `git meta checkout [-b] <branch>`: Safely switch or create feature branches across the parent meta-repo and all submodules.
- `git meta commit -m "<msg>"`: Create coordinated atomic commits across modified submodules and update parent commit pointers.
- `git meta push`: Enforce bottom-up pushes to remote origins before updating parent pointer references.
- `git meta create-pr`: Open Pull Requests across all modified repositories and the parent meta-repo in one step.
- `git meta sync`: Fetch upstream changes, fast-forward submodules, and align root pointers to main.
- `git meta rebase <upstream>`: Perform two-phase rebasing across child submodules and parent references safely.
- `git meta retry-merge --pr <id>`: Manually re-trigger cascade merge execution from unmerged dependency nodes.
- `git meta agents`: Output standardized machine-readable guidelines and operation rules for AI coding agents.
- `git meta init`: Onboard your workspace with backend tracking, automated Git hooks, and webhook integration.
- `git meta connect [github|gitlab]`: Open the GitHub App install or GitLab OAuth authorization page in your browser.
:::

## Built for you *and* your AI coding agents {#agents}

Submodule orchestration rules and machine-readable protocols built directly into the CLI:

- **Standardized Agent Rules**: Run `git meta agents` to export workspace guidelines (`AGENTS.md`) preventing AI agents from executing raw Git commands that corrupt submodule pointers.
- **Deterministic JSON Output**: Every `git meta` command accepts `--json` for predictable state parsing and structured agent tool integration.
- **Autonomous Coordination**: Agents can safely inspect drift, create branches, execute bottom-up pushes, and trigger cascade merges without breaking pointer alignment.
- **Dynamic Feedback**: Status checks and webhooks report topological dependency resolution dynamically back to AI agent workflows.
