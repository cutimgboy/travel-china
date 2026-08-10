"use client";

import { Button, Field, Input, Select } from "@travel-china/ui";
import { useState } from "react";

export interface CityEditDraft {
  name: string;
  province: string;
  status: "draft" | "published";
}

export interface CityEditFormProps {
  initialValue: CityEditDraft;
  onCancel: () => void;
  onSubmit: (value: CityEditDraft) => void;
}

export function CityEditForm({
  initialValue,
  onCancel,
  onSubmit,
}: CityEditFormProps) {
  const [draft, setDraft] = useState(initialValue);
  const [nameError, setNameError] = useState<string>();

  return (
    <form
      className="space-y-5"
      noValidate
      onSubmit={(event) => {
        event.preventDefault();
        const name = draft.name.trim();
        if (!name) {
          setNameError("请输入城市名称");
          return;
        }

        setNameError(undefined);
        onSubmit({ ...draft, name });
      }}
    >
      <Field
        error={nameError}
        invalid={nameError !== undefined}
        label="城市名称"
        required
      >
        <Input
          autoComplete="off"
          invalid={nameError !== undefined}
          name="city-name"
          onChange={(event) => {
            setDraft((current) => ({ ...current, name: event.target.value }));
            if (nameError !== undefined) setNameError(undefined);
          }}
          value={draft.name}
        />
      </Field>
      <Field label="所属省级行政区">
        <Input
          autoComplete="off"
          name="city-province"
          onChange={(event) =>
            setDraft((current) => ({
              ...current,
              province: event.target.value,
            }))
          }
          value={draft.province}
        />
      </Field>
      <Field label="状态">
        <Select
          onValueChange={(value) =>
            setDraft((current) => ({
              ...current,
              status: value as CityEditDraft["status"],
            }))
          }
          options={[
            { label: "草稿", value: "draft" },
            { label: "已发布", value: "published" },
          ]}
          placeholder="选择状态"
          value={draft.status}
        />
      </Field>
      <div className="flex justify-end gap-3">
        <Button onClick={onCancel} type="button" variant="outline">
          取消
        </Button>
        <Button type="submit">保存</Button>
      </div>
    </form>
  );
}
