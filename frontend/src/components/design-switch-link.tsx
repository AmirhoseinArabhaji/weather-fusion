'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useSyncExternalStore, type CSSProperties } from 'react';

export interface DesignSwitchLinkProps {
  href: string;
  children: React.ReactNode;
  className?: string;
  style?: CSSProperties;
}

const subscribe = () => () => {};

/**
 * Switches between the current dashboard and the /new-look preview while
 * preserving the current location query params so both views match.
 */
export default function DesignSwitchLink({ href, children, className, style }: DesignSwitchLinkProps) {
  const router = useRouter();
  const search = useSyncExternalStore(
    subscribe,
    () => window.location.search,
    () => '',
  );

  return (
    <Link
      href={`${href}${search}`}
      className={className}
      style={style}
      onClick={(e) => {
        if (typeof window !== 'undefined') {
          e.preventDefault();
          router.push(`${href}${window.location.search}`);
        }
      }}
    >
      {children}
    </Link>
  );
}
