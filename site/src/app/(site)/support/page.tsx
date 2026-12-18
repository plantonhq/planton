import fs from 'fs';
import path from 'path';
import { pageMetadata } from '@/lib/page-metadata';
import { LegalContent } from '@/components/legal/LegalContent';

export const metadata = pageMetadata('/support');

// The page the App Store's Support URL points to: how to reach the company, and the way to
// delete an account. Its words live in content/support.md and render in the legal pages' prose.
export default function SupportPage() {
  const content = fs.readFileSync(path.join(process.cwd(), 'content/support.md'), 'utf-8');

  return <LegalContent content={content} />;
}
