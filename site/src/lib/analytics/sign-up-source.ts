/**
 * Where a visitor came from, as one word: the link's utm_source when it carries one, else the host
 * of the site that sent them, else `direct`. Lowercased and trimmed, and a host's leading `www.`
 * dropped, so one origin is always one word.
 *
 * The platform names a new account's sign-up source by the same rule (its SignUpSourceNormalizer),
 * so a visit to planton.ai and the sign-up it leads to read as one source. Both are pinned by one
 * table of cases: planton-platform's
 * product/apis/ai/planton/companyos/arrival/testdata/sign-up-source.cases.json, copied to
 * scripts/testdata/ and checked in the build (scripts/check-sign-up-source.mjs). Change the rule
 * there first.
 */

/** The source of a visitor no link and no referring site sent. */
export const DIRECT_SOURCE = 'direct';

const WWW = 'www.';

/** The one word for a link's utm_source and the referring site's host, either possibly absent. */
export function signUpSource(utmSource: string | undefined, referrerHost: string | undefined): string {
  const utm = (utmSource ?? '').trim().toLowerCase();
  if (utm) return utm;
  let host = (referrerHost ?? '').trim().toLowerCase();
  if (host.startsWith(WWW)) host = host.slice(WWW.length);
  return host || DIRECT_SOURCE;
}
