#!/usr/bin/env node
'use strict';

const fs = require('fs');
const path = require('path');
const {execFileSync, execSync} = require('child_process');

function parseArgs() {
    const args = process.argv.slice(2);
    const options = {
        provider: 'github',
        org: '',
        demoNumber: null,
        prefix: '',
        visibility: 'public',
        workspace: '',
        outputDir: path.resolve(__dirname, '..', 'scratch', 'demo-recordings'),
        server: 'https://api.metastac.kr',
        headless: false,
        clean: true,
        keep: false,
        login: false,
        help: false
    };

    for(let i = 0; i < args.length; i++) {
        const arg = args[i];
        if(arg === '-p' || arg === '--provider') {
            options.provider = (args[++i] || '').toLowerCase();
        } else if(arg === '-o' || arg === '--org' || arg === '--group' || arg === '-g') {
            options.org = args[++i] || '';
        } else if(arg === '-n' || arg === '--demo-number' || arg === '--number') {
            options.demoNumber = parseInt(args[++i], 10);
        } else if(arg === '-s' || arg === '--server') {
            options.server = args[++i] || 'https://api.metastac.kr';
        } else if(arg === '--prefix') {
            options.prefix = args[++i] || '';
        } else if(arg === '--visibility') {
            options.visibility = args[++i] || 'public';
        } else if(arg === '-w' || arg === '--workspace') {
            options.workspace = args[++i];
        } else if(arg === '--output-dir') {
            options.outputDir = path.resolve(args[++i]);
        } else if(arg === '--headless') {
            options.headless = true;
        } else if(arg === '--login' || arg === '--auth') {
            options.login = true;
        } else if(arg === '--clean') {
            options.clean = true;
            options.keep = false;
        } else if(arg === '--keep') {
            options.keep = true;
            options.clean = false;
        } else if(arg === '-h' || arg === '--help') {
            options.help = true;
        }
    }

    if(!options.prefix) {
        if(options.demoNumber !== null && !isNaN(options.demoNumber)) {
            options.prefix = `metastore-${options.demoNumber}`;
        } else {
            options.prefix = 'metastore';
        }
    }

    if(!options.workspace) {
        options.workspace = path.resolve(__dirname, '..', 'scratch', options.prefix);
    }

    return options;
}

function showHelp() {
    console.log(`
MetaStackr Synchronized Demo Recorder
=====================================
Records a synchronized Asciinema terminal session (.cast) and Playwright browser video (.webm)
using identical repo topology and milestone timing on GitHub or GitLab.

Usage:
  node scripts/record_meta_demo.js [options]

Options:
  -p, --provider <github|gitlab>  VCS provider (default: github)
  -n, --demo-number <number>      Optional numeric suffix for prefix
  -o, --org <org/group>           VCS organization or GitLab group (default: authenticated user)
  -s, --server <url>              MetaStackr backend URL (default: https://api.metastac.kr)
  --prefix <name>                 Repo name prefix (default: metastore)
  --visibility <public|private>   Remote repo visibility (default: public)
  -w, --workspace <dir>           Local workspace dir (default: scratch/<prefix>)
  --output-dir <dir>              Output dir (default: scratch/demo-recordings)
  --keep                          Keep remote and local repos after recording
  --clean                         Delete remote and local repos after recording (default: true)
  --login                         Open browser to sign into GitHub/GitLab and save profile
  --headless                      Run browser with --headless=new
  -h, --help                      Show this help message
`);
}

function sleepMs(ms) {
    return new Promise(resolve => setTimeout(resolve, ms));
}

function sleepSyncMs(ms) {
    if(ms < 1) {
        return;
    }
    Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, ms);
}

function runExecFile(bin, args, cwd, extraEnv = {}) {
    const isVcsCli = bin === 'glab' || bin === 'gh';
    const maxAttempts = isVcsCli ? 4 : 1;
    let lastRes = null;
    for(let attempt = 0; attempt < maxAttempts; attempt++) {
        const start = Date.now();
        try {
            const stdout = execFileSync(bin, args, {
                cwd,
                encoding: 'utf-8',
                timeout: 120000,
                stdio: ['ignore', 'pipe', 'pipe'],
                env: {...process.env, ...extraEnv}
            });
            return {exitCode: 0, durationMs: Date.now() - start, stdout: stdout || '', stderr: ''};
        } catch(err) {
            lastRes = {
                exitCode: typeof err.status === 'number' ? err.status : 1,
                durationMs: Date.now() - start,
                stdout: err.stdout ? String(err.stdout) : '',
                stderr: err.stderr ? String(err.stderr) : (err.message || '')
            };
            const combined = `${lastRes.stderr}\n${lastRes.stdout}`;
            const rateLimited = combined.indexOf('HTTP 429') > -1
                || combined.indexOf('rate limit') > -1
                || combined.indexOf('Retry later') > -1;
            if(!rateLimited || attempt >= maxAttempts - 1) {
                return lastRes;
            }
            sleepSyncMs((attempt + 1) * 8000);
        }
    }
    return lastRes;
}

class DemoClock {
    constructor() {
        this.epoch = null;
    }

    start() {
        this.epoch = Date.now();
    }

    elapsed() {
        if(!this.epoch) {
            return 0;
        }
        return parseFloat(((Date.now() - this.epoch) / 1000).toFixed(6));
    }

    async waitUntil(targetSeconds) {
        if(!this.epoch) {
            return;
        }
        const diff = targetSeconds * 1000 - (Date.now() - this.epoch);
        if(diff > 0) {
            await sleepMs(diff);
        }
    }
}

class AsciicastRecorder {
    constructor(outputFilePath, clock, width = 104, height = 30) {
        this.outputFilePath = outputFilePath;
        this.clock = clock;
        this.width = width;
        this.height = height;

        const header = {
            version: 2,
            width: this.width,
            height: this.height,
            timestamp: Math.floor(Date.now() / 1000),
            env: {SHELL: '/bin/zsh', TERM: 'xterm-256color'}
        };

        fs.mkdirSync(path.dirname(outputFilePath), {recursive: true});
        fs.writeFileSync(outputFilePath, `${JSON.stringify(header)}\n`);
    }

    recordOutput(text) {
        process.stdout.write(text);
        const line = JSON.stringify([this.clock.elapsed(), 'o', text]);
        fs.appendFileSync(this.outputFilePath, `${line}\n`);
    }

    renderPrompt(repoName = 'metastore-root', branchName = 'main') {
        const prompt = `\r\n\x1b[38;5;39m➜\x1b[0m \x1b[1;32m${repoName}\x1b[0m \x1b[38;5;214mgit:(\x1b[1;31m${branchName}\x1b[38;5;214m)\x1b[0m \x1b[38;5;39m$\x1b[0m `;
        this.recordOutput(prompt);
    }

    async typeCommand(cmdText, typingDurationMs = 950) {
        const len = Math.max(1, cmdText.length);
        const delayPerChar = Math.max(12, Math.floor(typingDurationMs / len));
        for(const char of cmdText) {
            this.recordOutput(char);
            await sleepMs(delayPerChar);
        }
        await sleepMs(160);
        this.recordOutput('\r\n');
    }

    async executeCommand(cmdStr, cwd, {
        targetStart = null,
        targetEnd = null,
        branch = 'main',
        repoName = 'metastore-root'
    } = {}) {
        if(targetStart !== null) {
            await this.clock.waitUntil(targetStart);
        }

        this.renderPrompt(repoName, branch);
        await sleepMs(220);

        const typingDuration = Math.min(1300, Math.max(600, cmdStr.length * 20));
        await this.typeCommand(cmdStr, typingDuration);

        let output = '';
        try {
            output = execSync(cmdStr, {
                cwd,
                env: {
                    ...process.env,
                    FORCE_COLOR: '1',
                    CLICOLOR_FORCE: '1',
                    PAGER: 'cat'
                },
                encoding: 'utf-8',
                stdio: ['pipe', 'pipe', 'pipe']
            });
        } catch(err) {
            output = (err.stdout ? err.stdout.toString() : '') + (err.stderr ? err.stderr.toString() : err.message);
        }

        if(output) {
            const formatted = output.replace(/\r?\n/g, '\r\n');
            this.recordOutput(formatted);
            if(!formatted.endsWith('\r\n')) {
                this.recordOutput('\r\n');
            }
        }

        if(targetEnd !== null) {
            await this.clock.waitUntil(targetEnd);
        }
        return output;
    }
}

function verifyPrerequisites(provider) {
    console.log('\nVerifying prerequisites...');
    const repoRoot = path.resolve(__dirname, '..');
    const localBinary = path.join(repoRoot, 'git-meta');
    if(!fs.existsSync(localBinary)) {
        console.log('Building local git-meta binary...');
        const buildRes = runExecFile('go', ['build', '-o', localBinary, './cmd/git-meta'], repoRoot);
        if(buildRes.exitCode !== 0) {
            throw new Error(`Failed building git-meta: ${buildRes.stderr || buildRes.stdout}`);
        }
    }
    process.env.PATH = `${repoRoot}:${process.env.PATH || ''}`;
    console.log(`  git-meta binary: ${localBinary}`);

    if(provider === 'github') {
        const res = runExecFile('gh', ['auth', 'status'], repoRoot);
        if(res.exitCode !== 0) {
            throw new Error(`gh CLI is not authenticated: ${res.stderr}`);
        }
        console.log('  gh CLI authenticated');
    } else if(provider === 'gitlab') {
        const res = runExecFile('glab', ['auth', 'status'], repoRoot);
        if(res.exitCode !== 0) {
            throw new Error(`glab CLI is not authenticated: ${res.stderr}`);
        }
        console.log('  glab CLI authenticated');
    } else {
        throw new Error(`Unsupported provider: ${provider}`);
    }

    require('playwright');
    const extensionPath = path.join(repoRoot, 'extensions', 'chrome');
    if(!fs.existsSync(extensionPath)) {
        throw new Error(`Chrome extension missing at ${extensionPath}`);
    }
    console.log(`  Chrome extension: ${extensionPath}`);
}

function deleteRemoteRepo(provider, owner, repoName) {
    const fullRepo = owner ? `${owner}/${repoName}` : repoName;
    if(provider === 'github') {
        const res = runExecFile('gh', ['repo', 'delete', fullRepo, '--yes'], process.cwd());
        return {ok: res.exitCode === 0, error: res.stderr || res.stdout};
    }

    //use glab api directly rather than glab repo delete to avoid silent retryablehttp 429 hangs
    const encoded = encodeURIComponent(fullRepo);
    const delRes = runExecFile('glab', ['api', '-X', 'DELETE', `projects/${encoded}`], process.cwd());

    //best-effort immediate permanent purge if gitlab placed the project in delayed deletion
    const searchRes = runExecFile('glab', ['api', `projects?owned=true&search=${encodeURIComponent(repoName)}`], process.cwd());
    if(searchRes.exitCode === 0 && searchRes.stdout.trim()) {
        try {
            const projects = JSON.parse(searchRes.stdout);
            for(const proj of projects) {
                const pathName = String(proj.path_with_namespace || '');
                const lower = pathName.toLowerCase();
                if(lower.indexOf(fullRepo.toLowerCase()) === 0 && (proj.marked_for_deletion_on || lower.indexOf('deletion_scheduled') > -1)) {
                    runExecFile('glab', [
                        'api', '-X', 'DELETE',
                        `projects/${proj.id}?permanently_remove=true&full_path=${encodeURIComponent(pathName)}`
                    ], process.cwd());
                }
            }
        } catch {
            //ignore delayed deletion purge failures on plans that restrict immediate purge
        }
    }
    return {ok: delRes.exitCode === 0, error: delRes.stderr || delRes.stdout};
}

function cleanupDemoEnvironment(provider, owner, repoNames, workspace) {
    console.log('\nCleaning up remote and local demo repositories...');
    const failed = [];
    for(const repoName of repoNames) {
        const res = deleteRemoteRepo(provider, owner, repoName);
        if(res.ok) {
            console.log(`  deleted remote ${owner}/${repoName}`);
        } else if(String(res.error || '').toLowerCase().indexOf('not found') < 0 && String(res.error || '').indexOf('404') < 0) {
            failed.push({repoName, error: res.error});
        }
    }
    if(workspace && fs.existsSync(workspace)) {
        fs.rmSync(workspace, {recursive: true, force: true});
        console.log(`  removed workspace ${workspace}`);
    }
    if(failed.length > 0) {
        console.warn('  cleanup warnings:', failed);
    }
}

async function bootstrapRepositories(options) {
    console.log(`\nBootstrapping demo repositories for [${options.provider.toUpperCase()}]...`);
    const {provider, org, prefix, visibility, workspace, server} = options;

    const rootRepoName = `${prefix}-root`;
    const sub1RepoName = `${prefix}-orders`;
    const sub2RepoName = `${prefix}-payments`;

    let owner = org;
    if(!owner) {
        if(provider === 'github') {
            owner = execSync('gh api user --jq .login', {encoding: 'utf-8'}).trim();
        } else {
            const userJson = JSON.parse(execSync('glab api user', {encoding: 'utf-8'}));
            owner = userJson.username || userJson.nickname || '';
        }
    }
    if(!owner) {
        throw new Error(`Could not determine authenticated owner for ${provider}`);
    }

    console.log(`  owner:     ${owner}`);
    console.log(`  repos:     ${rootRepoName}, ${sub1RepoName}, ${sub2RepoName}`);
    console.log(`  workspace: ${workspace}`);

    fs.rmSync(workspace, {recursive: true, force: true});
    fs.mkdirSync(workspace, {recursive: true});

    const rootLocalDir = path.join(workspace, rootRepoName);
    const sub1LocalDir = path.join(workspace, sub1RepoName);
    const sub2LocalDir = path.join(workspace, sub2RepoName);

    deleteRemoteRepo(provider, owner, sub1RepoName);
    deleteRemoteRepo(provider, owner, sub2RepoName);
    deleteRemoteRepo(provider, owner, rootRepoName);

    const createRemoteRepo = repoName => {
        const fullRepo = `${owner}/${repoName}`;
        console.log(`  creating remote ${fullRepo}...`);
        if(provider === 'github') {
            const res = runExecFile('gh', ['repo', 'create', fullRepo, `--${visibility}`], process.cwd());
            if(res.exitCode !== 0) {
                throw new Error(`Failed creating GitHub repo ${fullRepo}: ${res.stderr || res.stdout}`);
            }
            return;
        }
        const visFlag = visibility === 'private' ? '--private' : '--public';
        const args = ['repo', 'create', repoName, visFlag, '--skipGitInit'];
        if(org) {
            args.push('--group', org);
        }
        const res = runExecFile('glab', args, process.cwd());
        if(res.exitCode !== 0) {
            throw new Error(`Failed creating GitLab repo ${fullRepo}: ${res.stderr || res.stdout}`);
        }
    };

    createRemoteRepo(sub1RepoName);
    createRemoteRepo(sub2RepoName);
    createRemoteRepo(rootRepoName);

    const getRemoteURL = repoName => provider === 'github'
        ? `https://github.com/${owner}/${repoName}.git`
        : `git@gitlab.com:${owner}/${repoName}.git`;

    const sub1RemoteURL = getRemoteURL(sub1RepoName);
    const sub2RemoteURL = getRemoteURL(sub2RepoName);
    const rootRemoteURL = getRemoteURL(rootRepoName);

    const initGitRepo = (dir, remoteURL, commitMsg) => {
        fs.rmSync(path.join(dir, '.git'), {recursive: true, force: true});
        execSync('git init -b main', {cwd: dir, stdio: 'ignore'});
        execSync(`git remote add origin ${remoteURL}`, {cwd: dir, stdio: 'ignore'});
        execSync('git add .', {cwd: dir, stdio: 'ignore'});
        execSync(`git commit -m "${commitMsg}"`, {cwd: dir, stdio: 'ignore'});
    };

    const pushWithRetry = (dir, name, maxRetries = 6) => {
        for(let i = 0; i < maxRetries; i++) {
            const res = runExecFile('git', ['push', '-u', 'origin', 'main', '--force'], dir);
            if(res.exitCode === 0) {
                return;
            }
            if(i === maxRetries - 1) {
                throw new Error(`Failed pushing ${name}: ${res.stderr || res.stdout}`);
            }
            sleepSyncMs(2000);
        }
    };

    const addSubmoduleWithRetry = (dir, remoteURL, subPath, maxRetries = 6) => {
        for(let i = 0; i < maxRetries; i++) {
            const res = runExecFile('git', ['submodule', 'add', '--force', '-b', 'main', remoteURL, subPath], dir);
            if(res.exitCode === 0) {
                return;
            }
            if(i === maxRetries - 1) {
                throw new Error(`Failed adding submodule ${subPath}: ${res.stderr || res.stdout}`);
            }
            sleepSyncMs(2000);
        }
    };

    //1. Orders service submodule
    fs.mkdirSync(path.join(sub1LocalDir, 'handlers'), {recursive: true});
    fs.writeFileSync(path.join(sub1LocalDir, 'go.mod'), `module ${prefix}/orders\n\ngo 1.22\n`);
    fs.writeFileSync(path.join(sub1LocalDir, 'main.go'), `package main

import (
\t"fmt"
\t"net/http"
)

func main() {
\tfmt.Println("Orders Service running on :8081")
\thttp.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
\t\tw.Write([]byte("{\\"status\\":\\"ok\\",\\"orders\\":[]}"))
\t})
\t_ = http.ListenAndServe(":8081", nil)
}
`);
    fs.writeFileSync(path.join(sub1LocalDir, 'handlers', 'order.go'), `package handlers

type OrderItem struct {
\tID       string  \`json:"id"\`
\tQuantity int     \`json:"qty"\`
\tPrice    float64 \`json:"price"\`
}

func CalculateSubtotal(items []OrderItem) float64 {
\tvar total float64
\tfor _, it := range items {
\t\ttotal += it.Price * float64(it.Quantity)
\t}
\treturn total
}
`);
    fs.writeFileSync(path.join(sub1LocalDir, 'README.md'), '# Orders Microservice\n\nHandles cart and checkout order processing.\n');
    initGitRepo(sub1LocalDir, sub1RemoteURL, 'feat(orders): initial orders microservice setup');
    pushWithRetry(sub1LocalDir, sub1RepoName);

    //2. Payments service submodule
    fs.mkdirSync(path.join(sub2LocalDir, 'routes'), {recursive: true});
    fs.writeFileSync(path.join(sub2LocalDir, 'package.json'), JSON.stringify({
        name: 'payments-service',
        version: '1.0.0',
        description: 'Payment gateway integration service',
        main: 'index.js'
    }, null, 2));
    fs.writeFileSync(path.join(sub2LocalDir, 'index.js'), `const express = require('express');
const app = express();
app.use(express.json());

app.get('/health', (req, res) => res.json({status: 'payments-healthy'}));
app.listen(8082, () => console.log('Payments Service listening on :8082'));
`);
    fs.writeFileSync(path.join(sub2LocalDir, 'routes', 'payment.js'), `module.exports = {
    processPayment: async (amount, currency = 'USD') => {
        console.log(\`Processing \${amount} \${currency}\`);
        return {success: true, txnId: 'txn_' + Date.now()};
    }
};
`);
    fs.writeFileSync(path.join(sub2LocalDir, 'README.md'), '# Payments Microservice\n\nIntegrates payment gateways.\n');
    initGitRepo(sub2LocalDir, sub2RemoteURL, 'feat(payments): initial payment gateway setup');
    pushWithRetry(sub2LocalDir, sub2RepoName);

    //3. Parent meta-repository
    fs.mkdirSync(rootLocalDir, {recursive: true});
    fs.writeFileSync(path.join(rootLocalDir, 'README.md'), '# MetaStore Platform\n\nUnified meta-repository orchestrating orders and payments via MetaStackr.\n');
    fs.writeFileSync(path.join(rootLocalDir, 'docker-compose.yml'), `version: '3.8'
services:
  orders:
    build: ./services/orders
    ports: ["8081:8081"]
  payments:
    build: ./services/payments
    ports: ["8082:8082"]
`);
    initGitRepo(rootLocalDir, rootRemoteURL, 'chore(meta): initialize meta-repository baseline');

    fs.mkdirSync(path.join(rootLocalDir, 'services'), {recursive: true});
    addSubmoduleWithRetry(rootLocalDir, sub1RemoteURL, 'services/orders');
    addSubmoduleWithRetry(rootLocalDir, sub2RemoteURL, 'services/payments');

    //ensure submodules start attached to main rather than detached HEAD
    execSync('git checkout main', {cwd: path.join(rootLocalDir, 'services', 'orders'), stdio: 'ignore'});
    execSync('git checkout main', {cwd: path.join(rootLocalDir, 'services', 'payments'), stdio: 'ignore'});
    execSync('git add . && git commit -m "chore(meta): link orders and payments submodules"', {cwd: rootLocalDir, stdio: 'ignore'});
    pushWithRetry(rootLocalDir, rootRepoName);

    //4. Onboard to MetaStackr
    console.log('  onboarding via git meta init...');
    const initArgs = ['init', '--server', server, '--json'];
    if(provider === 'github') {
        initArgs.push('--skip-webhooks');
    }
    const initRes = runExecFile('git-meta', initArgs, rootLocalDir);
    if(initRes.exitCode !== 0) {
        throw new Error(`git meta init failed: ${initRes.stderr || initRes.stdout}`);
    }

    //commit AGENTS.md / .agents/AGENTS.md generated by git meta init so feature branches stay clean
    const dirtyRes = runExecFile('git', ['status', '--porcelain'], rootLocalDir);
    if(dirtyRes.stdout.trim().length > 0) {
        execSync('git add -A && git commit -m "chore: onboard MetaStackr AGENTS.md"', {cwd: rootLocalDir, stdio: 'ignore'});
        pushWithRetry(rootLocalDir, rootRepoName);
    }

    //5. Configure deterministic auto-merge policy rules
    console.log('  configuring Auto-Merge Policy Rules...');
    const cfgRes = runExecFile('git-meta', [
        'config',
        '--server', server,
        '--auto-merge', 'true',
        '--require-root-approval', 'false',
        '--submodule-changes-only', 'true',
        '--merge-method', 'merge',
        '--json'
    ], rootLocalDir);
    if(cfgRes.exitCode !== 0) {
        throw new Error(`git meta config failed: ${cfgRes.stderr || cfgRes.stdout}`);
    }

    console.log('Repositories bootstrapped and onboarded.\n');
    return {
        owner,
        rootRepoName,
        sub1RepoName,
        sub2RepoName,
        rootLocalDir,
        sub1LocalDir,
        sub2LocalDir,
        rootRemoteURL,
        sub1RemoteURL,
        sub2RemoteURL
    };
}

class BrowserRecorder {
    constructor(outputDir, extensionPath, clock, provider, headless = false) {
        this.outputDir = outputDir;
        this.rawVideoDir = path.join(outputDir, `raw-video-${provider}`);
        this.extensionPath = extensionPath;
        this.clock = clock;
        this.provider = provider;
        this.headless = headless;
        this.userDataDir = path.resolve(__dirname, '..', 'scratch', 'playwright-demo-profile');
        this.context = null;
        this.warmupPage = null;
        this.warmupVideo = null;
        this.page = null;
        this.recordedVideo = null;
    }

    async start() {
        const playwright = require('playwright');
        fs.rmSync(this.rawVideoDir, {recursive: true, force: true});
        fs.mkdirSync(this.rawVideoDir, {recursive: true});
        //clear cached MV3 service worker bytecode so latest extension edits load immediately
        fs.rmSync(path.join(this.userDataDir, 'Default', 'Service Worker'), {recursive: true, force: true});

        const args = [
            `--disable-extensions-except=${this.extensionPath}`,
            `--load-extension=${this.extensionPath}`
        ];
        if(this.headless) {
            args.push('--headless=new');
        }

        console.log(`\nLaunching Chromium (${this.headless ? 'headless' : 'headed'}) with MetaStackr extension...`);
        this.context = await playwright.chromium.launchPersistentContext(this.userDataDir, {
            headless: false,
            viewport: {width: 1280, height: 720},
            recordVideo: {dir: this.rawVideoDir, size: {width: 1280, height: 720}},
            args
        });

        const pages = this.context.pages();
        this.warmupPage = pages.length > 0 ? pages[0] : await this.context.newPage();
        this.warmupVideo = this.warmupPage.video();
    }

    async verifyAuthAndWarmup(repoWebURL) {
        await this.warmupPage.goto(repoWebURL, {waitUntil: 'domcontentloaded', timeout: 30000});
        await sleepMs(1000);
        await this.recoverFromGitLabRateLimit(this.warmupPage);

        const url = this.warmupPage.url().toLowerCase();
        const isLogin = url.indexOf('/login') > -1
            || url.indexOf('/users/sign_in') > -1
            || url.indexOf('/sessions/two-factor') > -1;
        if(isLogin) {
            throw new Error(`Browser profile is not signed into ${this.provider} (at ${url}). Run: node scripts/record_meta_demo.js --provider ${this.provider} --login`);
        }
    }

    async startRecordedSession(startUrl) {
        //open fresh page right at t=0.00s so video timestamps match the asciicast clock
        this.page = await this.context.newPage();
        this.recordedVideo = this.page.video();
        if(this.warmupPage && !this.warmupPage.isClosed()) {
            await this.warmupPage.close();
        }
        this.clock.start();
        await this.navigateTo(startUrl, {waitUntilSettled: false});
    }

    async recoverFromGitLabRateLimit(targetPage = this.page) {
        if(this.provider !== 'gitlab' || !targetPage) {
            return;
        }
        for(let attempt = 0; attempt < 4; attempt++) {
            const text = await targetPage.locator('body').innerText().catch(() => '');
            if(text.indexOf('Rate limit exceeded') < 0) {
                return;
            }
            console.log(`  GitLab rate limit page detected; waiting 20s (attempt ${attempt + 1}/4)...`);
            await sleepMs(20000);
            await targetPage.reload({waitUntil: 'domcontentloaded', timeout: 30000}).catch(() => {});
            await sleepMs(1200);
        }
    }

    async waitForUiSettled({expectMetaTab = false, expectChildBanner = false, timeoutMs = 20000} = {}) {
        await this.page.waitForLoadState('load', {timeout: 15000}).catch(() => {});
        await this.page.waitForLoadState('networkidle', {timeout: 3500}).catch(() => {});
        await this.page.evaluate(() => document.fonts ? document.fonts.ready : Promise.resolve()).catch(() => {});
        if(expectMetaTab) {
            await this.page.waitForSelector('#metastackr-submodules-tab', {state: 'visible', timeout: timeoutMs});
        }
        if(expectChildBanner) {
            await this.page.waitForSelector('#metastackr-child-pr-banner', {state: 'visible', timeout: timeoutMs});
        }
        await this.page.evaluate(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)))).catch(() => {});
    }

    async initMousePointer() {
        await this.page.evaluate(() => {
            if(document.getElementById('demo-mouse-pointer')) {
                return;
            }
            const cursor = document.createElement('div');
            cursor.id = 'demo-mouse-pointer';
            cursor.style.cssText = [
                'position: fixed',
                'left: 640px',
                'top: 360px',
                'width: 22px',
                'height: 22px',
                'background: #FACC15',
                'border: 2px solid #FFFFFF',
                'border-radius: 50%',
                'box-shadow: 0 0 16px rgba(250, 204, 21, 0.9)',
                'pointer-events: none',
                'z-index: 2147483647',
                'transition: left 0.35s cubic-bezier(0.16, 1, 0.3, 1), top 0.35s cubic-bezier(0.16, 1, 0.3, 1), transform 0.15s ease',
                'transform: translate(-50%, -50%)'
            ].join(';');
            document.body.appendChild(cursor);
        }).catch(() => {});
    }

    async moveAndClick(selector, stepDescription, {targetStart = null, targetEnd = null, timeout = 15000} = {}) {
        if(targetStart !== null) {
            await this.clock.waitUntil(targetStart);
        }

        console.log(`  [Browser t=${this.clock.elapsed().toFixed(2)}s] ${stepDescription}`);
        let clicked = false;
        try {
            const loc = this.page.locator(selector).first();
            await loc.waitFor({state: 'visible', timeout});
            await loc.scrollIntoViewIfNeeded({timeout: 5000}).catch(() => {});
            await this.initMousePointer();
            const box = await loc.boundingBox();
            if(box) {
                const targetX = box.x + box.width / 2;
                const targetY = box.y + box.height / 2;

                await this.page.evaluate(({x, y}) => {
                    const cursor = document.getElementById('demo-mouse-pointer');
                    if(cursor) {
                        cursor.style.left = `${x}px`;
                        cursor.style.top = `${y}px`;
                        cursor.style.transform = 'translate(-50%, -50%) scale(1.28)';
                    }
                }, {x: targetX, y: targetY});

                await this.page.mouse.move(targetX, targetY, {steps: 14});
                await sleepMs(260);

                await this.page.evaluate(() => {
                    const cursor = document.getElementById('demo-mouse-pointer');
                    if(cursor) {
                        cursor.style.transform = 'translate(-50%, -50%) scale(0.88)';
                    }
                });

                await loc.click({timeout: 8000});
                clicked = true;
                await sleepMs(180);

                await this.page.evaluate(() => {
                    const cursor = document.getElementById('demo-mouse-pointer');
                    if(cursor) {
                        cursor.style.transform = 'translate(-50%, -50%) scale(1)';
                    }
                });
            }
        } catch(err) {
            console.warn(`  [Browser] Click missed (${selector}): ${err.message}`);
        }

        if(targetEnd !== null) {
            await this.clock.waitUntil(targetEnd);
        }
        return clicked;
    }

    async navigateTo(url, {targetStart = null, targetEnd = null, timeout = 30000, waitUntilSettled = true} = {}) {
        if(targetStart !== null) {
            await this.clock.waitUntil(targetStart);
        }

        const cleanUrl = (url || '')
            .replace(/\x1B\[[0-?]*[ -/]*[@-~]/g, '')
            .replace(/[\u001b\u009b][[()#;?]*(?:[0-9]{1,4}(?:;[0-9]{0,4})*)?[0-9A-ORZcf-nqry=><]/g, '')
            .trim()
            .replace(/[\)\],;'"\.]+$/, '');

        console.log(`  [Browser t=${this.clock.elapsed().toFixed(2)}s] Navigate -> ${cleanUrl}`);
        try {
            await this.page.goto(cleanUrl, {waitUntil: 'domcontentloaded', timeout});
            await sleepMs(600);
            await this.recoverFromGitLabRateLimit();
            if(waitUntilSettled) {
                await this.waitForUiSettled({timeoutMs: 10000}).catch(() => {});
            }
            await this.initMousePointer();
        } catch(err) {
            console.warn(`  [Browser] Navigate notice: ${err.message}`);
        }

        if(targetEnd !== null) {
            await this.clock.waitUntil(targetEnd);
        }
    }

    async stop(finalVideoPath) {
        let rawVideoPath = null;
        let warmupVideoPath = null;
        if(this.recordedVideo) {
            rawVideoPath = await this.recordedVideo.path().catch(() => null);
        }
        if(this.warmupVideo) {
            warmupVideoPath = await this.warmupVideo.path().catch(() => null);
        }
        if(this.context) {
            await this.context.close();
            this.context = null;
        }

        if(warmupVideoPath && warmupVideoPath !== rawVideoPath && fs.existsSync(warmupVideoPath)) {
            fs.rmSync(warmupVideoPath, {force: true});
        }

        if(rawVideoPath && fs.existsSync(rawVideoPath)) {
            fs.mkdirSync(path.dirname(finalVideoPath), {recursive: true});
            fs.copyFileSync(rawVideoPath, finalVideoPath);
            fs.rmSync(this.rawVideoDir, {recursive: true, force: true});
            console.log(`Browser recording saved -> ${finalVideoPath}`);
            return finalVideoPath;
        }
        return null;
    }

    async abortClose() {
        if(this.context) {
            await this.context.close().catch(() => {});
            this.context = null;
        }
        fs.rmSync(this.rawVideoDir, {recursive: true, force: true});
    }
}

async function waitForGitLabRateLimitReset() {
    const checkOnce = () => {
        const res = runExecFile('glab', ['api', '--include', 'user'], process.cwd());
        const text = `${res.stdout || ''}\n${res.stderr || ''}`;
        const remMatch = text.match(/ratelimit-remaining:\s*(\d+)/i);
        const rstMatch = text.match(/ratelimit-reset:\s*(\d+)/i);
        return {
            remaining: remMatch ? parseInt(remMatch[1], 10) : 100,
            resetEpoch: rstMatch ? parseInt(rstMatch[1], 10) : 0
        };
    };

    const first = checkOnce();
    if(first.remaining < 90) {
        const nowEpoch = Math.floor(Date.now() / 1000);
        const rawWait = first.resetEpoch > nowEpoch ? (first.resetEpoch - nowEpoch + 3) : 60;
        const waitSec = Math.max(5, Math.min(65, rawWait));
        console.log(`Waiting ${waitSec}s for GitLab burst rate limit reset (remaining=${first.remaining})...`);
        await sleepMs(waitSec * 1000);
        const second = checkOnce();
        console.log(`  GitLab rate limit after reset: remaining=${second.remaining}`);
    }
}

async function isMetaPrMergedOnBackend(serverUrl, repoFullName, prNumber, branch) {
    const base = String(serverUrl || 'https://api.metastac.kr').replace(/\/$/, '');
    const url = `${base}/api/v1/prs/status?repo=${encodeURIComponent(repoFullName)}&pr=${prNumber}&branch=${encodeURIComponent(branch)}`;
    try {
        const res = await fetch(url, {signal: AbortSignal.timeout(4000)});
        if(!res.ok) {
            return false;
        }
        const data = await res.json();
        const metaPr = data && (data.meta_pr || data.MetaPR);
        const status = String((metaPr && metaPr.status) || '').toUpperCase();
        return status === 'MERGED';
    } catch {
        return false;
    }
}

function getPrState(provider, owner, repoName, prNumber) {
    const fullName = `${owner}/${repoName}`;
    if(provider === 'github') {
        const res = runExecFile('gh', [
            'pr', 'view', String(prNumber),
            '--repo', fullName,
            '--json', 'state,mergedAt,mergeStateStatus'
        ], process.cwd());
        if(res.exitCode !== 0 || !res.stdout.trim()) {
            return {merged: false, state: 'UNKNOWN'};
        }
        const data = JSON.parse(res.stdout);
        const state = String(data.state || '').toUpperCase();
        return {merged: state === 'MERGED' || Boolean(data.mergedAt), state};
    }

    const encoded = encodeURIComponent(fullName);
    const res = runExecFile('glab', ['api', `projects/${encoded}/merge_requests/${prNumber}`], process.cwd());
    if(res.exitCode !== 0 || !res.stdout.trim()) {
        return {merged: false, state: 'UNKNOWN'};
    }
    const data = JSON.parse(res.stdout);
    const state = String(data.state || '').toLowerCase();
    return {merged: state === 'merged', state: state.toUpperCase()};
}

function getNativePrSignalsPresent(provider, owner, repoName, prNumber) {
    const fullName = `${owner}/${repoName}`;
    if(provider === 'github') {
        const res = runExecFile('gh', [
            'pr', 'view', String(prNumber),
            '--repo', fullName,
            '--json', 'comments,statusCheckRollup'
        ], process.cwd());
        if(res.exitCode !== 0 || !res.stdout.trim()) {
            return false;
        }
        const data = JSON.parse(res.stdout);
        const hasComment = (data.comments || []).some(c => String(c.body || '').toLowerCase().indexOf('metastackr') > -1);
        const hasCheck = (data.statusCheckRollup || []).some(c => String(c.name || c.context || '').toLowerCase().indexOf('metastackr') > -1);
        return hasComment || hasCheck;
    }

    const encoded = encodeURIComponent(fullName);
    const res = runExecFile('glab', ['api', `projects/${encoded}/merge_requests/${prNumber}/notes`], process.cwd());
    if(res.exitCode !== 0 || !res.stdout.trim()) {
        return false;
    }
    const notes = JSON.parse(res.stdout);
    return notes.some(n => String(n.body || '').toLowerCase().indexOf('metastackr') > -1);
}

function mergeViaCli(provider, owner, repoName, prNumber) {
    if(provider === 'github') {
        return runExecFile('gh', ['pr', 'merge', String(prNumber), '--repo', `${owner}/${repoName}`, '--merge'], process.cwd());
    }
    return runExecFile('glab', ['mr', 'merge', String(prNumber), '--repo', `${owner}/${repoName}`, '--yes'], process.cwd());
}

async function waitForUiMergedBadge(page, provider, timeoutMs = 20000) {
    const start = Date.now();
    while(Date.now() - start < timeoutMs) {
        if(provider === 'gitlab') {
            const visible = await page.locator([
                '[data-testid="issuable-status-badge"]:has-text("Merged")',
                '[data-testid="status-badge"]:has-text("Merged")',
                '.issuable-status-box:has-text("Merged")',
                '.mr-state-widget:has-text("Merged")'
            ].join(', ')).first().isVisible().catch(() => false);
            if(visible) {
                return true;
            }
        } else {
            const visible = await page.locator([
                '[data-component="StateLabel"][data-status="pullMerged"]',
                'header[class*="PageLayout-Header"] [data-component="StateLabel"]:has-text("Merged")',
                '[title="Status: Merged"]',
                '.State--merged'
            ].join(', ')).first().isVisible().catch(() => false);
            if(visible) {
                return true;
            }
        }
        await sleepMs(1000);
    }
    return false;
}

async function waitForMatrixStatuses(page, expectedCount = 2, expectedStatus = '', timeoutMs = 15000) {
    const start = Date.now();
    while(Date.now() - start < timeoutMs) {
        const rows = await page.locator('#metastackr-submodules-panel .metastackr-grid-row').evaluateAll(els => {
            return els.map(el => {
                const statusEl = el.querySelector('.col-status .status-badge');
                const linkEl = el.querySelector('.col-pr a');
                return {
                    status: statusEl ? statusEl.innerText.trim().toUpperCase() : '',
                    href: linkEl ? linkEl.getAttribute('href') : ''
                };
            });
        }).catch(() => []);

        if(rows.length >= expectedCount) {
            if(!expectedStatus || rows.every(r => r.status === expectedStatus.toUpperCase())) {
                return rows;
            }
        }
        await sleepMs(1000);
    }
    return [];
}

function ffmpegHasLibx264() {
    try {
        const out = execSync('ffmpeg -encoders 2>/dev/null', {encoding: 'utf-8'});
        return out.indexOf('libx264') > -1;
    } catch {
        return false;
    }
}

async function main() {
    const options = parseArgs();
    if(options.help) {
        showHelp();
        process.exit(0);
    }

    console.log('MetaStackr Synchronized Demo Recorder');
    console.log('====================================');
    console.log(`  Provider:  ${options.provider}`);
    console.log(`  Prefix:    ${options.prefix}`);
    console.log(`  Server:    ${options.server}`);
    console.log(`  OutputDir: ${options.outputDir}`);
    console.log(`  Workspace: ${options.workspace}`);

    verifyPrerequisites(options.provider);

    if(options.login) {
        const clock = new DemoClock();
        const browser = new BrowserRecorder(
            options.outputDir,
            path.resolve(__dirname, '..', 'extensions', 'chrome'),
            clock,
            options.provider,
            false
        );
        await browser.start();
        const loginUrl = options.provider === 'gitlab'
            ? 'https://gitlab.com/users/sign_in'
            : 'https://github.com/login';
        await browser.warmupPage.goto(loginUrl, {waitUntil: 'domcontentloaded'});
        console.log(`\nLog into ${options.provider} in the browser window, then press [Enter] to save profile...`);
        await new Promise(resolve => process.stdin.once('data', resolve));
        await browser.abortClose();
        process.exit(0);
    }

    const bootstrap = await bootstrapRepositories(options);
    const allRepoNames = [bootstrap.rootRepoName, bootstrap.sub1RepoName, bootstrap.sub2RepoName];

    let cleaned = false;
    const ensureCleanup = () => {
        if(cleaned || !options.clean || options.keep) {
            return;
        }
        cleaned = true;
        cleanupDemoEnvironment(options.provider, bootstrap.owner, allRepoNames, options.workspace);
    };

    const onSignal = sig => {
        console.warn(`\nReceived ${sig}, cleaning up demo repositories...`);
        ensureCleanup();
        process.exit(1);
    };
    process.once('SIGINT', () => onSignal('SIGINT'));
    process.once('SIGTERM', () => onSignal('SIGTERM'));

    const demoNumSuffix = options.demoNumber !== null && !isNaN(options.demoNumber) ? `-${options.demoNumber}` : '';
    const baseName = `demo-${options.provider}${demoNumSuffix}`;
    const defaultBaseName = `demo-${options.provider}`;

    const castFilePath = path.join(options.outputDir, `${baseName}.cast`);
    const webmFilePath = path.join(options.outputDir, `${baseName}.webm`);
    const mp4FilePath = path.join(options.outputDir, `${baseName}.mp4`);

    const clock = new DemoClock();
    const term = new AsciicastRecorder(castFilePath, clock);
    const browser = new BrowserRecorder(
        options.outputDir,
        path.resolve(__dirname, '..', 'extensions', 'chrome'),
        clock,
        options.provider,
        options.headless
    );

    const isGitLab = options.provider === 'gitlab';
    const repoName = bootstrap.rootRepoName;
    const featureBranch = 'feat/instant-discounts';
    const repoWebURL = bootstrap.rootRemoteURL
        .replace(/\.git$/, '')
        .replace(/^git@github\.com:/, 'https://github.com/')
        .replace(/^git@gitlab\.com:/, 'https://gitlab.com/');

    try {
        await browser.start();
        await browser.verifyAuthAndWarmup(repoWebURL);
        if(isGitLab) {
            await waitForGitLabRateLimitReset();
        }

        console.log('\nStarting synchronized 156s recording at t = 0.00s...');
        await browser.startRecordedSession(repoWebURL);

        //ACT 1: Terminal edits, drift detection, atomic commit, bottom-up push & PR creation (0s -> 46s)
        console.log('\n=== ACT 1: Terminal Workflow [0s -> 46s] ===');
        await term.executeCommand(`git meta checkout -b ${featureBranch}`, bootstrap.rootLocalDir, {
            targetStart: 0.5,
            targetEnd: 6.0,
            branch: 'main',
            repoName
        });

        await term.executeCommand('echo "// feat(orders): 15% VIP checkout promo" >> services/orders/handlers/order.go', bootstrap.rootLocalDir, {
            targetStart: 6.0,
            targetEnd: 9.0,
            branch: featureBranch,
            repoName
        });

        await term.executeCommand('echo "// feat(payments): Apple Pay tokenization" >> services/payments/routes/payment.js', bootstrap.rootLocalDir, {
            targetStart: 9.0,
            targetEnd: 12.0,
            branch: featureBranch,
            repoName
        });

        await term.executeCommand('git meta status', bootstrap.rootLocalDir, {
            targetStart: 12.0,
            targetEnd: 17.5,
            branch: featureBranch,
            repoName
        });

        await term.executeCommand('git meta commit -m "feat(checkout): add VIP discounts and Apple Pay"', bootstrap.rootLocalDir, {
            targetStart: 17.5,
            targetEnd: 22.5,
            branch: featureBranch,
            repoName
        });

        await term.executeCommand('git meta push', bootstrap.rootLocalDir, {
            targetStart: 22.5,
            targetEnd: 29.5,
            branch: featureBranch,
            repoName
        });

        const prOutput = await term.executeCommand('git meta create-pr --title "feat(checkout): add VIP discounts and Apple Pay"', bootstrap.rootLocalDir, {
            targetStart: 29.5,
            targetEnd: 39.5,
            branch: featureBranch,
            repoName
        });

        await term.executeCommand('git meta status', bootstrap.rootLocalDir, {
            targetStart: 39.5,
            targetEnd: 46.0,
            branch: featureBranch,
            repoName
        });

        let rootPRURL = isGitLab
            ? `https://gitlab.com/${bootstrap.owner}/${bootstrap.rootRepoName}/-/merge_requests/1`
            : `https://github.com/${bootstrap.owner}/${bootstrap.rootRepoName}/pull/1`;
        let sub1PRURL = isGitLab
            ? `https://gitlab.com/${bootstrap.owner}/${bootstrap.sub1RepoName}/-/merge_requests/1`
            : `https://github.com/${bootstrap.owner}/${bootstrap.sub1RepoName}/pull/1`;
        let sub2PRURL = isGitLab
            ? `https://gitlab.com/${bootstrap.owner}/${bootstrap.sub2RepoName}/-/merge_requests/1`
            : `https://github.com/${bootstrap.owner}/${bootstrap.sub2RepoName}/pull/1`;

        const cleanPrOutput = (prOutput || '')
            .replace(/\x1B\[[0-?]*[ -/]*[@-~]/g, '')
            .replace(/[\u001b\u009b][[()#;?]*(?:[0-9]{1,4}(?:;[0-9]{0,4})*)?[0-9A-ORZcf-nqry=><]/g, '');
        const urlMatches = cleanPrOutput.match(/https:\/\/(?:github\.com|gitlab\.com)\/[a-zA-Z0-9_\-\.\/]+/g) || [];
        for(const rawU of urlMatches) {
            const cleanU = rawU.replace(/[\)\],;'"\.]+$/, '').trim();
            if(cleanU.indexOf(bootstrap.rootRepoName) > -1 && (cleanU.indexOf('/pull/') > -1 || cleanU.indexOf('/merge_requests/') > -1)) {
                rootPRURL = cleanU;
            }
            if(cleanU.indexOf(bootstrap.sub1RepoName) > -1 && (cleanU.indexOf('/pull/') > -1 || cleanU.indexOf('/merge_requests/') > -1)) {
                sub1PRURL = cleanU;
            }
            if(cleanU.indexOf(bootstrap.sub2RepoName) > -1 && (cleanU.indexOf('/pull/') > -1 || cleanU.indexOf('/merge_requests/') > -1)) {
                sub2PRURL = cleanU;
            }
        }

        //ACT 2: Browser Root PR, MetaStackr Matrix, Auto-Merge Policy Rules & Merge Child PR #1 (46s -> 86s)
        console.log('\n=== ACT 2: Browser Matrix, Policy Rules & Child #1 Merge [46s -> 86s] ===');
        await browser.navigateTo(rootPRURL, {targetStart: 46.0});

        //wait briefly for native MetaStackr comment/check on GitHub; skip reload on GitLab to preserve burst quota
        if(!isGitLab) {
            while(clock.elapsed() < 50.5) {
                if(getNativePrSignalsPresent(options.provider, bootstrap.owner, bootstrap.rootRepoName, 1)) {
                    const bodyText = await browser.page.locator('body').innerText().catch(() => '');
                    if(bodyText.toLowerCase().indexOf('submodule synchronization') < 0) {
                        await browser.page.reload({waitUntil: 'domcontentloaded'}).catch(() => {});
                    }
                    break;
                }
                await sleepMs(1000);
            }
        }
        await browser.waitForUiSettled({expectMetaTab: true, timeoutMs: 12000}).catch(() => {});
        await clock.waitUntil(52.0);

        await browser.moveAndClick('#metastackr-submodules-tab', 'Opening MetaStackr Matrix tab...', {
            targetStart: 52.0,
            timeout: 15000
        });
        await waitForMatrixStatuses(browser.page, 2, 'OPEN', 8000);
        await clock.waitUntil(58.0);

        await browser.moveAndClick('#metastackr-submodules-panel .metastackr-settings-details summary', 'Expanding Auto-Merge Policy Rules...', {
            targetStart: 58.0,
            targetEnd: 63.0,
            timeout: 15000
        });

        const sub1MatrixLink = `#metastackr-submodules-panel a[href*="/${bootstrap.sub1RepoName}/pull/"], #metastackr-submodules-panel a[href*="/${bootstrap.sub1RepoName}/-/merge_requests/"]`;
        const clickedSub1 = await browser.moveAndClick(sub1MatrixLink, 'Clicking metastore-orders link in MetaStackr matrix...', {
            targetStart: 63.0,
            timeout: 15000
        });
        if(clickedSub1) {
            await browser.page.waitForURL(u => u.toString().indexOf(bootstrap.sub1RepoName) > -1, {timeout: 12000}).catch(() => {});
            await browser.recoverFromGitLabRateLimit();
        }
        if(browser.page.url().indexOf(bootstrap.sub1RepoName) < 0) {
            await browser.navigateTo(sub1PRURL);
        }
        await browser.waitForUiSettled({expectChildBanner: true, timeoutMs: 15000}).catch(() => {});
        await clock.waitUntil(69.0);

        const mergeBtnSelector = isGitLab
            ? '[data-testid="merge-button"]:visible, [data-testid="ready-to-merge-btn"]:visible, [data-testid="merge-immediately-button"]:visible, button.qa-merge-button:visible, .mr-state-widget button:has-text("Merge"):visible'
            : 'button:has-text("Merge pull request"):visible, button:has-text("Squash and merge"):visible, button:has-text("Rebase and merge"):visible';
        const mergedClick = await browser.moveAndClick(mergeBtnSelector, 'Merging Child PR #1 (metastore-orders)...', {
            targetStart: 69.0,
            timeout: 15000
        });

        if(mergedClick) {
            if(isGitLab) {
                const confirmGl = '[data-testid="merge-immediately-button"]:visible, button:has-text("Merge immediately"):visible';
                if(await browser.page.locator(confirmGl).first().isVisible({timeout: 1800}).catch(() => false)) {
                    await browser.moveAndClick(confirmGl, 'Confirming GitLab merge...', {timeout: 5000});
                }
            } else {
                const confirmGh = 'button:has-text("Confirm merge"):visible, button:has-text("Confirm squash and merge"):visible, button:has-text("Confirm rebase and merge"):visible';
                await browser.moveAndClick(confirmGh, 'Confirming GitHub merge...', {timeout: 8000});
            }
        } else {
            mergeViaCli(options.provider, bootstrap.owner, bootstrap.sub1RepoName, 1);
            await browser.page.reload({waitUntil: 'domcontentloaded'}).catch(() => {});
            await browser.recoverFromGitLabRateLimit();
        }

        await waitForUiMergedBadge(browser.page, options.provider, 15000);
        await browser.waitForUiSettled({expectChildBanner: true, timeoutMs: 10000}).catch(() => {});
        await clock.waitUntil(78.0);

        const clickedBack1 = await browser.moveAndClick('#metastackr-child-pr-banner a', 'Returning to Parent PR via MetaStackr banner...', {
            targetStart: 78.0,
            timeout: 15000
        });
        if(clickedBack1) {
            await browser.page.waitForURL(u => u.toString().indexOf(bootstrap.rootRepoName) > -1, {timeout: 12000}).catch(() => {});
            await browser.recoverFromGitLabRateLimit();
        }
        if(browser.page.url().indexOf(bootstrap.rootRepoName) < 0) {
            await browser.navigateTo(rootPRURL);
        }
        await clock.waitUntil(86.0);

        //ACT 3: Terminal CLI status + Child PR #2 CLI merge + Browser confirmation (86s -> 106s)
        console.log('\n=== ACT 3: Coordinated Terminal & Browser [86s -> 106s] ===');
        if(!isGitLab) {
            await browser.navigateTo(sub2PRURL, {targetStart: 86.0, waitUntilSettled: false});
        }

        await term.executeCommand('git meta status', bootstrap.rootLocalDir, {
            targetStart: 87.0,
            targetEnd: 92.5,
            branch: featureBranch,
            repoName
        });

        const cliMergeCmd = isGitLab
            ? `glab mr merge 1 --repo ${bootstrap.owner}/${bootstrap.sub2RepoName} --yes`
            : `gh pr merge 1 --repo ${bootstrap.owner}/${bootstrap.sub2RepoName} --merge`;
        await term.executeCommand(cliMergeCmd, bootstrap.rootLocalDir, {
            targetStart: 92.5,
            targetEnd: 98.5,
            branch: featureBranch,
            repoName
        });

        if(!isGitLab) {
            await clock.waitUntil(98.5);
            await browser.page.reload({waitUntil: 'domcontentloaded'}).catch(() => {});
            await waitForUiMergedBadge(browser.page, options.provider, 8000);
            await browser.waitForUiSettled({expectChildBanner: true, timeoutMs: 10000}).catch(() => {});
            await clock.waitUntil(103.0);

            const clickedBack2 = await browser.moveAndClick('#metastackr-child-pr-banner a', 'Returning to Root PR via MetaStackr banner...', {
                targetStart: 103.0,
                timeout: 15000
            });
            if(clickedBack2) {
                await browser.page.waitForURL(u => u.toString().indexOf(bootstrap.rootRepoName) > -1, {timeout: 12000}).catch(() => {});
            }
            if(browser.page.url().indexOf(bootstrap.rootRepoName) < 0) {
                await browser.navigateTo(rootPRURL);
            }
        }
        await clock.waitUntil(106.0);

        //ACT 4: Cascade Auto-Merge completion & Matrix verification (106s -> 142s)
        console.log('\n=== ACT 4: Cascade Auto-Merge Showcase [106s -> 142s] ===');
        let rootMerged = false;
        const rootFullName = `${bootstrap.owner}/${bootstrap.rootRepoName}`;
        while(clock.elapsed() < 128.0) {
            if(await isMetaPrMergedOnBackend(options.server, rootFullName, 1, featureBranch)) {
                rootMerged = true;
                console.log(`  [t=${clock.elapsed().toFixed(2)}s] Cascade auto-merge confirmed on ${bootstrap.rootRepoName}!`);
                break;
            }
            await sleepMs(1500);
        }

        if(!rootMerged) {
            console.warn(`  Warning: Root PR ${bootstrap.rootRepoName} not yet MERGED by t=${clock.elapsed().toFixed(2)}s`);
        }

        await browser.page.reload({waitUntil: 'domcontentloaded'}).catch(() => {});
        await browser.recoverFromGitLabRateLimit();
        await waitForUiMergedBadge(browser.page, options.provider, 8000);
        await browser.waitForUiSettled({expectMetaTab: true, timeoutMs: 12000}).catch(() => {});
        await clock.waitUntil(130.0);

        await browser.moveAndClick('#metastackr-submodules-tab', 'Opening MetaStackr Matrix showing both children MERGED...', {
            targetStart: 130.0,
            timeout: 15000
        });
        await waitForMatrixStatuses(browser.page, 2, 'MERGED', 8000);
        await clock.waitUntil(136.0);

        const overviewTabSelector = isGitLab
            ? '#tab-overview, a[data-action="show"], a:has-text("Overview"):visible'
            : 'a[href$="/pull/1"]:visible, a:has-text("Conversation"):visible, a:has-text("Overview"):visible';
        await browser.moveAndClick(overviewTabSelector, 'Showing merged Parent PR Overview...', {
            targetStart: 136.0,
            targetEnd: 142.0,
            timeout: 15000
        });

        //ACT 5: Terminal Checkout & Sync Main Branch (142s -> 156s)
        console.log('\n=== ACT 5: Terminal Checkout & Sync Main [142s -> 156s] ===');
        const navMainPromise = browser.navigateTo(repoWebURL, {targetStart: 142.0, waitUntilSettled: false});

        await term.executeCommand('git meta checkout main', bootstrap.rootLocalDir, {
            targetStart: 142.5,
            targetEnd: 147.0,
            branch: featureBranch,
            repoName
        });

        await term.executeCommand('git meta sync', bootstrap.rootLocalDir, {
            targetStart: 147.0,
            targetEnd: 152.5,
            branch: 'main',
            repoName
        });

        await term.executeCommand('git meta status', bootstrap.rootLocalDir, {
            targetStart: 152.5,
            targetEnd: 155.5,
            branch: 'main',
            repoName
        });

        await navMainPromise;
        term.renderPrompt(repoName, 'main');
        await clock.waitUntil(150.0);
        await browser.page.mouse.move(642, 362).catch(() => {});
        await clock.waitUntil(155.5);
        await browser.page.mouse.move(648, 368).catch(() => {});
        await clock.waitUntil(156.0);

        console.log('\nFinalizing recordings...');
        const savedWebm = await browser.stop(webmFilePath);

        if(ffmpegHasLibx264() && savedWebm && fs.existsSync(savedWebm)) {
            console.log('Transcoding WebM to H.264 MP4 via ffmpeg...');
            try {
                execSync(`ffmpeg -y -i "${savedWebm}" -c:v libx264 -pix_fmt yuv420p "${mp4FilePath}"`, {stdio: 'ignore'});
            } catch(err) {
                console.warn(`ffmpeg conversion warning: ${err.message}`);
            }
        }

        const webAssetsDir = path.resolve(__dirname, '..', 'web', 'assets');
        if(fs.existsSync(webAssetsDir)) {
            if(fs.existsSync(castFilePath)) {
                fs.copyFileSync(castFilePath, path.join(webAssetsDir, `${defaultBaseName}.cast`));
                if(options.provider === 'github') {
                    fs.copyFileSync(castFilePath, path.join(webAssetsDir, 'demo.cast'));
                }
            }
            if(fs.existsSync(webmFilePath)) {
                fs.copyFileSync(webmFilePath, path.join(webAssetsDir, `${defaultBaseName}.webm`));
            }
            if(fs.existsSync(mp4FilePath)) {
                fs.copyFileSync(mp4FilePath, path.join(webAssetsDir, `${defaultBaseName}.mp4`));
            }
            console.log(`Synced demo assets to ${webAssetsDir}`);
        }
    } catch(err) {
        await browser.abortClose();
        throw err;
    } finally {
        ensureCleanup();
    }

    console.log('\nDEMO RECORDING COMPLETE');
    console.log(`  WebM: ${webmFilePath}`);
    console.log(`  Cast: ${castFilePath}`);
}

main().catch(err => {
    console.error('\nFatal error during demo recording:', err);
    process.exit(1);
});
