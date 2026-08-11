import type { Meta, StoryObj } from "@storybook/nextjs-vite";

import { Input } from "./input";

const meta = {
  title: "Components/Input",
  component: Input,
  parameters: {
    docs: {
      description: {
        component:
          "Keyboard: use Tab to focus the native input and type normally. Prefixes and suffixes are decorative; provide the input's label or aria-label separately.",
      },
    },
  },
} satisfies Meta<typeof Input>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Sizes: Story = {
  render: () => (
    <div className="grid max-w-md gap-3">
      <Input aria-label="Small input" inputSize="sm" placeholder="Small" />
      <Input aria-label="Medium input" inputSize="md" placeholder="Medium" />
      <Input aria-label="Large input" inputSize="lg" placeholder="Large" />
    </div>
  ),
};

export const DecorationsAndStates: Story = {
  render: () => (
    <div className="grid max-w-md gap-3">
      <Input
        aria-label="Website path"
        prefix={<span>／</span>}
        placeholder="city-guide"
        suffix={<span>.cn</span>}
      />
      <Input aria-label="Invalid input" invalid placeholder="Needs attention" />
      <Input
        aria-label="Disabled input"
        disabled
        value="Unavailable"
        readOnly
      />
    </div>
  ),
};

export const LongLocalizedContent: Story = {
  render: () => (
    <div className="grid max-w-xl gap-3">
      <Input
        aria-label="Long English destination name"
        defaultValue="Continue editing this destination with localized content"
      />
      <Input
        aria-label="จังหวัดปลายทาง"
        defaultValue="กรุณาระบุจังหวัดปลายทาง"
      />
    </div>
  ),
};

export const Compact: Story = {
  globals: { density: "compact" },
  render: () => (
    <Input aria-label="Compact input" placeholder="Compact density" />
  ),
};
