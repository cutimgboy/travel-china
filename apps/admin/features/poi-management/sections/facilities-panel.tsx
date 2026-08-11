import { Checkbox } from "@travel-china/ui";
import { useFormContext, useWatch } from "react-hook-form";

import type { PoiEditorOption } from "../poi-admin-model";
import type { PoiEditorDraft } from "../poi-editor-draft";

export function FacilitiesPanel({
  facilities,
}: {
  facilities: readonly PoiEditorOption[];
}) {
  const { control, setValue } = useFormContext<PoiEditorDraft>();
  const selected = useWatch({ control, name: "facilityIds" });

  return (
    <section aria-labelledby="facilities-heading" className="space-y-5">
      <div>
        <h2 className="text-xl font-semibold" id="facilities-heading">
          设施
        </h2>
        <p className="mt-1 text-sm text-[var(--color-text-secondary)]">
          设施只能引用当前字典中的已有项目。
        </p>
      </div>
      <div className="grid gap-3 sm:grid-cols-2">
        {facilities.map((facility) => {
          const checked = selected.includes(facility.value);
          return (
            <label
              className="flex items-center gap-2 rounded-[var(--radius-md)] border border-[var(--color-border)] p-3 text-sm"
              key={facility.value}
            >
              <Checkbox
                checked={checked}
                disabled={facility.disabled}
                onCheckedChange={(nextChecked) =>
                  setValue(
                    "facilityIds",
                    nextChecked
                      ? [...selected, facility.value]
                      : selected.filter((id) => id !== facility.value),
                    { shouldDirty: true, shouldValidate: true },
                  )
                }
              />
              {facility.label}
            </label>
          );
        })}
      </div>
    </section>
  );
}
