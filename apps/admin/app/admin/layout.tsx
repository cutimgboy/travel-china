import { AdminShell } from "../../features/admin-shell";

export default function AdminLayout({
  children,
}: Readonly<React.PropsWithChildren>) {
  return <AdminShell>{children}</AdminShell>;
}
