import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { useState } from "react";

import { Tabs, TabsList, TabsPanel, TabsTrigger } from "./tabs";

const meta = {
  title: "Components/Tabs",
  component: Tabs,
  parameters: {
    docs: {
      description: {
        component:
          "Keyboard: focus a tab, then use ArrowLeft, ArrowRight, Home, or End to move among enabled tabs and select the matching panel.",
      },
    },
  },
} satisfies Meta<typeof Tabs>;

export default meta;

type Story = StoryObj<typeof meta>;

function ExampleTabs({ disabled = false }: { disabled?: boolean }) {
  const [value, setValue] = useState("first");

  return (
    <Tabs onValueChange={setValue} value={value}>
      <TabsList aria-label="示例区域">
        <TabsTrigger value="first">第一项</TabsTrigger>
        <TabsTrigger value="second">第二项</TabsTrigger>
        <TabsTrigger disabled={disabled} value="third">
          第三项
        </TabsTrigger>
      </TabsList>
      <TabsPanel value="first">第一项内容</TabsPanel>
      <TabsPanel value="second">第二项内容</TabsPanel>
      <TabsPanel value="third">第三项内容</TabsPanel>
    </Tabs>
  );
}

export const Default: Story = { render: () => <ExampleTabs /> };

export const Disabled: Story = { render: () => <ExampleTabs disabled /> };

export const Compact: Story = {
  globals: { density: "compact" },
  render: () => <ExampleTabs />,
};

export const LongContent: Story = {
  render: () => {
    const [value, setValue] = useState("first");
    return (
      <Tabs onValueChange={setValue} value={value}>
        <TabsList aria-label="多语言示例区域">
          <TabsTrigger value="first">
            Continue reviewing this long localized section
          </TabsTrigger>
          <TabsTrigger value="second">
            เลือกส่วนเนื้อหาที่มีข้อความยาว
          </TabsTrigger>
        </TabsList>
        <TabsPanel value="first">Long localized content.</TabsPanel>
        <TabsPanel value="second">เนื้อหาหลายภาษาที่ยาวขึ้น</TabsPanel>
      </Tabs>
    );
  },
};
