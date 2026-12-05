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

## 2. Connect Your Platform {#connect-platform}

Connect the platform that hosts your repositories (you only need **one** — connect both only if you manage repos across both):

```bash
# Auto-detect from the current repo, or specify github / gitlab directly:
git meta connect
git meta connect github
git meta connect gitlab
```

Or open the link directly in your browser:

- **GitHub:** [Install the MetaStackr GitHub App](https://github.com/apps/metastackr) on your account or organization and grant access to your meta-repository and its submodules.
- **GitLab:** [Connect GitLab via OAuth](https://gitlab.com/oauth/authorize?client_id=81a2a92df4cbfc8d514aa59e1a3a8b33dcbd235a9431508f33bcbb5120ceaa58&redirect_uri=https://api.metastac.kr/oauth/gitlab/callback&response_type=code&scope=api+read_repository+write_repository) so `git meta init` can register project webhooks and run cascade merges.

## 3. Install the Chrome Extension {#chrome-extension}

The **MetaStackr Chrome Extension** adds a dedicated **MetaStackr** submodule status matrix tab, auto-merge policy rule checkboxes, and parent/child navigation banners directly inside GitHub Pull Requests and GitLab Merge Requests.

- **Releases / ZIP:** [Download `metastackr-chrome.zip` from GitHub Releases](https://github.com/eliotstocker/MetaStackr/releases) *(Chrome Web Store listing submission is in progress)*.

To load it right away in Chrome, Brave, Arc, or Edge:

1. Download and unzip `metastackr-chrome.zip`.
2. Open `chrome://extensions` and enable **Developer mode** (top right).
3. Click **Load unpacked** and select the unzipped folder.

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
