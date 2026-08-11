"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import {
  Badge,
  Button,
  Card,
  CardContent,
  Dialog,
  Select,
} from "@travel-china/ui";
import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import { FormProvider, useForm, useWatch } from "react-hook-form";

import type { AdminSessionState } from "../../lib/admin-session";
import {
  isPoiAdminFailure,
  type PoiAdminFailure,
  type PoiAdminGateway,
  type PoiEditorRecord,
} from "./poi-admin-gateway";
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
  confirmReload?: () => boolean;
  createIdempotencyKey?: () => string;
  dictionaries: PoiEditorDictionaries;
  gateway: Pick<PoiAdminGateway, "offline" | "publish" | "saveDraft">;
  initialDraft: PoiEditorDraft;
  onDraftChange?: (draft: PoiEditorDraft) => void;
  onNavigate: (destination: string) => void;
  onReload: () => void;
  poiId: string;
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

function defaultReloadConfirmation(): boolean {
  return window.confirm("重新加载将丢失当前未保存的本地草稿，确定继续吗？");
}

function defaultIdempotencyKey(): string {
  const generated = globalThis.crypto?.randomUUID?.();
  return (
    generated ?? `poi-${Date.now()}-${Math.random().toString(36).slice(2)}`
  );
}

function nonEmptyIdempotencyKey(createKey: () => string): string {
  const key = createKey().trim();
  return key.length > 0 ? key : defaultIdempotencyKey();
}

function isDraftObject(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

function draftValuesEqual(left: unknown, right: unknown): boolean {
  if (Object.is(left, right)) return true;
  if (Array.isArray(left) || Array.isArray(right)) {
    return (
      Array.isArray(left) &&
      Array.isArray(right) &&
      left.length === right.length &&
      left.every((value, index) => draftValuesEqual(value, right[index]))
    );
  }
  if (!isDraftObject(left) || !isDraftObject(right)) return false;
  const leftKeys = Object.keys(left);
  const rightKeys = Object.keys(right);
  return (
    leftKeys.length === rightKeys.length &&
    leftKeys.every(
      (key) =>
        Object.hasOwn(right, key) && draftValuesEqual(left[key], right[key]),
    )
  );
}

function copyDraftValue<T>(value: T): T {
  return value === undefined ? value : structuredClone(value);
}

function mergePostSubmitChanges(
  serverValue: unknown,
  submittedValue: unknown,
  latestValue: unknown,
): unknown {
  if (draftValuesEqual(latestValue, submittedValue)) {
    return copyDraftValue(serverValue);
  }
  if (
    isDraftObject(serverValue) &&
    isDraftObject(submittedValue) &&
    isDraftObject(latestValue)
  ) {
    const keys = new Set([
      ...Object.keys(serverValue),
      ...Object.keys(latestValue),
    ]);
    return Object.fromEntries(
      [...keys].map((key) => [
        key,
        mergePostSubmitChanges(
          serverValue[key],
          submittedValue[key],
          latestValue[key],
        ),
      ]),
    );
  }
  return copyDraftValue(latestValue);
}

function mergeReturnedDraft(
  returnedDraft: PoiEditorDraft,
  submittedDraft: PoiEditorDraft,
  latestDraft: PoiEditorDraft,
): PoiEditorDraft {
  return mergePostSubmitChanges(
    returnedDraft,
    submittedDraft,
    latestDraft,
  ) as PoiEditorDraft;
}

function fieldErrorMessage(field: string, code: string): string {
  const knownMessages: Record<string, string> = {
    "categoryDetails.cuisineId": "请选择菜系",
    facilityIds: "请选择设施",
    "location.latitude": "请补充有效纬度",
    "media.0.altText": "请补充媒体替代文本",
    "translations.zh.name": "请补充简体中文名称",
  };
  return knownMessages[field] ?? `${field}：${code}`;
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
  confirmReload = defaultReloadConfirmation,
  createIdempotencyKey = defaultIdempotencyKey,
  dictionaries,
  gateway,
  initialDraft,
  onDraftChange,
  onNavigate,
  onReload,
  poiId,
  status,
  statusLog,
  version,
}: PoiEditorScreenProps) {
  const [activeSection, setActiveSection] = useState<PoiEditorSection>("basic");
  const [actionFailure, setActionFailure] = useState<PoiAdminFailure>();
  const [confirmation, setConfirmation] = useState<"offline" | "publish">();
  const [currentStatus, setCurrentStatus] = useState(status);
  const [currentVersion, setCurrentVersion] = useState(version);
  const [previewLocale, setPreviewLocale] = useState<PoiLocale>("en");
  const [previewOverride, setPreviewOverride] = useState<boolean>();
  const [saveMayBePartial, setSaveMayBePartial] = useState(false);
  const [session, setSession] = useState<AdminSessionState>({ kind: "ready" });
  const [submitting, setSubmitting] = useState<
    "offline" | "publish" | "save" | undefined
  >();
  const submissionInFlight = useRef(false);
  const narrowEditor = useNarrowEditor();
  const previewVisible = previewOverride ?? !narrowEditor;
  const form = useForm<PoiEditorDraft>({
    defaultValues: initialDraft,
    mode: "onBlur",
    resolver: zodResolver(poiEditorDraftSchema),
  });
  const draft = useWatch({ control: form.control }) as PoiEditorDraft;
  const { isDirty } = form.formState;
  const routeIdentity = JSON.stringify([poiId, version]);
  const routeGeneration = useRef(0);
  const synchronizedRouteIdentity = useRef(routeIdentity);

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

  useEffect(
    () => () => {
      routeGeneration.current += 1;
    },
    [routeIdentity],
  );

  useEffect(() => {
    if (synchronizedRouteIdentity.current === routeIdentity) return;
    synchronizedRouteIdentity.current = routeIdentity;
    submissionInFlight.current = false;
    setCurrentStatus(status);
    setCurrentVersion(version);
    setActionFailure(undefined);
    setConfirmation(undefined);
    setSaveMayBePartial(false);
    setSession({ kind: "ready" });
    setSubmitting(undefined);
    form.reset(initialDraft);
  }, [form, initialDraft, routeIdentity, status, version]);

  useDirtyNavigationBoundary({
    confirmNavigation,
    dirty: isDirty,
    onNavigate,
  });

  const poiName = draft.translations.zh.name.trim() || "未命名 POI";

  function applyRecord(
    record: PoiEditorRecord,
    submittedDraft: PoiEditorDraft,
  ): void {
    const mergedDraft = mergeReturnedDraft(
      record.draft,
      submittedDraft,
      form.getValues(),
    );
    setCurrentStatus(record.status);
    setCurrentVersion(record.version);
    setActionFailure(undefined);
    setSaveMayBePartial(false);
    setSession({ kind: "ready" });
    setConfirmation(undefined);
    form.reset(record.draft);
    for (const key of Object.keys(mergedDraft) as (keyof PoiEditorDraft)[]) {
      if (!draftValuesEqual(mergedDraft[key], record.draft[key])) {
        form.setValue(key, mergedDraft[key], { shouldDirty: true });
      }
    }
  }

  async function runAction(action: "offline" | "publish" | "save") {
    if (submissionInFlight.current) return;
    const actionGeneration = routeGeneration.current;
    const submittedDraft = structuredClone(form.getValues());
    submissionInFlight.current = true;
    setSubmitting(action);
    if (session.kind === "ready") {
      setActionFailure(undefined);
      setSaveMayBePartial(false);
    }
    try {
      const idempotencyKey = nonEmptyIdempotencyKey(createIdempotencyKey);
      const record =
        action === "save"
          ? await gateway.saveDraft({
              draft: submittedDraft,
              idempotencyKey,
              poiId,
              version: currentVersion,
            })
          : await gateway[action]({
              idempotencyKey,
              poiId,
              version: currentVersion,
            });
      if (actionGeneration !== routeGeneration.current) return;
      applyRecord(record, submittedDraft);
    } catch (error) {
      if (actionGeneration !== routeGeneration.current) return;
      const failure: PoiAdminFailure = isPoiAdminFailure(error)
        ? error
        : { kind: "service", requestId: "unknown", retryable: false };
      setConfirmation(undefined);
      if (
        session.kind === "ready" ||
        failure.kind === "unauthorized" ||
        failure.kind === "forbidden"
      ) {
        setActionFailure(failure);
        setSaveMayBePartial(action === "save");
      }
      if (failure.kind === "unauthorized" || failure.kind === "forbidden") {
        setSession({ kind: failure.kind });
      }
    } finally {
      if (actionGeneration !== routeGeneration.current) return;
      submissionInFlight.current = false;
      setSubmitting(undefined);
    }
  }

  function navigateAfterDirtyConfirmation(destination: string): void {
    if (isDirty && !confirmNavigation(destination)) return;
    onNavigate(destination);
  }

  function reloadAfterConfirmation(): void {
    if (confirmReload()) onReload();
  }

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
              <Badge variant="warning">{currentStatus}</Badge>
              <span>版本 {currentVersion}</span>
              <span aria-live="polite">
                {isDirty ? "有未保存的更改" : "所有更改已保存"}
              </span>
            </div>
          </div>
          <div className="flex flex-wrap items-center justify-end gap-2">
            <Button
              disabled={submitting !== undefined}
              loading={submitting === "save"}
              onClick={() => void runAction("save")}
              type="button"
              variant="secondary"
            >
              保存草稿
            </Button>
            <Button
              disabled={submitting !== undefined}
              onClick={() =>
                setConfirmation(
                  currentStatus === "online" ? "offline" : "publish",
                )
              }
              type="button"
              variant={currentStatus === "online" ? "outline" : "primary"}
            >
              {currentStatus === "online" ? "下线" : "发布"}
            </Button>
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

        {session.kind === "unauthorized" ? (
          <div
            className="rounded-[var(--radius-md)] border border-[var(--color-border)] bg-[var(--color-surface)] p-4"
            role="alert"
          >
            <strong>管理员会话已失效</strong>
            <p className="mt-1 text-sm text-[var(--color-text-secondary)]">
              请通过正式管理员入口重新认证后再试。请求 ID：
              {actionFailure?.requestId}
            </p>
            <Button
              className="mt-3"
              onClick={() => navigateAfterDirtyConfirmation("/admin")}
              size="sm"
              type="button"
              variant="secondary"
            >
              返回管理后台入口
            </Button>
          </div>
        ) : null}
        {session.kind === "forbidden" ? (
          <div
            className="rounded-[var(--radius-md)] border border-[var(--color-border)] bg-[var(--color-surface)] p-4"
            role="alert"
          >
            <strong>当前管理员无权执行此操作</strong>
            <p className="mt-1 text-sm text-[var(--color-text-secondary)]">
              请联系系统管理员申请权限。请求 ID：{actionFailure?.requestId}
            </p>
            <Button
              className="mt-3"
              onClick={() => navigateAfterDirtyConfirmation("/admin/pois")}
              size="sm"
              type="button"
              variant="secondary"
            >
              返回 POI 列表
            </Button>
          </div>
        ) : null}
        {actionFailure?.kind === "notFound" ? (
          <p role="alert">
            POI 不存在或已被删除。请求 ID：{actionFailure.requestId}
          </p>
        ) : null}
        {actionFailure?.kind === "service" ? (
          <p role="alert">
            {actionFailure.retryable
              ? "服务暂时不可用，请稍后重试"
              : "操作未完成，请联系支持人员"}
            。请求 ID：{actionFailure.requestId}
          </p>
        ) : null}
        {actionFailure?.kind === "validation" ? (
          <div className="space-y-2" role="alert">
            <strong>请修正以下字段后重试</strong>
            <ul className="space-y-1">
              {actionFailure.fieldErrors.map((fieldError, index) => {
                const section = toPoiEditorSection(fieldError.field);
                const message = fieldErrorMessage(
                  fieldError.field,
                  fieldError.code,
                );
                return (
                  <li key={`${fieldError.field}-${fieldError.code}-${index}`}>
                    {section === undefined ? (
                      <span>
                        {message}（{fieldError.field}）
                      </span>
                    ) : (
                      <button
                        className="text-left text-[var(--color-action-primary)] underline"
                        onClick={() => setActiveSection(section)}
                        type="button"
                      >
                        {message}（{fieldError.field}）
                      </button>
                    )}
                  </li>
                );
              })}
            </ul>
            <small>请求 ID：{actionFailure.requestId}</small>
          </div>
        ) : null}
        {saveMayBePartial &&
        actionFailure !== undefined &&
        submitting === undefined ? (
          <div className="rounded-[var(--radius-md)] border border-[var(--color-border)] bg-[var(--color-surface-subtle)] p-4">
            <p>
              保存包含多个服务端步骤，服务器可能已经保存了较早的部分内容；当前本地草稿仍被保留。
            </p>
            <Button
              className="mt-3"
              onClick={reloadAfterConfirmation}
              size="sm"
              type="button"
              variant="outline"
            >
              重新加载服务端内容
            </Button>
          </div>
        ) : null}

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
                    currentStatus={currentStatus}
                    entries={statusLog}
                    version={currentVersion}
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

        <Dialog
          closeLabel="关闭"
          description="服务端内容不会自动与本地草稿合并。"
          footer={
            <div className="flex justify-end gap-2">
              <Button
                onClick={() => setActionFailure(undefined)}
                size="sm"
                type="button"
                variant="secondary"
              >
                继续编辑
              </Button>
              <Button
                onClick={reloadAfterConfirmation}
                size="sm"
                type="button"
                variant="outline"
              >
                重新加载服务端内容
              </Button>
            </div>
          }
          onOpenChange={(open) => {
            if (!open) setActionFailure(undefined);
          }}
          open={actionFailure?.kind === "conflict"}
          title="内容版本已变化"
        >
          <p>
            其他管理员已更新此
            POI。当前本地草稿已保留，请重新加载后人工处理差异。
          </p>
        </Dialog>

        <Dialog
          closeLabel="关闭"
          description="操作将由服务端校验当前版本。"
          footer={
            <div className="flex justify-end gap-2">
              <Button
                disabled={submitting !== undefined}
                onClick={() => setConfirmation(undefined)}
                size="sm"
                type="button"
                variant="secondary"
              >
                取消
              </Button>
              <Button
                disabled={submitting !== undefined}
                loading={submitting === confirmation}
                onClick={() => {
                  if (confirmation !== undefined) void runAction(confirmation);
                }}
                size="sm"
                type="button"
                variant={confirmation === "offline" ? "destructive" : "primary"}
              >
                确认{confirmation === "offline" ? "下线" : "发布"}
              </Button>
            </div>
          }
          onOpenChange={(open) => {
            if (!open && submitting === undefined) setConfirmation(undefined);
          }}
          open={confirmation !== undefined}
          title={confirmation === "offline" ? "下线 POI" : "发布 POI"}
        >
          <p>
            确认{confirmation === "offline" ? "下线" : "发布"}“{poiName}”吗？
          </p>
        </Dialog>
      </section>
    </FormProvider>
  );
}
