'use client';

/**
 * The website's analytics: PostHog, with nothing kept in the visitor's browser.
 *
 * PostHog runs in cookieless mode with memory persistence, so it writes no cookie and nothing to
 * local or session storage. It counts visitors with a privacy-preserving hash computed on
 * PostHog's servers, which needs the project's "Enable cookieless tracking" setting on (without
 * it PostHog discards every event). It records a page view for the first page and one for each
 * route change, and the named events the site sends through `track`. Nothing else: no
 * autocapture, no heatmaps, no session recording, no surveys or widgets, and no script loaded
 * beyond this bundle, so nothing PostHog does can change what the page shows.
 *
 * It starts only in a production build served at planton.ai. Development, local previews of the
 * export and every pull request's preview (review-<n>.planton.dev) send nothing, and never load
 * the library.
 *
 * Events go to planton.ai/ingest, which the apex router hands to the console, whose relay forwards
 * them to PostHog's US cloud without the visitor's cookies. The browser talks only to planton.ai.
 *
 * Every event carries `surface: 'site'`, so the site's visitors are counted apart from the
 * console's, and `source`: how the visit began (sign-up-source.ts), by the rule the platform uses
 * for a new account's sign-up source.
 */

import type { PostHog } from 'posthog-js';
import { readFirstLanding } from '@planton/website-shell';
import { SITE } from '@/data/site-pages';
import { signUpSource } from './sign-up-source';

/**
 * planton-prod's project key: production's PostHog project. Public by design: a project key can
 * only send events, and every visitor's browser holds it.
 */
const POSTHOG_PROJECT_KEY = 'phc_ruC8AoQzc9jRHNodqvJu6GKDtGeWi3QpJ8JTwmksC3M5';

/** The one host analytics runs on. */
const ANALYTICS_HOST = new URL(SITE.url).hostname;

/** A named event's properties: a closed, non-identifying vocabulary chosen by each caller. */
export type EventProperties = Readonly<Record<string, string | number | undefined>>;

let client: Promise<PostHog> | null = null;

/** Start PostHog once, on planton.ai in a production build; anywhere else, do nothing. */
export function startAnalytics(): void {
  if (client || process.env.NODE_ENV !== 'production' || window.location.hostname !== ANALYTICS_HOST) return;
  const landing = readFirstLanding();
  const utmSource = landing.words.find(([name]) => name === 'utm_source')?.[1];
  const source = signUpSource(utmSource, landing.referrerHost);
  client = import('posthog-js').then(({ default: posthog }) => {
    posthog.init(POSTHOG_PROJECT_KEY, {
      api_host: '/ingest',
      ui_host: 'https://us.posthog.com',
      cookieless_mode: 'always',
      persistence: 'memory',
      // The first page, then each route change: the app router navigates with the History API.
      capture_pageview: 'history_change',
      autocapture: false,
      capture_heatmaps: false,
      capture_dead_clicks: false,
      capture_performance: false,
      capture_exceptions: false,
      disable_session_recording: true,
      disable_surveys: true,
      disable_product_tours: true,
      disable_conversations: true,
      disable_web_experiments: true,
      // Nothing beyond this bundle: no recorder, toolbar or widget script is ever fetched.
      disable_external_dependency_loading: true,
      // Runs before the first page view, so every event carries both.
      loaded: (instance) => instance.register({ surface: 'site', source }),
    });
    return posthog;
  });
}

/** Send a named event; dropped where analytics does not run. */
export function track(event: string, properties: EventProperties): void {
  void client?.then((posthog) => posthog.capture(event, properties));
}
