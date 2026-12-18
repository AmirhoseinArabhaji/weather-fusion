import type { Metadata } from 'next';
import NewLookDashboard from '@/components/new-look/new-look-dashboard';
import '@/components/new-look/new-look.css';

export const metadata: Metadata = {
  title: 'New look preview',
  description: 'Preview of the redesigned Weather Fusion dashboard.',
  robots: { index: false, follow: false },
};

export default function NewLookPage() {
  return <NewLookDashboard />;
}
