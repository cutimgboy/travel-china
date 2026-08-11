import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { useState } from "react";

import { Field } from "../field";
import { Checkbox } from "./checkbox";

const meta = {
  title: "Components/Checkbox",
  component: Checkbox,
  parameters: {
    docs: {
      description: {
        component:
          "Keyboard: use Tab to focus the native checkbox and Space to change its controlled state.",
      },
    },
  },
} satisfies Meta<typeof Checkbox>;

export default meta;

type Story = StoryObj<typeof meta>;

function ControlledCheckbox({
  disabled = false,
  indeterminate = false,
}: {
  disabled?: boolean;
  indeterminate?: boolean;
}) {
  const [checked, setChecked] = useState(false);

  return (
    <label className="text-text inline-flex items-center gap-2 text-sm">
      <Checkbox
        checked={checked}
        disabled={disabled}
        indeterminate={indeterminate}
        onCheckedChange={setChecked}
      />
      启用此选项
    </label>
  );
}

export const Default: Story = { render: () => <ControlledCheckbox /> };

export const Disabled: Story = {
  render: () => <ControlledCheckbox disabled />,
};

export const ErrorDescription: Story = {
  render: () => (
    <div className="max-w-sm">
      <Field
        description="该设置影响通用表单行为。"
        error="请确认该选项。"
        invalid
        label="选项"
      >
        <Checkbox checked={false} onCheckedChange={() => undefined} />
      </Field>
    </div>
  ),
};

export const Compact: Story = {
  globals: { density: "compact" },
  render: () => <ControlledCheckbox />,
};

export const Indeterminate: Story = {
  render: () => <ControlledCheckbox indeterminate />,
};
