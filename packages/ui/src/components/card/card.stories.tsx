import type { Meta, StoryObj } from "@storybook/nextjs-vite";

import { Card, CardContent, CardFooter, CardHeader } from "./card";

const meta = {
  title: "Components/Card",
  component: Card,
  parameters: {
    docs: {
      description: {
        component:
          "Keyboard: Card is structural and does not receive focus. Use the real link or button composed inside it for keyboard interaction.",
      },
    },
  },
} satisfies Meta<typeof Card>;

export default meta;

type Story = StoryObj<typeof meta>;

function ExampleCard() {
  return (
    <Card className="max-w-lg">
      <CardHeader>
        <h3 className="text-lg font-semibold">探索下一座城市</h3>
        <p className="text-[var(--color-text-secondary)]">
          内容由应用组合；Card 只负责结构与表面。
        </p>
      </CardHeader>
      <CardContent>
        <a className="text-action-primary underline" href="/cities/beijing">
          浏览北京的完整旅行信息
        </a>
      </CardContent>
      <CardFooter>
        <span className="text-[var(--color-text-muted)]">Updated today</span>
      </CardFooter>
    </Card>
  );
}

export const Composition: Story = {
  render: () => <ExampleCard />,
};

export const Compact: Story = {
  globals: { density: "compact" },
  render: () => <ExampleCard />,
};
