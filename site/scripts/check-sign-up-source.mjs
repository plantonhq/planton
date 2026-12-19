/**
 * Sign-up source guard: the website names a page view's source by the same rule the platform
 * names a new account's sign-up source, so a visit and the sign-up it leads to read as one source.
 *
 * The rule is pinned by one table of cases, canonical in planton-platform
 * (product/apis/ai/planton/companyos/arrival/testdata/sign-up-source.cases.json) and copied to
 * scripts/testdata/sign-up-source.cases.json. This runs the website's normalizer
 * (src/lib/analytics/sign-up-source.ts) over every case and fails on any mismatch, naming it.
 *
 * Usage:  node --experimental-strip-types scripts/check-sign-up-source.mjs
 */

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { signUpSource } from '../src/lib/analytics/sign-up-source.ts';

const GUARD = 'sign-up source guard';
const siteRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const casesFile = path.join(siteRoot, 'scripts/testdata/sign-up-source.cases.json');
const { cases } = JSON.parse(fs.readFileSync(casesFile, 'utf8'));

if (!Array.isArray(cases) || cases.length === 0) {
  console.error(`${GUARD}: no cases in ${path.relative(siteRoot, casesFile)}`);
  process.exit(1);
}

const failures = cases.flatMap((c) => {
  const got = signUpSource(c.utm_source, c.referrer_host);
  return got === c.source ? [] : [`  ${c.name}: utm_source ${JSON.stringify(c.utm_source)}, referrer_host ${JSON.stringify(c.referrer_host)} gave ${JSON.stringify(got)}, want ${JSON.stringify(c.source)}`];
});

if (failures.length) {
  console.error(`${GUARD}: ${failures.length} of ${cases.length} cases fail; the website's rule (src/lib/analytics/sign-up-source.ts) must match the platform's:`);
  for (const f of failures) console.error(f);
  process.exit(1);
}
console.log(`${GUARD}: all ${cases.length} cases match`);
