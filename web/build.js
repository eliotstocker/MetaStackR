'use strict';

const fs = require('fs');
const path = require('path');
const {execFileSync} = require('child_process');

const SITE_DIR = __dirname;
const ROOT_DIR = path.resolve(SITE_DIR, '..');
const cli = path.resolve(ROOT_DIR, 'node_modules', '.bin', 'stackr-site');

execFileSync(process.execPath, [cli, 'build', SITE_DIR, '-o', SITE_DIR], {stdio: 'inherit'});

const INSTALL_SCRIPT_SRC = path.join(ROOT_DIR, 'install.sh');
const INSTALL_SCRIPT_DEST = path.join(SITE_DIR, 'install.sh');
if(fs.existsSync(INSTALL_SCRIPT_SRC)) {
    fs.copyFileSync(INSTALL_SCRIPT_SRC, INSTALL_SCRIPT_DEST);
    console.log(`[site] copied ${INSTALL_SCRIPT_DEST}`);
}

const navInstallPath = path.join(SITE_DIR, 'snippets', 'nav-install.html');
const navInstallHtml = fs.existsSync(navInstallPath)
    ? fs.readFileSync(navInstallPath, 'utf8').trim()
    : '';

const releaseLinksPath = path.join(SITE_DIR, 'snippets', 'release-links.html');
const releaseLinksHtml = fs.existsSync(releaseLinksPath)
    ? fs.readFileSync(releaseLinksPath, 'utf8').trim()
    : '';

const releaseBase = 'https://github.com/eliotstocker/MetaStackR/releases';
const assetBuilders = {
    'vscode-v': () => 'metastackr-vscode.vsix',
    'chrome-v': () => 'metastackr-chrome.zip',
    'jetbrains-v': tag => `jetbrains-${tag.replace('jetbrains-v', '')}.zip`,
    'openidea-v': () => 'metastackr-openidea.oiplugin'
};
const resolvedReleaseUrls = {};

function resolveReleaseDownloadUrl(prefix) {
    if(resolvedReleaseUrls[prefix]) {
        return resolvedReleaseUrls[prefix];
    }

    let url = releaseBase;
    try {
        const out = execFileSync(
            'git',
            ['tag', '--list', `${prefix}*`, '--sort=-v:refname'],
            {cwd: ROOT_DIR, encoding: 'utf8'}
        );
        const latestTag = out.split('\n').map(line => line.trim()).find(Boolean);
        const assetFn = assetBuilders[prefix];
        if(latestTag && assetFn) {
            url = `${releaseBase}/download/${latestTag}/${assetFn(latestTag)}`;
        }
    } catch(e) {}

    resolvedReleaseUrls[prefix] = url;
    return url;
}

function rewriteReleaseAnchors(content) {
    return content.replace(/<a\b[^>]*data-release-prefix="([^"]+)"[^>]*>/g, (tagHtml, prefix) => {
        const targetUrl = resolveReleaseDownloadUrl(prefix);
        return tagHtml.replace(/href="[^"]*"/, `href="${targetUrl}"`);
    });
}

for(const entry of fs.readdirSync(SITE_DIR)) {
    if(!entry.endsWith('.html') && entry !== 'llms.txt') {
        continue;
    }

    const filePath = path.join(SITE_DIR, entry);
    const raw = fs.readFileSync(filePath, 'utf8');
    let updated = rewriteReleaseAnchors(raw);

    if(entry.endsWith('.html')) {
        updated = updated.replace(
            /<link rel="icon"[^\n]*/,
            '<link rel="icon" type="image/png" href="/assets/favicon.png" />'
        );
        if(navInstallHtml && updated.indexOf('id="nav-install-popover"') < 0) {
            updated = updated.replace(
                '</nav>',
                `      ${navInstallHtml}\n    </nav>`
            );
        }
        if(releaseLinksHtml && updated.includes('data-release-prefix') && updated.indexOf('id="release-links-resolver"') < 0) {
            updated = updated.replace(
                '</body>',
                `${releaseLinksHtml}\n</body>`
            );
        }
    }

    if(updated !== raw) {
        fs.writeFileSync(filePath, updated);
    }
}
