const test = require('node:test');
const assert = require('node:assert');
const fs = require('fs');
const path = require('path');
const os = require('os');
const Module = require('module');

// Lightweight VS Code API mock for standalone Node.js test execution
const originalRequire = Module.prototype.require;
Module.prototype.require = function (request) {
    if (request === 'vscode') {
        return {
            Uri: {
                file: (p) => ({ fsPath: p, scheme: 'file' })
            },
            StatusBarAlignment: { Left: 1, Right: 2 },
            window: {
                createStatusBarItem: () => ({ show: () => {}, hide: () => {}, text: '', tooltip: '' }),
                showErrorMessage: () => {},
                showInformationMessage: () => {},
                withProgress: async (opts, task) => task()
            },
            commands: {
                registerCommand: () => ({ dispose: () => {} }),
                executeCommand: async () => {}
            },
            scm: {
                createSourceControl: () => ({
                    inputBox: {},
                    createResourceGroup: () => ({ resourceStates: [], hideWhenEmpty: true }),
                    dispose: () => {}
                })
            },
            workspace: {
                createFileSystemWatcher: () => ({
                    onDidChange: () => {},
                    onDidCreate: () => {},
                    onDidDelete: () => {},
                    dispose: () => {}
                }),
                onDidChangeWorkspaceFolders: () => ({ dispose: () => {} }),
                workspaceFolders: [{ uri: { fsPath: os.tmpdir() } }],
                getConfiguration: () => ({ get: () => true })
            }
        };
    }
    return originalRequire.apply(this, arguments);
};

const extension = require('../extension.js');

test('extension module exports required lifecycle & helper methods', () => {
    assert.strictEqual(typeof extension.activate, 'function');
    assert.strictEqual(typeof extension.deactivate, 'function');
    assert.strictEqual(typeof extension.isRepoInitialized, 'function');
    assert.strictEqual(typeof extension.createResourceState, 'function');
    assert.strictEqual(typeof extension.runGitMetaCmd, 'function');
    assert.strictEqual(typeof extension.getRepoForPath, 'function');
    assert.strictEqual(typeof extension.getSubmodulePaths, 'function');
});

test('createResourceState correctly formats resource state object', () => {
    const absPath = '/tmp/repo/sub/file.txt';
    const stateAdded = extension.createResourceState(absPath, 'A', true, '[sub]');
    assert.strictEqual(stateAdded.resourceUri.fsPath, absPath);
    assert.strictEqual(stateAdded.contextValue, 'stagedResource');
    assert.strictEqual(stateAdded.decorations.tooltip.includes('Added'), true);
    assert.strictEqual(stateAdded.decorations.tooltip.includes('Staged'), true);

    const stateDeleted = extension.createResourceState(absPath, 'D', false, '[sub]');
    assert.strictEqual(stateDeleted.contextValue, 'changeResource');
    assert.strictEqual(stateDeleted.decorations.strikeThrough, true);
    assert.strictEqual(stateDeleted.decorations.tooltip.includes('Unstaged'), true);

    const stateRenamed = extension.createResourceState(absPath, 'R', true, '[sub]');
    assert.strictEqual(stateRenamed.decorations.tooltip.includes('Renamed'), true);

    const stateUntracked = extension.createResourceState(absPath, '?', false, '[sub]');
    assert.strictEqual(stateUntracked.decorations.faded, true);
    assert.strictEqual(stateUntracked.decorations.tooltip.includes('Untracked'), true);
});

test('isRepoInitialized identifies AGENTS.md MetaStackr marker and hooks', async () => {
    const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'vscode-ext-test-'));
    try {
        const initFalse = await extension.isRepoInitialized(tmpDir);
        assert.strictEqual(initFalse, false);

        fs.writeFileSync(path.join(tmpDir, 'AGENTS.md'), '# MetaStackr Managed Repo\ngit meta status');
        const initTrue = await extension.isRepoInitialized(tmpDir);
        assert.strictEqual(initTrue, true);

        // Hook file test
        const hookDir = path.join(tmpDir, '.git', 'hooks');
        fs.mkdirSync(hookDir, { recursive: true });
        fs.writeFileSync(path.join(hookDir, 'post-checkout'), '#!/bin/sh\ngit-meta sync');
        const hookTrue = await extension.isRepoInitialized(tmpDir);
        assert.strictEqual(hookTrue, true);
    } finally {
        fs.rmSync(tmpDir, { recursive: true, force: true });
    }
});

test('getSubmodulePaths parses .gitmodules file', async () => {
    const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'vscode-ext-subm-'));
    try {
        const emptyPaths = await extension.getSubmodulePaths(tmpDir);
        assert.deepStrictEqual(emptyPaths, []);

        const gitmodules = `
[submodule "sub1"]
    path = sub1
    url = https://github.com/owner/sub1.git
[submodule "vendor/sub2"]
    path = vendor/sub2
    url = git@github.com:owner/sub2.git
`;
        fs.writeFileSync(path.join(tmpDir, '.gitmodules'), gitmodules);
        const parsed = await extension.getSubmodulePaths(tmpDir);
        assert.deepStrictEqual(parsed, ['sub1', 'vendor/sub2']);
    } finally {
        fs.rmSync(tmpDir, { recursive: true, force: true });
    }
});

test('getRepoForPath resolves root vs submodule repo directory', () => {
    const rootPath = '/workspace/meta';
    const rootFile = '/workspace/meta/src/main.js';
    const subFile = '/workspace/meta/packages/sub1/index.js';

    const rootTarget = extension.getRepoForPath(rootFile, rootPath);
    assert.strictEqual(rootTarget.repoDir, rootPath);
    assert.strictEqual(rootTarget.relPath, 'src/main.js');

    const subTarget = extension.getRepoForPath(subFile, rootPath);
    assert.strictEqual(subTarget.repoDir, rootPath);
});

test('setUninitializedState resets state and displays statusBar prompt', async () => {
    await extension.activate({ subscriptions: [] });
    assert.doesNotThrow(() => {
        extension.setUninitializedState(true);
        extension.setUninitializedState(false);
    });
});
