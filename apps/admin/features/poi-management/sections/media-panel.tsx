import { Button, Field, Input, Select } from "@travel-china/ui";
import { useState } from "react";
import { useFormContext, useWatch } from "react-hook-form";

import type { PoiEditorOption } from "../poi-admin-model";
import {
  poiLocaleLabels,
  poiLocales,
  type PoiEditorDraft,
  type PoiLocale,
  type PoiMediaDraft,
} from "../poi-editor-draft";

function emptyAltText(): PoiMediaDraft["altTextByLocale"] {
  return Object.fromEntries(poiLocales.map((locale) => [locale, ""])) as Record<
    PoiLocale,
    string
  >;
}

export function MediaPanel({
  mediaAssets,
}: {
  mediaAssets: readonly PoiEditorOption[];
}) {
  const [altLocale, setAltLocale] = useState<PoiLocale>("zh");
  const [selectedAssetId, setSelectedAssetId] = useState("");
  const { control, register, setValue } = useFormContext<PoiEditorDraft>();
  const media = useWatch({ control, name: "media" });

  const replaceMedia = (next: readonly PoiMediaDraft[]) => {
    setValue(
      "media",
      next.map((item, sortOrder) => ({
        ...item,
        purpose: sortOrder === 0 ? "cover" : "gallery",
        sortOrder,
      })),
      { shouldDirty: true, shouldValidate: true },
    );
  };

  const move = (index: number, offset: number) => {
    const target = index + offset;
    if (target < 0 || target >= media.length) return;
    const next = [...media];
    const [item] = next.splice(index, 1);
    if (item === undefined) return;
    next.splice(target, 0, item);
    replaceMedia(next);
  };

  return (
    <section aria-labelledby="media-heading" className="space-y-5">
      <div>
        <h2 className="text-xl font-semibold" id="media-heading">
          媒体
        </h2>
        <p className="mt-1 text-sm text-[var(--color-text-secondary)]">
          仅维护媒体库中已有资源的关系、顺序和替代文本。
        </p>
      </div>

      <div className="grid gap-3 sm:grid-cols-[1fr_auto]">
        <Select
          aria-label="已有媒体资源"
          onValueChange={setSelectedAssetId}
          options={mediaAssets.filter(
            (asset) => !media.some((item) => item.mediaAssetId === asset.value),
          )}
          placeholder="选择已有媒体"
          value={selectedAssetId}
        />
        <Button
          disabled={selectedAssetId === ""}
          onClick={() => {
            replaceMedia([
              ...media,
              {
                altTextByLocale: emptyAltText(),
                mediaAssetId: selectedAssetId,
                purpose: media.length === 0 ? "cover" : "gallery",
                sortOrder: media.length,
              },
            ]);
            setSelectedAssetId("");
          }}
          type="button"
          variant="outline"
        >
          关联已有媒体
        </Button>
      </div>

      <Field label="替代文本语言">
        <Select
          aria-label="替代文本语言"
          onValueChange={(value) => setAltLocale(value as PoiLocale)}
          options={poiLocales.map((locale) => ({
            label: poiLocaleLabels[locale],
            value: locale,
          }))}
          placeholder="选择语言"
          value={altLocale}
        />
      </Field>

      <ol className="space-y-3">
        {media.map((item, index) => (
          <li
            className="rounded-[var(--radius-md)] border border-[var(--color-border)] p-4"
            data-testid="media-relation"
            key={item.mediaAssetId}
          >
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <strong>{item.mediaAssetId}</strong>
                <p className="text-xs text-[var(--color-text-secondary)]">
                  {index === 0 ? "封面" : "图库"} · 顺序 {index + 1}
                </p>
              </div>
              <div className="flex gap-1">
                <Button
                  aria-label={`上移 ${item.mediaAssetId}`}
                  disabled={index === 0}
                  onClick={() => move(index, -1)}
                  size="sm"
                  type="button"
                  variant="ghost"
                >
                  上移
                </Button>
                <Button
                  aria-label={`下移 ${item.mediaAssetId}`}
                  disabled={index === media.length - 1}
                  onClick={() => move(index, 1)}
                  size="sm"
                  type="button"
                  variant="ghost"
                >
                  下移
                </Button>
                <Button
                  aria-label={`移除 ${item.mediaAssetId}`}
                  onClick={() =>
                    replaceMedia(media.filter((_, at) => at !== index))
                  }
                  size="sm"
                  type="button"
                  variant="ghost"
                >
                  移除
                </Button>
              </div>
            </div>
            <Field
              className="mt-3"
              label={`${poiLocaleLabels[altLocale]}替代文本`}
            >
              <Input
                {...register(`media.${index}.altTextByLocale.${altLocale}`)}
              />
            </Field>
          </li>
        ))}
      </ol>
    </section>
  );
}
