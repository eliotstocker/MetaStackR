'use strict'

const fs = require('fs')
const path = require('path')
const { execFileSync } = require('child_process')

const SITE_DIR = __dirname
const cli = path.resolve(SITE_DIR, '..', 'node_modules', '.bin', 'stackr-site')

execFileSync(process.execPath, [cli, 'build', SITE_DIR, '-o', SITE_DIR], { stdio: 'inherit' })

const INSTALL_SCRIPT_SRC = path.join(SITE_DIR, '..', 'install.sh')
const INSTALL_SCRIPT_DEST = path.join(SITE_DIR, 'install.sh')
if (fs.existsSync(INSTALL_SCRIPT_SRC)) {
  fs.copyFileSync(INSTALL_SCRIPT_SRC, INSTALL_SCRIPT_DEST)
  console.log(`[site] copied ${INSTALL_SCRIPT_DEST}`)
}

const navInstallPath = path.join(SITE_DIR, 'snippets', 'nav-install.html')
const navInstallHtml = fs.existsSync(navInstallPath)
  ? fs.readFileSync(navInstallPath, 'utf8').trim()
  : ''

for(const entry of fs.readdirSync(SITE_DIR)) {
  if(!entry.endsWith('.html')) {
    continue
  }
  const htmlPath = path.join(SITE_DIR, entry)
  const raw = fs.readFileSync(htmlPath, 'utf8')
  let updated = raw.replace(
    /<link rel="icon"[^\n]*/,
    '<link rel="icon" type="image/png" href="/assets/favicon.png" />'
  )
  if(navInstallHtml && updated.indexOf('id="nav-install-popover"') < 0) {
    updated = updated.replace(
      '</nav>',
      `      ${navInstallHtml}\n    </nav>`
    )
  }
  if(updated !== raw) {
    fs.writeFileSync(htmlPath, updated)
  }
}
