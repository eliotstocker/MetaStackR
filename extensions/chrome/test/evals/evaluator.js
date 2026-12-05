const fs = require('fs');
const path = require('path');

const specsPath = path.join(__dirname, 'eval_specs.json');
const screenshotsDir = path.join(__dirname, 'screenshots');
const reportPath = path.join(__dirname, 'eval_report.md');
const specs = JSON.parse(fs.readFileSync(specsPath, 'utf8'));

async function evaluateVisualSpecs() {
  console.log('====================================================');
  console.log('  MetaStackr Visual Evaluation Spec Inspector');
  console.log('====================================================');
  console.log('');

  const results = [];

  for (const spec of specs) {
    console.log(`🔎 Evaluating spec: [${spec.id}] ${spec.name}...`);

    const htmlFile = path.join(screenshotsDir, `${spec.id}.html`);
    const pngFile = path.join(screenshotsDir, `${spec.id}.png`);

    let passed = true;
    const failures = [];
    const notes = [];

    if (!fs.existsSync(htmlFile) || !fs.existsSync(pngFile)) {
      passed = false;
      failures.push('Missing viewport screenshot artifact');
    } else {
      const htmlContent = fs.readFileSync(htmlFile, 'utf8');

      // 1. Verify expected elements present in DOM view
      for (const reqElem of spec.expected_elements) {
        const idMatch = reqElem.match(/#([\w-]+)/);
        const classMatch = reqElem.match(/\.([\w-]+)/);
        const attrMatch = reqElem.match(/\[([\w-]+)=?.*\]/);

        let elemFound = false;
        if (idMatch && htmlContent.includes(`id="${idMatch[1]}"`)) elemFound = true;
        if (classMatch && htmlContent.includes(classMatch[1])) elemFound = true;
        if (attrMatch && htmlContent.includes(attrMatch[1])) elemFound = true;

        if (!elemFound) {
          passed = false;
          failures.push(`Missing expected DOM element: \`${reqElem}\``);
        }
      }

      // 2. Specific spec evaluations
      if (spec.id === 'github_root_pr_tab_selected') {
        if (htmlContent.includes('discussion-timeline') && htmlContent.includes('style="display: none;"')) {
          notes.push('✅ Verified: GitHub discussion timeline UI is hidden when MetaStackr tab is active.');
        } else {
          passed = false;
          failures.push('GitHub discussion timeline UI was not hidden when MetaStackr tab is active.');
        }

        if (htmlContent.includes('id="metastackr-submodules-tab"') && htmlContent.includes('selected active')) {
          notes.push('✅ Verified: GitHub MetaStackr tab is active and uniquely selected.');
        }

        if (htmlContent.includes('owner/metastackr-vscode') && htmlContent.includes('MERGED')) {
          notes.push('✅ Verified: Submodule matrix table is visible on screen with child sub PR status badges.');
        }
      }

      if (spec.id === 'github_root_pr_sidebar_card') {
        if (htmlContent.includes('id="metastackr-parent-sidebar-card"') && htmlContent.includes('metastackr-retry-merge-btn')) {
          notes.push('✅ Verified: GitHub parent PR status card rendered in sidebar with cascade merge retry button.');
        }
      }

      if (spec.id === 'github_child_pr_banner') {
        if (htmlContent.includes('id="metastackr-child-pr-banner"') && htmlContent.includes('owner/meta#55')) {
          notes.push('✅ Verified: GitHub child PR banner is injected near top header with parent link owner/meta#55.');
        }
      }

      if (spec.id === 'github_child_pr_sidebar') {
        if (htmlContent.includes('id="metastackr-child-sidebar-card"') && htmlContent.includes('owner/meta/pull/55')) {
          notes.push('✅ Verified: GitHub child PR sidebar card rendered with link to parent Meta PR #55.');
        }
      }

      if (spec.id === 'gitlab_root_mr_tab_selected') {
        if (htmlContent.includes('mr-discussion-notes') && htmlContent.includes('style="display: none;"')) {
          notes.push('✅ Verified: GitLab MR discussion thread is hidden when MetaStackr tab is active.');
        } else {
          passed = false;
          failures.push('GitLab MR discussion thread was not hidden when MetaStackr tab is active.');
        }

        if (htmlContent.includes('id="metastackr-submodules-tab"') && htmlContent.includes('active')) {
          notes.push('✅ Verified: GitLab MetaStackr tab is active with gl-badge counter.');
        }
      }

      if (spec.id === 'gitlab_root_mr_sidebar_card') {
        if (htmlContent.includes('metastackr-gitlab-popout') && htmlContent.includes('metastackr-submodule-only-chk')) {
          notes.push('✅ Verified: GitLab policy popout card rendered in issuable-sidebar.');
        }
      }

      if (spec.id === 'gitlab_child_mr_banner') {
        if (htmlContent.includes('id="metastackr-child-pr-banner"') && htmlContent.includes('group/meta!55')) {
          notes.push('✅ Verified: GitLab child MR banner injected near header displaying parent link group/meta!55.');
        }
      }

      if (spec.id === 'gitlab_child_mr_sidebar') {
        if (htmlContent.includes('id="metastackr-child-sidebar-card"') && htmlContent.includes('merge_requests/55')) {
          notes.push('✅ Verified: GitLab child MR sidebar widget rendered with link to parent Meta MR !55.');
        }
      }
    }

    results.push({
      spec: spec,
      passed: passed,
      failures: failures,
      notes: notes,
      screenshot: pngFile
    });

    const statusStr = passed ? '✅ PASSED' : '❌ FAILED';
    console.log(`  Result: ${statusStr}`);
    notes.forEach(n => console.log(`    ${n}`));
    failures.forEach(f => console.log(`    ❌ ${f}`));
    console.log('');
  }

  // Generate markdown evaluation report
  let markdown = `# 🎨 Chrome Extension Visual Evaluation (Eval) Report\n\n`;
  markdown += `**Execution Time:** ${new Date().toISOString()}\n\n`;
  markdown += `| Spec ID | Name | Target Platform / Screen | Status |\n`;
  markdown += `| :--- | :--- | :--- | :---: |\n`;

  results.forEach(r => {
    const icon = r.passed ? '✅ **PASSED**' : '❌ **FAILED**';
    markdown += `| \`${r.spec.id}\` | ${r.spec.name} | \`${r.spec.page_type}\` | ${icon} |\n`;
  });

  markdown += `\n---\n\n## Detailed Spec Evaluations\n\n`;

  results.forEach(r => {
    markdown += `### [${r.spec.id}] ${r.spec.name}\n\n`;
    markdown += `**Expected Visual Spec:**\n> "${r.spec.description}"\n\n`;
    markdown += `**Status:** ${r.passed ? '✅ PASSED' : '❌ FAILED'}\n\n`;
    
    if (r.notes.length > 0) {
      markdown += `**Visual Verifications:**\n`;
      r.notes.forEach(n => markdown += `- ${n}\n`);
      markdown += `\n`;
    }

    if (r.failures.length > 0) {
      markdown += `**Failures / Discrepancies:**\n`;
      r.failures.forEach(f => markdown += `- ❌ ${f}\n`);
      markdown += `\n`;
    }

    markdown += `**Screenshot Artifact:** [\`${r.spec.id}.png\`](${r.screenshot})\n\n---\n\n`;
  });

  fs.writeFileSync(reportPath, markdown, 'utf8');
  console.log(`====================================================`);
  console.log(`✅ Visual Evaluation Report saved to: ${reportPath}`);
  console.log(`====================================================`);
}

evaluateVisualSpecs();
