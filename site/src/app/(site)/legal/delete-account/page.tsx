import fs from 'fs';
import path from 'path';
import { pageMetadata } from '@/lib/page-metadata';
import { LegalContent } from '@/components/legal/LegalContent';

export const metadata = pageMetadata('/legal/delete-account');

export default function DeleteAccountPage() {
  const content = fs.readFileSync(
    path.join(process.cwd(), 'content/legal/delete-account.md'),
    'utf-8',
  );

  return <LegalContent content={content} />;
}
