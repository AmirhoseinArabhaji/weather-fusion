import type { Metadata, Viewport } from 'next';
import { JetBrains_Mono, Space_Grotesk } from 'next/font/google';
import { GoogleAnalytics } from '@next/third-parties/google';
import './globals.css';

const spaceGrotesk = Space_Grotesk({
  subsets: ['latin'],
  weight: ['500', '600', '700'],
  variable: '--font-space-grotesk',
  display: 'swap',
});

const jetbrainsMono = JetBrains_Mono({
  subsets: ['latin'],
  weight: ['400', '500', '600'],
  variable: '--font-jetbrains-mono',
  display: 'swap',
});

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
    <html lang="en" className={`${spaceGrotesk.variable} ${jetbrainsMono.variable}`}>
      <body>
        {children}
        {process.env.NEXT_PUBLIC_GA_ID && <GoogleAnalytics gaId={process.env.NEXT_PUBLIC_GA_ID} />}
      </body>
    </html>
  );
}
