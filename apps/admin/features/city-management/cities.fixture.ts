import type { ManagedCity } from "./city-management-screen";

export const managedCities: readonly ManagedCity[] = [
  { id: "beijing", name: "北京", province: "北京市", status: "published" },
  { id: "shanghai", name: "上海", province: "上海市", status: "draft" },
  { id: "chongqing", name: "重庆", province: "重庆市", status: "published" },
];
