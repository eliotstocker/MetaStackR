'use strict';

const fs = require('fs');
const path = require('path');
const vcs = require('./vcs');
const {bootstrapTopology} = require('./topology');

function setRepoPolicy(binPath, repoDir, server, reporter, policy) {
    const args = [
        'config',
        '--server', server,
        '--auto-merge', String(policy.autoMerge),
        '--require-root-approval', String(policy.requireRootApproval),
        '--submodule-changes-only', String(policy.submoduleChangesOnly),
        '--merge-method', policy.mergeMethod || 'merge',
        '--json'
    ];
    const res = vcs.runMeta(binPath, args, repoDir, reporter);
    reporter.recordAssertion(`Configured repo policy in ${path.basename(repoDir)}`, res.exitCode === 0, policy);
}

function resolvePrNumberFromUrl(url) {
    const match = String(url || '').match(/\/(?:pull|merge_requests)\/(\d+)/);
    return match ? parseInt(match[1], 10) : null;
}

function findTrackedPr(remoteData, repoFullName) {
    if(!remoteData || !remoteData.MetaPR) {
        return null;
    }
    const meta = remoteData.MetaPR;
    const target = repoFullName.toLowerCase();
    if(meta.meta_repo_full_name && meta.meta_repo_full_name.toLowerCase() === target) {
        return {
            repoFullName: meta.meta_repo_full_name,
            prNumber: meta.pr_number,
            status: String(meta.status || 'OPEN').toUpperCase()
        };
    }
    const children = meta.child_prs || meta.childPRs || [];
    for(let i = 0; i < children.length; i++) {
        const c = children[i];
        const name = c.repo_full_name || c.repoFullName || '';
        if(name.toLowerCase() === target) {
            return {
                repoFullName: name,
                prNumber: c.pr_number || c.prNumber,
                status: String(c.status || 'OPEN').toUpperCase()
            };
        }
    }
    return null;
}

async function waitForMetaPrTracked(binPath, rootDir, expectedRootRepo, expectedChildRepos, reporter, timeoutMs) {
    return vcs.waitForCondition(() => {
        const res = vcs.runMeta(binPath, ['status', '--json'], rootDir, reporter, {allowFailure: true});
        if(res.exitCode !== 0 || !res.json || !res.json.data) {
            return null;
        }
        const {local_status: localStatus, remote_pr: remotePr} = res.json.data;
        if(!remotePr || !remotePr.MetaPR) {
            return null;
        }
        const meta = remotePr.MetaPR;
        if(meta.meta_repo_full_name && meta.meta_repo_full_name.toLowerCase() !== expectedRootRepo.fullName.toLowerCase()) {
            return null;
        }
        const children = meta.child_prs || meta.childPRs || [];
        const allPresent = expectedChildRepos.every(repo => {
            return children.some(c => {
                const name = (c.repo_full_name || c.repoFullName || '').toLowerCase();
                return name === repo.fullName.toLowerCase();
            });
        });
        if(!allPresent) {
            return null;
        }
        return {localStatus, remotePr, meta, children};
    }, {
        timeoutMs,
        intervalMs: 3000,
        label: `git-meta status tracking ${expectedChildRepos.map(r => r.repoName).join(', ')}`
    });
}

function getExpectedPrInfo(provider, owner, repoInfo, branch, prResults) {
    if(Array.isArray(prResults)) {
        const hit = prResults.find(r => {
            const url = String(r.url || r.URL || '');
            return url.indexOf(`/${repoInfo.repoName}/`) > -1;
        });
        if(hit) {
            const url = hit.url || hit.URL;
            const prNumber = hit.number || hit.PRNumber || resolvePrNumberFromUrl(url);
            if(prNumber && url) {
                return {prNumber, url};
            }
        }
    }
    const list = vcs.listOpenPrsForBranch(provider, owner, repoInfo.repoName, branch);
    if(list.length > 0) {
        return {
            prNumber: list[0].number,
            url: list[0].url || vcs.getPrUrl(provider, owner, repoInfo.repoName, list[0].number)
        };
    }
    throw new Error(`Could not resolve PR number/URL for ${repoInfo.fullName} on branch ${branch}`);
}

async function runAllScenarios(ctx) {
    const {binPath, server, provider, owner, repos, reporter, browser, timeoutMs, prefix} = ctx;
    const runTag = prefix.replace(/^ms-e2e-/, '');
    const s1Branch = `feat/e2e-${runTag}-all`;
    const s2Branch = `feat/e2e-${runTag}-direct`;
    const s3Branch = `feat/e2e-${runTag}-l3`;
    const s4Branch = `feat/e2e-${runTag}-sub-root`;

    //scenario 1: 4-repo nested topology setup, changes in all subrepos (no root change), manual root merge
    await bootstrapTopology(ctx);

    const rootDir = repos.root.localDir;
    const subADir = path.join(rootDir, 'packages', 'sub-a');
    const subANestedDir = path.join(subADir, 'libs', 'nested');
    const subBDir = path.join(rootDir, 'packages', 'sub-b');

    await reporter.step('s1-01-policy-and-branch', 'Configure auto-merge=false and checkout scenario 1 branch', () => {
        setRepoPolicy(binPath, rootDir, server, reporter, {
            autoMerge: false,
            requireRootApproval: false,
            submoduleChangesOnly: true,
            mergeMethod: 'merge'
        });
        vcs.runMeta(binPath, ['checkout', '-b', s1Branch, '--json'], rootDir, reporter);
    });

    await reporter.step('s1-02-edit-all-subrepos', 'Modify files in all 3 sub-repos (no direct root edits)', () => {
        fs.appendFileSync(path.join(subADir, 'module-a.txt'), 's1-sub-a-change\n');
        fs.appendFileSync(path.join(subBDir, 'service.txt'), 's1-sub-b-change\n');
        fs.appendFileSync(path.join(subANestedDir, 'nested.txt'), 's1-nested-change\n');

        const statusRes = vcs.runMeta(binPath, ['status', '--json'], rootDir, reporter);
        const local = statusRes.json && statusRes.json.data && statusRes.json.data.local_status;
        reporter.recordAssertion('Local status detects uncommitted changes', Boolean(local && local.has_uncommitted));
    });

    let s1Prs = {};
    await reporter.step('s1-03-commit-push-create-pr', 'Commit, push, and create PRs via git-meta', () => {
        vcs.runMeta(binPath, ['commit', '-m', 'feat(e2e): update all submodules including nested', '--json'], rootDir, reporter);
        vcs.runMeta(binPath, ['push', '--json'], rootDir, reporter);
        const createRes = vcs.runMeta(binPath, [
            'create-pr',
            '--title', 'feat(e2e): update all submodules including nested',
            '--json'
        ], rootDir, reporter);
        const prData = (createRes.json && createRes.json.data && (createRes.json.data.prs || createRes.json.data)) || [];

        s1Prs = {
            root: getExpectedPrInfo(provider, owner, repos.root, s1Branch, prData),
            subA: getExpectedPrInfo(provider, owner, repos.subA, s1Branch, prData),
            subANested: getExpectedPrInfo(provider, owner, repos.subANested, s1Branch, prData),
            subB: getExpectedPrInfo(provider, owner, repos.subB, s1Branch, prData)
        };
    });

    await reporter.step('s1-04-verify-cli-status', 'Verify git-meta status --json shows Meta PR and all 3 child PRs OPEN', async () => {
        const tracked = await waitForMetaPrTracked(
            binPath,
            rootDir,
            repos.root,
            [repos.subA, repos.subANested, repos.subB],
            reporter,
            timeoutMs
        );
        reporter.recordAssertion('Local tree is clean after push and create-pr', !tracked.localStatus.has_uncommitted);
        [repos.subA, repos.subANested, repos.subB].forEach(r => {
            const found = findTrackedPr(tracked.remotePr, r.fullName);
            reporter.recordAssertion(`CLI tracks ${r.repoName} as OPEN`, Boolean(found && found.status === 'OPEN'), found || {});
        });
    });

    await reporter.step('s1-05-verify-root-pr-ui', 'Verify top-level PR UI, native checks/comments, and MetaStackr matrix', async () => {
        await browser.verifyParentPrUi({
            prUrl: s1Prs.root.url,
            owner,
            repoName: repos.root.repoName,
            prNumber: s1Prs.root.prNumber,
            expectedChildren: [
                {repoName: repos.subANested.repoName, status: 'OPEN'},
                {repoName: repos.subA.repoName, status: 'OPEN'},
                {repoName: repos.subB.repoName, status: 'OPEN'}
            ],
            expectedPolicy: {
                autoMerge: false,
                requireRootApproval: false,
                submoduleChangesOnly: true
            },
            screenshotPrefix: 's1-root-initial'
        });
    });

    //merge bottom-up so nested child pointer settles cleanly
    const s1MergeOrder = [
        {key: 'subANested', info: repos.subANested, pr: s1Prs.subANested, parentInfo: repos.subA, parentPr: s1Prs.subA},
        {key: 'subA', info: repos.subA, pr: s1Prs.subA, parentInfo: repos.root, parentPr: s1Prs.root},
        {key: 'subB', info: repos.subB, pr: s1Prs.subB, parentInfo: repos.root, parentPr: s1Prs.root}
    ];
    const mergedSoFar = new Set();

    for(let i = 0; i < s1MergeOrder.length; i++) {
        const item = s1MergeOrder[i];
        await reporter.step(`s1-06-${i + 1}-merge-${item.key}`, `Navigate from root PR UI to ${item.info.repoName} PR, merge, and verify parent status`, async () => {
            await browser.clickSubmodulePrFromMatrix(item.info.repoName);
            await browser.verifyChildPrUi({
                owner,
                childRepoName: item.info.repoName,
                childPrNumber: item.pr.prNumber,
                parentRepoName: repos.root.repoName,
                parentPrNumber: s1Prs.root.prNumber,
                screenshotSlug: `s1-${item.key}-before-merge`
            });
            await browser.mergeCurrentPrInUi(`${item.info.repoName}#${item.pr.prNumber}`, `s1-${item.key}-after-merge`);

            mergedSoFar.add(item.key);
            await browser.returnToParentFromChildUi(repos.root.repoName);

            const expectedMatrix = s1MergeOrder.map(m => ({
                repoName: m.info.repoName,
                status: mergedSoFar.has(m.key) ? 'MERGED' : 'OPEN'
            }));
            await browser.verifyParentPrUi({
                prUrl: s1Prs.root.url,
                owner,
                repoName: repos.root.repoName,
                prNumber: s1Prs.root.prNumber,
                expectedChildren: expectedMatrix,
                screenshotPrefix: `s1-root-after-${item.key}`,
                checkNativeSignals: false
            });
        });
    }

    await reporter.step('s1-07-merge-root-manual', 'Verify root PR stayed open (auto-merge=false) and merge manually in UI', async () => {
        await vcs.sleep(8000);
        const rootBefore = vcs.getPrState(provider, owner, repos.root.repoName, s1Prs.root.prNumber);
        reporter.recordAssertion('Root PR did not auto-merge when auto-merge=false', !rootBefore.merged, rootBefore);

        await browser.navigate(s1Prs.root.url);
        await browser.mergeCurrentPrInUi(`${repos.root.repoName}#${s1Prs.root.prNumber}`, 's1-root-after-manual-merge');
        const rootAfter = vcs.getPrState(provider, owner, repos.root.repoName, s1Prs.root.prNumber);
        reporter.recordAssertion('Root PR merged cleanly via UI', rootAfter.merged, rootAfter);

        vcs.runMeta(binPath, ['checkout', 'main', '--json'], rootDir, reporter);
        vcs.runMeta(binPath, ['sync', '--json'], rootDir, reporter);
    });

    //scenario 2: direct descendant submodule only + auto-merge enabled
    let s2Prs = {};
    await reporter.step('s2-01-branch-edit-commit-pr', 'Enable auto-merge and update only direct submodule sub-b', async () => {
        setRepoPolicy(binPath, rootDir, server, reporter, {
            autoMerge: true,
            requireRootApproval: false,
            submoduleChangesOnly: true,
            mergeMethod: 'merge'
        });
        vcs.runMeta(binPath, ['checkout', '-b', s2Branch, '--json'], rootDir, reporter);
        fs.appendFileSync(path.join(subBDir, 'service.txt'), 's2-direct-sub-b-change\n');

        vcs.runMeta(binPath, ['commit', '-m', 'feat(e2e): update direct submodule sub-b only', '--json'], rootDir, reporter);
        vcs.runMeta(binPath, ['push', '--json'], rootDir, reporter);
        const createRes = vcs.runMeta(binPath, [
            'create-pr',
            '--title', 'feat(e2e): update direct submodule sub-b only',
            '--json'
        ], rootDir, reporter);
        const prData = (createRes.json && createRes.json.data && (createRes.json.data.prs || createRes.json.data)) || [];

        s2Prs = {
            root: getExpectedPrInfo(provider, owner, repos.root, s2Branch, prData),
            subB: getExpectedPrInfo(provider, owner, repos.subB, s2Branch, prData)
        };
        await waitForMetaPrTracked(binPath, rootDir, repos.root, [repos.subB], reporter, timeoutMs);
    });

    await reporter.step('s2-02-merge-child-and-verify-automerge', 'Merge sub-b PR in UI and verify top-level PR auto-merges', async () => {
        await browser.verifyParentPrUi({
            prUrl: s2Prs.root.url,
            owner,
            repoName: repos.root.repoName,
            prNumber: s2Prs.root.prNumber,
            expectedChildren: [{repoName: repos.subB.repoName, status: 'OPEN'}],
            expectedPolicy: {
                autoMerge: true,
                requireRootApproval: false,
                submoduleChangesOnly: true
            },
            screenshotPrefix: 's2-root-initial'
        });
        await browser.clickSubmodulePrFromMatrix(repos.subB.repoName);
        await browser.verifyChildPrUi({
            owner,
            childRepoName: repos.subB.repoName,
            childPrNumber: s2Prs.subB.prNumber,
            parentRepoName: repos.root.repoName,
            parentPrNumber: s2Prs.root.prNumber,
            screenshotSlug: 's2-subB-before-merge'
        });
        await browser.mergeCurrentPrInUi(`${repos.subB.repoName}#${s2Prs.subB.prNumber}`, 's2-subB-after-merge');
        await browser.returnToParentFromChildUi(repos.root.repoName);

        await vcs.waitForCondition(() => {
            const state = vcs.getPrState(provider, owner, repos.root.repoName, s2Prs.root.prNumber);
            return state.merged;
        }, {
            timeoutMs,
            intervalMs: 4000,
            label: `auto-merge of root PR ${repos.root.repoName}#${s2Prs.root.prNumber}`
        });
        await browser.waitForPrMergedInUi(s2Prs.root.url, `${repos.root.repoName}#${s2Prs.root.prNumber}`, 's2-root-automerged');

        vcs.runMeta(binPath, ['checkout', 'main', '--json'], rootDir, reporter);
        vcs.runMeta(binPath, ['sync', '--json'], rootDir, reporter);
    });

    //scenario 3: level-3 nested descendant only + cascade auto-merge
    let s3Prs = {};
    await reporter.step('s3-01-branch-edit-commit-pr', 'Update only level-3 nested submodule and create PR chain', async () => {
        setRepoPolicy(binPath, subADir, server, reporter, {
            autoMerge: true,
            requireRootApproval: false,
            submoduleChangesOnly: true,
            mergeMethod: 'merge'
        });
        vcs.runMeta(binPath, ['checkout', '-b', s3Branch, '--json'], rootDir, reporter);
        fs.appendFileSync(path.join(subANestedDir, 'nested.txt'), 's3-level3-only-change\n');

        vcs.runMeta(binPath, ['commit', '-m', 'feat(e2e): update level-3 nested submodule only', '--json'], rootDir, reporter);
        vcs.runMeta(binPath, ['push', '--json'], rootDir, reporter);
        const createRes = vcs.runMeta(binPath, [
            'create-pr',
            '--title', 'feat(e2e): update level-3 nested submodule only',
            '--json'
        ], rootDir, reporter);
        const prData = (createRes.json && createRes.json.data && (createRes.json.data.prs || createRes.json.data)) || [];

        s3Prs = {
            root: getExpectedPrInfo(provider, owner, repos.root, s3Branch, prData),
            subA: getExpectedPrInfo(provider, owner, repos.subA, s3Branch, prData),
            subANested: getExpectedPrInfo(provider, owner, repos.subANested, s3Branch, prData)
        };
        await waitForMetaPrTracked(binPath, rootDir, repos.root, [repos.subANested, repos.subA], reporter, timeoutMs);
    });

    await reporter.step('s3-02-merge-l3-and-verify-cascade', 'Merge level-3 PR in UI and verify cascade auto-merge up to root', async () => {
        await browser.verifyParentPrUi({
            prUrl: s3Prs.root.url,
            owner,
            repoName: repos.root.repoName,
            prNumber: s3Prs.root.prNumber,
            expectedChildren: [
                {repoName: repos.subANested.repoName, status: 'OPEN'},
                {repoName: repos.subA.repoName, status: 'OPEN'}
            ],
            expectedPolicy: {
                autoMerge: true,
                requireRootApproval: false,
                submoduleChangesOnly: true
            },
            screenshotPrefix: 's3-root-initial'
        });

        await browser.clickSubmodulePrFromMatrix(repos.subANested.repoName);
        await browser.verifyChildPrUi({
            owner,
            childRepoName: repos.subANested.repoName,
            childPrNumber: s3Prs.subANested.prNumber,
            parentRepoName: repos.root.repoName,
            parentPrNumber: s3Prs.root.prNumber,
            screenshotSlug: 's3-subANested-before-merge'
        });
        await browser.mergeCurrentPrInUi(`${repos.subANested.repoName}#${s3Prs.subANested.prNumber}`, 's3-subANested-after-merge');
        await browser.returnToParentFromChildUi(repos.root.repoName);

        await vcs.waitForCondition(() => {
            const subAState = vcs.getPrState(provider, owner, repos.subA.repoName, s3Prs.subA.prNumber);
            const rootState = vcs.getPrState(provider, owner, repos.root.repoName, s3Prs.root.prNumber);
            return subAState.merged && rootState.merged;
        }, {
            timeoutMs,
            intervalMs: 4000,
            label: 'cascade auto-merge of sub-a and root PRs'
        });

        await browser.waitForPrMergedInUi(s3Prs.root.url, `${repos.root.repoName}#${s3Prs.root.prNumber}`, 's3-root-cascade-automerged');

        vcs.runMeta(binPath, ['checkout', 'main', '--json'], rootDir, reporter);
        vcs.runMeta(binPath, ['sync', '--json'], rootDir, reporter);
    });

    //scenario 4: submodule + root data changes with submodule-changes-only guard
    let s4Prs = {};
    await reporter.step('s4-01-branch-edit-sub-and-root', 'Update both sub-b and root repo data, then commit, push, and create PRs', async () => {
        setRepoPolicy(binPath, rootDir, server, reporter, {
            autoMerge: true,
            requireRootApproval: false,
            submoduleChangesOnly: true,
            mergeMethod: 'merge'
        });
        vcs.runMeta(binPath, ['checkout', '-b', s4Branch, '--json'], rootDir, reporter);
        fs.appendFileSync(path.join(subBDir, 'service.txt'), 's4-sub-b-change\n');
        fs.appendFileSync(path.join(rootDir, 'README.md'), '\nUpdated by E2E scenario 4.\n');

        vcs.runMeta(binPath, ['commit', '-m', 'feat(e2e): update sub-b and root README', '--json'], rootDir, reporter);
        vcs.runMeta(binPath, ['push', '--json'], rootDir, reporter);
        const createRes = vcs.runMeta(binPath, [
            'create-pr',
            '--title', 'feat(e2e): update sub-b and root README',
            '--json'
        ], rootDir, reporter);
        const prData = (createRes.json && createRes.json.data && (createRes.json.data.prs || createRes.json.data)) || [];

        s4Prs = {
            root: getExpectedPrInfo(provider, owner, repos.root, s4Branch, prData),
            subB: getExpectedPrInfo(provider, owner, repos.subB, s4Branch, prData)
        };
        await waitForMetaPrTracked(binPath, rootDir, repos.root, [repos.subB], reporter, timeoutMs);
    });

    await reporter.step('s4-02-verify-guard-and-manual-merge', 'Merge sub-b, verify root auto-merge is blocked by root edits, then merge root manually', async () => {
        await browser.verifyParentPrUi({
            prUrl: s4Prs.root.url,
            owner,
            repoName: repos.root.repoName,
            prNumber: s4Prs.root.prNumber,
            expectedChildren: [{repoName: repos.subB.repoName, status: 'OPEN'}],
            expectedPolicy: {
                autoMerge: true,
                requireRootApproval: false,
                submoduleChangesOnly: true
            },
            screenshotPrefix: 's4-root-initial'
        });

        await browser.clickSubmodulePrFromMatrix(repos.subB.repoName);
        await browser.verifyChildPrUi({
            owner,
            childRepoName: repos.subB.repoName,
            childPrNumber: s4Prs.subB.prNumber,
            parentRepoName: repos.root.repoName,
            parentPrNumber: s4Prs.root.prNumber,
            screenshotSlug: 's4-subB-before-merge'
        });
        await browser.mergeCurrentPrInUi(`${repos.subB.repoName}#${s4Prs.subB.prNumber}`, 's4-subB-after-merge');
        await browser.returnToParentFromChildUi(repos.root.repoName);

        await browser.verifyParentPrUi({
            prUrl: s4Prs.root.url,
            owner,
            repoName: repos.root.repoName,
            prNumber: s4Prs.root.prNumber,
            expectedChildren: [{repoName: repos.subB.repoName, status: 'MERGED'}],
            screenshotPrefix: 's4-root-subB-merged',
            checkNativeSignals: false
        });

        //allow webhook processing window before asserting root PR did not auto-merge
        await vcs.sleep(15000);
        const rootBefore = vcs.getPrState(provider, owner, repos.root.repoName, s4Prs.root.prNumber);
        reporter.recordAssertion(
            'Root PR auto-merge paused when root files changed with submodule-changes-only=true',
            !rootBefore.merged,
            rootBefore
        );

        await browser.navigate(s4Prs.root.url);
        await browser.mergeCurrentPrInUi(`${repos.root.repoName}#${s4Prs.root.prNumber}`, 's4-root-after-manual-merge');
        const rootAfter = vcs.getPrState(provider, owner, repos.root.repoName, s4Prs.root.prNumber);
        reporter.recordAssertion('Root PR merged manually via UI', rootAfter.merged, rootAfter);
    });
}

module.exports = {runAllScenarios};
