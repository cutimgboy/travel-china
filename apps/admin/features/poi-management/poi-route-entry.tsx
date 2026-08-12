"use client";

import { useRouter } from "next/navigation";
import { useEffect, useMemo, useState } from "react";

import { isPoiAdminFailure, type PoiAdminGateway } from "./poi-admin-gateway";
import type {
  PoiCategoryView,
  PoiListQuery,
  PoiStatusLogEntry,
} from "./poi-admin-model";
import { createEmptyPoiEditorDraft } from "./poi-editor-draft";
import type { PoiEditorDictionaries } from "./poi-editor-screen";
import { PoiEditorScreen } from "./poi-editor-screen";
import { serializePoiListQuery } from "./poi-list-query";
import { PoiListScreen, type PoiListScreenState } from "./poi-list-screen";

export interface PoiListRouteProps {
  gateway: PoiAdminGateway;
  query: PoiListQuery;
}

export function PoiListRoute({ gateway, query }: PoiListRouteProps) {
  const router = useRouter();
  const [revision, setRevision] = useState(0);
  const [state, setState] = useState<PoiListScreenState>({ kind: "loading" });

  useEffect(() => {
    let active = true;
    void gateway
      .list(query)
      .then((page) => {
        if (!active) return;
        setState(
          page.items.length === 0
            ? {
                kind: "empty",
                ...(page.overview === undefined
                  ? {}
                  : { overview: page.overview }),
              }
            : { kind: "ready", page },
        );
      })
      .catch((error: unknown) => {
        if (!active) return;
        if (isPoiAdminFailure(error)) {
          if (error.kind === "unauthorized" || error.kind === "forbidden") {
            setState({ kind: error.kind });
            return;
          }
          setState({
            kind: "error",
            message: `POI 加载失败。请求 ID：${error.requestId}`,
          });
          return;
        }
        setState({ kind: "error", message: "POI 加载失败，请稍后重试。" });
      });
    return () => {
      active = false;
    };
  }, [gateway, query, revision]);

  return (
    <PoiListScreen
      capabilities={gateway.listCapabilities}
      onCreate={() => {
        const params = new URLSearchParams();
        params.set("category", query.category ?? "attraction");
        if (query.cityId !== undefined) params.set("cityId", query.cityId);
        router.push(`/admin/pois/new?${params.toString()}`);
      }}
      onDeleteConfirm={async (_poi, command) => {
        await gateway.softDelete(command);
        setRevision((value) => value + 1);
      }}
      onOfflineConfirm={async (_poi, command) => {
        await gateway.offline(command);
        setRevision((value) => value + 1);
      }}
      onPoiNavigate={(poi) => router.push(`/admin/pois/${poi.id}`)}
      onPublishConfirm={async (_poi, command) => {
        await gateway.publish(command);
        setRevision((value) => value + 1);
      }}
      onQueryChange={(nextQuery) => {
        const params = serializePoiListQuery(nextQuery).toString();
        router.push(params === "" ? "/admin/pois" : `/admin/pois?${params}`);
      }}
      onSessionAction={() => router.push("/admin")}
      query={query}
      state={state}
    />
  );
}

export interface PoiEditorRouteProps {
  category?: PoiCategoryView;
  cityId?: string;
  gateway: PoiAdminGateway;
  poiId?: string;
}

type EditorLoadState =
  | { kind: "loading" }
  | { kind: "unauthorized" }
  | { kind: "forbidden" }
  | { kind: "notFound" }
  | { kind: "error"; message: string }
  | {
      kind: "ready";
      dictionaries: PoiEditorDictionaries;
      draft: ReturnType<typeof createEmptyPoiEditorDraft>;
      poiId: string;
      status: "draft" | "online" | "offline";
      statusLog: readonly PoiStatusLogEntry[];
      version: number;
    };

export function PoiEditorRoute({
  category = "attraction",
  cityId,
  gateway,
  poiId,
}: PoiEditorRouteProps) {
  const router = useRouter();
  const [revision, setRevision] = useState(0);
  const [state, setState] = useState<EditorLoadState>({ kind: "loading" });

  useEffect(() => {
    let active = true;
    const load = async (): Promise<
      Extract<EditorLoadState, { kind: "ready" }>
    > => {
      if (poiId === undefined) {
        const draft = createEmptyPoiEditorDraft(category);
        draft.cityId = cityId ?? "";
        return {
          dictionaries: await gateway.loadEditorOptions(),
          draft,
          kind: "ready",
          poiId: "new",
          status: "draft",
          statusLog: [],
          version: 0,
        };
      }
      const record = await gateway.loadEditor(poiId);
      const [dictionaries, statusLog] = await Promise.all([
        gateway.loadEditorOptions(),
        gateway.loadStatusLog(poiId),
      ]);
      return {
        dictionaries,
        draft: record.draft,
        kind: "ready",
        poiId: record.id,
        status: record.status,
        statusLog,
        version: record.version,
      };
    };
    void load()
      .then((loaded) => {
        if (active) setState(loaded);
      })
      .catch((error: unknown) => {
        if (!active) return;
        if (isPoiAdminFailure(error)) {
          if (
            error.kind === "unauthorized" ||
            error.kind === "forbidden" ||
            error.kind === "notFound"
          ) {
            setState({ kind: error.kind });
            return;
          }
        }
        const requestId = isPoiAdminFailure(error)
          ? error.requestId
          : "unknown";
        setState({
          kind: "error",
          message: `POI 编辑器加载失败。请求 ID：${requestId}`,
        });
      });
    return () => {
      active = false;
    };
  }, [category, cityId, gateway, poiId, revision]);

  const editorGateway = useMemo(
    () => ({
      offline: gateway.offline.bind(gateway),
      publish: gateway.publish.bind(gateway),
      saveDraft: async (command: Parameters<typeof gateway.saveDraft>[0]) => {
        if (command.poiId !== "new") return gateway.saveDraft(command);
        const created = await gateway.createDraft(
          command.draft,
          command.idempotencyKey,
        );
        router.replace(`/admin/pois/${created.id}`);
        return created;
      },
    }),
    [gateway, router],
  );

  if (state.kind === "loading") {
    return <p aria-live="polite">POI 编辑器加载中</p>;
  }
  if (state.kind === "error") {
    return <p role="alert">{state.message}</p>;
  }
  if (state.kind === "unauthorized") {
    return <p role="alert">请先验证管理员身份后再加载 POI 编辑器。</p>;
  }
  if (state.kind === "forbidden") {
    return <p role="alert">当前管理员无权加载此 POI 编辑器。</p>;
  }
  if (state.kind === "notFound") {
    return <p role="alert">POI 不存在或已被删除。</p>;
  }
  return (
    <PoiEditorScreen
      categoryLocked={poiId !== undefined}
      dictionaries={state.dictionaries}
      gateway={editorGateway}
      initialDraft={state.draft}
      onNavigate={(destination) => router.push(destination)}
      onReload={() => setRevision((value) => value + 1)}
      poiId={state.poiId}
      status={state.status}
      statusLog={state.statusLog}
      version={state.version}
    />
  );
}
