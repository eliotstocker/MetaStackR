import fs from 'fs';
import path from 'path';

const MUTATING_SUBCOMMANDS = new Set(['checkout', 'switch', 'commit', 'push', 'rebase', 'merge']);
const READONLY_SUBCOMMANDS = new Set(['status', 'diff', 'log', 'show', 'rev-parse', 'branch', 'ls-files']);

export function parseGitmodulesPaths(content) {
    if(!content || typeof content !== 'string') {
        return [];
    }
    const paths = [];
    for(const line of content.split(/\r?\n/)) {
        const match = line.match(/^\s*path\s*=\s*(.+?)\s*$/);
        if(!match) {
            continue;
        }
        const normalized = match[1].replace(/\\/g, '/').replace(/^\.\//, '').replace(/\/+$/, '');
        if(normalized.length > 0 && !paths.includes(normalized)) {
            paths.push(normalized);
        }
    }
    return paths;
}

export function loadSubmodulePaths(rootDir) {
    if(!rootDir) {
        return [];
    }
    const gmPath = path.join(rootDir, '.gitmodules');
    if(!fs.existsSync(gmPath)) {
        return [];
    }
    return parseGitmodulesPaths(fs.readFileSync(gmPath, 'utf8'));
}

function matchSubmodulePath(rawTarget, submodulePaths) {
    if(!rawTarget) {
        return null;
    }
    const cleaned = rawTarget
        .replace(/^['"]|['"]$/g, '')
        .replace(/\\/g, '/')
        .replace(/^\.\//, '')
        .replace(/\/+$/, '');
    if(cleaned.length < 1) {
        return null;
    }
    for(const subPath of submodulePaths) {
        if(cleaned === subPath || cleaned.startsWith(`${subPath}/`)) {
            return subPath;
        }
    }
    return null;
}

export function inspectBashCommand(command, submodulePaths = []) {
    if(!command || typeof command !== 'string' || submodulePaths.length < 1) {
        return {blocked: false};
    }

    //allow coordinated git meta / git-meta commands directly
    const normalizedCmd = command.trim();
    const parts = normalizedCmd.split(/\s*(?:&&|\|\||;|\n)\s*/);

    let activeSubmodule = null;
    for(const segment of parts) {
        const trimmed = segment.trim();
        if(trimmed.length < 1) {
            continue;
        }

        const cdMatch = trimmed.match(/^cd\s+([^\s;|&]+)/);
        if(cdMatch) {
            const target = cdMatch[1];
            if(target === '..' || target === '-' || target.startsWith('/')) {
                activeSubmodule = null;
            } else {
                const matched = matchSubmodulePath(target, submodulePaths);
                if(matched) {
                    activeSubmodule = matched;
                }
            }
            continue;
        }

        if(/^(?:git\s+meta|git-meta)\b/.test(trimmed)) {
            continue;
        }

        //check git -C <subpath> <subcommand> or git --git-dir=<subpath>/.git <subcommand>
        let targetSubmodule = activeSubmodule;
        const cFlagMatch = trimmed.match(/\bgit\b[^;&|]*?\s-C\s+([^\s;|&]+)/);
        if(cFlagMatch) {
            targetSubmodule = matchSubmodulePath(cFlagMatch[1], submodulePaths) || targetSubmodule;
        }
        const gitDirMatch = trimmed.match(/\bgit\b[^;&|]*?\s--git-dir(?:=|\s+)([^\s;|&]+)/);
        if(gitDirMatch) {
            targetSubmodule = matchSubmodulePath(gitDirMatch[1], submodulePaths) || targetSubmodule;
        }

        if(!targetSubmodule) {
            continue;
        }

        //extract git subcommand skipping leading git flags such as -C <dir>
        const tokens = trimmed.match(/\bgit\b(.*)$/);
        if(!tokens) {
            continue;
        }
        const args = tokens[1].trim().split(/\s+/);
        let subcommand = '';
        for(let i = 0; i < args.length; i++) {
            const tok = args[i];
            if(tok === '-C' || tok === '--git-dir' || tok === '--work-tree' || tok === '-c') {
                i++;
                continue;
            }
            if(tok.startsWith('-')) {
                continue;
            }
            subcommand = tok;
            break;
        }

        if(!subcommand || READONLY_SUBCOMMANDS.has(subcommand)) {
            continue;
        }

        if(MUTATING_SUBCOMMANDS.has(subcommand)) {
            return {
                blocked: true,
                submodule: targetSubmodule,
                subcommand,
                reason: `Blocked raw 'git ${subcommand}' inside submodule '${targetSubmodule}'. Use 'git meta ${subcommand}' or the metastackr_* tools instead so parent pointers stay aligned.`
            };
        }
    }

    return {blocked: false};
}
