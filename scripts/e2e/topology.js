'use strict';

const fs = require('fs');
const path = require('path');
const vcs = require('./vcs');

function pushWithRetry(dir, label, reporter, maxRetries = 6) {
    for(let i = 0; i < maxRetries; i++) {
        const res = vcs.runGit(['push', '-u', 'origin', 'main', '--force'], dir, reporter, {allowFailure: true});
        if(res.exitCode === 0) {
            return;
        }
        if(i === maxRetries - 1) {
            throw new Error(`Failed pushing ${label} after ${maxRetries} attempts: ${res.stderr || res.stdout}`);
        }
        //wait briefly for newly created remote repository to become writable
        vcs.sleepSync(2);
    }
}

function addSubmoduleWithRetry(dir, remoteUrl, subPath, reporter, maxRetries = 6) {
    for(let i = 0; i < maxRetries; i++) {
        const res = vcs.runGit(['submodule', 'add', '--force', '-b', 'main', remoteUrl, subPath], dir, reporter, {allowFailure: true});
        if(res.exitCode === 0) {
            return;
        }
        if(i === maxRetries - 1) {
            throw new Error(`Failed adding submodule ${subPath}: ${res.stderr || res.stdout}`);
        }
        //wait briefly for remote submodule repository to settle
        vcs.sleepSync(2);
    }
}

function initGitRepo(dir, remoteUrl, commitMsg, reporter) {
    fs.rmSync(path.join(dir, '.git'), {recursive: true, force: true});
    vcs.runGit(['init', '-b', 'main'], dir, reporter);
    vcs.runGit(['remote', 'add', 'origin', remoteUrl], dir, reporter);
    vcs.runGit(['add', '.'], dir, reporter);
    vcs.runGit(['commit', '-m', commitMsg], dir, reporter);
}

function registerRepo(ctx, key, repoName, localDir) {
    const {provider, owner} = ctx;
    const fullName = `${owner}/${repoName}`;
    const remoteUrl = vcs.getRemoteUrl(provider, owner, repoName);
    const webUrl = vcs.getWebUrl(provider, owner, repoName);

    //track before remote creation so cleanup still deletes partially provisioned repos
    ctx.createdRepos.push({key, repoName, fullName});
    const info = {key, repoName, fullName, localDir, remoteUrl, webUrl};
    ctx.repos[key] = info;
    ctx.reporter.repos[key] = info;
    return info;
}

async function bootstrapTopology(ctx) {
    const {provider, owner, org, prefix, visibility, workspace, server, githubWebhooks, binPath, reporter} = ctx;

    const rootName = `${prefix}-root`;
    const subAName = `${prefix}-sub-a`;
    const subANestedName = `${prefix}-sub-a-nested`;
    const subBName = `${prefix}-sub-b`;

    fs.rmSync(workspace, {recursive: true, force: true});
    fs.mkdirSync(workspace, {recursive: true});

    const subANestedDir = path.join(workspace, subANestedName);
    const subADir = path.join(workspace, subAName);
    const subBDir = path.join(workspace, subBName);
    const rootDir = path.join(workspace, rootName);

    const subANested = registerRepo(ctx, 'subANested', subANestedName, subANestedDir);
    const subA = registerRepo(ctx, 'subA', subAName, subADir);
    const subB = registerRepo(ctx, 'subB', subBName, subBDir);
    const root = registerRepo(ctx, 'root', rootName, rootDir);

    await reporter.step('setup-1-create-remotes', 'Create 4 remote repositories on VCS provider', () => {
        vcs.createRepo(provider, owner, org, subANestedName, visibility, reporter);
        vcs.createRepo(provider, owner, org, subAName, visibility, reporter);
        vcs.createRepo(provider, owner, org, subBName, visibility, reporter);
        vcs.createRepo(provider, owner, org, rootName, visibility, reporter);
    });

    await reporter.step('setup-2-init-subrepos', 'Initialize level-3 nested repo and level-2 submodule repos', () => {
        //level 3 nested repo
        fs.mkdirSync(subANestedDir, {recursive: true});
        fs.writeFileSync(path.join(subANestedDir, 'README.md'), '# Nested Library (Level 3)\n');
        fs.writeFileSync(path.join(subANestedDir, 'nested.txt'), 'nested-v1\n');
        initGitRepo(subANestedDir, subANested.remoteUrl, 'chore: init level-3 nested repo', reporter);
        pushWithRetry(subANestedDir, subANestedName, reporter);

        //level 2 sub-a containing level 3 submodule
        fs.mkdirSync(path.join(subADir, 'libs'), {recursive: true});
        fs.writeFileSync(path.join(subADir, 'README.md'), '# Submodule A (Level 2)\n');
        fs.writeFileSync(path.join(subADir, 'module-a.txt'), 'sub-a-v1\n');
        initGitRepo(subADir, subA.remoteUrl, 'chore: init sub-a base', reporter);
        addSubmoduleWithRetry(subADir, subANested.remoteUrl, 'libs/nested', reporter);
        vcs.runGit(['add', '.'], subADir, reporter);
        vcs.runGit(['commit', '-m', 'chore: add level-3 nested submodule'], subADir, reporter);
        pushWithRetry(subADir, subAName, reporter);

        //level 2 sub-b
        fs.mkdirSync(subBDir, {recursive: true});
        fs.writeFileSync(path.join(subBDir, 'README.md'), '# Submodule B (Level 2)\n');
        fs.writeFileSync(path.join(subBDir, 'service.txt'), 'sub-b-v1\n');
        initGitRepo(subBDir, subB.remoteUrl, 'chore: init sub-b repo', reporter);
        pushWithRetry(subBDir, subBName, reporter);
    });

    await reporter.step('setup-3-init-root-topology', 'Create top-level meta-repo with 2 submodules and recursive nested clone', () => {
        fs.mkdirSync(path.join(rootDir, 'packages'), {recursive: true});
        fs.writeFileSync(path.join(rootDir, 'README.md'), '# MetaStackr E2E Root Meta-Repo\n');
        fs.writeFileSync(path.join(rootDir, 'root-config.txt'), 'root-v1\n');
        initGitRepo(rootDir, root.remoteUrl, 'chore: init root meta-repo', reporter);

        addSubmoduleWithRetry(rootDir, subA.remoteUrl, 'packages/sub-a', reporter);
        addSubmoduleWithRetry(rootDir, subB.remoteUrl, 'packages/sub-b', reporter);
        vcs.runGit(['submodule', 'update', '--init', '--recursive'], rootDir, reporter);

        //ensure nested submodules sit on main branch rather than detached head
        const subAPath = path.join(rootDir, 'packages', 'sub-a');
        const nestedPath = path.join(subAPath, 'libs', 'nested');
        vcs.runGit(['checkout', 'main'], subAPath, reporter);
        vcs.runGit(['checkout', 'main'], path.join(rootDir, 'packages', 'sub-b'), reporter);
        vcs.runGit(['checkout', 'main'], nestedPath, reporter);

        vcs.runGit(['add', '.'], rootDir, reporter);
        vcs.runGit(['commit', '-m', 'chore: wire packages/sub-a and packages/sub-b submodules'], rootDir, reporter);
        pushWithRetry(rootDir, rootName, reporter);
    });

    await reporter.step('setup-4-onboard-metastackr', 'Onboard repositories with git-meta init and webhook setup', () => {
        const useWebhooks = provider === 'gitlab' || githubWebhooks;
        const initArgs = ['init', '--server', server, '--json'];
        if(!useWebhooks) {
            initArgs.push('--skip-webhooks');
        }
        const initRes = vcs.runMeta(binPath, initArgs, rootDir, reporter);
        reporter.recordAssertion('git-meta init succeeded', initRes.exitCode === 0, {
            json: initRes.json
        });

        //ensure github webhooks are explicitly registered when --github-webhooks is requested
        if(provider === 'github' && githubWebhooks) {
            const secret = (initRes.json && initRes.json.data && initRes.json.data.webhook_secret) || '';
            const webhookUrl = `${server.replace(/\/$/, '')}/webhooks/github`;
            const dirs = [
                rootDir,
                path.join(rootDir, 'packages', 'sub-a'),
                path.join(rootDir, 'packages', 'sub-b'),
                path.join(rootDir, 'packages', 'sub-a', 'libs', 'nested')
            ];
            dirs.forEach(dir => {
                const hookArgs = ['setup-webhook', '--url', webhookUrl, '--json'];
                if(secret) {
                    hookArgs.push('--secret', secret);
                }
                const hookRes = vcs.runMeta(binPath, hookArgs, dir, reporter);
                reporter.recordAssertion(`setup-webhook succeeded in ${path.basename(dir)}`, hookRes.exitCode === 0);
            });
        }

        //commit onboarding files (AGENTS.md) on main so scenario branches stay clean
        const dirtyRes = vcs.runGit(['status', '--porcelain'], rootDir, reporter);
        if(dirtyRes.stdout.trim().length > 0) {
            vcs.runGit(['add', '-A'], rootDir, reporter);
            vcs.runGit(['commit', '-m', 'chore: onboard MetaStackr AGENTS.md'], rootDir, reporter);
            pushWithRetry(rootDir, rootName, reporter);
        }
    });

    return ctx;
}

function cleanupTopology(ctx) {
    if(ctx.cleanedUp) {
        return ctx.reporter.cleanup;
    }
    ctx.cleanedUp = true;

    const {provider, owner, workspace, reporter} = ctx;
    const summary = {
        status: 'completed',
        deletedRepos: [],
        failedRepos: [],
        workspaceRemoved: false
    };

    const reversed = [...ctx.createdRepos].reverse();
    reversed.forEach(repo => {
        const res = vcs.deleteRepo(provider, owner, repo.repoName);
        if(res.ok) {
            summary.deletedRepos.push(repo.fullName);
            reporter.log('cleanup', `Deleted remote repo ${repo.fullName}`);
        } else {
            summary.failedRepos.push({repo: repo.fullName, error: res.error});
            reporter.log('warn', `Failed deleting remote repo ${repo.fullName}: ${res.error}`);
        }
    });

    if(workspace && fs.existsSync(workspace)) {
        try {
            fs.rmSync(workspace, {recursive: true, force: true});
            summary.workspaceRemoved = true;
            reporter.log('cleanup', `Removed local workspace ${workspace}`);
        } catch(err) {
            summary.workspaceError = err.message;
            reporter.log('warn', `Failed removing local workspace ${workspace}: ${err.message}`);
        }
    }

    if(summary.failedRepos.length > 0 || summary.workspaceError) {
        summary.status = 'partial';
    }
    reporter.cleanup = summary;
    return summary;
}

module.exports = {
    bootstrapTopology,
    cleanupTopology
};
