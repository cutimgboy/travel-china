"use client";

import {
  Badge,
  Button,
  DataTable,
  Dialog,
  Input,
  Select,
  Tabs,
  TabsList,
  TabsPanel,
  TabsTrigger,
  type DataTableColumn,
} from "@travel-china/ui";
import { useCallback, useMemo, useRef, useState } from "react";

import type { AdminSessionState } from "../../lib/admin-session";
import {
  isPoiAdminFailure,
  type PoiAdminFailure,
  type VersionedPoiAction,
} from "./poi-admin-gateway";
import type {
  PoiCategoryView,
  PoiListCapabilities,
  PoiListItem,
  PoiListOverview,
  PoiListPage,
  PoiListQuery,
  PoiStatusView,
} from "./poi-admin-model";
import { withPoiListPatch, type PoiListPatch } from "./poi-list-query";

export type PoiListScreenState =
  | { kind: "loading" }
  | { kind: "empty"; overview?: PoiListOverview }
  | { kind: "error"; message: string }
  | { kind: "unauthorized" }
  | { kind: "forbidden" }
  | { kind: "ready"; page: PoiListPage };

type FailedAdminSessionState = Exclude<AdminSessionState, { kind: "ready" }>;

export interface PoiListScreenProps {
  capabilities: PoiListCapabilities;
  createIdempotencyKey?: () => string;
  onCreate?: () => void;
  onDeleteConfirm: (
    poi: PoiListItem,
    command: VersionedPoiAction,
  ) => Promise<void> | void;
  onOfflineConfirm: (
    poi: PoiListItem,
    command: VersionedPoiAction,
  ) => Promise<void> | void;
  onPoiNavigate: (poi: PoiListItem) => void;
  onPublishConfirm: (
    poi: PoiListItem,
    command: VersionedPoiAction,
  ) => Promise<void> | void;
  onQueryChange: (query: PoiListQuery) => void;
  onSessionAction?: (session: FailedAdminSessionState) => void;
  query: PoiListQuery;
  state: PoiListScreenState;
}

const categoryLabels: Record<PoiCategoryView, string> = {
  attraction: "景点",
  restaurant: "餐厅",
  museum: "博物馆",
  shopping: "商城",
  experience: "体验",
  embassy: "大使馆",
};

const statusBadge: Record<
  PoiStatusView,
  { label: string; variant: "warning" | "success" | "neutral" }
> = {
  draft: { label: "草稿", variant: "warning" },
  online: { label: "已上线", variant: "success" },
  offline: { label: "已下线", variant: "neutral" },
};

const overviewCards = [
  ["全部 POI", "all"],
  ["草稿", "draft"],
  ["已上线", "online"],
  ["已下线", "offline"],
  ["待补翻译", "translationMissing"],
] as const;

const unsupportedFilterMessage = "当前服务尚不支持此筛选条件。";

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

function listData(state: PoiListScreenState): readonly PoiListItem[] {
  return state.kind === "ready" ? state.page.items : [];
}

function availableOverview(
  state: PoiListScreenState,
  supported: boolean,
): PoiListOverview | undefined {
  if (!supported) return undefined;
  if (state.kind === "ready") return state.page.overview;
  if (state.kind === "empty") return state.overview;
  return undefined;
}

export function PoiListScreen({
  capabilities,
  createIdempotencyKey = defaultIdempotencyKey,
  onCreate,
  onDeleteConfirm,
  onOfflineConfirm,
  onPoiNavigate,
  onPublishConfirm,
  onQueryChange,
  onSessionAction,
  query,
  state,
}: PoiListScreenProps) {
  const [deleteFailure, setDeleteFailure] = useState<PoiAdminFailure>();
  const [deleteCandidate, setDeleteCandidate] = useState<PoiListItem>();
  const [deleteSubmitting, setDeleteSubmitting] = useState(false);
  const [failedSession, setFailedSession] = useState<FailedAdminSessionState>();
  const [actionCandidate, setActionCandidate] = useState<{
    action: "offline" | "publish";
    poi: PoiListItem;
  }>();
  const [actionFailure, setActionFailure] = useState<PoiAdminFailure>();
  const [actionSubmitting, setActionSubmitting] = useState(false);
  const deleteInFlight = useRef(false);
  const actionInFlight = useRef(false);
  const changeQuery = useCallback(
    (patch: PoiListPatch) => {
      onQueryChange(withPoiListPatch(query, patch));
    },
    [onQueryChange, query],
  );
  const columns = useMemo<readonly DataTableColumn<PoiListItem>[]>(
    () => [
      {
        accessor: (poi) => poi.name,
        header: "名称",
        id: "name",
      },
      {
        cell: ({ row }) => categoryLabels[row.category],
        header: "类型",
        id: "category",
      },
      {
        accessor: (poi) => poi.cityId,
        header: "城市",
        id: "cityId",
      },
      {
        cell: ({ row }) => {
          const status = statusBadge[row.status];
          return <Badge variant={status.variant}>{status.label}</Badge>;
        },
        header: "状态",
        id: "status",
      },
      {
        accessor: (poi) => poi.updatedAt,
        header: "最近更新",
        id: "updatedAt",
      },
      {
        align: "end",
        cell: ({ row }) => (
          <span className="flex justify-end gap-1">
            <Button
              aria-label={`编辑 ${row.name}`}
              onClick={() => onPoiNavigate(row)}
              size="sm"
              type="button"
              variant="ghost"
            >
              编辑
            </Button>
            <Button
              aria-label={`${row.status === "online" ? "下线" : "发布"} ${row.name}`}
              onClick={() =>
                setActionCandidate({
                  action: row.status === "online" ? "offline" : "publish",
                  poi: row,
                })
              }
              size="sm"
              type="button"
              variant="ghost"
            >
              {row.status === "online" ? "下线" : "发布"}
            </Button>
            <Button
              aria-label={`删除 ${row.name}`}
              onClick={() => setDeleteCandidate(row)}
              size="sm"
              type="button"
              variant="ghost"
            >
              删除
            </Button>
          </span>
        ),
        header: "操作",
        id: "actions",
      },
    ],
    [onPoiNavigate],
  );
  const page = state.kind === "ready" ? state.page : undefined;
  const nextCursor = page?.nextCursor;
  const overview = availableOverview(state, capabilities.overview);
  const disabledDescriptionId = "poi-list-unsupported-filter";
  const errorContent =
    state.kind === "error" ? <p role="alert">{state.message}</p> : undefined;
  const visibleSession: FailedAdminSessionState | undefined =
    state.kind === "unauthorized" || state.kind === "forbidden"
      ? { kind: state.kind }
      : failedSession;

  async function confirmDelete(): Promise<void> {
    if (deleteCandidate === undefined || deleteInFlight.current) return;
    deleteInFlight.current = true;
    setDeleteSubmitting(true);
    setDeleteFailure(undefined);
    setFailedSession(undefined);
    try {
      await onDeleteConfirm(deleteCandidate, {
        idempotencyKey: nonEmptyIdempotencyKey(createIdempotencyKey),
        poiId: deleteCandidate.id,
        version: deleteCandidate.version,
      });
      setDeleteCandidate(undefined);
    } catch (error) {
      const failure: PoiAdminFailure = isPoiAdminFailure(error)
        ? error
        : { kind: "service", requestId: "unknown", retryable: false };
      setDeleteCandidate(undefined);
      setDeleteFailure(failure);
      if (failure.kind === "unauthorized" || failure.kind === "forbidden") {
        setFailedSession({ kind: failure.kind });
      }
    } finally {
      deleteInFlight.current = false;
      setDeleteSubmitting(false);
    }
  }

  async function confirmStatusAction(): Promise<void> {
    if (actionCandidate === undefined || actionInFlight.current) return;
    actionInFlight.current = true;
    setActionSubmitting(true);
    setActionFailure(undefined);
    setFailedSession(undefined);
    const { action, poi } = actionCandidate;
    const command = {
      idempotencyKey: nonEmptyIdempotencyKey(createIdempotencyKey),
      poiId: poi.id,
      version: poi.version,
    };
    try {
      await (action === "publish"
        ? onPublishConfirm(poi, command)
        : onOfflineConfirm(poi, command));
      setActionCandidate(undefined);
    } catch (error) {
      const failure: PoiAdminFailure = isPoiAdminFailure(error)
        ? error
        : { kind: "service", requestId: "unknown", retryable: false };
      setActionCandidate(undefined);
      setActionFailure(failure);
      if (failure.kind === "unauthorized" || failure.kind === "forbidden") {
        setFailedSession({ kind: failure.kind });
      }
    } finally {
      actionInFlight.current = false;
      setActionSubmitting(false);
    }
  }

  return (
    <section aria-labelledby="poi-list-heading" className="space-y-5">
      <div className="flex items-start justify-between gap-4">
        <div>
          <p className="text-action-primary text-sm font-medium">内容管理</p>
          <h1
            className="text-text mt-2 text-3xl font-semibold"
            id="poi-list-heading"
          >
            POI 数据中心
          </h1>
          <p className="mt-2 text-sm text-[var(--color-text-secondary)]">
            管理六类 POI 内容、状态与排序。
          </p>
        </div>
        <Button
          disabled={onCreate === undefined}
          onClick={onCreate}
          type="button"
        >
          新建 POI
        </Button>
      </div>

      <dl className="grid gap-3 sm:grid-cols-2 xl:grid-cols-5">
        {overviewCards.map(([label, key]) => (
          <div
            className="rounded-[var(--radius-md)] border border-[var(--color-border)] bg-[var(--color-surface)] px-4 py-3"
            key={key}
          >
            <dt className="text-sm text-[var(--color-text-secondary)]">
              {label}
            </dt>
            <dd className="mt-1 text-2xl font-semibold text-[var(--color-text)]">
              {overview?.[key] ?? "—"}
            </dd>
          </div>
        ))}
      </dl>

      <Tabs
        onValueChange={(value) =>
          changeQuery({
            category: value === "all" ? undefined : (value as PoiCategoryView),
          })
        }
        value={query.category ?? "all"}
      >
        <TabsList aria-label="POI 类型">
          <TabsTrigger value="all">全部 POI</TabsTrigger>
          {(Object.keys(categoryLabels) as PoiCategoryView[]).map(
            (category) => (
              <TabsTrigger key={category} value={category}>
                {categoryLabels[category]}
              </TabsTrigger>
            ),
          )}
        </TabsList>
        <TabsPanel value={query.category ?? "all"}>
          <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-6">
            <Input
              aria-describedby={
                capabilities.keywordFilter ? undefined : disabledDescriptionId
              }
              aria-label="关键词"
              disabled={!capabilities.keywordFilter}
              onChange={(event) => changeQuery({ keyword: event.target.value })}
              placeholder="关键词"
              value={query.keyword ?? ""}
            />
            <Input
              aria-label="城市 ID"
              onChange={(event) => changeQuery({ cityId: event.target.value })}
              placeholder="城市 ID"
              value={query.cityId ?? ""}
            />
            <Select
              aria-label="状态"
              onValueChange={(value) =>
                changeQuery({
                  status:
                    value === "all" ? undefined : (value as PoiStatusView),
                })
              }
              options={[
                { label: "全部状态", value: "all" },
                { label: "草稿", value: "draft" },
                { label: "已上线", value: "online" },
                { label: "已下线", value: "offline" },
              ]}
              placeholder="状态"
              value={query.status ?? "all"}
            />
            <Input
              aria-describedby={
                capabilities.dictionaryFilter
                  ? undefined
                  : disabledDescriptionId
              }
              aria-label="字典 ID"
              disabled={!capabilities.dictionaryFilter}
              onChange={(event) =>
                changeQuery({ dictionaryId: event.target.value })
              }
              placeholder="字典 ID"
              value={query.dictionaryId ?? ""}
            />
            <Input
              aria-describedby={
                capabilities.facilityFilter ? undefined : disabledDescriptionId
              }
              aria-label="设施 ID"
              disabled={!capabilities.facilityFilter}
              onChange={(event) =>
                changeQuery({ facilityId: event.target.value })
              }
              placeholder="设施 ID"
              value={query.facilityId ?? ""}
            />
            <Select
              {...(capabilities.stableSort
                ? {}
                : { "aria-describedby": disabledDescriptionId })}
              aria-label="排序"
              disabled={!capabilities.stableSort}
              onValueChange={(value) =>
                changeQuery({ sort: value as PoiListQuery["sort"] })
              }
              options={[
                { label: "默认排序", value: "sortOrder" },
                { label: "最近更新", value: "updatedAt" },
              ]}
              placeholder="排序"
              value={query.sort}
            />
          </div>
          {capabilities.keywordFilter &&
          capabilities.dictionaryFilter &&
          capabilities.facilityFilter &&
          capabilities.stableSort ? null : (
            <p
              className="mt-2 text-sm text-[var(--color-text-secondary)]"
              id={disabledDescriptionId}
            >
              {unsupportedFilterMessage}
            </p>
          )}
        </TabsPanel>
      </Tabs>

      {visibleSession?.kind === "unauthorized" ? (
        <div role="alert">
          <strong>管理员会话已失效</strong>
          <p>请通过正式管理员入口重新认证后再试。</p>
          <Button
            className="mt-3"
            onClick={() => onSessionAction?.({ kind: "unauthorized" })}
            size="sm"
            type="button"
            variant="secondary"
          >
            返回管理后台入口
          </Button>
        </div>
      ) : visibleSession?.kind === "forbidden" ? (
        <div role="alert">
          <strong>当前管理员无权访问 POI 数据中心</strong>
          <p>请联系系统管理员申请所需权限。</p>
          <Button
            className="mt-3"
            onClick={() => onSessionAction?.({ kind: "forbidden" })}
            size="sm"
            type="button"
            variant="secondary"
          >
            返回管理后台首页
          </Button>
        </div>
      ) : (
        <DataTable
          columns={columns}
          data={listData(state)}
          emptyContent={<p>暂无 POI</p>}
          errorContent={errorContent}
          getRowId={(poi) => poi.id}
          labels={{
            nextPage: "下一页",
            page: (current, total) => `第 ${current} / ${total} 页`,
            previousPage: "上一页",
            selectAllRows: "选择全部 POI",
            selectRow: (name) => `选择 ${name}`,
            sortAscending: (column) => `按${column}升序排序`,
            sortDescending: (column) => `按${column}降序排序`,
          }}
          loading={state.kind === "loading"}
          loadingContent={<p>POI 加载中</p>}
          tableLabel="POI 列表"
        />
      )}

      {deleteFailure !== undefined && failedSession === undefined ? (
        <p role="alert">
          {deleteFailure.kind === "notFound"
            ? "POI 不存在或已被删除"
            : deleteFailure.kind === "conflict"
              ? "内容版本已变化，请刷新列表后重试"
              : deleteFailure.kind === "validation"
                ? "删除请求未通过服务端校验"
                : deleteFailure.kind === "service" && deleteFailure.retryable
                  ? "服务暂时不可用，请稍后重试"
                  : "操作未完成，请联系支持人员"}
          。请求 ID：{deleteFailure.requestId}
        </p>
      ) : null}

      {actionFailure !== undefined && failedSession === undefined ? (
        <p role="alert">
          {actionFailure.kind === "notFound"
            ? "POI 不存在或已被删除"
            : actionFailure.kind === "conflict"
              ? "内容版本已变化，请刷新列表后重试"
              : actionFailure.kind === "validation"
                ? "状态操作未通过服务端校验"
                : actionFailure.kind === "service" && actionFailure.retryable
                  ? "服务暂时不可用，请稍后重试"
                  : "操作未完成，请联系支持人员"}
          。请求 ID：{actionFailure.requestId}
        </p>
      ) : null}

      {nextCursor === undefined ? null : (
        <footer className="flex justify-end border-t border-[var(--color-border)] pt-3">
          <Button
            onClick={() => changeQuery({ cursor: nextCursor })}
            size="sm"
            type="button"
            variant="secondary"
          >
            下一页
          </Button>
        </footer>
      )}

      <Dialog
        closeLabel="关闭"
        description="删除后不会在公开内容中展示。"
        footer={
          <div className="flex justify-end gap-2">
            <Button
              onClick={() => setDeleteCandidate(undefined)}
              size="sm"
              type="button"
              variant="secondary"
            >
              取消
            </Button>
            <Button
              disabled={deleteSubmitting}
              loading={deleteSubmitting}
              onClick={() => void confirmDelete()}
              size="sm"
              type="button"
              variant="destructive"
            >
              确认删除
            </Button>
          </div>
        }
        onOpenChange={(open) => {
          if (!open && !deleteSubmitting) setDeleteCandidate(undefined);
        }}
        open={deleteCandidate !== undefined}
        title="删除 POI"
      >
        <p>确认删除“{deleteCandidate?.name}”吗？</p>
      </Dialog>
      <Dialog
        closeLabel="关闭"
        description={
          actionCandidate?.action === "publish"
            ? "发布后公开内容将对访客可见。"
            : "下线后公开内容将不再对访客展示。"
        }
        footer={
          <div className="flex justify-end gap-2">
            <Button
              onClick={() => setActionCandidate(undefined)}
              size="sm"
              type="button"
              variant="secondary"
            >
              取消
            </Button>
            <Button
              disabled={actionSubmitting}
              loading={actionSubmitting}
              onClick={() => void confirmStatusAction()}
              size="sm"
              type="button"
            >
              确认{actionCandidate?.action === "publish" ? "发布" : "下线"}
            </Button>
          </div>
        }
        onOpenChange={(open) => {
          if (!open && !actionSubmitting) setActionCandidate(undefined);
        }}
        open={actionCandidate !== undefined}
        title={`${actionCandidate?.action === "publish" ? "发布" : "下线"} POI`}
      >
        <p>
          确认{actionCandidate?.action === "publish" ? "发布" : "下线"}“
          {actionCandidate?.poi.name}”吗？
        </p>
      </Dialog>
    </section>
  );
}
