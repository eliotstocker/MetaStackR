# Chrome Web Store Listing — MetaStackr

> Last Updated: 2026-12-05
> Item ID: `pnogdmdcnojkbckkioohoalmjmnielkj`
> Store URL: https://chromewebstore.google.com/detail/metastackr/pnogdmdcnojkbckkioohoalmjmnielkj

## Store Listing

**Extension Name**
MetaStackr

**Short Description**
Track nested Git submodules, synchronize pull and merge requests, and manage cascade auto-merge rules on GitHub and GitLab.

**Detailed Description**
MetaStackr brings multi-repository submodule visibility and cascade merge controls directly into GitHub Pull Requests and GitLab Merge Requests.

FEATURES
• Submodule Status Matrix — View every direct and nested child pull or merge request, branch commit SHA, and merge readiness state in one dedicated MetaStackr tab on the parent PR or MR.
• Parent and Child Navigation — Jump directly from the parent matrix to any submodule PR/MR, and navigate back via an inline banner and sidebar card on each child PR/MR.
• Nested Submodule Support — Tracks multi-level submodule hierarchies so intermediate and nested repositories remain aligned up to the root repository.
• Auto-Merge Policy Rules — Configure cascade auto-merge, root approval checks, submodule-changes-only guards, required status checks, and default merge methods directly from the parent PR/MR tab.

HOW TO USE
1. Install MetaStackr and initialize your meta-repository with the git-meta CLI or MetaStackr server.
2. Open any synchronized Pull Request on GitHub or Merge Request on GitLab.
3. Click the MetaStackr tab to inspect linked child PRs/MRs and adjust auto-merge policy rules.
4. On any linked child PR or MR, use the top banner or sidebar card to return directly to its parent meta PR/MR.

PRIVACY
MetaStackr reads only the active repository slug, pull or merge request number, and branch name from GitHub PR and GitLab MR pages you visit to fetch and update orchestration status via https://api.metastac.kr. It does not track browsing history, run analytics, or collect personal credentials. Full privacy policy: https://metastac.kr/privacy.html

PERMISSIONS
• Access to GitHub Pull Request pages (github.com/*/*/pull/*) and GitLab Merge Request pages (gitlab.com/*/-/merge_requests/*) — displays the MetaStackr tab, submodule status matrix, parent/child links, and policy rules inside the PR/MR interface.
• Access to https://api.metastac.kr/* — retrieves synchronized child PR/MR statuses and saves policy configuration changes you submit.

SUPPORT
Questions, bug reports, or feature requests: eliot@piratemedia.tv or https://github.com/eliotstocker/MetaStackr/issues

Version 1.0.1 — Added GitLab Merge Request UI integration, nested multi-level submodule matrix support, streamlined permissions, and production icons.

**Category**
Developer Tools

**Single Purpose**
Displays synchronized multi-repository submodule statuses, parent/child navigation links, and cascade merge policy controls inside GitHub Pull Request and GitLab Merge Request pages.

**Primary Language**
English

## Graphics & Assets

| Asset | Dimensions | Status | Filename |
|---|---|---|---|
| Store Icon [REQUIRED] | 128×128 PNG | ✅ Ready | `store-assets/store-icon-128.png` |
| Screenshot 1 [REQUIRED] | 1280×800 PNG | ✅ Ready | `store-assets/screenshot-1-github-matrix.png` |
| Screenshot 2 [RECOMMENDED] | 1280×800 PNG | ✅ Ready | `store-assets/screenshot-2-gitlab-matrix.png` |
| Screenshot 3 [RECOMMENDED] | 1280×800 PNG | ✅ Ready | `store-assets/screenshot-3-github-child-banner.png` |
| Screenshot 4 | 1280×800 PNG | ✅ Ready | `store-assets/screenshot-4-gitlab-child-banner.png` |
| Small Promo Tile [RECOMMENDED] | 440×280 PNG | ✅ Ready | `store-assets/promo-small-440x280.png` |

### Screenshot Notes
- `screenshot-1-github-matrix.png`: Parent GitHub Pull Request showing injected MetaStackr tab, multi-level submodule status matrix (`OPEN` count), and expanded Auto-Merge Policy Rules panel.
- `screenshot-2-gitlab-matrix.png`: Parent GitLab Merge Request showing injected MetaStackr tab, nested Submodule Merge Request Matrix, and Auto-Merge Policy Rules panel.
- `screenshot-3-github-child-banner.png`: Linked nested child GitHub Pull Request displaying the top parent banner, native MetaStackr comment, and sidebar navigation card.
- `screenshot-4-gitlab-child-banner.png`: Linked nested child GitLab Merge Request showing the top parent banner and native MetaStackr linkage note.

## Permissions Justification

| Permission / Field | Type | Justification |
|---|---|---|
| `https://api.metastac.kr/*` | `host_permissions` | Connects to the MetaStackr orchestration API to look up tracked parent/child pull and merge request statuses and persist repository auto-merge policy updates saved by the user. |
| `https://github.com/*/*/pull/*` | `content_scripts.matches` | Enhances GitHub Pull Request pages with the MetaStackr Submodule Matrix tab, Auto-Merge Policy Rules controls, and child-to-parent navigation banners/cards. |
| `https://gitlab.com/*/-/merge_requests/*` | `content_scripts.matches` | Enhances GitLab Merge Request pages with the MetaStackr Submodule Matrix tab, Auto-Merge Policy Rules controls, and child-to-parent navigation banners/cards. |

## Privacy & Data Use

### Data Collection

**Does the extension collect user data?** Yes

| Data Type | Collected? | Transmitted Off-Device? | Purpose | Shared with Third Parties? |
|---|---|---|---|---|
| Personally identifiable info | No | No | N/A | No |
| Health info | No | No | N/A | No |
| Financial info | No | No | N/A | No |
| Authentication info | No | No | N/A | No |
| Personal communications | No | No | N/A | No |
| Location | No | No | N/A | No |
| Web history | No | No | N/A | No |
| User activity | No | No | N/A | No |
| Website content | Yes | Yes | Reads active repository slug, PR/MR number, and branch name on GitHub PR / GitLab MR pages to query submodule sync status from `api.metastac.kr`. | No |

### Data Use Certification
- [x] Data is NOT sold to third parties
- [x] Data is NOT used for purposes unrelated to the extension's core functionality
- [x] Data is NOT used for creditworthiness or lending purposes

## Privacy Policy

**Privacy Policy URL**
https://metastac.kr/privacy.html

## Distribution

**Visibility**: Public
**Regions**: All regions

## Developer Info

**Publisher Name**: Eliot Stocker
**Contact Email**: eliot@piratemedia.tv
**Support URL**: https://github.com/eliotstocker/MetaStackr/issues
**Homepage URL**: https://metastac.kr

## Version History

| Version | Date | Changes | Status |
|---|---|---|---|
| 1.0.1 | 2026-12-05 | Added GitLab Merge Request UI support, nested submodule matrix rendering, tightened MV3 permissions, added brand icons and CWS assets. | Submitted (Pending Publish) |

## Review Notes

### Reviewer Testing Notes
- The extension only injects UI on GitHub Pull Request (`https://github.com/*/*/pull/*`) and GitLab Merge Request (`https://gitlab.com/*/-/merge_requests/*`) pages belonging to repositories tracked by MetaStackr. Untracked PR/MR pages remain completely unmodified.
- No remote scripts or obfuscated code are used; all logic is bundled inside `background.js` and `content.js`.
- Note on fallback code: `content.js` and `background.js` include a graceful local-daemon fallback (`http://localhost:8080`) for self-hosted/local CLI users without adding `localhost` to `host_permissions`.
