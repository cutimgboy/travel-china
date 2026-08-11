import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import {
  createEmptyPoiEditorDraft,
  poiLocales,
  toPoiEditorDraft,
  toTranslationProgress,
} from "./poi-editor-draft";
import { poiEditorDraftSchema } from "./poi-editor-schema";
import { DraftPreview, toPoiPreviewModel } from "./draft-preview";

describe("POI editor draft and preview", () => {
  it("initializes every supported locale and preserves numeric input strings losslessly", () => {
    const draft = toPoiEditorDraft({
      ...createEmptyPoiEditorDraft("attraction"),
      categoryDetails: {
        category: "attraction",
        recommendedDurationMinutes: "00090",
        typeId: "attraction-palace",
      },
      location: { latitude: "039.900000", longitude: "116.400000" },
      referencePrice: "00012.3400",
      sortOrder: "0012",
      translations: {
        zh: {
          address: "北京市东城区",
          description: "当前表单中的完整介绍",
          name: "故宫博物院",
          summary: "明清皇家宫殿",
        },
      },
    });

    expect(Object.keys(draft.translations)).toEqual(poiLocales);
    expect(draft.referencePrice).toBe("00012.3400");
    expect(draft.sortOrder).toBe("0012");
    expect(draft.location.latitude).toBe("039.900000");
    expect(draft.categoryDetails.category).toBe("attraction");
    if (draft.categoryDetails.category === "attraction") {
      expect(draft.categoryDetails.recommendedDurationMinutes).toBe("00090");
    }
  });

  it("counts a translation complete only when content and required SEO fields are present", () => {
    const draft = createEmptyPoiEditorDraft("museum");
    draft.translations.zh.name = "故宫博物院";
    draft.translations.zh.summary = "明清皇家宫殿";
    draft.translations.zh.description = "当前表单中的完整介绍";
    draft.translations.zh.address = "北京市东城区";
    draft.translations.en.name = "Optional fields do not make this complete";
    draft.translations.en.seoTitle = "Forbidden City";

    expect(toTranslationProgress(draft)).toEqual({ complete: 0, total: 13 });

    draft.translations.zh.seoTitle = "故宫博物院旅行指南";
    draft.translations.zh.seoDescription = "了解故宫博物院的开放信息与游览建议";
    expect(toTranslationProgress(draft)).toEqual({ complete: 1, total: 13 });
  });

  it("projects only the requested local draft locale and marks it as an unpublished preview", () => {
    const draft = createEmptyPoiEditorDraft("museum");
    draft.translations.en.name = "Published-looking English name";
    draft.translations.zh.name = "尚未保存的中文名称";
    draft.translations.zh.summary = "只来自当前表单";

    const preview = toPoiPreviewModel(draft, "zh");

    expect(preview.badge).toBe("草稿预览");
    expect(preview.name).toBe("尚未保存的中文名称");
    expect(preview.summary).toBe("只来自当前表单");
    expect(preview).not.toHaveProperty("published");
    render(<DraftPreview draft={draft} locale="zh" />);
    expect(
      screen.getByRole("complementary", { name: "草稿预览" }),
    ).toHaveTextContent("尚未保存的中文名称");
  });

  it("does not fall back to another locale when the requested draft translation is empty", () => {
    const draft = createEmptyPoiEditorDraft("experience");
    draft.translations.en.name = "English local draft";

    expect(toPoiPreviewModel(draft, "zh").name).toBe("");
  });

  it("permits incomplete drafts while hinting on malformed non-empty values", () => {
    const incomplete = createEmptyPoiEditorDraft("embassy");
    expect(poiEditorDraftSchema.safeParse(incomplete).success).toBe(true);

    const malformed = {
      ...incomplete,
      categoryDetails: {
        ...incomplete.categoryDetails,
        phone: "not a phone ☃",
      },
      location: { latitude: "91", longitude: "-181" },
      referencePrice: "12.3.4",
      sortOrder: "-1",
    };
    const result = poiEditorDraftSchema.safeParse(malformed);

    expect(result.success).toBe(false);
    if (!result.success) {
      expect(result.error.issues.map((issue) => issue.path.join("."))).toEqual(
        expect.arrayContaining([
          "categoryDetails.phone",
          "location.latitude",
          "location.longitude",
          "referencePrice",
          "sortOrder",
        ]),
      );
    }
  });
});
