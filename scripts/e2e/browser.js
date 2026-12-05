'use strict';

const fs = require('fs');
const path = require('path');
const vcs = require('./vcs');

class BrowserDriver {
    constructor({extensionPath, profileDir, headless, provider, reporter, timeoutMs = 90000, tracePath = ''}) {
        this.extensionPath = path.resolve(extensionPath);
        this.profileDir = path.resolve(profileDir);
        this.headless = Boolean(headless);
        this.provider = provider;
        this.reporter = reporter;
        this.timeoutMs = timeoutMs;
        this.tracePath = tracePath ? path.resolve(tracePath) : '';
        this.tracingActive = false;
        this.context = null;
        this.page = null;
    }

    async start() {
        const playwright = require('playwright');
        fs.mkdirSync(this.profileDir, {recursive: true});
        //clear cached MV3 service worker bytecode so edits to background.js take effect immediately
        fs.rmSync(path.join(this.profileDir, 'Default', 'Service Worker'), {recursive: true, force: true});

        const args = [
            `--disable-extensions-except=${this.extensionPath}`,
            `--load-extension=${this.extensionPath}`
        ];
        if(this.headless) {
            //chromium headless=new keeps chrome extension content scripts active
            args.push('--headless=new');
        }

        this.context = await playwright.chromium.launchPersistentContext(this.profileDir, {
            headless: false,
            viewport: {width: 1360, height: 900},
            args
        });

        if(this.tracePath) {
            await this.context.tracing.start({screenshots: true, snapshots: true, sources: false});
            this.tracingActive = true;
            this.reporter.log('browser', `Playwright tracing active -> ${this.tracePath}`);
        }

        const pages = this.context.pages();
        this.page = pages.length > 0 ? pages[0] : await this.context.newPage();
        this.page.on('pageerror', err => {
            this.reporter.log('pageerror', err.message, {stack: err.stack});
        });
        this.reporter.log('browser', `Launched Chromium with Chrome extension (${this.headless ? 'headless' : 'headed'})`);
    }

    async openLogin() {
        const loginUrl = this.provider === 'gitlab'
            ? 'https://gitlab.com/users/sign_in'
            : 'https://github.com/login';
        await this.page.goto(loginUrl, {waitUntil: 'domcontentloaded'});
        console.log(`\nLog into ${this.provider} in the opened browser window.`);
        console.log('Press [Enter] here once login is complete to save the profile...');
        await new Promise(resolve => process.stdin.once('data', resolve));
        await this.assertAuthenticated();
    }

    _buildLoginError(reason, currentUrl) {
        const err = new Error([
            `Web authentication check failed for ${this.provider}: ${reason} (at ${currentUrl}).`,
            `Browser profile directory: ${this.profileDir}`,
            'To fix this:',
            `  1. Run: node scripts/e2e/run.js --provider ${this.provider} --login`,
            `  2. Sign into ${this.provider} (including any 2FA prompt) in the Chromium window that opens.`,
            '  3. Press [Enter] in the terminal to save the session, then re-run the E2E suite.'
        ].join('\n'));
        err.isAuthError = true;
        return err;
    }

    async _detectAuthState() {
        const currentUrl = this.page.url();
        const lowerUrl = currentUrl.toLowerCase();
        const authPaths = [
            '/login',
            '/users/sign_in',
            '/session',
            '/sessions/two-factor',
            '/sessions/verified-device'
        ];
        const hitAuthPath = authPaths.some(p => lowerUrl.indexOf(p) > -1);

        const domState = await this.page.evaluate(provider => {
            const isVisible = sel => {
                const el = document.querySelector(sel);
                if(!el) {
                    return false;
                }
                const style = window.getComputedStyle(el);
                return style.display !== 'none' && style.visibility !== 'hidden';
            };

            if(provider === 'gitlab') {
                const gonUser = (window.gon && window.gon.current_username) || '';
                const hasAvatar = Boolean(document.querySelector('[data-testid="user-avatar-content"], [data-testid="user-menu-toggle"], .header-user-avatar'));
                const hasLoginForm = isVisible('#user_login')
                    || isVisible('input[name="user[login]"]')
                    || isVisible('input[name="user[otp_attempt]"]')
                    || isVisible('form[action*="/users/sign_in"]');
                return {
                    webUser: String(gonUser).trim(),
                    signedIn: Boolean(gonUser || hasAvatar),
                    hasLoginForm
                };
            }

            const metaEl = document.querySelector('meta[name="user-login"]');
            const metaUser = metaEl ? (metaEl.getAttribute('content') || '').trim() : '';
            const hasLoginForm = isVisible('input[name="login"]')
                || isVisible('input[name="app_otp"]')
                || isVisible('input[name="otp"]')
                || isVisible('form[action="/session"]');
            return {
                webUser: metaUser,
                signedIn: metaUser.length > 0,
                hasLoginForm
            };
        }, this.provider).catch(() => ({webUser: '', signedIn: false, hasLoginForm: false}));

        return {
            currentUrl,
            hitAuthPath,
            webUser: domState.webUser,
            signedIn: domState.signedIn,
            hasLoginForm: domState.hasLoginForm
        };
    }

    async assertAuthenticated(expectedUser = '') {
        const checkUrl = this.provider === 'gitlab'
            ? 'https://gitlab.com/-/user_settings/profile'
            : 'https://github.com/settings/profile';
        await this.page.goto(checkUrl, {waitUntil: 'domcontentloaded', timeout: 30000});
        await vcs.sleep(1200);

        const state = await this._detectAuthState();
        if(state.hitAuthPath) {
            throw this._buildLoginError('redirected to login or 2FA page', state.currentUrl);
        }
        if(state.hasLoginForm) {
            throw this._buildLoginError('login or 2FA prompt detected on page', state.currentUrl);
        }
        if(!state.signedIn) {
            throw this._buildLoginError('no active signed-in session found in browser profile', state.currentUrl);
        }

        if(expectedUser && state.webUser && state.webUser.toLowerCase() !== expectedUser.toLowerCase()) {
            this.reporter.log('warn', `Web browser is signed in as '${state.webUser}' while CLI owner is '${expectedUser}'`);
        }

        this.reporter.recordAssertion(`Browser profile authenticated on ${this.provider}`, true, {
            url: state.currentUrl,
            webUser: state.webUser || '(detected via session UI)'
        });
    }

    async waitForUiSettled({expectMetaTab = false, expectChildBanner = false, expectSidebarCard = false, timeoutMs = 20000} = {}) {
        await this.page.waitForLoadState('load', {timeout: 15000}).catch(() => {});
        await this.page.waitForLoadState('networkidle', {timeout: 4000}).catch(() => {});
        await this.page.evaluate(() => document.fonts ? document.fonts.ready : Promise.resolve()).catch(() => {});
        if(expectMetaTab) {
            await this.page.waitForSelector('#metastackr-submodules-tab', {state: 'visible', timeout: timeoutMs});
        }
        if(expectChildBanner) {
            await this.page.waitForSelector('#metastackr-child-pr-banner', {state: 'visible', timeout: timeoutMs});
        }
        if(expectSidebarCard && this.provider !== 'gitlab') {
            await this.page.waitForSelector('#metastackr-sidebar-card', {state: 'visible', timeout: timeoutMs});
        }
        await this.page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)))).catch(() => {});
    }

    async recoverFromGitLabRateLimit() {
        if(this.provider !== 'gitlab') {
            return;
        }
        for(let attempt = 0; attempt < 4; attempt++) {
            const text = await this.page.locator('body').innerText().catch(() => '');
            if(text.indexOf('Rate limit exceeded') < 0) {
                return;
            }
            this.reporter.log('browser', `GitLab web rate limit page detected; waiting 20s before reload (attempt ${attempt + 1}/4)`);
            await vcs.sleep(20000);
            await this.page.reload({waitUntil: 'domcontentloaded', timeout: 30000});
            await vcs.sleep(1500);
        }
    }

    async navigate(url) {
        await this.page.goto(url, {waitUntil: 'domcontentloaded', timeout: 30000});
        await vcs.sleep(1200);
        await this.recoverFromGitLabRateLimit();
        const state = await this._detectAuthState();
        if(state.hitAuthPath || state.hasLoginForm) {
            throw this._buildLoginError('session expired or redirected to login during run', state.currentUrl);
        }
    }

    async verifyParentPrUi({
        prUrl,
        owner,
        repoName,
        prNumber,
        expectedChildren,
        expectedPolicy = null,
        screenshotPrefix,
        checkNativeSignals = true
    }) {
        const isGitLab = this.provider === 'gitlab';
        await this.navigate(prUrl);
        await this.waitForUiSettled({expectMetaTab: true, expectSidebarCard: true});
        await this.reporter.saveScreenshot(this.page, `${screenshotPrefix}-overview`, `Parent PR overview (${repoName}#${prNumber})`);

        if(checkNativeSignals) {
            const nativeReady = await vcs.waitForCondition(async () => {
                const info = vcs.getPrCommentsAndChecks(this.provider, owner, repoName, prNumber);
                const hasMetaCheck = info.checks.some(c => {
                    const text = `${c.name || ''} ${c.title || ''}`.toLowerCase();
                    return text.indexOf('metastackr') > -1;
                });
                const hasMetaComment = info.comments.some(b => {
                    const lower = String(b || '').toLowerCase();
                    return lower.indexOf('metastackr') > -1 || lower.indexOf('submodule synchronization') > -1;
                });
                return (hasMetaCheck || hasMetaComment) ? info : null;
            }, {
                timeoutMs: this.timeoutMs,
                intervalMs: 3000,
                label: `native VCS MetaStackr check or comment on ${owner}/${repoName}#${prNumber}`
            });
            const bodyText = await this.page.locator('body').innerText().catch(() => '');
            const lowerBody = bodyText.toLowerCase();
            const alreadyRendered = lowerBody.indexOf('submodule synchronization') > -1
                || lowerBody.indexOf('metastackr') > -1;
            if(!alreadyRendered) {
                await this.page.reload({waitUntil: 'domcontentloaded'});
                await this.recoverFromGitLabRateLimit();
                await this.waitForUiSettled({expectMetaTab: true, expectSidebarCard: true});
            }
            this.reporter.recordAssertion(
                `Native VCS UI shows MetaStackr check/comment on ${repoName}#${prNumber}`,
                true,
                {checksCount: nativeReady.checks.length, commentsCount: nativeReady.comments.length}
            );
            await this.reporter.saveScreenshot(this.page, `${screenshotPrefix}-native`, `Native VCS checks/comments on ${repoName}#${prNumber}`);
        }

        //wait for chrome extension tab and counter badge
        await this.page.waitForSelector('#metastackr-submodules-tab', {timeout: 20000});
        const badgeText = await this.page.locator('#metastackr-submodules-tab').innerText();
        this.reporter.recordAssertion(
            `Chrome extension MetaStackr tab injected on ${repoName}#${prNumber}`,
            badgeText.indexOf(String(expectedChildren.length)) > -1,
            {tabText: badgeText.trim(), expectedCount: expectedChildren.length}
        );

        if(!isGitLab) {
            const sidebarVisible = await this.page.locator('#metastackr-sidebar-card').isVisible().catch(() => false);
            this.reporter.recordAssertion(
                `Chrome extension parent sidebar card visible on ${repoName}#${prNumber}`,
                sidebarVisible
            );
        }

        await this.page.click('#metastackr-submodules-tab');
        await this.page.waitForSelector('#metastackr-submodules-panel', {state: 'visible', timeout: 15000});

        const matchedRows = await vcs.waitForCondition(async () => {
            const rows = await this.page.locator('#metastackr-submodules-panel .metastackr-grid-row').evaluateAll(els => {
                return els.map(el => {
                    const repoEl = el.querySelector('.col-repo');
                    const pathEl = el.querySelector('.col-path');
                    const statusEl = el.querySelector('.col-status .status-badge');
                    const linkEl = el.querySelector('.col-pr a');
                    return {
                        repo: repoEl ? repoEl.innerText.trim() : '',
                        path: pathEl ? pathEl.innerText.trim() : '',
                        status: statusEl ? statusEl.innerText.trim().toUpperCase() : '',
                        prHref: linkEl ? linkEl.getAttribute('href') : ''
                    };
                });
            });

            const allMatched = expectedChildren.every(exp => {
                const target = exp.repoName.toLowerCase();
                return rows.some(r => {
                    const rLower = r.repo.toLowerCase();
                    const repoMatch = rLower === target
                        || rLower.endsWith(`/${target}`)
                        || (exp.path && r.path === exp.path);
                    const statusMatch = !exp.status || r.status === exp.status.toUpperCase();
                    return repoMatch && statusMatch;
                });
            });
            return allMatched ? rows : null;
        }, {
            timeoutMs: this.timeoutMs,
            intervalMs: 2500,
            label: `MetaStackr UI matrix matching ${JSON.stringify(expectedChildren)}`
        });

        this.reporter.recordAssertion(
            `MetaStackr UI matrix matches expected child PR statuses on ${repoName}#${prNumber}`,
            true,
            {rows: matchedRows}
        );
        await this.waitForUiSettled();
        await this.reporter.saveScreenshot(this.page, `${screenshotPrefix}-matrix`, `MetaStackr matrix on ${repoName}#${prNumber}`);

        if(expectedPolicy) {
            await this.verifyPolicyCheckboxes(expectedPolicy, `${screenshotPrefix}-policy`, `${repoName}#${prNumber}`);
        }
        return matchedRows;
    }

    async verifyPolicyCheckboxes(expectedPolicy, screenshotSlug, prLabel) {
        const details = this.page.locator('#metastackr-submodules-panel .metastackr-settings-details');
        await details.waitFor({state: 'visible', timeout: 10000});
        const isOpen = await details.evaluate(el => el.hasAttribute('open'));
        if(!isOpen) {
            await details.locator('summary').click();
        }

        const actual = await vcs.waitForCondition(async () => {
            const state = await this.page.evaluate(() => {
                const auto = document.getElementById('metastackr-auto-merge-chk');
                const approval = document.getElementById('metastackr-require-approval-chk');
                const subOnly = document.getElementById('metastackr-submodule-only-chk');
                if(!auto || !approval || !subOnly) {
                    return null;
                }
                return {
                    autoMerge: Boolean(auto.checked),
                    requireRootApproval: Boolean(approval.checked),
                    submoduleChangesOnly: Boolean(subOnly.checked)
                };
            });
            if(!state) {
                return null;
            }
            const matches = (expectedPolicy.autoMerge === undefined || state.autoMerge === expectedPolicy.autoMerge)
                && (expectedPolicy.requireRootApproval === undefined || state.requireRootApproval === expectedPolicy.requireRootApproval)
                && (expectedPolicy.submoduleChangesOnly === undefined || state.submoduleChangesOnly === expectedPolicy.submoduleChangesOnly);
            return matches ? state : null;
        }, {
            timeoutMs: Math.min(this.timeoutMs, 20000),
            intervalMs: 1000,
            label: `MetaStackr policy checkboxes matching ${JSON.stringify(expectedPolicy)} on ${prLabel}`
        });

        this.reporter.recordAssertion(
            `Auto-Merge Policy Rules checkboxes match expected config on ${prLabel}`,
            true,
            {expected: expectedPolicy, actual}
        );
        await this.waitForUiSettled();
        await this.reporter.saveScreenshot(this.page, screenshotSlug, `Policy rules UI (${prLabel})`);
    }

    async clickSubmodulePrFromMatrix(childRepoName) {
        const panelVisible = await this.page.locator('#metastackr-submodules-panel').isVisible().catch(() => false);
        if(!panelVisible) {
            await this.page.waitForSelector('#metastackr-submodules-tab', {timeout: 15000});
            await this.page.click('#metastackr-submodules-tab');
            await this.page.waitForSelector('#metastackr-submodules-panel', {state: 'visible', timeout: 15000});
        }

        const link = this.page.locator([
            `#metastackr-submodules-panel a[href*="/${childRepoName}/pull/"]`,
            `#metastackr-submodules-panel a[href*="/${childRepoName}/-/merge_requests/"]`
        ].join(', ')).first();
        await link.waitFor({state: 'visible', timeout: 15000});
        const href = await link.getAttribute('href');
        await Promise.all([
            this.page.waitForURL(url => {
                const s = url.toString();
                return s.indexOf(`/${childRepoName}/pull/`) > -1 || s.indexOf(`/${childRepoName}/-/merge_requests/`) > -1;
            }, {timeout: 20000}),
            link.click()
        ]);
        await vcs.sleep(1500);
        await this.recoverFromGitLabRateLimit();
        this.reporter.log('browser', `Navigated from MetaStackr matrix into child PR: ${href || this.page.url()}`);
        return this.page.url();
    }

    async verifyChildPrUi({owner, childRepoName, childPrNumber, parentRepoName, parentPrNumber, screenshotSlug}) {
        await this.page.waitForSelector('#metastackr-child-pr-banner', {state: 'visible', timeout: 20000});
        const bannerText = await this.page.locator('#metastackr-child-pr-banner').innerText();
        const bannerHref = await this.page.locator('#metastackr-child-pr-banner a').getAttribute('href');

        const linksParent = (bannerHref && bannerHref.indexOf(parentRepoName) > -1)
            || bannerText.indexOf(parentRepoName) > -1;
        this.reporter.recordAssertion(
            `Child PR banner links back to ${parentRepoName}#${parentPrNumber}`,
            linksParent,
            {bannerHref, bannerText: bannerText.trim()}
        );

        await vcs.waitForCondition(async () => {
            const info = vcs.getPrCommentsAndChecks(this.provider, owner, childRepoName, childPrNumber);
            return info.comments.some(c => String(c || '').toLowerCase().indexOf('metastackr') > -1);
        }, {
            timeoutMs: this.timeoutMs,
            intervalMs: 3000,
            label: `native MetaStackr linkage comment on ${childRepoName}#${childPrNumber}`
        });

        const childBodyText = await this.page.locator('body').innerText().catch(() => '');
        const childLower = childBodyText.toLowerCase();
        const hasCommentOnPage = childLower.indexOf('metastackr child') > -1
            || childLower.indexOf('managed by parent meta') > -1;
        const hasSidebarAlready = await this.page.locator('#metastackr-sidebar-card').isVisible().catch(() => false);
        if(!hasCommentOnPage || !hasSidebarAlready) {
            await this.page.reload({waitUntil: 'domcontentloaded'});
            await vcs.sleep(1200);
            await this.recoverFromGitLabRateLimit();
            await this.page.waitForSelector('#metastackr-child-pr-banner', {state: 'visible', timeout: 15000});
        }

        const sidebarCard = this.page.locator('#metastackr-sidebar-card');
        await sidebarCard.waitFor({state: 'visible', timeout: 15000});
        const isIntermediateMeta = await this.page.locator('#metastackr-submodules-tab').isVisible().catch(() => false);
        if(!isIntermediateMeta) {
            const cardText = await sidebarCard.innerText();
            const cardHref = await sidebarCard.locator('a').first().getAttribute('href');
            const cardLinksParent = (cardHref && cardHref.indexOf(parentRepoName) > -1)
                || cardText.indexOf(`#${parentPrNumber}`) > -1;
            this.reporter.recordAssertion(
                `Child PR sidebar card visible and links to ${parentRepoName}#${parentPrNumber}`,
                cardLinksParent,
                {cardHref, cardText: cardText.trim()}
            );
        } else {
            this.reporter.recordAssertion(
                `Intermediate child PR ${childRepoName}#${childPrNumber} displays own MetaStackr sidebar card`,
                true,
                {parentRepoName, parentPrNumber}
            );
        }

        await this.waitForUiSettled({expectChildBanner: true, expectSidebarCard: true});
        await this.reporter.saveScreenshot(this.page, screenshotSlug, `Child PR before merge (${childRepoName}#${childPrNumber})`);
    }

    async mergeCurrentPrInUi(prLabel, screenshotAfterSlug) {
        const isGitLab = this.provider === 'gitlab';
        if(isGitLab) {
            const mergeBtn = this.page.locator([
                '[data-testid="merge-button"]:visible',
                '[data-testid="ready-to-merge-btn"]:visible',
                '[data-testid="merge-immediately-button"]:visible',
                'button.qa-merge-button:visible',
                '.mr-state-widget button:has-text("Merge"):visible',
                'button:has-text("Merge"):visible'
            ].join(', ')).first();
            await mergeBtn.waitFor({state: 'visible', timeout: 20000});
            await mergeBtn.click();

            //handle optional confirmation button if gitlab prompts
            const confirmBtn = this.page.locator('[data-testid="merge-immediately-button"]:visible, button:has-text("Merge immediately"):visible').first();
            if(await confirmBtn.isVisible({timeout: 2000}).catch(() => false)) {
                await confirmBtn.click();
            }

            await vcs.waitForCondition(async () => {
                const bodyText = await this.page.locator('body').innerText();
                return bodyText.indexOf('Merged') > -1;
            }, {
                timeoutMs: 30000,
                intervalMs: 1500,
                label: `GitLab UI merged state for ${prLabel}`
            });
        } else {
            //github PR UI may expose Merge pull request or Squash and merge depending on repo/UI variant
            const primaryMergeBtn = this.page.locator([
                'button:has-text("Merge pull request")',
                'button:has-text("Squash and merge")',
                'button:has-text("Rebase and merge")'
            ].join(', ')).first();
            await primaryMergeBtn.waitFor({state: 'visible', timeout: 20000});
            await primaryMergeBtn.click();

            const confirmMergeBtn = this.page.locator([
                'button:has-text("Confirm merge")',
                'button:has-text("Confirm squash and merge")',
                'button:has-text("Confirm rebase and merge")'
            ].join(', ')).first();
            await confirmMergeBtn.waitFor({state: 'visible', timeout: 10000});
            await confirmMergeBtn.click();

            await vcs.waitForCondition(async () => {
                const badge = await this.page.locator([
                    '[data-component="StateLabel"][data-status="pullMerged"]',
                    'header[class*="PageLayout-Header"] [data-component="StateLabel"]:has-text("Merged")',
                    '[title="Status: Merged"]',
                    '.State--merged'
                ].join(', ')).first().isVisible().catch(() => false);
                return badge;
            }, {
                timeoutMs: 30000,
                intervalMs: 1500,
                label: `GitHub UI merged badge for ${prLabel}`
            });
        }

        await vcs.sleep(1000);
        await this.waitForUiSettled();
        await this.reporter.saveScreenshot(this.page, screenshotAfterSlug, `PR merged in UI (${prLabel})`);
    }

    async returnToParentFromChildUi(expectedParentRepoName) {
        const bannerLink = this.page.locator('#metastackr-child-pr-banner a').first();
        await bannerLink.waitFor({state: 'visible', timeout: 15000});
        await Promise.all([
            this.page.waitForURL(url => url.toString().indexOf(expectedParentRepoName) > -1, {timeout: 20000}),
            bannerLink.click()
        ]);
        await vcs.sleep(1500);
        await this.recoverFromGitLabRateLimit();
        this.reporter.log('browser', `Returned to parent PR via MetaStackr banner: ${this.page.url()}`);
    }

    async waitForPrMergedInUi(prUrl, label, screenshotSlug) {
        await vcs.waitForCondition(async () => {
            await this.navigate(prUrl);
            if(this.provider === 'gitlab') {
                const mergedBadge = await this.page.locator([
                    '[data-testid="issuable-status-badge"]:has-text("Merged")',
                    '[data-testid="status-badge"]:has-text("Merged")',
                    '.issuable-status-box:has-text("Merged")',
                    '.gl-badge:has-text("Merged")',
                    '.mr-state-widget:has-text("Merged")'
                ].join(', ')).first().isVisible().catch(() => false);
                return mergedBadge;
            }
            const ghBadge = await this.page.locator([
                '[data-component="StateLabel"][data-status="pullMerged"]',
                'header[class*="PageLayout-Header"] [data-component="StateLabel"]:has-text("Merged")',
                '[title="Status: Merged"]',
                '.State--merged'
            ].join(', ')).first().isVisible().catch(() => false);
            return ghBadge;
        }, {
            timeoutMs: this.timeoutMs,
            intervalMs: 4000,
            label: `UI merged confirmation for ${label}`
        });
        await this.waitForUiSettled({expectMetaTab: true, expectSidebarCard: true, timeoutMs: 15000}).catch(() => this.waitForUiSettled());
        await this.reporter.saveScreenshot(this.page, screenshotSlug, `Confirmed merged in UI (${label})`);
    }

    async stopTrace() {
        if(!this.context || !this.tracingActive || !this.tracePath) {
            return null;
        }
        this.tracingActive = false;
        fs.mkdirSync(path.dirname(this.tracePath), {recursive: true});
        await this.context.tracing.stop({path: this.tracePath});
        this.reporter.log('browser', `Saved Playwright time-travel trace to ${this.tracePath}`);
        return this.tracePath;
    }

    async close() {
        if(this.context) {
            try {
                await this.stopTrace();
            } catch {
                //ignore trace stop errors during close
            }
            await this.context.close();
            this.context = null;
            this.page = null;
        }
    }
}

module.exports = {BrowserDriver};
