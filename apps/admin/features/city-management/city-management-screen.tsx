"use client";

import {
  Badge,
  Button,
  DataTable,
  Dialog,
  Input,
  Select,
  type DataTableColumn,
  type DataTableSort,
} from "@travel-china/ui";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";

import { CityEditForm, type CityEditDraft } from "./city-edit-form";

export interface ManagedCity {
  id: string;
  name: string;
  province: string;
  status: "draft" | "published";
}

export type CityManagementState =
  | { kind: "loading" }
  | { kind: "empty" }
  | { kind: "error"; message: string }
  | { kind: "ready"; cities: readonly ManagedCity[] };

export interface CityManagementScreenProps {
  onSortChange?: (sort: readonly DataTableSort[]) => void;
  onSubmit?: (value: CityEditDraft) => void;
  state: CityManagementState;
}

const statusBadge = {
  draft: { label: "草稿", variant: "warning" as const },
  published: { label: "已发布", variant: "success" as const },
};

function compareCities(
  cities: readonly ManagedCity[],
  sorting: readonly DataTableSort[],
) {
  const [activeSort] = sorting;
  if (activeSort?.id !== "name") return cities;

  return [...cities].sort((left, right) => {
    const compared = left.name.localeCompare(right.name, "zh-CN");
    return activeSort.direction === "asc" ? compared : -compared;
  });
}

export function CityManagementScreen({
  onSortChange,
  onSubmit,
  state,
}: CityManagementScreenProps) {
  const [filterText, setFilterText] = useState("");
  const [status, setStatus] = useState<"all" | ManagedCity["status"]>("all");
  const [sorting, setSorting] = useState<readonly DataTableSort[]>([]);
  const [selectedCity, setSelectedCity] = useState<ManagedCity>();
  const [dialogOpen, setDialogOpen] = useState(false);
  const [localCities, setLocalCities] = useState<readonly ManagedCity[]>();
  const [localOnlyNotice, setLocalOnlyNotice] = useState<string>();
  const lastEditActionRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!dialogOpen) lastEditActionRef.current?.focus();
  }, [dialogOpen]);

  const closeDialog = useCallback(() => {
    setDialogOpen(false);
  }, []);

  const openEditor = useCallback((city: ManagedCity) => {
    setSelectedCity(city);
    setDialogOpen(true);
  }, []);

  const columns = useMemo<readonly DataTableColumn<ManagedCity>[]>(
    () => [
      {
        accessor: (city) => city.name,
        header: "城市名称",
        id: "name",
        sortLabel: "城市名称",
        sortable: true,
      },
      {
        accessor: (city) => city.province,
        header: "所属省级行政区",
        id: "province",
      },
      {
        cell: ({ row }) => {
          const badge = statusBadge[row.status];
          return <Badge variant={badge.variant}>{badge.label}</Badge>;
        },
        header: "状态",
        id: "status",
      },
      {
        align: "end",
        cell: ({ row }) => (
          <Button
            aria-label={`编辑 ${row.name}`}
            onClick={(event) => {
              lastEditActionRef.current = event.currentTarget;
              openEditor(row);
            }}
            size="sm"
            type="button"
            variant="ghost"
          >
            编辑
          </Button>
        ),
        header: "操作",
        id: "actions",
      },
    ],
    [openEditor],
  );

  const readyCities =
    state.kind === "ready" ? (localCities ?? state.cities) : [];
  const visibleCities = compareCities(
    readyCities.filter((city) => {
      const matchesText = `${city.name}${city.province}`.includes(
        filterText.trim(),
      );
      const matchesStatus = status === "all" || city.status === status;
      return matchesText && matchesStatus;
    }),
    sorting,
  );

  const handleSortingChange = useCallback(
    (nextSorting: readonly DataTableSort[]) => {
      setSorting(nextSorting);
      onSortChange?.(nextSorting);
    },
    [onSortChange],
  );

  const handleSubmit = useCallback(
    (draft: CityEditDraft) => {
      if (selectedCity !== undefined && state.kind === "ready") {
        const updatedCity: ManagedCity = { ...selectedCity, ...draft };
        setLocalCities((current) =>
          (current ?? state.cities).map((city) =>
            city.id === updatedCity.id ? updatedCity : city,
          ),
        );
        setSelectedCity(updatedCity);
        setLocalOnlyNotice("仅在此验证会话中本地更新，未保存到服务端。");
      }
      onSubmit?.(draft);
      closeDialog();
    },
    [closeDialog, onSubmit, selectedCity, state],
  );

  const loading = state.kind === "loading";
  const errorContent =
    state.kind === "error" ? <p role="alert">{state.message}</p> : undefined;
  const emptyContent = <p>暂未找到城市</p>;

  return (
    <section aria-labelledby="city-management-heading" className="space-y-6">
      <div>
        <p className="text-action-primary text-sm font-medium">内容管理</p>
        <h1
          className="text-text mt-2 text-3xl font-semibold"
          id="city-management-heading"
        >
          城市管理
        </h1>
      </div>
      <div className="grid gap-3 md:grid-cols-[minmax(0,1fr)_12rem]">
        <Input
          aria-label="搜索城市"
          onChange={(event) => setFilterText(event.target.value)}
          placeholder="按城市或省级行政区搜索"
          value={filterText}
        />
        <Select
          aria-label="状态筛选"
          onValueChange={(value) => setStatus(value as typeof status)}
          options={[
            { label: "全部状态", value: "all" },
            { label: "已发布", value: "published" },
            { label: "草稿", value: "draft" },
          ]}
          placeholder="筛选状态"
          value={status}
        />
      </div>
      <DataTable
        columns={columns}
        data={visibleCities}
        emptyContent={emptyContent}
        errorContent={errorContent}
        getRowId={(city) => city.id}
        labels={{
          nextPage: "下一页",
          page: (current, total) => `第 ${current} / ${total} 页`,
          previousPage: "上一页",
          selectAllRows: "选择全部城市",
          selectRow: (name) => `选择 ${name}`,
          sortAscending: (column) => `按${column}升序排序`,
          sortDescending: (column) => `按${column}降序排序`,
        }}
        loading={loading}
        loadingContent={<p>城市加载中</p>}
        sorting={{ onChange: handleSortingChange, value: sorting }}
        tableLabel="城市列表"
      />
      {localOnlyNotice === undefined ? null : (
        <p className="text-sm text-[var(--color-text-secondary)]" role="status">
          {localOnlyNotice}
        </p>
      )}
      <Dialog
        closeLabel="关闭"
        onOpenChange={setDialogOpen}
        open={dialogOpen}
        title="编辑城市"
      >
        {selectedCity === undefined ? null : (
          <CityEditForm
            initialValue={{
              name: selectedCity.name,
              province: selectedCity.province,
              status: selectedCity.status,
            }}
            key={selectedCity.id}
            onCancel={closeDialog}
            onSubmit={handleSubmit}
          />
        )}
      </Dialog>
    </section>
  );
}
