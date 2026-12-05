const test = require('node:test');
const assert = require('node:assert');
const fs = require('fs');
const path = require('path');
const os = require('os');
const Module = require('module');

let statusBarShown = false;
const registeredTools = [];
const registeredTreeViews = [];

//lightweight VS Code API mock for standalone Node test execution
const originalRequire = Module.prototype.require;
Module.prototype.require = function(request) {
    if(request === 'vscode') {
        class EventEmitter {
            constructor() {
                this._listeners = [];
                this.event = listener => {
                    this._listeners.push(listener);
                    return {dispose: () => {}};
                };
            }

            fire(data) {
                this._listeners.forEach(fn => fn(data));
            }
        }

        class TreeItem {
            constructor(label) {
                this.label = label;
            }
        }

        class ThemeIcon {
            constructor(id) {
                this.id = id;
            }
        }

        class LanguageModelTextPart {
            constructor(value) {
                this.value = value;
            }
        }

        class LanguageModelToolResult {
            constructor(content) {
                this.content = content;
            }
        }

        return {
            EventEmitter,
            TreeItem,
            ThemeIcon,
            LanguageModelTextPart,
            LanguageModelToolResult,
            Uri: {
                file: p => ({fsPath: p, scheme: 'file'})
            },
            StatusBarAlignment: {Left: 1, Right: 2},
            window: {
                createStatusBarItem: () => ({
                    show: () => {
                        statusBarShown = true;
                    },
                    hide: () => {
                        statusBarShown = false;
                    },
                    text: '',
                    tooltip: ''
                }),
                registerTreeDataProvider: (viewId, provider) => {
                    registeredTreeViews.push({viewId, provider});
                    return {dispose: () => {}};
                },
                showErrorMessage: () => {},
                showInformationMessage: () => {},
                withProgress: (opts, task) => Promise.resolve(task())
            },
            commands: {
                registerCommand: () => ({dispose: () => {}}),
                executeCommand: () => Promise.resolve()
            },
            scm: {
                createSourceControl: () => ({
                    inputBox: {},
                    createResourceGroup: () => ({resourceStates: [], hideWhenEmpty: true}),
                    dispose: () => {}
                })
            },
            lm: {
                registerTool: (name, handler) => {
                    registeredTools.push({name, handler});
                    return {dispose: () => {}};
                }
            },
            workspace: {
                createFileSystemWatcher: () => ({
                    onDidChange: () => {},
                    onDidCreate: () => {},
                    onDidDelete: () => {},
                    dispose: () => {}
                }),
                onDidChangeWorkspaceFolders: () => ({dispose: () => {}}),
                workspaceFolders: [{uri: {fsPath: os.tmpdir()}}],
                getConfiguration: () => ({get: () => true})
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
    assert.strictEqual(typeof extension.filterRootEntries, 'function');
    assert.strictEqual(typeof extension.formatStatusTreeItems, 'function');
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

test('filterRootEntries hides submodule pointer rows', () => {
    const entries = [
        {relPath: 'README.md', absPath: '/repo/README.md'},
        {relPath: 'sub/orders', absPath: '/repo/sub/orders'},
        {relPath: 'sub/payments', absPath: '/repo/sub/payments'}
    ];
    const filtered = extension.filterRootEntries(entries, ['sub/orders', 'sub/payments']);
    assert.deepStrictEqual(filtered.map(e => e.relPath), ['README.md']);
});

test('formatStatusTreeItems renders branch, meta PR, and child submodules', () => {
    const items = extension.formatStatusTreeItems({
        success: true,
        data: {
            local_status: {
                meta_branch: 'feat/checkout',
                has_uncommitted: false,
                unpushed_commits: 1,
                submodules: [
                    {path: 'sub/orders', branch: 'feat/checkout', has_uncommitted: true, unpushed_commits: 0},
                    {path: 'sub/payments', branch: 'feat/checkout', has_uncommitted: false, unpushed_commits: 0}
                ]
            },
            remote_pr: {
                Reachable: true,
                MetaPR: {
                    pr_number: 12,
                    status: 'OPEN',
                    child_prs: [{submodule_path: 'sub/orders', pr_number: 4, status: 'MERGED'}]
                }
            }
        }
    });

    assert.strictEqual(items.length, 4);
    assert.strictEqual(items[0].label, 'Branch: feat/checkout');
    assert.strictEqual(items[0].description, '1 unpushed');
    assert.strictEqual(items[1].label, 'Meta PR #12');
    assert.strictEqual(items[1].description, 'OPEN');
    assert.strictEqual(items[2].label, 'sub/orders');
    assert.strictEqual(items[2].description, 'feat/checkout | dirty | PR #4 (MERGED)');
    assert.strictEqual(items[3].label, 'sub/payments');
    assert.strictEqual(items[3].description, 'feat/checkout | clean | no PR');
});

test('formatStatusTreeItems handles offline backend and missing local status', () => {
    const offline = extension.formatStatusTreeItems({
        local_status: {meta_branch: 'main', has_uncommitted: false, unpushed_commits: 0, submodules: []},
        remote_pr: {Reachable: false}
    });
    assert.strictEqual(offline[1].label, 'Meta PR: Backend offline');

    const empty = extension.formatStatusTreeItems({message: 'git meta not ready'});
    assert.strictEqual(empty.length, 1);
    assert.strictEqual(empty[0].label, 'git meta not ready');
});

test('isRepoInitialized identifies AGENTS.md MetaStackr marker and hooks', async () => {
    const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'vscode-ext-test-'));
    try {
        const initFalse = await extension.isRepoInitialized(tmpDir);
        assert.strictEqual(initFalse, false);

        fs.writeFileSync(path.join(tmpDir, 'AGENTS.md'), '# MetaStackr Managed Repo\ngit meta status');
        const initTrue = await extension.isRepoInitialized(tmpDir);
        assert.strictEqual(initTrue, true);

        const hookDir = path.join(tmpDir, '.git', 'hooks');
        fs.mkdirSync(hookDir, {recursive: true});
        fs.writeFileSync(path.join(hookDir, 'post-checkout'), '#!/bin/sh\ngit-meta sync');
        const hookTrue = await extension.isRepoInitialized(tmpDir);
        assert.strictEqual(hookTrue, true);
    } finally {
        fs.rmSync(tmpDir, {recursive: true, force: true});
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
        fs.rmSync(tmpDir, {recursive: true, force: true});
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

test('activate registers status tree view and LM tools and stays silent when uninitialized', async () => {
    registeredTools.length = 0;
    registeredTreeViews.length = 0;
    statusBarShown = true;

    await extension.activate({subscriptions: []});

    assert.strictEqual(statusBarShown, false);
    assert.strictEqual(registeredTreeViews.some(v => v.viewId === 'metastackr.statusView'), true);
    assert.deepStrictEqual(
        registeredTools.map(t => t.name),
        ['metastackr_status', 'metastackr_commit', 'metastackr_push', 'metastackr_checkout', 'metastackr_sync']
    );

    const statusTool = registeredTools.find(t => t.name === 'metastackr_status');
    const result = await statusTool.handler.invoke({input: {}});
    assert.strictEqual(result.content[0].value.includes('not initialized'), true);

    assert.doesNotThrow(() => {
        extension.setUninitializedState();
        assert.strictEqual(statusBarShown, false);
    });
});
