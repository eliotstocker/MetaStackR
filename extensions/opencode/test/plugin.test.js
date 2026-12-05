import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import {createMetaStackrPlugin} from '../index.js';
import {inspectBashCommand, parseGitmodulesPaths} from '../lib/guard.js';

function makeTempMetaWorkspace() {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'opencode-metastackr-'));
    fs.writeFileSync(path.join(dir, '.gitmodules'), [
        '[submodule "services/orders"]',
        '\tpath = services/orders',
        '\turl = https://github.com/acme/orders.git',
        '[submodule "services/payments"]',
        '\tpath = services/payments',
        '\turl = https://github.com/acme/payments.git',
        ''
    ].join('\n'));
    return dir;
}

test('parseGitmodulesPaths extracts normalized paths without duplicates', () => {
    const paths = parseGitmodulesPaths(`
[submodule "a"]
    path = ./services/orders/
[submodule "b"]
    path = services/orders
[submodule "c"]
    path = libs\\shared
`);
    assert.deepEqual(paths, ['services/orders', 'libs/shared']);
});

test('inspectBashCommand blocks mutating raw git commands inside submodules', () => {
    const subs = ['services/orders', 'services/payments'];

    const blockedCd = inspectBashCommand('cd services/orders && git commit -m "oops"', subs);
    assert.equal(blockedCd.blocked, true);
    assert.equal(blockedCd.submodule, 'services/orders');
    assert.equal(blockedCd.subcommand, 'commit');

    const blockedCFlag = inspectBashCommand('git -C services/payments checkout -b feat/x', subs);
    assert.equal(blockedCFlag.blocked, true);
    assert.equal(blockedCFlag.submodule, 'services/payments');
    assert.equal(blockedCFlag.subcommand, 'checkout');
});

test('inspectBashCommand allows read-only inspection and git meta commands', () => {
    const subs = ['services/orders'];

    assert.equal(inspectBashCommand('git meta commit -m "ok"', subs).blocked, false);
    assert.equal(inspectBashCommand('cd services/orders && git diff --stat', subs).blocked, false);
    assert.equal(inspectBashCommand('git commit -m "root commit"', subs).blocked, false);
});

test('plugin hooks enforce bash guard and inject submodule rules into system prompt', async () => {
    const tmp = makeTempMetaWorkspace();
    try {
        const calls = [];
        const pluginFactory = createMetaStackrPlugin({
            runner: async (args, cwd) => {
                calls.push({args, cwd});
                return JSON.stringify({ok: true, args});
            }
        });
        const hooks = await pluginFactory({worktree: tmp, directory: tmp});

        await assert.rejects(
            () => hooks['tool.execute.before']({tool: 'bash'}, {args: {command: 'cd services/orders && git push'}}),
            /Blocked raw 'git push' inside submodule 'services\/orders'/
        );

        await hooks['tool.execute.before']({tool: 'bash'}, {args: {command: 'git meta push'}});

        const sysOut = {system: []};
        await hooks['experimental.chat.system.transform']({sessionID: 's1'}, sysOut);
        assert.equal(sysOut.system.length, 1);
        assert.match(sysOut.system[0], /services\/orders/);
        assert.match(sysOut.system[0], /services\/payments/);

        await hooks.tool.metastackr_checkout.execute({branch: 'feat/demo', create: true}, {worktree: tmp});
        await hooks.tool.metastackr_commit.execute({message: 'feat: sync both'}, {worktree: tmp});
        await hooks.tool.metastackr_create_pr.execute({title: 'feat: sync both', draft: true}, {worktree: tmp});
        await hooks.tool.metastackr_status.execute({}, {worktree: tmp});
        await hooks.tool.metastackr_push.execute({}, {worktree: tmp});
        await hooks.tool.metastackr_sync.execute({}, {worktree: tmp});
        await hooks.tool.metastackr_rebase.execute({upstream: 'origin/main'}, {worktree: tmp});

        assert.deepEqual(calls.map(c => c.args), [
            ['checkout', '-b', 'feat/demo'],
            ['commit', '-m', 'feat: sync both'],
            ['create-pr', '--title', 'feat: sync both', '--draft'],
            ['status'],
            ['push'],
            ['sync'],
            ['rebase', 'origin/main']
        ]);
    } finally {
        fs.rmSync(tmp, {recursive: true, force: true});
    }
});
