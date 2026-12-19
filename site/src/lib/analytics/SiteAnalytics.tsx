'use client';

import { useEffect } from 'react';
import { startAnalytics } from './posthog';

/** Mounted once by the root layout: starts the site's analytics after the first page hydrates. Renders nothing. */
export function SiteAnalytics() {
  useEffect(() => {
    startAnalytics();
  }, []);
  return null;
}
