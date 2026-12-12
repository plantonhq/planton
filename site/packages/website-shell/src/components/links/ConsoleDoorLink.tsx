'use client';

import type { ComponentProps, FC } from 'react';
import Link from 'next/link';
import { useConsoleDoorHref } from '../../hooks/useConsoleDoorHref';

/**
 * A link that, when it leads to a console door (sign-up or sign-in), carries how the visitor
 * reached planton.ai (see useConsoleDoorHref). Server-rendered pages use it in place of a bare
 * link wherever a door may be the destination; any other destination renders unchanged.
 */
export const ConsoleDoorLink: FC<ComponentProps<typeof Link> & { href: string }> = ({ href, ...rest }) => (
  <Link href={useConsoleDoorHref(href)} {...rest} />
);
