import { Badge } from "@travel-china/ui";

import type { PoiStatusLogEntry, PoiStatusView } from "../poi-admin-model";

const statusLabels: Record<PoiStatusView, string> = {
  draft: "草稿",
  offline: "已下线",
  online: "已上线",
};

export function StatusLogPanel({
  currentStatus,
  entries,
  version,
}: {
  currentStatus: PoiStatusView;
  entries: readonly PoiStatusLogEntry[];
  version: number;
}) {
  return (
    <section aria-labelledby="status-log-heading" className="space-y-5">
      <div className="flex items-start justify-between gap-4">
        <div>
          <h2 className="text-xl font-semibold" id="status-log-heading">
            状态日志
          </h2>
          <p className="mt-1 text-sm text-[var(--color-text-secondary)]">
            只读展示服务端记录的状态变更。
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Badge variant="warning">{statusLabels[currentStatus]}</Badge>
          <span className="text-sm text-[var(--color-text-secondary)]">
            版本 {version}
          </span>
        </div>
      </div>
      {entries.length === 0 ? (
        <p className="text-sm text-[var(--color-text-secondary)]">
          暂无状态记录
        </p>
      ) : (
        <ol className="divide-y divide-[var(--color-border)] rounded-[var(--radius-md)] border border-[var(--color-border)]">
          {entries.map((entry) => (
            <li className="grid gap-1 p-4 text-sm" key={entry.requestId}>
              <strong>{entry.actorName}</strong>
              <span>
                {entry.fromStatus === undefined
                  ? statusLabels[entry.toStatus]
                  : `${statusLabels[entry.fromStatus]} → ${statusLabels[entry.toStatus]}`}
                {` · 版本 ${entry.beforeVersion} → ${entry.afterVersion}`}
              </span>
              <span className="text-[var(--color-text-secondary)]">
                {entry.at} · {entry.requestId}
              </span>
            </li>
          ))}
        </ol>
      )}
    </section>
  );
}
