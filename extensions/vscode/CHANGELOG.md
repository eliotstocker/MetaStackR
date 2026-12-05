# [1.1.0](https://github.com/eliotstocker/MetaStackR/compare/vscode-v1.0.0...vscode-v1.1.0) (2026-12-05)


### Bug Fixes

* **jetbrains:** align VCS API overrides with 2023.3 ([3259bb8](https://github.com/eliotstocker/MetaStackR/commit/3259bb8d4108e3587d3f293fd4fb461b3e42877d))
* **jetbrains:** use Git4Idea plugin id and Java 17 ([62dd57d](https://github.com/eliotstocker/MetaStackR/commit/62dd57dd5de46f35325f0c4877c0c154c1724df0))


### Features

* **jetbrains:** hide pointers and add status pane ([d5b9f31](https://github.com/eliotstocker/MetaStackR/commit/d5b9f3169d12136a4616ad47d28a7ffa83cc137f))
* **vscode:** simplify SCM, status pane and tools ([ce61cf1](https://github.com/eliotstocker/MetaStackR/commit/ce61cf16836853a577817c41e6284165e083b318))

# 1.0.0 (2026-12-05)


### Bug Fixes

* **chrome:** add gitlab tab class selectors and SPA route watcher for tab exit ([1c434a3](https://github.com/eliotstocker/MetaStackR/commit/1c434a391e4e3fd37b6a531beb456b939842048e))
* **chrome:** de-select all native li and a tab items when activating metastackr tab ([31a20c4](https://github.com/eliotstocker/MetaStackR/commit/31a20c48161a27231b52236bc3883871d1f18e5b))
* **chrome:** fix ReferenceError tabContainer is not defined in click handler ([a701780](https://github.com/eliotstocker/MetaStackR/commit/a701780ea78dc80a0a7e99800cb47f26f9cbaedb))
* **chrome:** refine gitlab pajamas tab layout and capture-phase tab switching ([1e5e098](https://github.com/eliotstocker/MetaStackR/commit/1e5e098921d09135476f222a77d54157c470bc27))
* **chrome:** remove redundant tabList click listener causing self-closing race condition ([1085b28](https://github.com/eliotstocker/MetaStackR/commit/1085b28408af5462eb8546c3b292dec6621aeb50))
* **chrome:** set subTab href to #metastackr and apply gitlab pajama tab styling ([de3c665](https://github.com/eliotstocker/MetaStackR/commit/de3c665525500e327288ecacf041b4e410bc77f0)), closes [#metastackr](https://github.com/eliotstocker/MetaStackR/issues/metastackr)
* **ci:** set tagFormat to core-v${version} in root .releaserc.json ([4542fa1](https://github.com/eliotstocker/MetaStackR/commit/4542fa175fdf5aee9bb643b74bc84eff8664fd60))
* **extension:** apply popout style guide strictly to GitLab while preserving GitHub Primer style on GitHub ([de280d3](https://github.com/eliotstocker/MetaStackR/commit/de280d30a91f89588578f0f894892e0accd4bdb2))
* **extension:** remove set to auto-merge button from gitlab popout ([d2222f2](https://github.com/eliotstocker/MetaStackR/commit/d2222f234af3a153e177d68ac3761fffd27301a1))
* **extension:** restore matrix table structure and apply screenshot style guide strictly to popped-out policy card ([fed2f83](https://github.com/eliotstocker/MetaStackR/commit/fed2f83dad9a97c48d44e20fef4b6ef9d3f81209))
* **gitlab:** assign full markdown matrix table body in EnsureRootPRComment and format GitLab MR URLs ([c27baf4](https://github.com/eliotstocker/MetaStackR/commit/c27baf48043cabb4b3d9fbe20f0f92d7926d3c75))
* **gitlab:** cut API burst and duplicate updates ([ceac71a](https://github.com/eliotstocker/MetaStackR/commit/ceac71ae9652db281b99e3914f3782b9b9ba7e89))
* **gitlab:** harden cascade merge and E2E ([1c9791a](https://github.com/eliotstocker/MetaStackR/commit/1c9791ad685b71e3f7ef7f7340c788f0cf362929))
* **gitlab:** overwrite initial comment and purge duplicate comments on merge requests ([704dad1](https://github.com/eliotstocker/MetaStackR/commit/704dad19fe3914f1defa6200d96a0dff23f99fe6))
* **gitlab:** resolve submodule paths via .gitmodules, route dynamic VCS client, and update pointers immediately on child PR merge ([b596f94](https://github.com/eliotstocker/MetaStackR/commit/b596f944f939bf2725bcc149f7d817a0031113c9))
* **gitlab:** use dedicated submodules endpoint to update branch pointers ([374bb7f](https://github.com/eliotstocker/MetaStackR/commit/374bb7f8048f51244b9501b60b0a7faf503282ed))
* **oauth:** register wildcard path for /oauth/gitlab/login route ([69dd63d](https://github.com/eliotstocker/MetaStackR/commit/69dd63d7b4b12ef421fd6ef2daa9e3e1ecda3265))
* **oauth:** route VCSForRepo through automatic token refresh for GitLab OAuth tokens ([8868ed9](https://github.com/eliotstocker/MetaStackR/commit/8868ed96f06a5bc8a7e39eb2448e2db2a4637656))
* **server:** allow per-repo UUID secret tokens and automated gitlab webhooks ([c8af992](https://github.com/eliotstocker/MetaStackR/commit/c8af992aff64b6b23d6d65a83f26193d5b464956))
* **server:** deduplicate and edit gitlab MR notes in-place via PUT ([081a36c](https://github.com/eliotstocker/MetaStackR/commit/081a36c116a900c19192e3a99e31345916c3a07f))
* **server:** fix build compilation errors in server.go for Lambda build ([d29a15c](https://github.com/eliotstocker/MetaStackR/commit/d29a15ceaf987c73d851f400c9f6b0021d40e81a))
* **server:** match MetaStackr note header string to prevent infinite webhook loop ([5e570c5](https://github.com/eliotstocker/MetaStackR/commit/5e570c569879cb42f36c912d6e413de929ab3fb9))
* **server:** only post/update MR note and do not modify MR description body ([b704e94](https://github.com/eliotstocker/MetaStackR/commit/b704e94af69e55d8048711460d756ec840e6103b))
* **server:** send Authorization Bearer header for GitLab OAuth tokens ([2ae3db9](https://github.com/eliotstocker/MetaStackR/commit/2ae3db94c92c36a7ed36428d726e3490e70d840c))
* **server:** skip legacy fallback path for gitmodules clients ([d441156](https://github.com/eliotstocker/MetaStackR/commit/d441156fb0c1185d6c89f8a23c698cc5d5fab946))
* **server:** use VCSForRepo for gitlab MR comment and check run dispatch ([a90ac61](https://github.com/eliotstocker/MetaStackR/commit/a90ac61e380c2b81ab7deee9ea80e2ca932fa92e))
* **web:** match full icon line in build post-processor ([df7373a](https://github.com/eliotstocker/MetaStackR/commit/df7373a07da45cdfc35d6f25886c407911f5066e))


### Features

* **chrome:** prepare extension for Chrome Web Store ([eed5b19](https://github.com/eliotstocker/MetaStackR/commit/eed5b195fa2aa1387ded6269020da7fc546288b2))
* **chrome:** publish Chrome extension zip to GitHub Releases ([3ead44c](https://github.com/eliotstocker/MetaStackR/commit/3ead44c81cb0ff7111df049c6e64948ff8f032aa))
* **cli:** add git meta connect command ([db094da](https://github.com/eliotstocker/MetaStackR/commit/db094da055abdc46ddbf37d80cab2979979aa640))
* **core:** add nested submodule cascade, tests, and E2E suite ([f6cddd8](https://github.com/eliotstocker/MetaStackR/commit/f6cddd844a4781feba4966d586deaa831a57721c))
* **core:** initial MetaStackr CLI engine, landing website, and CI/CD infrastructure ([5eb9234](https://github.com/eliotstocker/MetaStackR/commit/5eb9234bd73560b40a88b1c595a6ccfcce88e20a))
* **demo:** add synchronized multi-repo demo recording system and update website showcase ([af0dd25](https://github.com/eliotstocker/MetaStackR/commit/af0dd25a909f9d6529cc173b9e1216c66b4c214c))
* **extension:** Chrome browser extension for GitHub PR submodule synchronization matrix ([ff190b3](https://github.com/eliotstocker/MetaStackR/commit/ff190b3cf19f61737d426b7e38ea99f45ae3c345))
* **gitlab:** add dynamic submodule counts to status description and target_url redirect link ([56c07dd](https://github.com/eliotstocker/MetaStackR/commit/56c07dd07529490d5354da67f60c867f8945de94))
* **gitlab:** add GitLab theme matching, URL matching, OAuth token persistence & status re-verification ([81872c9](https://github.com/eliotstocker/MetaStackR/commit/81872c974c2a6ad7cd22cc164a1b6a2bb3f4703e))
* **gitlab:** native GitLab support, VCS provider detection, and policy config ([#1](https://github.com/eliotstocker/MetaStackR/issues/1)) ([14a007e](https://github.com/eliotstocker/MetaStackR/commit/14a007e9f8de94620acc4d4fefbc2ac5c1ea817b))
* **gitlab:** update auto-merge policy widget to match GitLab native style and enforce MR terminology across GitLab platform ([e84b5ea](https://github.com/eliotstocker/MetaStackR/commit/e84b5ea31797e2da68bd5f599db8d48256422818))
* **jetbrains:** publish JetBrains plugin to GitHub Releases ([49cdf73](https://github.com/eliotstocker/MetaStackR/commit/49cdf738a95f6b827f7104fc3ecfca4fb45cdc1a))
* **oauth:** add /oauth/gitlab/login endpoint for automated redirect with configured client_id ([f58d7f3](https://github.com/eliotstocker/MetaStackR/commit/f58d7f3e443231383b38a4bf41bc1fbebddb7570))
* **oauth:** add automatic server-side OAuth token refresh using refresh_token ([839fa6a](https://github.com/eliotstocker/MetaStackR/commit/839fa6ac262bfc32413e4b6000204818d58fd258))
* **oauth:** store user OAuth App tokens in user_vcs_tokens table and strip local CLI token transmission ([b7280b1](https://github.com/eliotstocker/MetaStackR/commit/b7280b1e79012a807f3f91c6762c9253149923f2))
* **opencode:** add MetaStackr plugin for OpenCode ([cb1b9ec](https://github.com/eliotstocker/MetaStackR/commit/cb1b9ec159d35ba532894f3b29c472cdc197681e))
* **policy:** policy rules engine, git meta config CLI, and submodule_changes_only rule ([3d669b9](https://github.com/eliotstocker/MetaStackR/commit/3d669b941d1f3287d08874a234ff7cf09f0b0d79))
* **server:** add GET /oauth/gitlab/callback handler for GitLab OAuth flow ([d38dba8](https://github.com/eliotstocker/MetaStackR/commit/d38dba8274398dfbe65e887ba7d542adb08fb25d))
* **server:** backend webhook engine, GitHub App authentication, and database persistence ([144cf18](https://github.com/eliotstocker/MetaStackR/commit/144cf1889e3723c4df72ff89b76c1c504d9f8a3c))
* **vcs:** dynamically match submodule paths from .gitmodules in HasNonSubmoduleFilesChanged ([fe54651](https://github.com/eliotstocker/MetaStackR/commit/fe546518fa2bf9c8dcd562646d72348ec62b4ea1))
* **vscode:** publish VS Code extension to GitHub Releases ([314fe0f](https://github.com/eliotstocker/MetaStackR/commit/314fe0f2be51196eb411ec1b62516860f2995fcf))
* **web:** add install dropdown and platform CTA row ([3ab0d66](https://github.com/eliotstocker/MetaStackR/commit/3ab0d66ff386fe028ba6ae2f59e7350c75093972))
* **web:** update synced demos, copy, and extension release links ([97d1021](https://github.com/eliotstocker/MetaStackR/commit/97d102109db7ecc97314b5fec8ac762268b7e546))
