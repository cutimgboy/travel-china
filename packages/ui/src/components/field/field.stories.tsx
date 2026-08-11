import type { Meta, StoryObj } from "@storybook/nextjs-vite";

import { Input } from "../input";
import { Field } from "./field";

const meta = {
  title: "Components/Field",
  component: Field,
  parameters: {
    docs: {
      description: {
        component:
          "Keyboard: use Tab to move to the control. Clicking the label focuses its associated control; errors are announced as alerts when rendered.",
      },
    },
  },
} satisfies Meta<typeof Field>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Normal: Story = {
  render: () => (
    <div className="max-w-md">
      <Field label="Destination name">
        <Input placeholder="Enter a destination" />
      </Field>
    </div>
  ),
};

export const RequiredWithDescription: Story = {
  render: () => (
    <div className="max-w-md">
      <Field
        description="This appears on the public destination page."
        label="Display name"
        required
      >
        <Input placeholder="Enter a localized name" />
      </Field>
    </div>
  ),
};

export const Invalid: Story = {
  render: () => (
    <div className="max-w-md">
      <Field
        error="Please provide a destination name before continuing."
        invalid
        label="Destination name"
        required
      >
        <Input />
      </Field>
    </div>
  ),
};

export const LongLocalizedContent: Story = {
  render: () => (
    <div className="grid max-w-xl gap-4">
      <Field
        description="Continue editing this destination with localized content for international travelers."
        label="Long English destination label"
      >
        <Input defaultValue="A destination name with a long localized value" />
      </Field>
      <Field
        description="โปรดระบุชื่อจุดหมายปลายทางที่จะแสดงแก่ผู้เดินทาง"
        label="จังหวัดปลายทาง"
      >
        <Input defaultValue="ชื่อจุดหมายปลายทางภาษาไทย" />
      </Field>
    </div>
  ),
};

export const Compact: Story = {
  globals: { density: "compact" },
  render: () => (
    <div className="max-w-md">
      <Field
        description="Compact density retains the same semantics."
        label="City"
      >
        <Input placeholder="Enter a city" />
      </Field>
    </div>
  ),
};
