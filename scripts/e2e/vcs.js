'use strict';

const fs = require('fs');
const path = require('path');
const {execFileSync, execSync} = require('child_process');

function sleepSyncMs(ms) {
    if(ms < 1) {
        return;
    }
    Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, ms);
}

function runExecFileOnce(bin, args, cwd, extraEnv = {}) {
    const start = Date.now();
    try {
        const stdout = execFileSync(bin, args, {
            cwd,
            encoding: 'utf-8',
            timeout: 120000,
            stdio: ['ignore', 'pipe', 'pipe'],
            env: {...process.env, ...extraEnv}
        });
        return {
            exitCode: 0,
            durationMs: Date.now() - start,
            stdout: stdout || '',
            stderr: ''
        };
    } catch(err) {
        return {
            exitCode: typeof err.status === 'number' ? err.status : 1,
            durationMs: Date.now() - start,
            stdout: err.stdout ? String(err.stdout) : '',
            stderr: err.stderr ? String(err.stderr) : (err.message || '')
        };
    }
}

function runExecFile(bin, args, cwd, extraEnv = {}) {
    const isVcsCli = bin === 'glab' || bin === 'gh';
    const maxAttempts = isVcsCli ? 4 : 1;
    let res = null;
    for(let attempt = 0; attempt < maxAttempts; attempt++) {
        res = runExecFileOnce(bin, args, cwd, extraEnv);
        if(res.exitCode === 0) {
            return res;
        }
        const combined = `${res.stderr}\n${res.stdout}`;
        const rateLimited = combined.indexOf('HTTP 429') > -1
            || combined.indexOf('rate limit') > -1
            || combined.indexOf('Retry later') > -1;
        if(!rateLimited || attempt >= maxAttempts - 1) {
            return res;
        }
        sleepSyncMs((attempt + 1) * 8000);
    }
    return res;
}

function buildLocalBinary(repoRoot, reporter) {
    const outPath = path.join(repoRoot, 'git-meta');
    const res = runExecFile('go', ['build', '-o', outPath, './cmd/git-meta'], repoRoot);
    reporter && reporter.recordCommand(`go build -o ${outPath} ./cmd/git-meta`, repoRoot, res);
    if(res.exitCode !== 0) {
        throw new Error(`Failed building local git-meta binary: ${res.stderr || res.stdout}`);
    }
    if(!fs.existsSync(outPath)) {
        throw new Error(`Built binary missing at ${outPath}`);
    }
    return outPath;
}

function runMeta(binPath, args, cwd, reporter, opts = {}) {
    const {allowFailure = false} = opts;
    const binDir = path.dirname(binPath);
    const cmdText = `${path.basename(binPath)} ${args.join(' ')}`;
    const res = runExecFile(binPath, args, cwd, {
        PATH: `${binDir}:${process.env.PATH || ''}`
    });
    reporter && reporter.recordCommand(cmdText, cwd, res);

    let json = null;
    if(args.indexOf('--json') > -1 && res.stdout.trim().length > 0) {
        try {
            json = JSON.parse(res.stdout);
        } catch {
            //ignore non-json output if command printed mixed text
        }
    }

    if(!allowFailure && (res.exitCode !== 0 || (json && json.success === false))) {
        const errDetail = (json && json.message) || res.stderr || res.stdout;
        throw new Error(`Command '${cmdText}' failed (exit ${res.exitCode}): ${errDetail}`);
    }

    return {...res, json};
}

function runGit(args, cwd, reporter, opts = {}) {
    const {allowFailure = false} = opts;
    const res = runExecFile('git', args, cwd);
    reporter && reporter.recordCommand(`git ${args.join(' ')}`, cwd, res);
    if(res.exitCode !== 0 && !allowFailure) {
        throw new Error(`git ${args.join(' ')} failed: ${res.stderr || res.stdout}`);
    }
    return res;
}

function checkAuth(provider, {keep = false} = {}) {
    if(provider === 'github') {
        const statusRes = runExecFile('gh', ['auth', 'status'], process.cwd());
        const combined = `${statusRes.stdout}\n${statusRes.stderr}`;
        if(statusRes.exitCode !== 0) {
            throw new Error(`GitHub CLI is not authenticated. Run: gh auth login\n${combined}`);
        }
        if(!keep && combined.indexOf('delete_repo') < 0) {
            throw new Error('GitHub CLI token is missing delete_repo scope needed for automatic cleanup. Run: gh auth refresh -s delete_repo (or pass --keep)');
        }
        return;
    }

    if(provider === 'gitlab') {
        const statusRes = runExecFile('glab', ['auth', 'status'], process.cwd());
        const combined = `${statusRes.stdout}\n${statusRes.stderr}`;
        if(statusRes.exitCode !== 0) {
            throw new Error(`GitLab CLI is not authenticated or token expired. Run: glab auth login\n${combined}`);
        }
        return;
    }

    throw new Error(`Unsupported VCS provider: ${provider}`);
}

function resolveOwner(provider, org) {
    if(org) {
        return org;
    }
    if(provider === 'github') {
        const res = runExecFile('gh', ['api', 'user', '--jq', '.login'], process.cwd());
        if(res.exitCode !== 0 || !res.stdout.trim()) {
            throw new Error(`Failed resolving GitHub user login: ${res.stderr}`);
        }
        return res.stdout.trim();
    }
    const res = runExecFile('glab', ['api', 'user'], process.cwd());
    if(res.exitCode !== 0 || !res.stdout.trim()) {
        throw new Error(`Failed resolving GitLab user: ${res.stderr}`);
    }
    const parsed = JSON.parse(res.stdout);
    const owner = parsed.username || parsed.nickname;
    if(!owner) {
        throw new Error('Could not determine GitLab username from glab api user');
    }
    return owner;
}

function getRemoteUrl(provider, owner, repoName) {
    if(provider === 'github') {
        return `https://github.com/${owner}/${repoName}.git`;
    }
    return `git@gitlab.com:${owner}/${repoName}.git`;
}

function getWebUrl(provider, owner, repoName) {
    if(provider === 'github') {
        return `https://github.com/${owner}/${repoName}`;
    }
    return `https://gitlab.com/${owner}/${repoName}`;
}

function getPrUrl(provider, owner, repoName, prNumber) {
    if(provider === 'github') {
        return `https://github.com/${owner}/${repoName}/pull/${prNumber}`;
    }
    return `https://gitlab.com/${owner}/${repoName}/-/merge_requests/${prNumber}`;
}

function createRepo(provider, owner, org, repoName, visibility, reporter) {
    const fullName = `${owner}/${repoName}`;
    if(provider === 'github') {
        const res = runExecFile('gh', ['repo', 'create', fullName, `--${visibility}`], process.cwd());
        reporter && reporter.recordCommand(`gh repo create ${fullName} --${visibility}`, process.cwd(), res);
        if(res.exitCode !== 0) {
            throw new Error(`Failed creating GitHub repo ${fullName}: ${res.stderr || res.stdout}`);
        }
        return fullName;
    }

    const visFlag = visibility === 'private' ? '--private' : '--public';
    const args = ['repo', 'create', repoName, visFlag, '--skipGitInit'];
    if(org) {
        args.push('--group', org);
    }
    const res = runExecFile('glab', args, process.cwd());
    reporter && reporter.recordCommand(`glab ${args.join(' ')}`, process.cwd(), res);
    if(res.exitCode !== 0) {
        throw new Error(`Failed creating GitLab repo ${fullName}: ${res.stderr || res.stdout}`);
    }
    return fullName;
}

function deleteRepo(provider, owner, repoName) {
    const fullName = `${owner}/${repoName}`;
    if(provider === 'github') {
        const res = runExecFile('gh', ['repo', 'delete', fullName, '--yes'], process.cwd());
        return {ok: res.exitCode === 0, error: res.stderr || res.stdout};
    }
    const encoded = encodeURIComponent(fullName);
    const res = runExecFile('glab', ['api', '-X', 'DELETE', `projects/${encoded}`], process.cwd());
    return {ok: res.exitCode === 0, error: res.stderr || res.stdout};
}

function getPrState(provider, owner, repoName, prNumber) {
    const fullName = `${owner}/${repoName}`;
    if(provider === 'github') {
        const res = runExecFile('gh', [
            'pr', 'view', String(prNumber),
            '--repo', fullName,
            '--json', 'state,mergedAt,url,headRefOid,title,mergeStateStatus'
        ], process.cwd());
        if(res.exitCode !== 0) {
            throw new Error(`gh pr view failed for ${fullName}#${prNumber}: ${res.stderr}`);
        }
        const data = JSON.parse(res.stdout);
        const state = String(data.state || '').toUpperCase();
        return {
            state,
            merged: state === 'MERGED' || Boolean(data.mergedAt),
            url: data.url,
            headSha: data.headRefOid,
            title: data.title
        };
    }

    const encoded = encodeURIComponent(fullName);
    const res = runExecFile('glab', ['api', `projects/${encoded}/merge_requests/${prNumber}`], process.cwd());
    if(res.exitCode !== 0) {
        throw new Error(`glab api MR view failed for ${fullName}!${prNumber}: ${res.stderr}`);
    }
    const data = JSON.parse(res.stdout);
    const rawState = String(data.state || '').toLowerCase();
    return {
        state: rawState === 'merged' ? 'MERGED' : rawState.toUpperCase(),
        merged: rawState === 'merged',
        url: data.web_url,
        headSha: data.sha,
        title: data.title
    };
}

function getPrCommentsAndChecks(provider, owner, repoName, prNumber) {
    const fullName = `${owner}/${repoName}`;
    if(provider === 'github') {
        const commentsRes = runExecFile('gh', ['api', `repos/${fullName}/issues/${prNumber}/comments`], process.cwd());
        const prInfo = getPrState(provider, owner, repoName, prNumber);
        const checksRes = prInfo.headSha
            ? runExecFile('gh', ['api', `repos/${fullName}/commits/${prInfo.headSha}/check-runs`], process.cwd())
            : {exitCode: 1, stdout: '{}'};

        const comments = commentsRes.exitCode === 0 ? JSON.parse(commentsRes.stdout) : [];
        const checksPayload = checksRes.exitCode === 0 ? JSON.parse(checksRes.stdout) : {check_runs: []};
        return {
            comments: Array.isArray(comments) ? comments.map(c => c.body || '') : [],
            checks: Array.isArray(checksPayload.check_runs)
                ? checksPayload.check_runs.map(r => ({
                    name: r.name,
                    status: r.status,
                    conclusion: r.conclusion,
                    title: r.output ? r.output.title : ''
                }))
                : []
        };
    }

    const encoded = encodeURIComponent(fullName);
    const notesRes = runExecFile('glab', ['api', `projects/${encoded}/merge_requests/${prNumber}/notes`], process.cwd());
    const notes = notesRes.exitCode === 0 ? JSON.parse(notesRes.stdout) : [];
    const mrRes = runExecFile('glab', ['api', `projects/${encoded}/merge_requests/${prNumber}`], process.cwd());
    const mrData = mrRes.exitCode === 0 ? JSON.parse(mrRes.stdout) : {};
    const statusesRes = mrData.sha
        ? runExecFile('glab', ['api', `projects/${encoded}/repository/commits/${mrData.sha}/statuses`], process.cwd())
        : {exitCode: 1, stdout: '[]'};
    const statuses = statusesRes.exitCode === 0 ? JSON.parse(statusesRes.stdout) : [];

    return {
        comments: Array.isArray(notes) ? notes.map(n => n.body || '') : [],
        checks: Array.isArray(statuses)
            ? statuses.map(s => ({
                name: s.name,
                status: s.status,
                conclusion: s.status,
                title: s.description || ''
            }))
            : []
    };
}

function listOpenPrsForBranch(provider, owner, repoName, branch) {
    const fullName = `${owner}/${repoName}`;
    if(provider === 'github') {
        const res = runExecFile('gh', [
            'pr', 'list',
            '--repo', fullName,
            '--head', branch,
            '--state', 'all',
            '--json', 'number,url,state'
        ], process.cwd());
        if(res.exitCode !== 0) {
            return [];
        }
        return JSON.parse(res.stdout);
    }

    const encoded = encodeURIComponent(fullName);
    const res = runExecFile('glab', [
        'api',
        `projects/${encoded}/merge_requests?source_branch=${encodeURIComponent(branch)}`
    ], process.cwd());
    if(res.exitCode !== 0) {
        return [];
    }
    const items = JSON.parse(res.stdout);
    return Array.isArray(items)
        ? items.map(m => ({number: m.iid, url: m.web_url, state: String(m.state || '').toUpperCase()}))
        : [];
}

function sleep(ms) {
    return new Promise(resolve => setTimeout(resolve, ms));
}

function sleepSync(seconds) {
    execSync(`sleep ${seconds}`);
}

async function waitForCondition(fn, {timeoutMs = 90000, intervalMs = 3000, label = 'condition'} = {}) {
    const deadline = Date.now() + timeoutMs;
    let lastErr = null;
    while(Date.now() < deadline) {
        try {
            const val = await fn();
            if(val) {
                return val;
            }
        } catch(err) {
            lastErr = err;
        }
        await sleep(intervalMs);
    }
    const suffix = lastErr ? ` (last error: ${lastErr.message})` : '';
    throw new Error(`Timed out after ${timeoutMs}ms waiting for ${label}${suffix}`);
}

module.exports = {
    buildLocalBinary,
    runMeta,
    runGit,
    checkAuth,
    resolveOwner,
    getRemoteUrl,
    getWebUrl,
    getPrUrl,
    createRepo,
    deleteRepo,
    getPrState,
    getPrCommentsAndChecks,
    listOpenPrsForBranch,
    sleep,
    sleepSync,
    waitForCondition
};
