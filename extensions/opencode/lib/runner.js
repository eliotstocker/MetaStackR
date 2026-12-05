import {execFile} from 'child_process';

export function runGitMeta(args, cwd, execFileImpl = execFile) {
    const fullArgs = [...args, '--json'];
    return new Promise((resolve, reject) => {
        execFileImpl('git-meta', fullArgs, {cwd}, (err, stdout, stderr) => {
            const outText = String(stdout || '').trim();
            const errText = String(stderr || '').trim();
            if(err) {
                const detail = outText || errText || err.message;
                reject(new Error(`git-meta ${fullArgs.join(' ')} failed: ${detail}`));
                return;
            }
            if(outText.length > 0) {
                try {
                    const parsed = JSON.parse(outText);
                    resolve(JSON.stringify(parsed, null, 2));
                    return;
                } catch {
                    resolve(outText);
                    return;
                }
            }
            resolve(errText || 'ok');
        });
    });
}
