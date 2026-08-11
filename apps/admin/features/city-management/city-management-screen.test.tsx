import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";

import { CityManagementScreen } from "./city-management-screen";

interface ManagedCity {
  id: string;
  name: string;
  province: string;
  status: "draft" | "published";
}

type CityManagementState =
  | { kind: "loading" }
  | { kind: "empty" }
  | { kind: "error"; message: string }
  | { kind: "ready"; cities: readonly ManagedCity[] };

const cities: readonly ManagedCity[] = [
  { id: "beijing", name: "北京", province: "北京市", status: "published" },
  { id: "shanghai", name: "上海", province: "上海市", status: "draft" },
];

function renderState(
  state: CityManagementState,
  options: Parameters<typeof CityManagementScreen>[0] = { state },
) {
  return render(<CityManagementScreen {...options} state={state} />);
}

describe("CityManagementScreen", () => {
  it("filters ready rows, applies the status selection, and reports controlled sorting", async () => {
    const user = userEvent.setup();
    let lastSort: readonly { id: string; direction: "asc" | "desc" }[] = [];

    renderState(
      { kind: "ready", cities },
      {
        onSortChange: (sort) => {
          lastSort = sort;
        },
        state: { kind: "ready", cities },
      },
    );

    expect(screen.getByRole("table", { name: "城市列表" })).toBeVisible();
    await user.type(screen.getByRole("textbox", { name: "搜索城市" }), "北京");
    expect(screen.getByText("北京")).toBeVisible();
    expect(screen.queryByText("上海")).not.toBeInTheDocument();

    await user.clear(screen.getByRole("textbox", { name: "搜索城市" }));
    await user.click(screen.getByRole("combobox", { name: "状态筛选" }));
    await user.click(screen.getByRole("option", { name: "已发布" }));
    expect(screen.getByText("北京")).toBeVisible();
    expect(screen.queryByText("上海")).not.toBeInTheDocument();

    await user.click(
      screen.getByRole("button", { name: "按城市名称升序排序" }),
    );
    expect(lastSort).toEqual([{ id: "name", direction: "asc" }]);
  });

  it("edits a selected city through the final dialog UI and validates required name", async () => {
    const user = userEvent.setup();
    let submitted:
      | { name: string; province: string; status: "draft" | "published" }
      | undefined;

    renderState(
      { kind: "ready", cities },
      {
        onSubmit: (value) => {
          submitted = value;
        },
        state: { kind: "ready", cities },
      },
    );

    await user.click(screen.getByRole("button", { name: "编辑 北京" }));
    expect(screen.getByRole("dialog", { name: "编辑城市" })).toBeVisible();
    const nameInput = screen.getByRole("textbox", { name: /城市名称/ });
    expect(nameInput).toHaveValue("北京");

    await user.clear(nameInput);
    await user.click(screen.getByRole("button", { name: "保存" }));
    expect(screen.getByRole("alert")).toHaveTextContent("请输入城市名称");

    await user.type(nameInput, "北京新名");
    await user.click(screen.getByRole("button", { name: "保存" }));
    expect(submitted).toEqual({
      name: "北京新名",
      province: "北京市",
      status: "published",
    });
  });

  it("keeps the default save local and makes the local-only outcome visible", async () => {
    const user = userEvent.setup();

    renderState({ kind: "ready", cities });
    await user.click(screen.getByRole("button", { name: "编辑 北京" }));
    const nameInput = screen.getByRole("textbox", { name: /城市名称/ });
    await user.clear(nameInput);
    await user.type(nameInput, "北京本地更新");
    await user.click(screen.getByRole("button", { name: "保存" }));

    expect(screen.getByText("北京本地更新")).toBeVisible();
    expect(
      screen.getByText("仅在此验证会话中本地更新，未保存到服务端。"),
    ).toBeVisible();
  });

  it("returns focus to the edit action when the dialog is cancelled", async () => {
    const user = userEvent.setup();

    renderState({ kind: "ready", cities });
    const editButton = screen.getByRole("button", { name: "编辑 北京" });
    editButton.focus();
    await user.click(editButton);
    await user.click(screen.getByRole("button", { name: "取消" }));

    expect(editButton).toHaveFocus();
  });

  it.each<CityManagementState>([
    { kind: "loading" },
    { kind: "empty" },
    { kind: "error", message: "城市数据暂时不可用" },
  ])("renders the %s state slot without stale city rows", (state) => {
    renderState(state);

    if (state.kind === "loading") {
      expect(screen.getByText("城市加载中")).toBeVisible();
    } else if (state.kind === "empty") {
      expect(screen.getByText("暂未找到城市")).toBeVisible();
    } else if (state.kind === "error") {
      expect(screen.getByRole("alert")).toHaveTextContent(state.message);
    }
    expect(screen.queryByText("北京")).not.toBeInTheDocument();
  });
});
