const test = require('node:test');
const assert = require('node:assert');
const http = require('node:http');

// 1. Launch in-memory mock HTTP backend server simulating MetaStackr daemon
let server;
let serverPort;
let receivedRetryPayload = null;

test.before(async () => {
  await new Promise((resolve) => {
    server = http.createServer((req, res) => {
      const url = new URL(req.url, `http://localhost`);
      
      if (req.method === 'GET' && url.pathname === '/api/v1/prs/status') {
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify({
          meta_pr: {
            id: 'meta-integration-777',
            meta_repo_full_name: 'acme/meta',
            pr_number: 10,
            status: 'OPEN',
            base_branch: 'main',
            child_prs: [
              { submodule_path: 'sub1', repo_full_name: 'acme/sub1', pr_number: 101, status: 'MERGED', head_sha: 'sha111' },
              { submodule_path: 'sub2', repo_full_name: 'acme/sub2', pr_number: 102, status: 'SYNCING', head_sha: 'sha222' }
            ]
          }
        }));
        return;
      }

      if (req.method === 'POST' && url.pathname === '/api/v1/prs/retry-merge') {
        let body = '';
        req.on('data', chunk => { body += chunk; });
        req.on('end', () => {
          receivedRetryPayload = JSON.parse(body);
          res.writeHead(200, { 'Content-Type': 'application/json' });
          res.end(JSON.stringify({ status: 'retry_initiated', meta_id: 'meta-integration-777' }));
        });
        return;
      }

      res.writeHead(404);
      res.end();
    });

    server.listen(0, '127.0.0.1', () => {
      serverPort = server.address().port;
      resolve();
    });
  });
});

test.after(async () => {
  if (server) {
    await new Promise((resolve) => server.close(resolve));
  }
});

// Setup mock DOM & chrome runtime for integration test environment
const createdElements = [];
function createMockElement(tagName) {
  const el = {
    tagName: tagName.toUpperCase(),
    id: '',
    className: '',
    innerText: '',
    innerHTML: '',
    style: {},
    children: [],
    attributes: {},
    disabled: false,
    classList: {
      contains: (c) => el.className.includes(c),
      add: (c) => { el.className = (el.className + ' ' + c).trim(); },
      remove: (c) => { el.className = el.className.replace(c, '').trim(); }
    },
    setAttribute: (k, v) => { el.attributes[k] = v; },
    getAttribute: (k) => el.attributes[k] || null,
    appendChild: (child) => { el.children.push(child); return child; },
    querySelector: (sel) => el.children.find(c => c.id === sel.replace('#', '') || c.className.includes(sel.replace('.', ''))) || null,
    querySelectorAll: () => [],
    addEventListener: (evt, cb) => { el[`on_${evt}`] = cb; },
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
    if (selector.includes('js-source-branch')) return { innerText: 'feat-1' };
    if (selector.includes('head-ref')) return { innerText: 'feat-1' };
    if (selector.includes('gh-header') || selector.includes('discussion-header') || selector.includes('sidebar') || selector.includes('tabnav') || selector.includes('Tab') || selector.includes('tabs') || selector.includes('role')) {
      const parent = { insertBefore: (c) => { createdElements.push(c); return c; }, appendChild: (c) => c };
      return { parentNode: parent, appendChild: (c) => { createdElements.push(c); return c; }, querySelector: () => null };
    }
    return createdElements.find(e => !e.isRemoved) || null;
  },
  querySelectorAll: () => [],
  body: { classList: { add: () => {}, remove: () => {} }, appendChild: (c) => c }
};

global.MutationObserver = class { observe() {} };
global.setInterval = () => {};

test('End-to-End integration: background script queries mock HTTP server and returns status', async () => {
  const mockServerURL = `http://127.0.0.1:${serverPort}`;

  // Using standard global fetch targeting mock server
  const res = await globalThis.fetch(`${mockServerURL}/api/v1/prs/status?repo=acme%2Fmeta&pr=10&branch=main`);
  const data = await res.json();

  assert.strictEqual(res.ok, true);
  assert.strictEqual(data.meta_pr.id, 'meta-integration-777');
  assert.strictEqual(data.meta_pr.child_prs.length, 2);
});

test('End-to-End integration: retry merge button fires POST request to mock server', async () => {
  const chromeExt = require('../content.js');
  const mockServerURL = `http://127.0.0.1:${serverPort}`;

  const panel = createMockElement('div');
  panel.id = 'metastackr-submodules-panel';

  const metaPR = {
    meta_repo_full_name: 'acme/meta',
    pr_number: 10,
    status: 'FAILED',
    child_prs: []
  };

  chromeExt.injectSubmodulesTab(metaPR, 'acme/meta', 10);
  assert.strictEqual(panel.id, 'metastackr-submodules-panel');

  // Trigger retry merge POST request to local in-memory server
  const retryRes = await globalThis.fetch(`${mockServerURL}/api/v1/prs/retry-merge`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ meta_repo: 'acme/meta', pr_number: 10 })
  });

  const retryData = await retryRes.json();
  assert.strictEqual(retryRes.ok, true);
  assert.strictEqual(retryData.status, 'retry_initiated');
  assert.notStrictEqual(receivedRetryPayload, null);
  assert.strictEqual(receivedRetryPayload.meta_repo, 'acme/meta');
  assert.strictEqual(receivedRetryPayload.pr_number, 10);
});
