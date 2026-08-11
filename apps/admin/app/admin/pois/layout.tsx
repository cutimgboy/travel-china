import { AdminShell } from "../../../features/admin-shell";

export default function AdminPoisLayout({
  children,
}: Readonly<React.PropsWithChildren>) {
  return <AdminShell>{children}</AdminShell>;
}
