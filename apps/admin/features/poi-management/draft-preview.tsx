import { Badge, Card, CardContent, CardHeader } from "@travel-china/ui";

import type { PoiEditorDraft, PoiLocale } from "./poi-editor-draft";

export interface PoiPreviewModel {
  address: string;
  badge: string;
  category: PoiEditorDraft["categoryDetails"]["category"];
  description: string;
  locale: PoiLocale;
  name: string;
  referencePrice: string;
  summary: string;
}

const draftBadgeByLocale: Partial<Record<PoiLocale, string>> = {
  zh: "草稿预览",
  "zh-TW": "草稿預覽",
};

export function toPoiPreviewModel(
  draft: PoiEditorDraft,
  locale: PoiLocale,
): PoiPreviewModel {
  const translation = draft.translations[locale];
  return {
    address: translation.address,
    badge: draftBadgeByLocale[locale] ?? "Draft preview",
    category: draft.categoryDetails.category,
    description: translation.description,
    locale,
    name: translation.name,
    referencePrice: draft.referencePrice,
    summary: translation.summary,
  };
}

export interface DraftPreviewProps {
  draft: PoiEditorDraft;
  locale: PoiLocale;
}

export function DraftPreview({ draft, locale }: DraftPreviewProps) {
  const preview = toPoiPreviewModel(draft, locale);

  return (
    <aside aria-label="草稿预览">
      <Card className="overflow-hidden">
        <div className="flex aspect-[16/9] items-center justify-center bg-[var(--color-surface-subtle)] text-sm text-[var(--color-text-secondary)]">
          {draft.media[0]?.mediaAssetId ?? "尚未关联媒体"}
        </div>
        <CardHeader className="space-y-3">
          <div className="flex items-center justify-between gap-3">
            <Badge variant="warning">{preview.badge}</Badge>
            <span className="text-xs text-[var(--color-text-secondary)] uppercase">
              {preview.locale}
            </span>
          </div>
          <div>
            <h2 className="text-xl font-semibold text-[var(--color-text)]">
              {preview.name || "未填写名称"}
            </h2>
            <p className="mt-1 text-sm text-[var(--color-text-secondary)]">
              {preview.summary || "未填写简介"}
            </p>
          </div>
        </CardHeader>
        <CardContent className="space-y-3 text-sm">
          <p>{preview.description || "未填写描述"}</p>
          <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-2">
            <dt className="text-[var(--color-text-secondary)]">地址</dt>
            <dd>{preview.address || "未填写"}</dd>
            <dt className="text-[var(--color-text-secondary)]">参考价格</dt>
            <dd>{preview.referencePrice || "未填写"}</dd>
          </dl>
        </CardContent>
      </Card>
    </aside>
  );
}
