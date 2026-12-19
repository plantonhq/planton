'use client';

import { useSyncExternalStore } from 'react';

// How a visitor reached planton.ai, handed on to the console's sign-up and sign-in doors.
//
// A click from the site to a door (planton.ai/signup, planton.ai/login) is same-site, so the door
// cannot tell where the visitor came from: the campaign words on the link they followed and the
// outside site that sent them belong to the page they landed on. This keeps that first landing
// for the visit -- in this module's memory only, never a cookie or any storage -- and every link
// to a door carries it as plain query words the console's doors read: utm_*, ref, src_referrer
// (a host, never a full address) and src_landing (a path). The memory lives as long as the page
// session: client-side navigation keeps it, a fresh visit starts over.
//
// The built HTML always holds the bare door link (the server snapshot); the words appear once the
// page hydrates, with no mismatch.

const DOOR_PATHS = new Set(['/signup', '/login']);
const DOOR_HOST = 'planton.ai';
const CARRIED_WORDS = ['utm_source', 'utm_medium', 'utm_campaign', 'utm_content', 'utm_term', 'ref'];
/** Planton's own sites (the site, the console, previews): never "the site that sent them". */
const OWN_SITES = ['planton.ai', 'planton.dev'];
const MAX_WORD = 100;

/** How the visit began: the link's words (utm_*, ref), the outside site that sent it (a host), and the page it landed on. */
export type FirstLanding = { words: [string, string][]; referrerHost?: string; landingPath?: string };

let firstLanding: FirstLanding | null = null;

function siteOf(host: string): string {
  return host.split('.').slice(-2).join('.');
}

function outsideHost(referrer: string): string | undefined {
  try {
    const host = new URL(referrer).hostname.toLowerCase();
    if (!host || host === window.location.hostname || OWN_SITES.includes(siteOf(host))) return undefined;
    return host;
  } catch {
    return undefined;
  }
}

/** The visit's first landing, read once, when the first page of the visit hydrates. */
function landing(): FirstLanding {
  if (firstLanding) return firstLanding;
  const params = new URLSearchParams(window.location.search);
  const words = CARRIED_WORDS.flatMap((name): [string, string][] => {
    const value = params.get(name)?.trim();
    return value && value.length <= MAX_WORD ? [[name, value]] : [];
  });
  const referrerHost = outsideHost(document.referrer);
  const saysSomething = words.length > 0 || referrerHost !== undefined;
  firstLanding = {
    words,
    referrerHost,
    landingPath: saysSomething ? window.location.pathname : undefined,
  };
  return firstLanding;
}

/**
 * The visit's first landing, the same one every door carries. The site's analytics name a page
 * view's source from it, so a visit and the sign-up it leads to name one source. Browser only.
 */
export function readFirstLanding(): FirstLanding {
  const first = landing();
  return { ...first, words: first.words.map(([name, value]): [string, string] => [name, value]) };
}

/** A console door's link with the visit's first landing added; any other link, unchanged. */
export function withFirstLanding(href: string): string {
  let url: URL;
  try {
    url = new URL(href, window.location.href);
  } catch {
    return href;
  }
  if (url.hostname !== DOOR_HOST || !DOOR_PATHS.has(url.pathname)) return href;
  const first = landing();
  for (const [name, value] of first.words) {
    if (!url.searchParams.has(name)) url.searchParams.set(name, value);
  }
  if (first.referrerHost) url.searchParams.set('src_referrer', first.referrerHost);
  if (first.landingPath) url.searchParams.set('src_landing', first.landingPath);
  return url.toString();
}

const noop = () => () => {};

/**
 * The href to render for a link: a console door carries how the visitor reached planton.ai, and
 * every other link is returned as it is.
 */
export function useConsoleDoorHref(href: string): string {
  return useSyncExternalStore(
    noop,
    () => withFirstLanding(href),
    () => href,
  );
}
