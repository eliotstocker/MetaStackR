const test = require('node:test');
const assert = require('node:assert');

// Mock chrome API globals
global.chrome = {
  runtime: {
    onMessage: {
      addListener: () => {}
    }
  }
};

const bg = require('../background.js');

test('background script exports handleBackgroundMessage function', () => {
  assert.strictEqual(typeof bg.handleBackgroundMessage, 'function');
});

test('handleBackgroundMessage processes fetchPRStatus request and sends response', async () => {
  let responseData = null;
  global.fetch = async (url) => {
    assert.strictEqual(url.includes('api/v1/prs/status'), true);
    assert.strictEqual(url.includes('repo=owner%2Frepo'), true);
    return {
      ok: true,
      json: async () => ({
        meta_pr: {
          id: 'meta-123',
          status: 'OPEN',
          pr_number: 10
        }
      })
    };
  };

  const req = { action: 'fetchPRStatus', repo: 'owner/repo', prNumber: 10, branch: 'main' };
  const result = bg.handleBackgroundMessage(req, {}, (res) => {
    responseData = res;
  });

  assert.strictEqual(result, true); // returns true for async sendResponse

  // Allow promise tick
  await new Promise(resolve => setTimeout(resolve, 20));
  assert.notStrictEqual(responseData, null);
  assert.strictEqual(responseData.success, true);
  assert.strictEqual(responseData.metaPR.id, 'meta-123');
});

test('handleBackgroundMessage falls back to local server when primary API fails', async () => {
  let responseData = null;
  let fetchCount = 0;

  global.fetch = async (url) => {
    fetchCount++;
    if (url.startsWith('https://api.metastac.kr')) {
      return { ok: false };
    }
    return {
      ok: true,
      json: async () => ({
        meta_pr: {
          id: 'meta-local-456',
          status: 'MERGED',
          pr_number: 5
        }
      })
    };
  };

  const req = { action: 'fetchPRStatus', repo: 'owner/meta', prNumber: 5, branch: 'feat' };
  bg.handleBackgroundMessage(req, {}, (res) => {
    responseData = res;
  });

  await new Promise(resolve => setTimeout(resolve, 30));
  assert.strictEqual(fetchCount, 2);
  assert.notStrictEqual(responseData, null);
  assert.strictEqual(responseData.success, true);
  assert.strictEqual(responseData.metaPR.id, 'meta-local-456');
  assert.strictEqual(responseData.serverURL, 'http://localhost:8080');
});
