import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { useState } from "react";

import { Field } from "../field";
import { Select } from "./select";

const priorities = [
  { label: "低", value: "low" },
  { label: "中", value: "medium" },
  { disabled: true, label: "高（暂不可用）", value: "high" },
] as const;

const meta = {
  title: "Components/Select",
  component: Select,
  parameters: {
    docs: {
      description: {
        component:
          "Keyboard: Tab reaches the trigger; Enter or Space opens it; Arrow keys move through enabled options; Enter selects; Escape closes and returns focus to the trigger.",
      },
    },
  },
} satisfies Meta<typeof Select>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Uncontrolled: Story = {
  render: () => (
    <div className="max-w-sm">
      <Select options={priorities} placeholder="请选择优先级" />
    </div>
  ),
};

export const Controlled: Story = {
  render: function ControlledSelect() {
    const [value, setValue] = useState("medium");
    return (
      <div className="grid max-w-sm gap-2">
        <Select
          aria-label="Controlled priority"
          onValueChange={setValue}
          options={priorities}
          placeholder="Choose priority"
          value={value}
        />
        <output className="text-sm text-[var(--color-text-secondary)]">
          Selected: {value}
        </output>
      </div>
    );
  },
};

export const GroupsAndDisabled: Story = {
  render: () => (
    <div className="max-w-sm">
      <Select
        groups={[
          {
            label: "亚洲语言",
            options: [
              { label: "中文（简体）", value: "zh-CN" },
              { label: "ไทย", value: "th" },
            ],
          },
          {
            label: "European languages",
            options: [
              {
                disabled: true,
                label: "English — temporarily unavailable",
                value: "en",
              },
            ],
          },
        ]}
        placeholder="选择显示语言"
      />
    </div>
  ),
};

export const FieldInvalidAssociation: Story = {
  render: () => (
    <div className="max-w-sm">
      <Field
        description="This choice is visible in a generic listing."
        error="请选择一个可用选项。"
        invalid
        label="内容状态"
        required
      >
        <Select options={priorities} placeholder="请选择状态" />
      </Field>
    </div>
  ),
};

export const LongLocalizedLabels: Story = {
  render: () => (
    <div className="max-w-sm">
      <Select
        aria-label="Long localized labels"
        options={[
          {
            label:
              "Continue reviewing this long English option before publishing it for international travelers",
            value: "english",
          },
          {
            label:
              "เลือกตัวเลือกภาษาไทยที่มีข้อความยาวเพื่อทดสอบการตัดคำและความกว้างของรายการ",
            value: "thai",
          },
        ]}
        placeholder="Choose a localized option"
      />
    </div>
  ),
};

export const Compact: Story = {
  globals: { density: "compact" },
  render: () => (
    <div className="max-w-sm">
      <Select options={priorities} placeholder="紧凑密度选择" />
    </div>
  ),
};
