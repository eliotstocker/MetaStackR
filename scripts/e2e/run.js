#!/usr/bin/env node
'use strict';

const fs = require('fs');
const path = require('path');
const {Reporter} = require('./reporter');
const vcs = require('./vcs');
const {cleanupTopology} = require('./topology');
const {BrowserDriver} = require('./browser');
const {runAllScenarios} = require('./scenarios');

function parseArgs(argv) {
    const opts = {
        provider: 'github',
        org: '',
        server: 'https://api.metastac.kr',
        githubWebhooks: false,
        visibility: 'public',
        bin: '',
        noBuild: false,
        interactive: false,
        keep: false,
        headless: false,
        login: false,
        outputDir: '',
        prefix: '',
        timeoutMs: 90000,
        help: false
    };

    for(let i = 0; i < argv.length; i++) {
        const arg = argv[i];
        if(arg === '-p' || arg === '--provider') {
            opts.provider = String(argv[++i] || '').toLowerCase();
        } else if(arg === '-o' || arg === '--org' || arg === '--group' || arg === '-g') {
            opts.org = argv[++i] || '';
        } else if(arg === '-s' || arg === '--server') {
            opts.server = argv[++i] || '';
        } else if(arg === '--github-webhooks') {
            opts.githubWebhooks = true;
        } else if(arg === '--visibility') {
            opts.visibility = argv[++i] || 'public';
        } else if(arg === '--bin') {
            opts.bin = path.resolve(argv[++i] || '');
        } else if(arg === '--no-build') {
            opts.noBuild = true;
        } else if(arg === '-i' || arg === '--interactive') {
            opts.interactive = true;
        } else if(arg === '--keep') {
            opts.keep = true;
        } else if(arg === '--headless') {
            opts.headless = true;
        } else if(arg === '--login') {
            opts.login = true;
        } else if(arg === '--output-dir') {
            opts.outputDir = path.resolve(argv[++i] || '');
        } else if(arg === '--prefix') {
            opts.prefix = argv[++i] || '';
        } else if(arg === '--timeout') {
            const sec = parseInt(argv[++i], 10);
            if(!isNaN(sec) && sec > 0) {
                opts.timeoutMs = sec * 1000;
            }
        } else if(arg === '-h' || arg === '--help') {
            opts.help = true;
        } else {
            throw new Error(`Unknown option: ${arg}`);
        }
    }

    if(!opts.prefix) {
        const rand = Math.floor(1000 + Math.random() * 9000);
        opts.prefix = `ms-e2e-${Date.now().toString(36)}-${rand}`;
    }

    if(!opts.outputDir) {
        const stamp = new Date().toISOString().replace(/[:.]/g, '-');
        opts.outputDir = path.resolve(__dirname, '..', '..', 'e2e-reports', `${stamp}-${opts.provider}`);
    }

    return opts;
}

function showHelp() {
    console.log(`MetaStackr End-to-End Acceptance Suite

Usage:
  node scripts/e2e/run.js [options]

Options:
  -p, --provider <github|gitlab>   Target VCS provider (default: github)
  -o, --org <org/group>            GitHub org or GitLab group (default: current user)
  -s, --server <url>               MetaStackr backend URL (default: https://api.metastac.kr)
      --github-webhooks            Register per-repo GitHub webhooks instead of relying only on GitHub App
      --visibility <public|private> Repository visibility (default: public)
      --bin <path>                 Path to git-meta binary (default: builds ./git-meta from this repo)
      --no-build                   Use existing ./git-meta without rebuilding
  -i, --interactive                Pause before closing browser and cleaning up repos
      --keep                       Keep remote repos and local workspace after run
      --headless                   Run Chromium with --headless=new (extensions still load)
      --login                      Open browser profile to sign into GitHub/GitLab and exit
      --output-dir <dir>           Report and screenshot directory (default: e2e-reports/<timestamp>-<provider>)
      --prefix <name>              Prefix for created repositories
      --timeout <seconds>          Polling timeout for webhooks/UI/auto-merge (default: 90)
  -h, --help                       Show this help message
`);
}

function pauseForInspection(promptText) {
    console.log(`\n${promptText}`);
    return new Promise(resolve => {
        if(!process.stdin.isTTY) {
            resolve();
            return;
        }
        process.stdin.resume();
        process.stdin.once('data', () => {
            process.stdin.pause();
            resolve();
        });
    });
}

async function main() {
    const opts = parseArgs(process.argv.slice(2));
    if(opts.help) {
        showHelp();
        process.exit(0);
    }

    const repoRoot = path.resolve(__dirname, '..', '..');
    const extensionPath = path.join(repoRoot, 'extensions', 'chrome');
    const profileDir = path.join(repoRoot, 'scratch', 'playwright-demo-profile');

    if(!fs.existsSync(extensionPath)) {
        throw new Error(`Chrome extension directory missing at ${extensionPath}`);
    }

    try {
        require('playwright');
    } catch {
        throw new Error('Playwright module not found. Install playwright before running E2E tests.');
    }

    if(opts.login) {
        const loginReporter = new Reporter(opts.outputDir, {provider: opts.provider, mode: 'login'});
        const browser = new BrowserDriver({
            extensionPath,
            profileDir,
            headless: false,
            provider: opts.provider,
            reporter: loginReporter
        });
        await browser.start();
        await browser.openLogin();
        await browser.close();
        console.log(`Saved ${opts.provider} browser profile to ${profileDir}`);
        process.exit(0);
    }

    const reporter = new Reporter(opts.outputDir, {
        provider: opts.provider,
        server: opts.server,
        githubWebhooks: opts.githubWebhooks,
        visibility: opts.visibility,
        prefix: opts.prefix,
        interactive: opts.interactive,
        keep: opts.keep
    });

    const ctx = {
        repoRoot,
        provider: opts.provider,
        org: opts.org,
        owner: '',
        server: opts.server,
        githubWebhooks: opts.githubWebhooks,
        visibility: opts.visibility,
        prefix: opts.prefix,
        workspace: path.join(repoRoot, 'scratch', opts.prefix),
        timeoutMs: opts.timeoutMs,
        binPath: '',
        repos: {},
        createdRepos: [],
        cleanedUp: false,
        reporter,
        browser: null
    };

    let exitCode = 0;
    let signalHandled = false;

    const handleSignal = sig => {
        if(signalHandled) {
            return;
        }
        signalHandled = true;
        reporter.log('warn', `Received ${sig}, aborting run and cleaning up...`);
        reporter.finish('aborted');
        if(!opts.keep) {
            cleanupTopology(ctx);
        }
        const paths = reporter.writeReports();
        console.log(`Report HTML: ${paths.htmlPath}`);
        console.log(`Report JSON: ${paths.jsonPath}`);
        process.exit(130);
    };

    process.on('SIGINT', handleSignal.bind(null, 'SIGINT'));
    process.on('SIGTERM', handleSignal.bind(null, 'SIGTERM'));

    try {
        await reporter.step('preflight-1-binary-and-auth', 'Build local git-meta binary and verify VCS CLI auth', () => {
            if(opts.bin) {
                if(!fs.existsSync(opts.bin)) {
                    throw new Error(`Specified --bin path does not exist: ${opts.bin}`);
                }
                ctx.binPath = opts.bin;
            } else if(opts.noBuild) {
                const defaultBin = path.join(repoRoot, 'git-meta');
                if(!fs.existsSync(defaultBin)) {
                    throw new Error(`--no-build passed but ${defaultBin} does not exist`);
                }
                ctx.binPath = defaultBin;
            } else {
                ctx.binPath = vcs.buildLocalBinary(repoRoot, reporter);
            }
            reporter.meta.binPath = ctx.binPath;

            vcs.checkAuth(opts.provider, {keep: opts.keep});
            ctx.owner = vcs.resolveOwner(opts.provider, opts.org);
            reporter.meta.owner = ctx.owner;
            reporter.recordAssertion(`Authenticated as ${ctx.owner} on ${opts.provider}`, true);
        });

        ctx.browser = new BrowserDriver({
            extensionPath,
            profileDir,
            headless: opts.headless,
            provider: opts.provider,
            reporter,
            timeoutMs: opts.timeoutMs,
            tracePath: path.join(reporter.outputDir, 'trace.zip')
        });

        await reporter.step('preflight-2-browser', 'Launch Chromium with MetaStackr extension and verify login', async () => {
            await ctx.browser.start();
            await ctx.browser.assertAuthenticated(!opts.org ? ctx.owner : '');
        });

        await runAllScenarios(ctx);
        reporter.finish('passed');
    } catch(err) {
        exitCode = 1;
        if(ctx.browser && ctx.browser.page && !ctx.browser.page.isClosed()) {
            try {
                await reporter.saveScreenshot(ctx.browser.page, 'failure-state', `Failure state: ${err.message}`);
            } catch {
                //ignore screenshot errors during failure teardown
            }
        }
        if(!reporter.error) {
            reporter.error = {message: err.message, stack: err.stack};
        }
        reporter.finish('failed');
        reporter.log('error', `Run stopped at first failure: ${err.message}`);
        if(err.isAuthError) {
            console.error(`\n[AUTH REQUIRED]\n${err.message}\n`);
        }
    } finally {
        if(ctx.browser) {
            try {
                const traceFile = await ctx.browser.stopTrace();
                if(traceFile) {
                    reporter.meta.tracePath = traceFile;
                }
            } catch(traceErr) {
                reporter.log('warn', `Error saving Playwright trace: ${traceErr.message}`);
            }
        }

        let paths = reporter.writeReports();
        if(opts.interactive && ctx.browser) {
            console.log(`\nInteractive mode active.`);
            console.log(`Report HTML: ${paths.htmlPath}`);
            console.log(`Report JSON: ${paths.jsonPath}`);
            if(reporter.meta.tracePath) {
                console.log(`Trace Viewer: npx playwright show-trace ${reporter.meta.tracePath}`);
            }
            await pauseForInspection('Press [Enter] to close browser and clean up repositories...');
        }

        if(ctx.browser) {
            try {
                await ctx.browser.close();
            } catch(closeErr) {
                reporter.log('warn', `Error closing browser: ${closeErr.message}`);
            }
        }

        if(!opts.keep) {
            cleanupTopology(ctx);
        } else {
            reporter.cleanup = {status: 'skipped (--keep)'};
            reporter.log('cleanup', 'Skipping repository cleanup because --keep was set');
        }

        paths = reporter.writeReports();
        console.log(`\nE2E Status: ${reporter.status.toUpperCase()}`);
        console.log(`Report HTML: ${paths.htmlPath}`);
        console.log(`Report JSON: ${paths.jsonPath}`);
        if(reporter.meta.tracePath) {
            console.log(`Trace Viewer: npx playwright show-trace ${reporter.meta.tracePath}`);
        }
    }

    process.exit(exitCode);
}

main().catch(err => {
    console.error(`Fatal E2E runner error: ${err.message}`);
    process.exit(1);
});
