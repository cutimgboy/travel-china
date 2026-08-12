import type { Metadata } from "next";

import "./globals.css";

export const metadata: Metadata = {
  robots: {
    follow: false,
    index: false,
  },
};

export default function RootLayout({
  children,
}: Readonly<React.PropsWithChildren>) {
  return (
    <html lang="zh-CN">
      <body>{children}</body>
    </html>
  );
}
