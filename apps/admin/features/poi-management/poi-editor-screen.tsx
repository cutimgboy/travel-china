"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { Badge, Button, Card, CardContent, Select } from "@travel-china/ui";
import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import { FormProvider, useForm, useWatch } from "react-hook-form";

import type {
  PoiEditorOption,
  PoiStatusLogEntry,
  PoiStatusView,
} from "./poi-admin-model";
import {
  poiLocaleLabels,
  poiLocales,
  type PoiEditorDraft,
  type PoiLocale,
} from "./poi-editor-draft";
import { poiEditorDraftSchema } from "./poi-editor-schema";
import { DraftPreview } from "./draft-preview";
import { useDirtyNavigationBoundary } from "./dirty-navigation-boundary";
import {
  BasicFields,
  type BasicFieldsDictionaries,
} from "./sections/basic-fields";
import { FacilitiesPanel } from "./sections/facilities-panel";
import { MediaPanel } from "./sections/media-panel";
import { StatusLogPanel } from "./sections/status-log-panel";
import { TranslationsPanel } from "./sections/translations-panel";

export interface PoiEditorDictionaries extends BasicFieldsDictionaries {
  facilities: readonly PoiEditorOption[];
  mediaAssets?: readonly PoiEditorOption[];
}

export type PoiEditorSection =
  "basic" | "translations" | "media" | "facilities" | "status-log";

export interface PoiEditorScreenProps {
  categoryLocked: boolean;
  confirmNavigation?: (destination: string) => boolean;
  dictionaries: PoiEditorDictionaries;
  initialDraft: PoiEditorDraft;
  onDraftChange?: (draft: PoiEditorDraft) => void;
  onNavigate: (destination: string) => void;
  status: PoiStatusView;
  statusLog: readonly PoiStatusLogEntry[];
  version: number;
}

const sections: readonly { label: string; value: PoiEditorSection }[] = [
  { label: "基础信息", value: "basic" },
  { label: "多语言内容", value: "translations" },
  { label: "媒体", value: "media" },
  { label: "设施", value: "facilities" },
  { label: "状态日志", value: "status-log" },
];

export function toPoiEditorSection(
  fieldPath: string,
): PoiEditorSection | undefined {
  if (fieldPath === "facilityIds" || fieldPath.startsWith("facilityIds.")) {
    return "facilities";
  }
  if (fieldPath === "media" || fieldPath.startsWith("media.")) return "media";
  if (fieldPath === "translations" || fieldPath.startsWith("translations.")) {
    return "translations";
  }
  if (
    fieldPath === "cityId" ||
    fieldPath === "phone" ||
    fieldPath === "referencePrice" ||
    fieldPath === "sortOrder" ||
    fieldPath === "location" ||
    fieldPath.startsWith("location.") ||
    fieldPath === "openingPeriods" ||
    fieldPath.startsWith("openingPeriods.") ||
    fieldPath === "categoryDetails" ||
    fieldPath.startsWith("categoryDetails.")
  ) {
    return "basic";
  }
  return undefined;
}

function defaultConfirmation(destination: string): boolean {
  return window.confirm(`有未保存的更改，确定离开并前往 ${destination} 吗？`);
}

const narrowEditorQuery = "(max-width: 1199px)";

function subscribeToNarrowEditor(onStoreChange: () => void): () => void {
  if (typeof window.matchMedia !== "function") return () => undefined;
  const mediaQuery = window.matchMedia(narrowEditorQuery);
  mediaQuery.addEventListener("change", onStoreChange);
  return () => mediaQuery.removeEventListener("change", onStoreChange);
}

function getNarrowEditorSnapshot(): boolean {
  return (
    typeof window.matchMedia === "function" &&
    window.matchMedia(narrowEditorQuery).matches
  );
}

function useNarrowEditor(): boolean {
  return useSyncExternalStore(
    subscribeToNarrowEditor,
    getNarrowEditorSnapshot,
    () => false,
  );
}

export function PoiEditorScreen({
  categoryLocked,
  confirmNavigation = defaultConfirmation,
  dictionaries,
  initialDraft,
  onDraftChange,
  onNavigate,
  status,
  statusLog,
  version,
}: PoiEditorScreenProps) {
  const [activeSection, setActiveSection] = useState<PoiEditorSection>("basic");
  const [previewLocale, setPreviewLocale] = useState<PoiLocale>("en");
  const [previewOverride, setPreviewOverride] = useState<boolean>();
  const narrowEditor = useNarrowEditor();
  const previewVisible = previewOverride ?? !narrowEditor;
  const form = useForm<PoiEditorDraft>({
    defaultValues: initialDraft,
    mode: "onBlur",
    resolver: zodResolver(poiEditorDraftSchema),
  });
  const draft = useWatch({ control: form.control }) as PoiEditorDraft;
  const { isDirty } = form.formState;
  const authoritativeVersion = useRef(version);

  useEffect(() => {
    if (onDraftChange !== undefined) onDraftChange(draft);
  }, [draft, onDraftChange]);

  useEffect(() => {
    if (!isDirty) return;
    const handleBeforeUnload = (event: BeforeUnloadEvent) => {
      event.preventDefault();
      event.returnValue = true;
    };
    window.addEventListener("beforeunload", handleBeforeUnload);
    return () => window.removeEventListener("beforeunload", handleBeforeUnload);
  }, [isDirty]);

  useEffect(() => {
    if (authoritativeVersion.current === version) return;
    authoritativeVersion.current = version;
    form.reset(initialDraft);
  }, [form, initialDraft, version]);

  useDirtyNavigationBoundary({
    confirmNavigation,
    dirty: isDirty,
    onNavigate,
  });

  return (
    <FormProvider {...form}>
      <section aria-labelledby="poi-editor-heading" className="space-y-4">
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div>
            <a
              className="text-action-primary text-sm font-medium"
              href="/admin/pois"
            >
              返回 POI 列表
            </a>
            <h1
              className="mt-2 text-3xl font-semibold text-[var(--color-text)]"
              id="poi-editor-heading"
            >
              POI 编辑器
            </h1>
            <div className="mt-2 flex items-center gap-2 text-sm text-[var(--color-text-secondary)]">
              <Badge variant="warning">{status}</Badge>
              <span>版本 {version}</span>
              <span aria-live="polite">
                {isDirty ? "有未保存的更改" : "所有更改已保存"}
              </span>
            </div>
          </div>
          <div className="flex items-center gap-2">
            <Select
              aria-label="预览语言"
              onValueChange={(value) => setPreviewLocale(value as PoiLocale)}
              options={poiLocales.map((locale) => ({
                label: poiLocaleLabels[locale],
                value: locale,
              }))}
              placeholder="预览语言"
              value={previewLocale}
            />
            <Button
              aria-pressed={previewVisible}
              onClick={() => setPreviewOverride(!previewVisible)}
              type="button"
              variant="outline"
            >
              切换草稿预览
            </Button>
          </div>
        </div>

        <div
          className={`grid items-start gap-4 lg:grid-cols-[224px_minmax(0,1fr)] ${
            previewVisible
              ? "min-[1200px]:grid-cols-[224px_minmax(0,1fr)_384px]"
              : ""
          }`}
        >
          <Card className="lg:sticky lg:top-4">
            <CardContent className="p-2">
              <nav aria-label="POI 配置" className="grid gap-1">
                {sections.map((section) => (
                  <button
                    aria-current={
                      activeSection === section.value ? "page" : undefined
                    }
                    className={`rounded-[var(--radius-sm)] px-3 py-2 text-left text-sm font-medium ${
                      activeSection === section.value
                        ? "bg-[var(--color-action-primary-subtle)] text-[var(--color-action-primary)]"
                        : "text-[var(--color-text-secondary)] hover:bg-[var(--color-surface-subtle)]"
                    }`}
                    key={section.value}
                    onClick={() => setActiveSection(section.value)}
                    type="button"
                  >
                    {section.label}
                  </button>
                ))}
              </nav>
            </CardContent>
          </Card>

          <Card>
            <CardContent className="p-5">
              <form
                aria-label="POI 草稿表单"
                noValidate
                onSubmit={(event) => event.preventDefault()}
              >
                {activeSection === "basic" ? (
                  <BasicFields
                    authoritativeVersion={version}
                    categoryLocked={categoryLocked}
                    dictionaries={dictionaries}
                  />
                ) : null}
                {activeSection === "translations" ? (
                  <TranslationsPanel />
                ) : null}
                {activeSection === "media" ? (
                  <MediaPanel mediaAssets={dictionaries.mediaAssets ?? []} />
                ) : null}
                {activeSection === "facilities" ? (
                  <FacilitiesPanel facilities={dictionaries.facilities} />
                ) : null}
                {activeSection === "status-log" ? (
                  <StatusLogPanel
                    currentStatus={status}
                    entries={statusLog}
                    version={version}
                  />
                ) : null}
              </form>
            </CardContent>
          </Card>

          {previewVisible ? (
            <div className="min-w-0 min-[1200px]:sticky min-[1200px]:top-4">
              <DraftPreview draft={draft} locale={previewLocale} />
            </div>
          ) : null}
        </div>
      </section>
    </FormProvider>
  );
}
