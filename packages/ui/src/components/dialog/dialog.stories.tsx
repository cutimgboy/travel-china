import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { useState } from "react";

import { Button } from "../button";
import { Input } from "../input";
import { Dialog } from "./dialog";

const meta = {
  title: "Components/Dialog",
  component: Dialog,
  parameters: {
    docs: {
      description: {
        component:
          "Keyboard: Tab stays within an open dialog, Escape closes it, and focus returns to the trigger. The overlay also dismisses the dialog by pointer.",
      },
    },
  },
} satisfies Meta<typeof Dialog>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Uncontrolled: Story = {
  render: () => (
    <Dialog
      closeLabel="关闭"
      description="这是一段由调用方提供的通用说明。"
      title="编辑内容"
      trigger={<Button>打开编辑</Button>}
    >
      <Input aria-label="显示名称" defaultValue="示例内容" />
    </Dialog>
  ),
};

export const DefaultOpen: Story = {
  render: () => (
    <Dialog
      closeLabel="关闭"
      defaultOpen
      description="默认打开的 Story 用于检查焦点环与键盘环。"
      title="默认打开的编辑器"
      trigger={<Button>打开默认编辑器</Button>}
    >
      <Input aria-label="显示名称" defaultValue="示例内容" />
    </Dialog>
  ),
};

export const Controlled: Story = {
  render: function ControlledDialog() {
    const [open, setOpen] = useState(false);
    return (
      <Dialog
        closeLabel="Close editor"
        onOpenChange={setOpen}
        open={open}
        title="Controlled editor"
        trigger={<Button>Open controlled editor</Button>}
      >
        <p>Open state is owned by this Story.</p>
      </Dialog>
    );
  },
};

export const LongContent: Story = {
  render: () => (
    <Dialog
      closeLabel="Close"
      description="This content remains scrollable within the viewport."
      title="Long generic content"
      trigger={<Button>Open long content</Button>}
    >
      <div className="grid gap-3 text-sm text-[var(--color-text-secondary)]">
        {Array.from({ length: 20 }, (_, index) => (
          <p key={index}>
            Continue reviewing this long English content section before sharing
            it with international travelers. 第 {index + 1}{" "}
            段说明包含较长的多语言文本。
          </p>
        ))}
      </div>
    </Dialog>
  ),
};

export const NestedFormAndFooter: Story = {
  render: () => (
    <Dialog
      closeLabel="关闭"
      footer={
        <>
          <Button variant="outline">取消</Button>
          <Button form="generic-editor" type="submit">
            保存
          </Button>
        </>
      }
      title="编辑通用信息"
      trigger={<Button>打开表单</Button>}
    >
      <form id="generic-editor" onSubmit={(event) => event.preventDefault()}>
        <Input aria-label="名称" defaultValue="泰山" name="name" />
      </form>
    </Dialog>
  ),
};

export const Compact: Story = {
  globals: { density: "compact" },
  render: () => (
    <Dialog
      closeLabel="关闭"
      title="紧凑密度对话框"
      trigger={<Button>打开</Button>}
    >
      <p>
        Dialog behavior and focus management stay unchanged under compact
        density.
      </p>
    </Dialog>
  ),
};
