import {inspectBashCommand, loadSubmodulePaths} from './lib/guard.js';
import {runGitMeta} from './lib/runner.js';

function createFallbackSchemaBuilder() {
    const makeType = typeName => {
        const node = {
            _type: typeName,
            _optional: false,
            _description: '',
            optional() {
                return {...node, _optional: true};
            },
            describe(text) {
                return {...node, _description: text};
            }
        };
        return node;
    };

    const fallbackTool = def => def;
    fallbackTool.schema = {
        string: () => makeType('string'),
        boolean: () => makeType('boolean'),
        number: () => makeType('number')
    };
    return fallbackTool;
}

async function resolveToolFactory(toolOverride) {
    if(toolOverride) {
        return toolOverride;
    }
    try {
        const mod = await import('@opencode-ai/plugin');
        if(mod && mod.tool) {
            return mod.tool;
        }
    } catch {
        //fall back when running tests without @opencode-ai/plugin installed
    }
    return createFallbackSchemaBuilder();
}

export function createMetaStackrPlugin({runner = runGitMeta, toolFactory = null} = {}) {
    return async function MetaStackrPlugin(ctx = {}) {
        const tool = await resolveToolFactory(toolFactory);
        const z = tool.schema;
        const defaultRoot = ctx.worktree || ctx.directory || process.cwd();
        const workDirFor = context => (context && (context.worktree || context.directory)) || defaultRoot;

        return {
            'tool.execute.before': async (input, output) => {
                if(!input || input.tool !== 'bash') {
                    return;
                }
                const command = output && output.args && output.args.command;
                const submodulePaths = loadSubmodulePaths(defaultRoot);
                const verdict = inspectBashCommand(command, submodulePaths);
                if(verdict.blocked) {
                    throw new Error(verdict.reason);
                }
            },

            'experimental.chat.system.transform': async (_input, output) => {
                if(!output || !Array.isArray(output.system)) {
                    return;
                }
                const submodulePaths = loadSubmodulePaths(defaultRoot);
                if(submodulePaths.length < 1) {
                    return;
                }
                output.system.push([
                    '<metastackr-rules>',
                    'This repository is a multi-repo MetaStackr workspace with Git submodules:',
                    ...submodulePaths.map(p => `- ${p}`),
                    'Rules:',
                    '- Do NOT run raw mutating git commands (checkout, switch, commit, push, rebase, merge) inside submodule directories.',
                    '- Use the metastackr_* tools (or `git meta <cmd> --json`) for multi-repo branches, commits, pushes, PR creation, rebases, and upstream sync.',
                    '</metastackr-rules>'
                ].join('\n'));
            },

            tool: {
                metastackr_status: tool({
                    description: 'Inspect local submodule drift alongside remote MetaStackr PR and cascade merge status.',
                    args: {},
                    execute: (_args, context) => runner(['status'], workDirFor(context))
                }),

                metastackr_checkout: tool({
                    description: 'Create or switch branches cleanly across the parent meta-repo and all submodules.',
                    args: {
                        branch: z.string().describe('Target branch name across root and submodules'),
                        create: z.boolean().optional().describe('Pass true to create the branch (-b)')
                    },
                    execute: (args, context) => {
                        const cmdArgs = args.create ? ['checkout', '-b', args.branch] : ['checkout', args.branch];
                        return runner(cmdArgs, workDirFor(context));
                    }
                }),

                metastackr_commit: tool({
                    description: 'Create coordinated commits across modified submodules and align parent commit pointers atomically.',
                    args: {
                        message: z.string().describe('Commit message used for modified submodules and root pointer update')
                    },
                    execute: (args, context) => runner(['commit', '-m', args.message], workDirFor(context))
                }),

                metastackr_push: tool({
                    description: 'Push modified submodule branches bottom-up before pushing the parent meta-repo.',
                    args: {},
                    execute: (_args, context) => runner(['push'], workDirFor(context))
                }),

                metastackr_create_pr: tool({
                    description: 'Open linked PRs or MRs across modified submodules and the parent meta-repo.',
                    args: {
                        title: z.string().describe('Pull request / merge request title'),
                        body: z.string().optional().describe('Optional description body'),
                        draft: z.boolean().optional().describe('Open PRs/MRs as draft when supported')
                    },
                    execute: (args, context) => {
                        const cmdArgs = ['create-pr', '--title', args.title];
                        if(args.body) {
                            cmdArgs.push('--body', args.body);
                        }
                        if(args.draft) {
                            cmdArgs.push('--draft');
                        }
                        return runner(cmdArgs, workDirFor(context));
                    }
                }),

                metastackr_sync: tool({
                    description: 'Fetch upstream changes, update submodules, and align parent pointers.',
                    args: {},
                    execute: (_args, context) => runner(['sync'], workDirFor(context))
                }),

                metastackr_rebase: tool({
                    description: 'Perform a two-phase rebase across child submodules first, then the parent meta-repo.',
                    args: {
                        upstream: z.string().describe('Upstream branch or ref to rebase onto (e.g. origin/main)')
                    },
                    execute: (args, context) => runner(['rebase', args.upstream], workDirFor(context))
                })
            }
        };
    };
}

export const MetaStackrPlugin = createMetaStackrPlugin();
export default MetaStackrPlugin;
