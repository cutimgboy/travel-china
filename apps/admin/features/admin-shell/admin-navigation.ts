export interface AdminNavigationItem {
  href?: string;
  label: string;
}

export interface AdminNavigationSection {
  items: readonly AdminNavigationItem[];
  label: string;
}

export const adminNavigationSections: readonly AdminNavigationSection[] = [
  {
    items: [{ href: "/admin/pois", label: "POI 数据中心" }],
    label: "内容管理",
  },
  {
    items: [
      { label: "城市管理" },
      { label: "酒店管理" },
      { label: "发布管理" },
    ],
    label: "后续区域",
  },
];
