const vscode = require('vscode');
const {exec, execFile} = require('child_process');
const path = require('path');
const fs = require('fs');

let statusBarItem;
let scmProvider = null;
let stagedGroup = null;
let changesGroup = null;
let statusProvider = null;
let isRefreshing = false;
let isRefreshingStatusView = false;
let refreshDebounceTimer = null;
let fileWatcher = null;

function createStatusProvider() {
    const Emitter = vscode.EventEmitter;
    const emitter = Emitter ? new Emitter() : {event: () => ({dispose: () => {}}), fire: () => {}};
    let items = [];

    return {
        onDidChangeTreeData: emitter.event,
        getChildren: () => items,
        getTreeItem: item => {
            if(typeof vscode.TreeItem !== 'function') {
                return item;
            }
            const treeItem = new vscode.TreeItem(item.label);
            treeItem.description = item.description || '';
            if(item.icon && typeof vscode.ThemeIcon === 'function') {
                treeItem.iconPath = new vscode.ThemeIcon(item.icon);
            }
            return treeItem;
        },
        setItems: nextItems => {
            items = nextItems;
            emitter.fire();
        },
        refresh: () => {
            const rootPath = getWorkspaceRoot();
            if(!rootPath || isRefreshingStatusView) {
                return Promise.resolve();
            }
            isRefreshingStatusView = true;
            return execGitMetaJson(rootPath, ['status'])
                .then(res => {
                    items = formatStatusTreeItems(res.parsed || {message: res.raw});
                    emitter.fire();
                })
                .catch(err => {
                    items = [{label: 'Status unavailable', description: err.message, icon: 'warning'}];
                    emitter.fire();
                })
                .finally(() => {
                    isRefreshingStatusView = false;
                });
        }
    };
}

function activate(context) {
    statusBarItem = vscode.window.createStatusBarItem(vscode.StatusBarAlignment.Left, 100);
    statusBarItem.hide();
    context.subscriptions.push(statusBarItem);

    statusProvider = createStatusProvider();
    if(typeof vscode.window.registerTreeDataProvider === 'function') {
        context.subscriptions.push(
            vscode.window.registerTreeDataProvider('metastackr.statusView', statusProvider)
        );
    }

    context.subscriptions.push(
        vscode.commands.registerCommand('metastackr.init', () => {
            const rootPath = getWorkspaceRoot();
            if(!rootPath) {
                vscode.window.showErrorMessage('No workspace folder open to initialize.');
                return;
            }

            return vscode.window.withProgress({
                location: vscode.ProgressLocation.Notification,
                title: 'Initializing MetaStackr...',
                cancellable: false
            }, () => new Promise(resolve => {
                runGitMetaCmd(['init'], err => {
                    if(err) {
                        vscode.window.showErrorMessage(`MetaStackr initialization failed: ${err.message}`);
                        return resolve();
                    }
                    execGitAsync('git config metastackr.initialized true', rootPath)
                        .catch(() => {})
                        .then(() => {
                            vscode.window.showInformationMessage('MetaStackr initialized. Unified source control is active.');
                            return setupInitializedWorkspace(context);
                        })
                        .then(resolve);
                });
            }));
        })
    );

    registerScmCommands(context);
    registerAgentTools(context);

    context.subscriptions.push(
        vscode.workspace.onDidChangeWorkspaceFolders(() => evaluateWorkspaceState(context))
    );

    return evaluateWorkspaceState(context);
}

function evaluateWorkspaceState(context) {
    const rootPath = getWorkspaceRoot();
    if(!rootPath) {
        setUninitializedState();
        return Promise.resolve();
    }

    return isRepoInitialized(rootPath).then(initialized => {
        if(initialized) {
            return setupInitializedWorkspace(context);
        }
        setUninitializedState();
    });
}

function isRepoInitialized(rootPath) {
    if(!rootPath) {
        return Promise.resolve(false);
    }

    return execGitAsync('git config --get metastackr.initialized', rootPath)
        .then(val => {
            if(val.trim() === 'true') {
                return true;
            }
            return hasMarkerFiles(rootPath);
        })
        .catch(() => hasMarkerFiles(rootPath));
}

function hasMarkerFiles(rootPath) {
    try {
        const agentsPath = path.join(rootPath, 'AGENTS.md');
        if(fs.existsSync(agentsPath)) {
            const content = fs.readFileSync(agentsPath, 'utf8');
            if(content.includes('MetaStackr') || content.includes('git-meta') || content.includes('git meta')) {
                return true;
            }
        }
    } catch(e) {}

    try {
        const hookPath = path.join(rootPath, '.git', 'hooks', 'post-checkout');
        if(fs.existsSync(hookPath)) {
            const content = fs.readFileSync(hookPath, 'utf8');
            if(content.includes('git-meta') || content.includes('git meta')) {
                return true;
            }
        }
    } catch(e) {}

    return false;
}

function setupInitializedWorkspace(context) {
    return Promise.resolve(vscode.commands.executeCommand('setContext', 'metastackr.isInitialized', true))
        .then(() => disableBuiltinGit())
        .then(() => {
            if(!scmProvider) {
                scmProvider = vscode.scm.createSourceControl('metastackr', 'MetaStackr');
                scmProvider.inputBox.placeholder = 'Message (Press Enter or Click Checkmark to Commit)';
                scmProvider.acceptInputCommand = {command: 'metastackr.commit', title: 'Commit'};

                stagedGroup = scmProvider.createResourceGroup('staged', 'Staged Changes');
                changesGroup = scmProvider.createResourceGroup('changes', 'Changes');
                stagedGroup.hideWhenEmpty = true;
                changesGroup.hideWhenEmpty = true;

                context.subscriptions.push(scmProvider);
            }

            statusBarItem.command = 'metastackr.refresh';
            statusBarItem.tooltip = 'MetaStackr: Click to refresh status';
            statusBarItem.text = '$(git-branch) MetaStackr: Active';
            statusBarItem.show();

            if(!fileWatcher) {
                fileWatcher = vscode.workspace.createFileSystemWatcher('**/*');
                fileWatcher.onDidChange(() => triggerDebouncedRefresh());
                fileWatcher.onDidCreate(() => triggerDebouncedRefresh());
                fileWatcher.onDidDelete(() => triggerDebouncedRefresh());
                context.subscriptions.push(fileWatcher);
            }

            return refreshStatus();
        });
}

function setUninitializedState() {
    vscode.commands.executeCommand('setContext', 'metastackr.isInitialized', false);

    if(scmProvider) {
        scmProvider.dispose();
        scmProvider = null;
        stagedGroup = null;
        changesGroup = null;
    }

    if(fileWatcher) {
        fileWatcher.dispose();
        fileWatcher = null;
    }

    if(statusProvider) {
        statusProvider.setItems([]);
    }

    if(statusBarItem) {
        statusBarItem.hide();
    }
}

function disableBuiltinGit() {
    const config = vscode.workspace.getConfiguration('metastackr');
    const autoDisable = config.get('autoDisableBuiltinGit', true);
    if(!autoDisable) {
        return Promise.resolve();
    }

    try {
        const gitConfig = vscode.workspace.getConfiguration('git');
        if(gitConfig.get('enabled') !== false) {
            return Promise.resolve(gitConfig.update('enabled', false, vscode.ConfigurationTarget.Workspace))
                .catch(err => {
                    console.warn('Could not update git.enabled setting:', err);
                });
        }
    } catch(err) {
        console.warn('Could not update git.enabled setting:', err);
    }

    return Promise.resolve();
}

function registerScmCommands(context) {
    context.subscriptions.push(
        vscode.commands.registerCommand('metastackr.openFile', resourceUri => {
            if(resourceUri) {
                return vscode.commands.executeCommand('vscode.open', resourceUri).catch(e => {
                    console.error('Failed to open file:', e);
                });
            }
        })
    );

    context.subscriptions.push(
        vscode.commands.registerCommand('metastackr.refresh', () => {
            refreshStatus();
        })
    );

    context.subscriptions.push(
        vscode.commands.registerCommand('metastackr.refreshStatusView', () => {
            if(statusProvider) {
                return statusProvider.refresh();
            }
        })
    );

    context.subscriptions.push(
        vscode.commands.registerCommand('metastackr.stage', resourceState => {
            const uri = resourceState?.resourceUri || (resourceState instanceof vscode.Uri ? resourceState : null);
            const rootPath = getWorkspaceRoot();
            if(!uri || !rootPath) {
                return;
            }

            const targetInfo = getRepoForPath(uri.fsPath, rootPath);
            return execGitAsync(`git add -- "${targetInfo.relPath}"`, targetInfo.repoDir)
                .then(() => refreshStatus())
                .catch(err => {
                    vscode.window.showErrorMessage(`Failed to stage ${targetInfo.relPath}: ${err.message}`);
                });
        })
    );

    context.subscriptions.push(
        vscode.commands.registerCommand('metastackr.unstage', resourceState => {
            const uri = resourceState?.resourceUri || (resourceState instanceof vscode.Uri ? resourceState : null);
            const rootPath = getWorkspaceRoot();
            if(!uri || !rootPath) {
                return;
            }

            const targetInfo = getRepoForPath(uri.fsPath, rootPath);
            return execGitAsync(`git restore --staged -- "${targetInfo.relPath}" || git reset HEAD -- "${targetInfo.relPath}"`, targetInfo.repoDir)
                .then(() => refreshStatus())
                .catch(err => {
                    vscode.window.showErrorMessage(`Failed to unstage ${targetInfo.relPath}: ${err.message}`);
                });
        })
    );

    context.subscriptions.push(
        vscode.commands.registerCommand('metastackr.stageAll', () => {
            const rootPath = getWorkspaceRoot();
            if(!rootPath) {
                return;
            }

            return getSubmodulePaths(rootPath)
                .then(submodules => {
                    const dirs = [rootPath, ...submodules.map(s => path.join(rootPath, s)).filter(d => fs.existsSync(d))];
                    return dirs.reduce((chain, dir) => chain.then(() => execGitAsync('git add -A', dir)), Promise.resolve());
                })
                .then(() => {
                    vscode.window.showInformationMessage('Staged all changes across worktree.');
                    return refreshStatus();
                })
                .catch(err => {
                    vscode.window.showErrorMessage(`Failed to stage all changes: ${err.message}`);
                });
        })
    );

    context.subscriptions.push(
        vscode.commands.registerCommand('metastackr.unstageAll', () => {
            const rootPath = getWorkspaceRoot();
            if(!rootPath) {
                return;
            }

            return getSubmodulePaths(rootPath)
                .then(submodules => {
                    const dirs = [rootPath, ...submodules.map(s => path.join(rootPath, s)).filter(d => fs.existsSync(d))];
                    return dirs.reduce(
                        (chain, dir) => chain.then(() => execGitAsync('git restore --staged . || git reset HEAD', dir)),
                        Promise.resolve()
                    );
                })
                .then(() => {
                    vscode.window.showInformationMessage('Unstaged all changes across worktree.');
                    return refreshStatus();
                })
                .catch(err => {
                    vscode.window.showErrorMessage(`Failed to unstage all changes: ${err.message}`);
                });
        })
    );

    context.subscriptions.push(
        vscode.commands.registerCommand('metastackr.commit', () => {
            if(!scmProvider) {
                return;
            }

            const existingMsg = scmProvider.inputBox.value.trim();
            const promptForMsg = existingMsg
                ? Promise.resolve(existingMsg)
                : vscode.window.showInputBox({
                    prompt: 'Enter commit message',
                    placeHolder: 'e.g. feat: implement user authentication'
                });

            return promptForMsg.then(msg => {
                if(!msg) {
                    return;
                }

                const hasStaged = stagedGroup?.resourceStates && stagedGroup.resourceStates.length > 0;
                const hasChanges = changesGroup?.resourceStates && changesGroup.resourceStates.length > 0;
                if(!hasStaged && !hasChanges) {
                    vscode.window.showInformationMessage('No changes found to commit.');
                    return;
                }

                const args = ['commit', '-m', msg];
                if(hasStaged) {
                    args.push('--staged');
                }

                return vscode.window.withProgress({
                    location: vscode.ProgressLocation.Notification,
                    title: hasStaged ? 'Committing staged changes with MetaStackr...' : 'Creating atomic commit across submodules...',
                    cancellable: false
                }, () => new Promise(resolve => {
                    runGitMetaCmd(args, err => {
                        if(err) {
                            vscode.window.showErrorMessage(`Commit failed: ${err.message}`);
                        } else {
                            scmProvider.inputBox.value = '';
                            vscode.window.showInformationMessage(hasStaged ? 'Staged commit succeeded.' : 'Atomic commit succeeded.');
                            refreshStatus();
                        }
                        resolve();
                    });
                }));
            });
        })
    );

    context.subscriptions.push(
        vscode.commands.registerCommand('metastackr.checkout', () => {
            return Promise.resolve(vscode.window.showInputBox({prompt: 'Enter branch name to checkout system-wide'}))
                .then(branch => {
                    if(!branch) {
                        return;
                    }

                    return vscode.window.withProgress({
                        location: vscode.ProgressLocation.Notification,
                        title: `Switching to branch '${branch}'...`,
                        cancellable: false
                    }, () => new Promise(resolve => {
                        runGitMetaCmd(['checkout', branch], err => {
                            if(err) {
                                vscode.window.showErrorMessage(`Checkout failed: ${err.message}`);
                            } else {
                                vscode.window.showInformationMessage(`Switched to branch '${branch}' across workspace.`);
                                refreshStatus();
                            }
                            resolve();
                        });
                    }));
                });
        })
    );

    context.subscriptions.push(
        vscode.commands.registerCommand('metastackr.push', () => {
            return vscode.window.withProgress({
                location: vscode.ProgressLocation.Notification,
                title: 'Pushing submodules and parent repo...',
                cancellable: false
            }, () => new Promise(resolve => {
                runGitMetaCmd(['push'], err => {
                    if(err) {
                        vscode.window.showErrorMessage(`Push failed: ${err.message}`);
                    } else {
                        vscode.window.showInformationMessage('Bottom-up push succeeded.');
                        refreshStatus();
                    }
                    resolve();
                });
            }));
        })
    );

    context.subscriptions.push(
        vscode.commands.registerCommand('metastackr.sync', () => {
            return vscode.window.withProgress({
                location: vscode.ProgressLocation.Notification,
                title: 'Syncing submodules...',
                cancellable: false
            }, () => new Promise(resolve => {
                runGitMetaCmd(['sync'], err => {
                    if(err) {
                        vscode.window.showErrorMessage(`Sync failed: ${err.message}`);
                    } else {
                        vscode.window.showInformationMessage('Submodules synced with upstream origin.');
                        refreshStatus();
                    }
                    resolve();
                });
            }));
        })
    );
}

function registerAgentTools(context) {
    if(!vscode.lm || typeof vscode.lm.registerTool !== 'function') {
        return;
    }

    const toolSpecs = [
        {name: 'metastackr_status', buildArgs: () => ['status']},
        {
            name: 'metastackr_commit',
            buildArgs: input => {
                const msg = String(input?.message || '').trim();
                if(!msg) {
                    return null;
                }
                return ['commit', '-m', msg, ...(input?.staged ? ['--staged'] : [])];
            }
        },
        {name: 'metastackr_push', buildArgs: () => ['push']},
        {
            name: 'metastackr_checkout',
            buildArgs: input => {
                const branch = String(input?.branch || '').trim();
                if(!branch) {
                    return null;
                }
                return ['checkout', ...(input?.create ? ['-b'] : []), branch];
            }
        },
        {name: 'metastackr_sync', buildArgs: () => ['sync']}
    ];

    const wrapResult = text => {
        if(typeof vscode.LanguageModelToolResult === 'function' && typeof vscode.LanguageModelTextPart === 'function') {
            return new vscode.LanguageModelToolResult([new vscode.LanguageModelTextPart(text)]);
        }
        return {content: [{value: text}]};
    };

    toolSpecs.forEach(spec => {
        const disposable = vscode.lm.registerTool(spec.name, {
            invoke: options => {
                const rootPath = getWorkspaceRoot();
                if(!rootPath) {
                    return Promise.resolve(wrapResult('No workspace folder is open.'));
                }

                return isRepoInitialized(rootPath).then(initialized => {
                    if(!initialized) {
                        return wrapResult('MetaStackr is not initialized in this workspace.');
                    }
                    const args = spec.buildArgs(options?.input || {});
                    if(!args) {
                        return wrapResult(`Missing required parameters for ${spec.name}.`);
                    }
                    return execGitMetaJson(rootPath, args)
                        .then(res => wrapResult(res.raw || JSON.stringify(res.parsed || {success: true})))
                        .catch(err => wrapResult(`MetaStackr error: ${err.message}`));
                });
            }
        });
        context.subscriptions.push(disposable);
    });
}

function triggerDebouncedRefresh() {
    if(refreshDebounceTimer) {
        clearTimeout(refreshDebounceTimer);
    }
    refreshDebounceTimer = setTimeout(() => {
        refreshStatus();
    }, 600);
}

function getWorkspaceRoot() {
    return vscode.workspace.workspaceFolders?.[0]?.uri.fsPath;
}

//map an absolute file path to its containing submodule or root repo
function getRepoForPath(filePath, rootPath) {
    const submodules = getSubmodulePathsSync(rootPath);
    for(const sub of submodules) {
        const subAbsDir = path.join(rootPath, sub);
        if(filePath.startsWith(subAbsDir + path.sep) || filePath === subAbsDir) {
            const relPath = path.relative(subAbsDir, filePath);
            return {repoDir: subAbsDir, relPath, isSubmodule: true, subPath: sub};
        }
    }
    const relPath = path.relative(rootPath, filePath);
    return {repoDir: rootPath, relPath, isSubmodule: false, subPath: ''};
}

function getSubmodulePathsSync(rootPath) {
    try {
        const gitmodulesPath = path.join(rootPath, '.gitmodules');
        if(!fs.existsSync(gitmodulesPath)) {
            return [];
        }
        const content = fs.readFileSync(gitmodulesPath, 'utf8');
        const matches = [];
        const regex = /path\s*=\s*(.+)/g;
        let match;
        while((match = regex.exec(content)) !== null) {
            matches.push(match[1].trim());
        }
        return matches;
    } catch(e) {
        return [];
    }
}

function getSubmodulePaths(rootPath) {
    return Promise.resolve(getSubmodulePathsSync(rootPath));
}

function filterRootEntries(entries, submodules) {
    const subSet = new Set(submodules || []);
    return (entries || []).filter(entry => !subSet.has(entry.relPath));
}

function formatStatusTreeItems(payload) {
    const data = payload?.data || payload || {};
    const local = data.local_status;
    const remote = data.remote_pr;

    if(!local) {
        return [{
            label: payload?.message || 'Run Refresh to load MetaStackr status',
            description: '',
            icon: 'info'
        }];
    }

    const formatDrift = (uncommitted, unpushed) => {
        const parts = [];
        if(uncommitted) {
            parts.push('dirty');
        }
        if(unpushed > 0) {
            parts.push(`${unpushed} unpushed`);
        }
        return parts.length < 1 ? 'clean' : parts.join(', ');
    };

    const items = [{
        label: `Branch: ${local.meta_branch || 'detached'}`,
        description: formatDrift(local.has_uncommitted, local.unpushed_commits),
        icon: 'git-branch'
    }];

    const metaPr = remote?.MetaPR;
    if(metaPr && metaPr.pr_number) {
        items.push({
            label: `Meta PR #${metaPr.pr_number}`,
            description: metaPr.status || 'OPEN',
            icon: 'git-pull-request'
        });
    } else if(remote && remote.Reachable === false) {
        items.push({
            label: 'Meta PR: Backend offline',
            description: 'local drift only',
            icon: 'warning'
        });
    } else {
        items.push({
            label: 'Meta PR: None',
            description: 'no open PR for branch',
            icon: 'git-pull-request'
        });
    }

    const childPrs = metaPr?.child_prs || [];
    (local.submodules || []).forEach(sub => {
        const child = childPrs.find(c => c.submodule_path === sub.path);
        const prLabel = child ? `PR #${child.pr_number} (${child.status || 'OPEN'})` : 'no PR';
        const drift = formatDrift(sub.has_uncommitted, sub.unpushed_commits);
        items.push({
            label: sub.path,
            description: `${sub.branch || 'detached'} | ${drift} | ${prLabel}`,
            icon: 'repo'
        });
    });

    return items;
}

function execGitAsync(cmd, cwd) {
    return new Promise((resolve, reject) => {
        exec(cmd, {cwd}, (err, stdout, stderr) => {
            if(err) {
                reject(new Error(stderr || stdout || err.message));
            } else {
                resolve(stdout);
            }
        });
    });
}

function parseGitPorcelain(cwd) {
    return execGitAsync('git status --porcelain=v1 -u', cwd)
        .then(stdout => {
            const entries = [];
            for(const line of stdout.split('\n')) {
                if(!line || line.length < 3) {
                    continue;
                }
                const stagedCode = line[0];
                const unstagedCode = line[1];
                let rawPath = line.substring(3).trim();
                if(rawPath.includes(' -> ')) {
                    rawPath = rawPath.split(' -> ')[1].trim();
                }
                if(rawPath.startsWith('"') && rawPath.endsWith('"')) {
                    rawPath = rawPath.slice(1, -1);
                }

                entries.push({
                    stagedCode: stagedCode !== ' ' && stagedCode !== '?' ? stagedCode : null,
                    unstagedCode: unstagedCode !== ' ' || stagedCode === '?' ? (stagedCode === '?' ? '?' : unstagedCode) : null,
                    relPath: rawPath,
                    absPath: path.join(cwd, rawPath)
                });
            }
            return entries;
        })
        .catch(() => []);
}

function refreshStatus() {
    if(isRefreshing || !scmProvider) {
        return Promise.resolve();
    }
    isRefreshing = true;

    const rootPath = getWorkspaceRoot();
    if(!rootPath) {
        isRefreshing = false;
        return Promise.resolve();
    }

    return getSubmodulePaths(rootPath)
        .then(submodules => {
            const branchPromise = execGitAsync('git symbolic-ref --short HEAD || git rev-parse --short HEAD', rootPath)
                .then(out => out.trim())
                .catch(() => 'main');

            const rootPromise = parseGitPorcelain(rootPath)
                .then(entries => filterRootEntries(entries, submodules));

            const subPromises = submodules.map(sub => {
                const subDir = path.join(rootPath, sub);
                if(!fs.existsSync(subDir)) {
                    return Promise.resolve({sub, entries: []});
                }
                return parseGitPorcelain(subDir).then(entries => ({sub, entries}));
            });

            return Promise.all([branchPromise, rootPromise, Promise.all(subPromises)]);
        })
        .then(([rootBranch, rootEntries, subResults]) => {
            const stagedList = [];
            const changesList = [];

            rootEntries.forEach(entry => {
                if(entry.stagedCode) {
                    stagedList.push(createResourceState(entry.absPath, entry.stagedCode, true, entry.relPath));
                }
                if(entry.unstagedCode) {
                    changesList.push(createResourceState(entry.absPath, entry.unstagedCode, false, entry.relPath));
                }
            });

            subResults.forEach(({sub, entries}) => {
                entries.forEach(entry => {
                    const displayLabel = `[${sub}] ${entry.relPath}`;
                    if(entry.stagedCode) {
                        stagedList.push(createResourceState(entry.absPath, entry.stagedCode, true, displayLabel));
                    }
                    if(entry.unstagedCode) {
                        changesList.push(createResourceState(entry.absPath, entry.unstagedCode, false, displayLabel));
                    }
                });
            });

            if(stagedGroup) {
                stagedGroup.resourceStates = stagedList;
            }
            if(changesGroup) {
                changesGroup.resourceStates = changesList;
            }

            const stagedCount = stagedList.length;
            const changesCount = changesList.length;
            if(stagedCount < 1 && changesCount < 1) {
                statusBarItem.text = `$(git-branch) Meta: ${rootBranch} $(check)`;
            } else {
                statusBarItem.text = `$(git-branch) Meta: ${rootBranch} | $(diff-added) ${stagedCount} staged, $(diff-modified) ${changesCount} changes`;
            }

            //update status tree without blocking local SCM refresh
            if(statusProvider) {
                statusProvider.refresh();
            }
        })
        .catch(err => {
            console.error('Error refreshing MetaStackr status:', err);
        })
        .finally(() => {
            isRefreshing = false;
        });
}

function createResourceState(absPath, statusCode, isStaged, displayLabel) {
    const uri = vscode.Uri.file(absPath);
    const isDeleted = statusCode === 'D';
    const isUntracked = statusCode === '?';

    let statusText = 'Modified';
    if(statusCode === 'A') {
        statusText = 'Added';
    } else if(statusCode === 'D') {
        statusText = 'Deleted';
    } else if(statusCode === 'R') {
        statusText = 'Renamed';
    } else if(statusCode === '?') {
        statusText = 'Untracked';
    }

    return {
        resourceUri: uri,
        command: {
            command: 'metastackr.openFile',
            title: 'Open File',
            arguments: [uri]
        },
        decorations: {
            tooltip: `${displayLabel}: ${statusText} (${isStaged ? 'Staged' : 'Unstaged'})`,
            strikeThrough: isDeleted,
            faded: isUntracked
        },
        contextValue: isStaged ? 'stagedResource' : 'changeResource'
    };
}

function execFilePromise(bin, args, cwd) {
    return new Promise((resolve, reject) => {
        execFile(bin, args, {cwd}, (err, stdout, stderr) => {
            resolve({err, stdout, stderr});
        });
    });
}

function execGitMetaJson(rootPath, args) {
    const cliArgs = [...args, '--json'];
    return execFilePromise('git', ['meta', ...cliArgs], rootPath).then(first => {
        const missingSubcmd = first.err && (first.err.code === 'ENOENT' || /'meta' is not a git command/i.test(first.stderr || ''));
        if(missingSubcmd) {
            return execFilePromise('git-meta', cliArgs, rootPath);
        }
        return first;
    }).then(({err, stdout, stderr}) => {
        const raw = (stdout || '').trim();
        if(err && !raw) {
            throw new Error((stderr || err.message || 'MetaStackr CLI error').trim());
        }
        try {
            const parsed = JSON.parse(raw);
            if(parsed.success === false) {
                throw new Error(parsed.message || 'MetaStackr CLI error');
            }
            return {raw, parsed};
        } catch(parseErr) {
            if(err) {
                throw new Error((stderr || raw || err.message).trim());
            }
            if(parseErr instanceof SyntaxError) {
                return {raw, parsed: null};
            }
            throw parseErr;
        }
    });
}

function runGitMetaCmd(args, callback) {
    const rootPath = getWorkspaceRoot();
    if(!rootPath) {
        callback(new Error('No workspace folder open'));
        return;
    }

    execGitMetaJson(rootPath, args)
        .then(res => callback(null, res.parsed?.message || res.raw || 'Command executed'))
        .catch(err => callback(err));
}

function deactivate() {}

module.exports = {
    activate,
    deactivate,
    isRepoInitialized,
    createResourceState,
    runGitMetaCmd,
    getRepoForPath,
    getSubmodulePaths,
    setUninitializedState,
    filterRootEntries,
    formatStatusTreeItems
};
