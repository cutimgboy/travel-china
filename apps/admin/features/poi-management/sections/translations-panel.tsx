import {
  Field,
  Input,
  Tabs,
  TabsList,
  TabsPanel,
  TabsTrigger,
  Textarea,
} from "@travel-china/ui";
import { useState } from "react";
import { useFormContext, useWatch } from "react-hook-form";

import {
  poiLocaleLabels,
  poiLocales,
  toTranslationProgress,
  type PoiEditorDraft,
  type PoiLocale,
} from "../poi-editor-draft";

const multilineFields = [
  ["summary", "简介"],
  ["description", "详细描述"],
  ["address", "地址"],
  ["openingNotes", "营业时间说明"],
  ["bestTimeToVisit", "最佳游览时间"],
  ["tips", "游览提示"],
  ["freePolicy", "免费政策"],
  ["collectionHighlights", "馆藏与展览亮点"],
  ["seoDescription", "SEO 描述"],
] as const;

export function TranslationsPanel() {
  const [locale, setLocale] = useState<PoiLocale>("en");
  const { control, register } = useFormContext<PoiEditorDraft>();
  const draft = useWatch({ control }) as PoiEditorDraft;
  const progress = toTranslationProgress(draft);

  return (
    <section aria-labelledby="translations-heading" className="space-y-5">
      <div className="flex items-start justify-between gap-4">
        <div>
          <h2 className="text-xl font-semibold" id="translations-heading">
            多语言内容
          </h2>
          <p className="mt-1 text-sm text-[var(--color-text-secondary)]">
            草稿允许不完整；发布规则由服务端最终校验。
          </p>
        </div>
        <strong className="text-sm text-[var(--color-text-secondary)]">
          {progress.complete} / {progress.total} 已完成
        </strong>
      </div>

      <Tabs
        onValueChange={(value) => setLocale(value as PoiLocale)}
        value={locale}
      >
        <TabsList aria-label="翻译语言" className="flex flex-wrap">
          {poiLocales.map((item) => (
            <TabsTrigger key={item} value={item}>
              {poiLocaleLabels[item]}
            </TabsTrigger>
          ))}
        </TabsList>
        {poiLocales.map((panelLocale) => (
          <TabsPanel
            className="grid gap-4 pt-5"
            key={panelLocale}
            value={panelLocale}
          >
            <Field label="名称" required>
              <Input {...register(`translations.${panelLocale}.name`)} />
            </Field>
            {multilineFields.map(([field, label]) => (
              <Field
                key={field}
                label={label}
                required={
                  field === "summary" ||
                  field === "description" ||
                  field === "address" ||
                  field === "seoDescription"
                }
              >
                <Textarea
                  rows={field === "description" ? 6 : 3}
                  {...register(`translations.${panelLocale}.${field}`)}
                />
              </Field>
            ))}
            <Field label="SEO 标题" required>
              <Input {...register(`translations.${panelLocale}.seoTitle`)} />
            </Field>
          </TabsPanel>
        ))}
      </Tabs>
    </section>
  );
}
