export default function AdminLayout({
  children,
}: Readonly<React.PropsWithChildren>) {
  return <div data-density="compact">{children}</div>;
}
