import type { CitySummary } from "./city-list";

export const citySummaries: readonly CitySummary[] = [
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
  {
    id: "chongqing",
    slug: "chongqing",
    name: "重庆",
    province: "重庆市",
    summary: "沿着山城步道与两江夜色，遇见立体而鲜活的日常。",
    imageSrc: "/images/cities/chongqing.jpg",
    tag: "山城夜景",
  },
];
