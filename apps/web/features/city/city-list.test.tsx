import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { CityList } from "./city-list";

interface CitySummary {
  id: string;
  slug: string;
  name: string;
  province: string;
  summary: string;
  imageSrc: string;
  tag: string;
}

type CityListState =
  | { kind: "loading" }
  | { kind: "empty" }
  | { kind: "error"; message: string }
  | { kind: "ready"; cities: readonly CitySummary[] };

const cities: readonly CitySummary[] = [
  {
    id: "beijing",
    slug: "beijing",
    name: "北京",
    province: "北京市",
    summary: "在古都城墙与当代街区之间，探索层层展开的中国故事。",
    imageSrc: "/images/cities/beijing.jpg",
    tag: "历史文化",
  },
  {
    id: "shanghai",
    slug: "shanghai",
    name: "上海",
    province: "上海市",
    summary: "从外滩天际线到里弄日常，感受港口城市的节奏。",
    imageSrc: "/images/cities/shanghai.jpg",
    tag: "都市风情",
  },
];

function renderState(state: CityListState) {
  return render(<CityList state={state} />);
}

describe("CityList", () => {
  it("renders each ready city as a media card with a localized badge and real city link", () => {
    renderState({ kind: "ready", cities });

    expect(screen.getAllByRole("article")).toHaveLength(cities.length);
    expect(screen.getByText("历史文化")).toBeVisible();
    expect(screen.getByRole("link", { name: "探索北京" })).toHaveAttribute(
      "href",
      "/zh-CN/cities/beijing",
    );
  });

  it("exposes loading with aria-busy", () => {
    renderState({ kind: "loading" });

    expect(screen.getByRole("status")).toHaveAttribute("aria-busy", "true");
    expect(screen.getByText("城市加载中")).toBeVisible();
  });

  it("offers a clear heading and action when no cities are available", () => {
    renderState({ kind: "empty" });

    expect(screen.getByRole("heading", { name: "暂未找到城市" })).toBeVisible();
    expect(screen.getByRole("link", { name: "查看旅行灵感" })).toHaveAttribute(
      "href",
      "/",
    );
  });

  it("announces an error and provides a server-safe GET retry action", () => {
    renderState({ kind: "error", message: "城市内容暂时不可用" });

    expect(screen.getByRole("alert")).toHaveTextContent("城市内容暂时不可用");
    const retry = screen.getByRole("button", { name: "重试" });
    expect(retry).toBeVisible();
    expect(retry.closest("form")).toHaveAttribute("action", "/zh-CN/cities");
    expect(retry.closest("form")).toHaveAttribute("method", "get");
  });

  it("preloads the deterministic first city without an explicit loading mode while leaving later cards lazy", () => {
    renderState({ kind: "ready", cities });

    const firstImage = screen.getByAltText("北京北京市城市风景");
    expect(firstImage).toHaveAttribute("width", "1600");
    expect(firstImage).toHaveAttribute("height", "1200");
    expect(firstImage).toHaveAttribute(
      "sizes",
      "(min-width: 1280px) 33vw, (min-width: 768px) 50vw, 100vw",
    );
    expect(firstImage).not.toHaveAttribute("loading");
    expect(firstImage.getAttribute("src")).toContain("/_next/image?url=");
    expect(
      document.head.querySelector('link[rel="preload"][as="image"]'),
    ).toBeInTheDocument();
    expect(screen.getByAltText("上海上海市城市风景")).toHaveAttribute(
      "loading",
      "lazy",
    );
  });
});
