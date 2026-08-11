export default function AdminPoisLoading() {
  return (
    <section aria-busy="true" aria-live="polite" className="space-y-4">
      <div className="h-10 w-72 animate-pulse rounded-[var(--radius-md)] bg-[var(--color-surface-subtle)]" />
      <div className="grid grid-cols-5 gap-3">
        {Array.from({ length: 5 }, (_, index) => (
          <div
            className="h-20 animate-pulse rounded-[var(--radius-md)] bg-[var(--color-surface-subtle)]"
            key={index}
          />
        ))}
      </div>
      <p>POI 数据加载中</p>
    </section>
  );
}
