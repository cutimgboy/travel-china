import type { ReactNode } from "react";

import { AdminNavigationClient } from "./admin-navigation-client";
import { adminShellStyles } from "./admin-shell.styles";

export interface AdminShellProps {
  children: ReactNode;
}

export function AdminShell({ children }: AdminShellProps) {
  return (
    <div
      className={adminShellStyles.root}
      data-density="compact"
      data-testid="admin-shell"
    >
      <header className={adminShellStyles.header}>
        <span className={adminShellStyles.wordmark}>旅迹中国 Admin</span>
      </header>
      <div className="flex min-h-[calc(100vh-var(--admin-header-height))]">
        <aside className={adminShellStyles.sidebar}>
          <AdminNavigationClient />
        </aside>
        <main className={adminShellStyles.content}>
          <nav aria-label="面包屑" className={adminShellStyles.breadcrumb}>
            <span>内容管理</span>
            <span aria-hidden="true">/</span>
            <span aria-current="page">POI 数据中心</span>
          </nav>
          <div className="mt-5">{children}</div>
        </main>
      </div>
    </div>
  );
}
