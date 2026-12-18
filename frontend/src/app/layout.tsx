import type { Metadata, Viewport } from 'next';
import { GoogleAnalytics } from '@next/third-parties/google';
import './globals.css';

const description =
  'Weather Fusion compares forecasts from multiple weather providers, measures how much they agree, and explains the consensus in plain language.';

export const metadata: Metadata = {
  title: {
    default: 'Weather Fusion — Multi-provider weather consensus',
    template: '%s | Weather Fusion',
  },
  description,
  applicationName: 'Weather Fusion',
  keywords: ['weather', 'forecast', 'consensus', 'multi-provider', 'AI', 'weather intelligence'],
  openGraph: {
    type: 'website',
    locale: 'en_US',
    siteName: 'Weather Fusion',
    title: 'Weather Fusion — Multi-provider weather consensus',
    description,
  },
  twitter: {
    card: 'summary',
    title: 'Weather Fusion',
    description,
  },
};

export const viewport: Viewport = {
  themeColor: [
    { media: '(prefers-color-scheme: light)', color: '#f7f8fc' },
    { media: '(prefers-color-scheme: dark)', color: '#12131e' },
  ],
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        {children}
        {process.env.NEXT_PUBLIC_GA_ID && <GoogleAnalytics gaId={process.env.NEXT_PUBLIC_GA_ID} />}
      </body>
    </html>
  );
}
