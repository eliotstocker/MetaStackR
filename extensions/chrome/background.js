const inFlightStatusRequests = new Map();

function handleBackgroundMessage(request, sender, sendResponse) {
  if (request.action === 'fetchPRStatus') {
    const { repo, prNumber, branch } = request;
    const reqKey = `${repo}#${prNumber || ''}@${branch || ''}`;

    if (inFlightStatusRequests.has(reqKey)) {
      inFlightStatusRequests.get(reqKey).push(sendResponse);
      return true;
    }

    const listeners = [sendResponse];
    inFlightStatusRequests.set(reqKey, listeners);

    const resolveAll = (payload) => {
      inFlightStatusRequests.delete(reqKey);
      listeners.forEach(fn => {
        try {
          fn(payload);
        } catch {
          //ignore closed message port from navigated/reloaded tab
        }
      });
    };

    const tryFetch = (serverURL, fallbackURL) => {
      const prParam = prNumber ? `&pr=${prNumber}` : '';
      const url = `${serverURL}/api/v1/prs/status?repo=${encodeURIComponent(repo)}${prParam}&branch=${encodeURIComponent(branch || '')}`;
      console.log('[MetaStackr Background] Querying status:', url);
      fetch(url, { cache: 'no-store' })
        .then(res => {
          if (!res.ok) throw new Error('Unreachable server');
          return res.json();
        })
        .then(data => {
          if (data && data.meta_pr) {
            console.log('[MetaStackr Background] Received MetaPR from', serverURL, data.meta_pr);
            resolveAll({ success: true, metaPR: data.meta_pr, parentMetaPR: data.parent_meta_pr || null, serverURL });
          } else if (fallbackURL) {
            tryFetch(fallbackURL, null);
          } else {
            console.log('[MetaStackr Background] No MetaPR returned from', serverURL);
            resolveAll({ success: false, metaPR: null });
          }
        })
        .catch(err => {
          console.warn('[MetaStackr Background] Fetch failed from', serverURL, err.message);
          if (fallbackURL) {
            tryFetch(fallbackURL, null);
          } else {
            resolveAll({ success: false, error: err.message });
          }
        });
    };

    tryFetch('https://api.metastac.kr', 'http://localhost:8080');
    return true; // async sendResponse
  }
}

if (typeof chrome !== 'undefined' && chrome.runtime && chrome.runtime.onMessage) {
  chrome.runtime.onMessage.addListener(handleBackgroundMessage);
}

if (typeof module !== 'undefined' && module.exports) {
  module.exports = { handleBackgroundMessage };
}
