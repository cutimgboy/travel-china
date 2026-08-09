import type { Meta, StoryObj } from "@storybook/nextjs-vite";

const meta = {
  title: "Foundation/Tokens",
} satisfies Meta;

export default meta;

type Story = StoryObj<typeof meta>;

function Swatch({ label, color }: { label: string; color: string }) {
  return (
    <div className="grid gap-2">
      <div
        className="h-12 rounded-[var(--radius-container)]"
        style={{ background: color }}
      />
      <span>{label}</span>
    </div>
  );
}

function DensitySample({ compact }: { compact: boolean }) {
  return (
    <section
      className="grid gap-2"
      data-density={compact ? "compact" : undefined}
    >
      <h3>{compact ? "Compact density" : "Default density"}</h3>
      <div
        className="rounded-[var(--radius-control)] border border-[var(--color-border-default)] px-[var(--control-padding-x-md)]"
        style={{
          height: "var(--control-height-md)",
          lineHeight: "var(--control-height-md)",
        }}
      >
        长文本 / Long localized control label / ป้ายกำกับแบบยาว
      </div>
    </section>
  );
}

export const Overview: Story = {
  render: () => (
    <main className="grid max-w-3xl gap-8 p-6">
      <section className="grid grid-cols-2 gap-4">
        <Swatch label="Action primary" color="var(--color-action-primary)" />
        <Swatch label="Status danger" color="var(--color-status-danger)" />
      </section>
      <DensitySample compact={false} />
      <DensitySample compact />
    </main>
  ),
};
