import type { Meta, StoryObj } from "@storybook/nextjs-vite";

import { Button } from "./button";

const meta = {
  title: "Components/Button",
  component: Button,
  parameters: {
    docs: {
      description: {
        component:
          "Keyboard: use Tab to focus a button, then Enter or Space to activate it. Loading and disabled buttons are not activatable.",
      },
    },
  },
} satisfies Meta<typeof Button>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Variants: Story = {
  render: () => (
    <div className="flex flex-wrap gap-3">
      <Button variant="primary">Primary</Button>
      <Button variant="secondary">Secondary</Button>
      <Button variant="outline">Outline</Button>
      <Button variant="ghost">Ghost</Button>
      <Button variant="destructive">Destructive</Button>
    </div>
  ),
};

export const Sizes: Story = {
  render: () => (
    <div className="flex flex-wrap items-center gap-3">
      <Button size="sm">Small</Button>
      <Button size="md">Medium</Button>
      <Button size="lg">Large</Button>
      <Button aria-label="关闭" size="icon">
        <span aria-hidden="true">×</span>
      </Button>
    </div>
  ),
};

export const LoadingAndDisabled: Story = {
  render: () => (
    <div className="flex flex-wrap gap-3">
      <Button loading>保存更改</Button>
      <Button disabled variant="outline">
        暂不可用
      </Button>
    </div>
  ),
};

export const AsChild: Story = {
  render: () => (
    <Button asChild>
      <a href="/cities">浏览城市</a>
    </Button>
  ),
};

export const LongLocalizedLabels: Story = {
  render: () => (
    <div className="grid justify-items-start gap-3">
      <Button>保存并继续编辑这座城市的旅行信息</Button>
      <Button variant="outline">
        Continue editing this destination with localized content
      </Button>
    </div>
  ),
};

export const Compact: Story = {
  globals: { density: "compact" },
  render: () => <Button>紧凑密度操作</Button>,
};
