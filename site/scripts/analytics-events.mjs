/**
 * What the site's analytics sent, for the browser checks.
 *
 * The site's analytics (src/lib/analytics/) start only at planton.ai, so a check that reads them
 * opens the export as https://planton.ai (ANALYTICS_BASE) and answers every planton.ai request
 * from its local preview server (`servePlantonAi`). planton.ai is HSTS-preloaded, so the browser
 * only ever asks for https, and request interception is how the local export answers.
 *
 * PostHog drops events from a browser that looks automated (navigator.webdriver, a HeadlessChrome
 * user agent or brand), so the checks launch with ANALYTICS_LAUNCH_ARGS and `recordAnalytics`
 * presents the page as a desktop Chrome. It then reads each batch PostHog posts to
 * planton.ai/ingest from the browser's own network log (gzip or plain); `events()` returns the
 * named events the current document sent, once PostHog's queue has had time to flush, as one
 * `['event', name, properties, all]` per event: `properties` are the caller's own (no `$`
 * properties, no super properties), `all` is everything PostHog sent. PostHog's own events
 * (`$pageview`, `$pageleave`) are left out. No test hook ships in the application.
 */

import zlib from 'node:zlib';

export const ANALYTICS_BASE = 'https://planton.ai';

export const ANALYTICS_LAUNCH_ARGS = ['--disable-blink-features=AutomationControlled'];

/** Properties every site event carries (registered once), and PostHog's own fields. */
const SHARED = new Set(['surface', 'source', 'token', 'distinct_id']);

/** PostHog flushes its queue every 3 seconds. */
const FLUSH_MS = 3500;

/**
 * Answer a planton.ai request from the local preview server (true), or leave it (false).
 * PostHog's /ingest is answered with an empty success.
 */
export async function servePlantonAi(request, localBase) {
  const url = request.url();
  if (!url.startsWith(`${ANALYTICS_BASE}/`)) return false;
  const { pathname, search } = new URL(url);
  if (pathname.startsWith('/ingest/')) {
    await request.respond({ status: 200, contentType: 'application/json', body: '{"status":1}' });
    return true;
  }
  const response = await fetch(`${localBase}${pathname}${search}`);
  await request.respond({
    status: response.status,
    contentType: response.headers.get('content-type') ?? 'application/octet-stream',
    body: Buffer.from(await response.arrayBuffer()),
  });
  return true;
}

function decode(entries) {
  const bytes = Buffer.concat((entries ?? []).map((e) => Buffer.from(e.bytes ?? '', 'base64')));
  let text = bytes[0] === 0x1f && bytes[1] === 0x8b ? zlib.gunzipSync(bytes).toString() : bytes.toString();
  if (text.startsWith('data=')) text = Buffer.from(decodeURIComponent(text.slice(5)), 'base64').toString();
  try {
    const parsed = JSON.parse(text);
    return Array.isArray(parsed) ? parsed : (parsed.batch ?? [parsed]);
  } catch {
    return [];
  }
}

export async function recordAnalytics(page) {
  const userAgent = (await page.browser().userAgent()).replace('HeadlessChrome', 'Chrome');
  await page.setUserAgent(userAgent);
  await page.evaluateOnNewDocument(() =>
    Object.defineProperty(navigator, 'userAgentData', {
      value: { brands: [{ brand: 'Google Chrome', version: '131' }], platform: 'macOS', mobile: false },
      configurable: true,
    })
  );
  const cdp = await page.createCDPSession();
  await cdp.send('Network.enable');
  const sent = [];
  cdp.on('Network.requestWillBeSent', ({ request, loaderId }) => {
    if (request.method !== 'POST' || !request.url.startsWith(`${ANALYTICS_BASE}/ingest/`)) return;
    for (const event of decode(request.postDataEntries)) if (event?.event) sent.push({ loaderId, event });
  });
  return {
    /** The named events the current document sent, once PostHog has flushed. */
    async events() {
      await new Promise((resolve) => setTimeout(resolve, FLUSH_MS));
      const { frameTree } = await cdp.send('Page.getFrameTree');
      return sent
        .filter((s) => s.loaderId === frameTree.frame.loaderId && !s.event.event.startsWith('$'))
        .map(({ event }) => {
          const all = event.properties ?? {};
          const own = Object.fromEntries(Object.entries(all).filter(([k]) => !k.startsWith('$') && !SHARED.has(k)));
          return ['event', event.event, own, all];
        });
    },
  };
}
