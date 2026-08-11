import "./globals.css";

export default function RootLayout({
  children,
}: Readonly<React.PropsWithChildren>) {
  return (
    <html lang="zh-CN">
      <body>{children}</body>
    </html>
  );
}
