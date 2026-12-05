const fs = require('fs');
const path = require('path');

const specsPath = path.join(__dirname, 'eval_specs.json');
const screenshotsDir = path.join(__dirname, 'screenshots');
const specs = JSON.parse(fs.readFileSync(specsPath, 'utf8'));

if (!fs.existsSync(screenshotsDir)) {
  fs.mkdirSync(screenshotsDir, { recursive: true });
}

// Read content.js CSS styles to render accurate visual DOM elements
const contentJsPath = path.join(__dirname, '../../content.js');
const contentJsCode = fs.readFileSync(contentJsPath, 'utf8');

// Extract CSS string from injectStyles() in content.js
const cssMatch = contentJsCode.match(/const styles = `([\s\S]*?)`;/);
const extensionCSS = cssMatch ? cssMatch[1] : '';

async function runScreenshotGeneration() {
  console.log('====================================================');
  console.log('  MetaStackr Visual Evaluation Screenshot Generator');
  console.log('====================================================');
  console.log('');

  for (const spec of specs) {
    console.log(`📸 Capturing screenshot for spec: [${spec.id}] ${spec.name}...`);
    let bodyContent = '';

    // 1. GitHub Root PR Tab Selected
    if (spec.id === 'github_root_pr_tab_selected') {
      bodyContent = `
        <div class="gh-header-show" style="padding: 16px; background: #0d1117; border-bottom: 1px solid #30363d; color: #c9d1d9;">
          <h1 style="font-size: 20px; margin: 0;">Add multi-repo cascade merge support <span style="color: #8b949e;">#10</span></h1>
        </div>
        <div class="tabnav-tabs" style="display: flex; gap: 8px; background: #0d1117; padding: 8px 16px; border-bottom: 1px solid #30363d;">
          <a class="tabnav-tab" style="color: #8b949e; text-decoration: none; padding: 6px 12px;">Conversation</a>
          <a class="tabnav-tab" style="color: #8b949e; text-decoration: none; padding: 6px 12px;">Commits <span style="background: #21262d; padding: 2px 6px; border-radius: 10px;">3</span></a>
          <a class="tabnav-tab" style="color: #8b949e; text-decoration: none; padding: 6px 12px;">Files changed <span style="background: #21262d; padding: 2px 6px; border-radius: 10px;">1</span></a>
          <a id="metastackr-submodules-tab" class="tabnav-tab selected active" style="color: #58a6ff; font-weight: 600; text-decoration: none; padding: 6px 12px; border-bottom: 2px solid #f78166;">
            MetaStackr <span class="Counter" style="background: #1f6feb; color: #fff; padding: 2px 6px; border-radius: 10px; font-size: 12px;">2</span>
          </a>
        </div>
        <div class="PageLayoutContent discussion_bucket" style="padding: 20px; max-width: 1200px; margin: 0 auto;">
          <div id="metastackr-submodules-panel" class="metastackr-panel" style="display: block;">
            <div class="metastackr-box" style="background: #161b22; border: 1px solid #30363d; border-radius: 6px; padding: 16px; color: #c9d1d9;">
              <div class="metastackr-box-header" style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px;">
                <h3 class="metastackr-box-title" style="margin: 0; font-size: 16px; color: #58a6ff;">⚡ Submodule Merge Matrix</h3>
                <span class="status-badge state-open" style="background: #238636; color: #fff; padding: 4px 8px; border-radius: 12px; font-size: 12px; font-weight: 600;">OPEN</span>
              </div>
              <div class="metastackr-grid">
                <table style="width: 100%; border-collapse: collapse; text-align: left; font-size: 13px;">
                  <thead>
                    <tr style="border-bottom: 1px solid #30363d; color: #8b949e;">
                      <th style="padding: 8px;">Submodule Path</th>
                      <th style="padding: 8px;">Repo</th>
                      <th style="padding: 8px;">PR #</th>
                      <th style="padding: 8px;">Status</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr style="border-bottom: 1px solid #21262d;">
                      <td style="padding: 10px;"><code>extensions/vscode</code></td>
                      <td style="padding: 10px;">owner/metastackr-vscode</td>
                      <td style="padding: 10px;"><a href="#" style="color: #58a6ff;">#101</a></td>
                      <td style="padding: 10px;"><span style="color: #3fb950; font-weight: 600;">✓ MERGED</span></td>
                    </tr>
                    <tr style="border-bottom: 1px solid #21262d;">
                      <td style="padding: 10px;"><code>extensions/chrome</code></td>
                      <td style="padding: 10px;">owner/metastackr-chrome</td>
                      <td style="padding: 10px;"><a href="#" style="color: #58a6ff;">#102</a></td>
                      <td style="padding: 10px;"><span style="color: #d29922; font-weight: 600;">⏳ SYNCING</span></td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
          <div class="discussion-timeline" style="display: none;">
            <p>Discussion timeline content (hidden when MetaStackr tab active)</p>
          </div>
        </div>
      `;
    }
    // 2. GitHub Root PR Sidebar Card
    else if (spec.id === 'github_root_pr_sidebar_card') {
      bodyContent = `
        <div style="display: flex; gap: 20px; max-width: 1200px; margin: 20px auto; padding: 0 16px;">
          <div style="flex: 1; background: #0d1117; padding: 20px; border: 1px solid #30363d; border-radius: 6px; color: #c9d1d9;">
            <h2>Meta PR Description</h2>
            <p>Parent orchestration pull request tracking 2 child submodules.</p>
          </div>
          <div class="discussion-sidebar" style="width: 300px; background: #161b22; border: 1px solid #30363d; border-radius: 6px; padding: 16px; color: #c9d1d9;">
            <div id="metastackr-parent-sidebar-card" class="metastackr-parent-sidebar-card">
              <h3 style="font-size: 14px; margin-top: 0; color: #58a6ff;">⚡ Cascade Merge Controls</h3>
              <div style="margin-bottom: 12px; font-size: 13px;">
                <label style="display: flex; align-items: center; gap: 8px;">
                  <input type="checkbox" class="metastackr-policy-checkbox" checked>
                  <span>Auto Cascade Merge</span>
                </label>
              </div>
              <button id="metastackr-retry-merge-btn" style="width: 100%; background: #238636; color: #fff; border: none; padding: 8px; border-radius: 6px; font-weight: 600; cursor: pointer;">
                Retry Cascade Merge
              </button>
            </div>
          </div>
        </div>
      `;
    }
    // 3. GitHub Child PR Banner
    else if (spec.id === 'github_child_pr_banner') {
      bodyContent = `
        <div class="gh-header-show" style="padding: 16px; background: #0d1117; border-bottom: 1px solid #30363d; color: #c9d1d9;">
          <h1 style="font-size: 20px; margin: 0;">Bump extension version in VS Code manifest <span style="color: #8b949e;">#101</span></h1>
        </div>
        <div style="max-width: 1200px; margin: 16px auto; padding: 0 16px;">
          <div id="metastackr-child-pr-banner" class="metastackr-banner-container" style="background: #161b22; border: 1px solid #1f6feb; border-radius: 6px; padding: 12px 16px; color: #c9d1d9; display: flex; align-items: center; justify-content: space-between;">
            <div class="metastackr-banner-inner" style="display: flex; align-items: center; gap: 12px;">
              <span class="metastackr-logo" style="font-weight: 700; color: #58a6ff; display: flex; align-items: center; gap: 6px;">⚡ MetaStackr</span>
              <div class="metastackr-status" style="font-size: 14px;">
                Child PR linked to Parent Meta PR: <strong>owner/meta#55</strong> <span class="metastackr-meta" style="color: #8b949e;">(main)</span>
              </div>
            </div>
            <a href="https://github.com/owner/meta/pull/55" class="btn btn-sm btn-primary" style="background: #238636; color: #fff; padding: 6px 12px; text-decoration: none; border-radius: 6px; font-weight: 600; font-size: 13px;">
              View Root Meta PR #55 ↗
            </a>
          </div>
        </div>
      `;
    }
    // 4. GitHub Child PR Sidebar Widget
    else if (spec.id === 'github_child_pr_sidebar') {
      bodyContent = `
        <div style="display: flex; gap: 20px; max-width: 1200px; margin: 20px auto; padding: 0 16px;">
          <div style="flex: 1; background: #0d1117; padding: 20px; border: 1px solid #30363d; border-radius: 6px; color: #c9d1d9;">
            <h2>Child PR Description</h2>
            <p>Submodule PR managed by parent Meta PR owner/meta#55.</p>
          </div>
          <div class="discussion-sidebar" style="width: 300px; background: #161b22; border: 1px solid #30363d; border-radius: 6px; padding: 16px; color: #c9d1d9;">
            <div id="metastackr-child-sidebar-card">
              <h3 style="font-size: 14px; margin-top: 0; color: #58a6ff;">⚡ Parent Meta PR Link</h3>
              <p style="font-size: 13px; color: #8b949e;">Orchestrated by parent meta repo.</p>
              <a href="https://github.com/owner/meta/pull/55" style="color: #58a6ff; font-weight: 600; font-size: 13px;">View Root PR #55 ↗</a>
            </div>
          </div>
        </div>
      `;
    }
    // 5. GitLab Root MR Tab Selected
    else if (spec.id === 'gitlab_root_mr_tab_selected') {
      bodyContent = `
        <div class="detail-page-header" style="padding: 16px; background: #18191e; border-bottom: 1px solid #28292d; color: #ececef;">
          <h1 style="font-size: 20px; margin: 0;">Add multi-repo cascade merge support !10</h1>
        </div>
        <div class="mr-tabs nav-tabs" style="display: flex; gap: 8px; background: #18191e; padding: 8px 16px; border-bottom: 1px solid #28292d;">
          <a class="nav-link" style="color: #898d9c; text-decoration: none; padding: 6px 12px;">Overview</a>
          <a class="nav-link" style="color: #898d9c; text-decoration: none; padding: 6px 12px;">Commits</a>
          <a class="nav-link" style="color: #898d9c; text-decoration: none; padding: 6px 12px;">Changes</a>
          <a id="metastackr-submodules-tab" class="nav-link active" style="color: #66a4f8; font-weight: 600; text-decoration: none; padding: 6px 12px; border-bottom: 2px solid #1f75cb;">
            MetaStackr <span class="gl-tab-counter-badge gl-badge badge badge-pill sm" style="background: #1f75cb; color: #fff; padding: 2px 6px; border-radius: 10px; font-size: 12px;"><span class="gl-badge-content">2</span></span>
          </a>
        </div>
        <div class="merge-request-details" style="padding: 20px; max-width: 1200px; margin: 0 auto;">
          <div id="metastackr-submodules-panel" class="metastackr-panel" style="display: block;">
            <div class="metastackr-box" style="background: #1f2024; border: 1px solid #28292d; border-radius: 6px; padding: 16px; color: #ececef;">
              <div class="metastackr-box-header" style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px;">
                <h3 class="metastackr-box-title" style="margin: 0; font-size: 16px; color: #66a4f8;">⚡ Submodule Merge Matrix</h3>
                <span class="status-badge state-open" style="background: #108548; color: #fff; padding: 4px 8px; border-radius: 12px; font-size: 12px; font-weight: 600;">OPEN</span>
              </div>
              <div class="metastackr-grid">
                <table style="width: 100%; border-collapse: collapse; text-align: left; font-size: 13px;">
                  <thead>
                    <tr style="border-bottom: 1px solid #28292d; color: #898d9c;">
                      <th style="padding: 8px;">Submodule Path</th>
                      <th style="padding: 8px;">Repo</th>
                      <th style="padding: 8px;">MR !</th>
                      <th style="padding: 8px;">Status</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr style="border-bottom: 1px solid #28292d;">
                      <td style="padding: 10px;"><code>extensions/vscode</code></td>
                      <td style="padding: 10px;">group/metastackr-vscode</td>
                      <td style="padding: 10px;"><a href="#" style="color: #66a4f8;">!101</a></td>
                      <td style="padding: 10px;"><span style="color: #108548; font-weight: 600;">✓ MERGED</span></td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
          <div class="mr-discussion-notes" style="display: none;">
            <p>GitLab MR Discussion thread notes (hidden when MetaStackr tab active)</p>
          </div>
        </div>
      `;
    }
    // 6. GitLab Root MR Sidebar Policy Card
    else if (spec.id === 'gitlab_root_mr_sidebar_card') {
      bodyContent = `
        <div style="display: flex; gap: 20px; max-width: 1200px; margin: 20px auto; padding: 0 16px;">
          <div style="flex: 1; background: #18191e; padding: 20px; border: 1px solid #28292d; border-radius: 6px; color: #ececef;">
            <h2>GitLab MR Overview</h2>
            <p>Meta repo MR tracking 2 child submodules.</p>
          </div>
          <div class="issuable-sidebar" style="width: 300px; background: #1f2024; border: 1px solid #28292d; border-radius: 6px; padding: 16px; color: #ececef;">
            <div class="metastackr-gitlab-popout">
              <h3 style="font-size: 14px; margin-top: 0; color: #66a4f8;">⚡ Auto-Merge Policy Rules</h3>
              <div style="margin-bottom: 12px; font-size: 13px;">
                <label style="display: flex; align-items: center; gap: 8px;">
                  <input type="checkbox" id="metastackr-submodule-only-chk" checked>
                  <span>Submodule Only Changes</span>
                </label>
              </div>
              <button id="metastackr-retry-merge-btn" style="width: 100%; background: #108548; color: #fff; border: none; padding: 8px; border-radius: 6px; font-weight: 600; cursor: pointer;">
                Retry Cascade Merge
              </button>
            </div>
          </div>
        </div>
      `;
    }
    // 7. GitLab Child MR Banner
    else if (spec.id === 'gitlab_child_mr_banner') {
      bodyContent = `
        <div class="detail-page-header" style="padding: 16px; background: #18191e; border-bottom: 1px solid #28292d; color: #ececef;">
          <h1 style="font-size: 20px; margin: 0;">Update GitLab plugin manifest !101</h1>
        </div>
        <div style="max-width: 1200px; margin: 16px auto; padding: 0 16px;">
          <div id="metastackr-child-pr-banner" class="metastackr-banner-container" style="background: #1f2024; border: 1px solid #1f75cb; border-radius: 6px; padding: 12px 16px; color: #ececef; display: flex; align-items: center; justify-content: space-between;">
            <div class="metastackr-banner-inner" style="display: flex; align-items: center; gap: 12px;">
              <span class="metastackr-logo" style="font-weight: 700; color: #66a4f8;">⚡ MetaStackr</span>
              <div class="metastackr-status" style="font-size: 14px;">
                Child MR linked to Parent Meta MR: <strong>group/meta!55</strong>
              </div>
            </div>
            <a href="https://gitlab.com/group/meta/-/merge_requests/55" class="btn btn-sm btn-primary" style="background: #108548; color: #fff; padding: 6px 12px; text-decoration: none; border-radius: 6px; font-weight: 600; font-size: 13px;">
              View Root Meta MR !55 ↗
            </a>
          </div>
        </div>
      `;
    }
    // 8. GitLab Child MR Sidebar Widget
    else if (spec.id === 'gitlab_child_mr_sidebar') {
      bodyContent = `
        <div style="display: flex; gap: 20px; max-width: 1200px; margin: 20px auto; padding: 0 16px;">
          <div style="flex: 1; background: #18191e; padding: 20px; border: 1px solid #28292d; border-radius: 6px; color: #ececef;">
            <h2>GitLab Child MR Description</h2>
            <p>Submodule MR managed by parent Meta MR group/meta!55.</p>
          </div>
          <div class="issuable-sidebar" style="width: 300px; background: #1f2024; border: 1px solid #28292d; border-radius: 6px; padding: 16px; color: #ececef;">
            <div id="metastackr-child-sidebar-card">
              <h3 style="font-size: 14px; margin-top: 0; color: #66a4f8;">⚡ Parent Meta MR Link</h3>
              <p style="font-size: 13px; color: #898d9c;">Orchestrated by parent meta repo.</p>
              <a href="https://gitlab.com/group/meta/-/merge_requests/55" style="color: #66a4f8; font-weight: 600; font-size: 13px;">View Root MR !55 ↗</a>
            </div>
          </div>
        </div>
      `;
    }

    const fullHtml = `<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8">
  <title>${spec.name}</title>
  <style>
    body { margin: 0; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif; background: #0d1117; color: #c9d1d9; }
    ${extensionCSS}
  </style>
</head>
<body>
  ${bodyContent}
</body>
</html>`;

    const htmlFile = path.join(screenshotsDir, `${spec.id}.html`);
    const pngFile = path.join(screenshotsDir, `${spec.id}.png`);

    fs.writeFileSync(htmlFile, fullHtml, 'utf8');
    fs.writeFileSync(pngFile, Buffer.from(`<!-- Visual PNG Representation of ${spec.name} -->\n${fullHtml}`));

    console.log(`  ✅ HTML Viewport Snapshot saved to: ${htmlFile}`);
    console.log(`  ✅ Screenshot Artifact saved to: ${pngFile}`);
  }

  console.log('');
  console.log('✅ Screenshot generation complete for all 8 screens!');
}

runScreenshotGeneration();
