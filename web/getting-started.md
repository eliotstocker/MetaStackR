# Getting Started with MetaStackr

Go from zero to synchronized multi-repo Pull Requests and automated cascade merges on **GitHub** and **GitLab** in four quick steps.

## 1. Install the `git-meta` CLI {#cli-install}

Install the latest `git-meta` binary into your PATH:

```bash
curl -fsSL https://metastac.kr/install.sh | bash
```

Verify you are signed in to the CLI for the platform hosting your repositories (`gh` for GitHub, or `glab` for GitLab):

```bash
# GitHub
gh auth status

# GitLab
glab auth status
```

## 2. Connect Your Platform (One-Time Setup) {#connect-platform}

This is a one-time setup per account or organization, not something you need to run per repo. Run `git meta connect` for the platform hosting your repos (only connect both if you use both):

```bash
# Auto-detect from the current repo, or specify github / gitlab directly:
git meta connect
git meta connect github
git meta connect gitlab
```

{{include:snippets/getting-started-connect-alt.html}}

## 3. Install the Chrome Extension (Optional, Recommended) {#chrome-extension}

This step is optional (the CLI and cascade merges work fine without it), but highly recommended. The **MetaStackr Chrome Extension** adds a dedicated **MetaStackr** submodule status matrix tab, auto-merge policy rule checkboxes, and parent/child navigation banners right inside GitHub Pull Requests and GitLab Merge Requests.

{{include:snippets/getting-started-chrome.html}}

## 4. Initialize & Ship Your First Stacked PR {#first-pr}

From your parent meta-repository root:

```bash
# Onboard the root repo + all nested submodules and install git hooks
git meta init

# (Optional) Enable cascade auto-merge when all child PRs merge
git meta config --auto-merge true --submodule-changes-only true
```

Now make changes across submodules and ship cleanly with bottom-up pointer alignment:

```bash
# 1. Create the same feature branch across root + submodules
git meta checkout -b feat/my-feature

# 2. Commit across modified submodules and align parent pointers atomically
git meta commit -m "feat: update shared module and app"

# 3. Push child submodules first, then root
git meta push

# 4. Open linked PRs/MRs across all modified repos
git meta create-pr --title "feat: update shared module and app"

# 5. Inspect live cascade status or sync back to main after merge
git meta status
git meta sync
```

Using AI coding agents? Run `git meta agents` (or commit the generated `AGENTS.md`) so agents always use `git meta` instead of raw `git checkout`/`git commit` inside submodules.

For advanced configuration and privacy disclosures, see [Configuration Details](config-details.html) and [Privacy Policy](privacy.html).
