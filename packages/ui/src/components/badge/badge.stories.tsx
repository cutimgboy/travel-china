import type { Meta, StoryObj } from "@storybook/nextjs-vite";

import { Badge } from "./badge";

const meta = {
  title: "Components/Badge",
  component: Badge,
  parameters: {
    docs: {
      description: {
        component:
          "Keyboard: Badge is presentational and does not receive focus. Its visible text communicates meaning without relying on color alone.",
      },
    },
  },
} satisfies Meta<typeof Badge>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Variants: Story = {
  render: () => (
    <div className="flex flex-wrap gap-3">
      <Badge variant="neutral">草稿</Badge>
      <Badge variant="info">Information</Badge>
      <Badge variant="success">已发布</Badge>
      <Badge variant="warning">Требует проверки</Badge>
      <Badge variant="danger">需要处理</Badge>
      <Badge variant="brand">精选内容</Badge>
    </div>
  ),
};

export const Compact: Story = {
  globals: { density: "compact" },
  render: () => <Badge variant="success">已发布</Badge>,
};
