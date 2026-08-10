import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";

import { Button } from "../button";
import { Input } from "../input";
import { expectNoA11yViolations } from "../../test/a11y";
import { Dialog } from "./dialog";

describe("Dialog", () => {
  it("wraps focus exactly in both directions, closes on Escape and returns focus", async () => {
    const user = userEvent.setup();
    render(
      <>
        <Dialog
          closeLabel="关闭"
          description="修改基础信息"
          title="编辑内容"
          trigger={<Button>打开编辑</Button>}
        >
          <Input aria-label="名称" />
          <Button>保存草稿</Button>
        </Dialog>
        <Button>页面外操作</Button>
      </>,
    );

    const trigger = screen.getByRole("button", { name: "打开编辑" });
    await user.tab();
    expect(trigger).toHaveFocus();
    await user.keyboard("{Enter}");

    const dialog = screen.getByRole("dialog");
    expect(dialog).toBeVisible();
    const close = screen.getByRole("button", { name: "关闭" });
    const name = screen.getByRole("textbox", { name: "名称" });
    const saveDraft = screen.getByRole("button", { name: "保存草稿" });
    expect(close).toHaveFocus();

    await user.tab();
    expect(name).toHaveFocus();
    await user.tab();
    expect(saveDraft).toHaveFocus();
    await user.tab();
    expect(close).toHaveFocus();
    await user.tab({ shift: true });
    expect(saveDraft).toHaveFocus();
    await user.keyboard("{Escape}");

    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(trigger).toHaveFocus();
  });

  it("uses a localized close name and allows an omitted description", async () => {
    const user = userEvent.setup();
    render(
      <Dialog
        closeLabel="Close editor"
        title="Edit generic item"
        trigger={<Button>Open</Button>}
      >
        <p>Body</p>
      </Dialog>,
    );

    await user.click(screen.getByRole("button", { name: "Open" }));
    const dialog = screen.getByRole("dialog", { name: "Edit generic item" });
    expect(dialog).not.toHaveAttribute("aria-describedby");

    await user.click(screen.getByRole("button", { name: "Close editor" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("supports default and controlled open state", async () => {
    const user = userEvent.setup();
    const onOpenChange = vi.fn();

    function ControlledDialog() {
      const [open, setOpen] = useState(false);
      return (
        <Dialog
          closeLabel="Close"
          onOpenChange={(nextOpen) => {
            onOpenChange(nextOpen);
            setOpen(nextOpen);
          }}
          open={open}
          title="Controlled dialog"
          trigger={<Button>Open controlled</Button>}
        >
          <p>Controlled body</p>
        </Dialog>
      );
    }

    const { rerender } = render(
      <Dialog closeLabel="关闭" defaultOpen title="默认打开">
        <p>Default body</p>
      </Dialog>,
    );
    expect(screen.getByRole("dialog", { name: "默认打开" })).toBeVisible();

    rerender(<ControlledDialog />);
    await user.click(screen.getByRole("button", { name: "Open controlled" }));
    expect(onOpenChange).toHaveBeenCalledWith(true);
    expect(
      screen.getByRole("dialog", { name: "Controlled dialog" }),
    ).toBeVisible();
  });

  it("keeps native nested form submission in the dialog", async () => {
    const user = userEvent.setup();
    const onSubmit = vi.fn((event: React.FormEvent<HTMLFormElement>) => {
      event.preventDefault();
    });

    render(
      <Dialog
        closeLabel="关闭"
        title="编辑资料"
        trigger={<Button>打开</Button>}
      >
        <form onSubmit={onSubmit}>
          <Input aria-label="名称" name="name" required />
          <Button type="submit">保存</Button>
        </form>
      </Dialog>,
    );

    await user.click(screen.getByRole("button", { name: "打开" }));
    await user.type(screen.getByRole("textbox", { name: "名称" }), "北京");
    await user.click(screen.getByRole("button", { name: "保存" }));

    expect(onSubmit).toHaveBeenCalledTimes(1);
    expect(screen.getByRole("dialog", { name: "编辑资料" })).toBeVisible();
  });

  it("closes by overlay pointer dismissal and constrains long content", async () => {
    const user = userEvent.setup();
    render(
      <Dialog
        closeLabel="Close"
        title="Long content"
        trigger={<Button>Open long</Button>}
      >
        <p>{"Long generic content. ".repeat(80)}</p>
      </Dialog>,
    );

    await user.click(screen.getByRole("button", { name: "Open long" }));
    const dialog = screen.getByRole("dialog", { name: "Long content" });
    expect(dialog).toHaveClass(
      "max-h-[calc(100dvh-var(--space-8))]",
      "overflow-y-auto",
    );

    await user.click(document.querySelector("[data-dialog-overlay]")!);
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("has no axe violations while open", async () => {
    const user = userEvent.setup();
    const { container } = render(
      <Dialog
        closeLabel="关闭"
        description="可访问说明"
        title="通用编辑"
        trigger={<Button>打开</Button>}
      >
        <Input aria-label="名称" />
      </Dialog>,
    );

    await user.click(screen.getByRole("button", { name: "打开" }));
    await expectNoA11yViolations(container.ownerDocument.body);
  });
});
