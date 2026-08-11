import type { Meta, StoryObj } from "@storybook/nextjs-vite";

import { Field } from "../field";
import { Textarea } from "./textarea";

const meta = {
  title: "Components/Textarea",
  component: Textarea,
  parameters: {
    docs: {
      description: {
        component:
          "Keyboard: use Tab to focus the native textarea, then type or use standard text editing shortcuts.",
      },
    },
  },
} satisfies Meta<typeof Textarea>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {
  render: () => <Textarea aria-label="示例说明" placeholder="输入说明" />,
};

export const Disabled: Story = {
  render: () => (
    <Textarea aria-label="不可编辑说明" disabled value="暂不可编辑" readOnly />
  ),
};

export const ErrorDescription: Story = {
  render: () => (
    <div className="max-w-xl">
      <Field
        description="请提供简短、清晰的说明。"
        error="说明不能为空。"
        invalid
        label="说明"
      >
        <Textarea />
      </Field>
    </div>
  ),
};

export const Compact: Story = {
  globals: { density: "compact" },
  render: () => <Textarea aria-label="紧凑说明" placeholder="紧凑密度" />,
};

export const LongContent: Story = {
  render: () => (
    <Textarea
      aria-label="长文本说明"
      defaultValue="Continue editing this long localized content so the field can demonstrate wrapping, scrolling, and comfortable reading in a generic form."
      rows={6}
    />
  ),
};
