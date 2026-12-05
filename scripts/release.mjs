import fs from 'node:fs';
import path from 'node:path';
import semanticRelease from 'semantic-release';

const [configPath, ...flags] = process.argv.slice(2);
if(!configPath) {
    console.error('Usage: node scripts/release.mjs <config-path> [--dry-run]');
    process.exit(1);
}

const config = JSON.parse(fs.readFileSync(path.resolve(configPath), 'utf8'));
const dryRun = flags.includes('--dry-run');

semanticRelease(
    {...config, ...(dryRun ? {dryRun: true, ci: false} : {})},
    {cwd: process.cwd(), env: process.env}
)
    .then(result => {
        if(!result) {
            console.log(`No release published for ${configPath}`);
            return;
        }
        console.log(`Processed release ${result.nextRelease.gitTag} using ${configPath}`);
    })
    .catch(err => {
        console.error(err);
        process.exit(1);
    });
