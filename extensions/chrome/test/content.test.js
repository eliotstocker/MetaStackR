const test = require('node:test');
const assert = require('node:assert');

// Mock browser global environment before loading content.js
const createdElements = [];

function createMockElement(tagName) {
  const el = {
    tagName: tagName.toUpperCase(),
    id: '',
    className: '',
    innerText: '',
    innerHTML: '',
    style: {},
    dataset: {},
    children: [],
    attributes: {},
    classList: {
      contains: (c) => el.className.includes(c),
      add: (c) => { el.className = (el.className + ' ' + c).trim(); },
      remove: (c) => { el.className = el.className.replace(c, '').trim(); }
    },
    setAttribute: (k, v) => { el.attributes[k] = v; },
    getAttribute: (k) => el.attributes[k] || null,
    removeAttribute: (k) => { delete el.attributes[k]; },
    appendChild: (child) => { el.children.push(child); return child; },
    querySelector: (sel) => el.children.find(c => c.id === sel.replace('#', '') || c.className.includes(sel.replace('.', ''))) || null,
    querySelectorAll: () => [],
    addEventListener: () => {},
    remove: () => { el.isRemoved = true; }
  };
  createdElements.push(el);
  return el;
}

global.window = {
  location: {
    hostname: 'github.com',
    pathname: '/home'
  },
  addEventListener: () => {},
  removeEventListener: () => {}
};

global.document = {
  addEventListener: () => {},
  removeEventListener: () => {},
  readyState: 'complete',
  createElement: createMockElement,
  getElementById: (id) => createdElements.find(e => e.id === id && !e.isRemoved) || null,
  querySelector: (selector) => {
    if (selector.includes('js-source-branch')) {
      return { innerText: 'feature/gl-branch' };
    }
    if (selector.includes('head-ref')) {
      return { innerText: 'feature/gh-branch' };
    }
    if (selector.includes('gh-header') || selector.includes('discussion-header') || selector.includes('js-issues-results')) {
      const parent = {
        insertBefore: (child, ref) => { createdElements.push(child); return child; },
        appendChild: (child) => { createdElements.push(child); return child; }
      };
      return {
        parentNode: parent,
        appendChild: (child) => { createdElements.push(child); return child; },
        insertBefore: (child, ref) => { createdElements.push(child); return child; }
      };
    }
    return createdElements.find(e => !e.isRemoved) || null;
  },
  querySelectorAll: () => [],
  body: {
    classList: { add: () => {}, remove: () => {} },
    appendChild: (child) => child
  }
};
global.MutationObserver = class {
  observe() {}
};
global.setInterval = () => {};
global.fetch = async () => ({ ok: true, json: async () => ({ meta_pr: { id: "1" } }) });

const chromeExt = require('../content.js');

test('getPRUrl generates correct URLs for GitHub and GitLab', () => {
  window.location.hostname = 'github.com';
  const ghUrl = chromeExt.getPRUrl('meta-org/root-repo', 105);
  assert.strictEqual(ghUrl, 'https://github.com/meta-org/root-repo/pull/105');

  window.location.hostname = 'gitlab.com';
  const glUrl = chromeExt.getPRUrl('gitlab-group/root-repo', 88);
  assert.strictEqual(glUrl, 'https://gitlab.com/gitlab-group/root-repo/-/merge_requests/88');
});

test('getPRInfoFromURL parses GitHub pull request URLs', () => {
  window.location.hostname = 'github.com';
  window.location.pathname = '/acme-corp/meta-project/pull/77';

  const prInfo = chromeExt.getPRInfoFromURL();
  assert.notStrictEqual(prInfo, null);
  assert.strictEqual(prInfo.owner, 'acme-corp');
  assert.strictEqual(prInfo.repo, 'meta-project');
  assert.strictEqual(prInfo.prNumber, 77);
  assert.strictEqual(prInfo.repoFullName, 'acme-corp/meta-project');
});

test('getPRInfoFromURL parses GitLab merge request URLs', () => {
  window.location.hostname = 'gitlab.com';
  window.location.pathname = '/my-group/sub-group/repo/-/merge_requests/123';

  const prInfo = chromeExt.getPRInfoFromURL();
  assert.notStrictEqual(prInfo, null);
  assert.strictEqual(prInfo.prNumber, 123);
  assert.strictEqual(prInfo.repoFullName, 'my-group/sub-group/repo');
});

test('getBranchName extracts branch name from GitHub and GitLab DOM elements', () => {
  window.location.hostname = 'gitlab.com';
  const glBranch = chromeExt.getBranchName();
  assert.strictEqual(glBranch, 'feature/gl-branch');

  window.location.hostname = 'github.com';
  const ghBranch = chromeExt.getBranchName();
  assert.strictEqual(ghBranch, 'feature/gh-branch');
});

test('injectSubmodulesTab handles parent PR status and submodule count calculation', () => {
  const metaPR = {
    meta_repo_full_name: 'owner/meta',
    pr_number: 10,
    status: 'OPEN',
    child_prs: [
      { submodule_path: 'sub1', status: 'MERGED' },
      { submodule_path: 'sub2', status: 'OPEN' }
    ]
  };

  assert.doesNotThrow(() => {
    chromeExt.injectSubmodulesTab(metaPR, 'owner/meta', 10);
  });
});

test('injectParentMetaPRBanner constructs parent PR linkage banner', () => {
  const metaPR = {
    meta_repo_full_name: 'owner/meta',
    pr_number: 55,
    status: 'OPEN'
  };

  chromeExt.injectParentMetaPRBanner(metaPR);
  const banner = document.getElementById('metastackr-child-pr-banner');
  assert.notStrictEqual(banner, null);
  assert.strictEqual(banner.innerHTML.includes('owner/meta'), true);
  assert.strictEqual(banner.innerHTML.includes('#55'), true);
});

test('cleanupMetaStackrPanel resets panel display state and active class', () => {
  const panel = createMockElement('div');
  panel.id = 'metastackr-submodules-panel';
  panel.style.display = 'block';

  chromeExt.cleanupMetaStackrPanel();
  assert.strictEqual(panel.style.display, 'none');
});

test('getBranchName extracts head branch from GitHub React BranchName components', () => {
  window.location.hostname = 'github.com';
  const origQueryAll = document.querySelectorAll;
  document.querySelectorAll = (sel) => {
    if (sel.includes('data-component="BranchName"')) {
      return [
        { innerText: 'main' },
        { innerText: 'feat/new-react-pr-head' }
      ];
    }
    return [];
  };

  try {
    assert.strictEqual(chromeExt.getBranchName(), 'feat/new-react-pr-head');
  } finally {
    document.querySelectorAll = origQueryAll;
  }
});

test('injectSubmodulesTab clones React TabNavLink classes and dynamic selected class', () => {
  window.location.hostname = 'github.com';
  const origQuerySelector = document.querySelector;
  const origGetById = document.getElementById;

  const activeSibling = createMockElement('a');
  activeSibling.className = 'TabNavLink__LGP-9p selected__NLIm71 position-relative';
  activeSibling.setAttribute('aria-current', 'page');

  const counterSample = createMockElement('span');
  counterSample.className = 'ml-2 prc-CounterLabel-CounterLabel-X-kRU';

  const tabList = createMockElement('div');
  tabList.className = 'TabNavList__wLlQxB';
  tabList.querySelector = (sel) => {
    if (sel === 'a') return activeSibling;
    if (sel.includes('CounterLabel')) return counterSample;
    return null;
  };
  tabList.querySelectorAll = () => [activeSibling];

  const injected = [];
  tabList.appendChild = (child) => {
    injected.push(child);
    return child;
  };

  let clickHandler = null;
  const origCreate = document.createElement;
  document.createElement = (tag) => {
    const el = origCreate(tag);
    el.addEventListener = (ev, fn) => {
      if (ev === 'click') clickHandler = fn;
    };
    return el;
  };
  document.getElementById = () => null;
  document.querySelector = (sel) => {
    if (sel.includes('TabNavList')) return tabList;
    return null;
  };

  try {
    chromeExt.injectSubmodulesTab({
      meta_repo_full_name: 'owner/meta',
      pr_number: 10,
      status: 'OPEN',
      child_prs: [{ submodule_path: 'sub1', status: 'OPEN' }]
    }, 'owner/meta', 10);

    assert.strictEqual(injected.length, 1);
    const subTab = injected[0];
    assert.strictEqual(subTab.className, 'TabNavLink__LGP-9p position-relative');
    assert.strictEqual(subTab.getAttribute('data-ms-selected-class'), 'selected__NLIm71');
    assert.strictEqual(subTab.innerHTML.includes('prc-CounterLabel-CounterLabel-X-kRU'), true);

    assert.strictEqual(typeof clickHandler, 'function');
    clickHandler({ preventDefault: () => {}, stopPropagation: () => {} });
    assert.strictEqual(subTab.className.includes('selected__NLIm71'), true);
    assert.strictEqual(activeSibling.className.includes('selected__NLIm71'), false);
  } finally {
    document.querySelector = origQuerySelector;
    document.getElementById = origGetById;
    document.createElement = origCreate;
  }
});

test('cleanupMetaStackrPanel strips dynamic selected__ classes and restores SplitPageLayout elements', () => {
  const origQuerySelector = document.querySelector;
  const origGetById = document.getElementById;

  const subTab = createMockElement('a');
  subTab.id = 'metastackr-submodules-tab';
  subTab.className = 'TabNavLink__LGP-9p selected active selected__NLIm71';
  subTab.setAttribute('aria-current', 'page');

  const splitPane = createMockElement('div');
  splitPane.style.display = 'none';
  const splitContent = createMockElement('div');
  splitContent.style.display = 'none';

  document.getElementById = (id) => (id === 'metastackr-submodules-tab' ? subTab : null);
  document.querySelector = (sel) => {
    if (sel.includes('SplitPageLayout.Content')) return splitContent;
    if (sel.includes('PageLayout-PaneWrapper')) return splitPane;
    return null;
  };

  try {
    chromeExt.cleanupMetaStackrPanel();
    assert.strictEqual(subTab.className, 'TabNavLink__LGP-9p');
    assert.strictEqual(subTab.getAttribute('aria-current'), null);
    assert.strictEqual(splitPane.style.display, '');
    assert.strictEqual(splitContent.style.display, '');
  } finally {
    document.querySelector = origQuerySelector;
    document.getElementById = origGetById;
  }
});
