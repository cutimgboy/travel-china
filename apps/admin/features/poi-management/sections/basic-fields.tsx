import {
  Button,
  Checkbox,
  Field,
  Input,
  Select,
  type InputProps,
} from "@travel-china/ui";
import {
  Controller,
  get,
  useFormContext,
  useWatch,
  type FieldError,
  type FieldPath,
} from "react-hook-form";

import type { PoiEditorOption } from "../poi-admin-model";
import {
  createCategoryDetailsDraft,
  type PoiEditorDraft,
} from "../poi-editor-draft";

export interface BasicFieldsDictionaries {
  cities: readonly PoiEditorOption[];
  experienceCategories?: readonly PoiEditorOption[];
  museumTypes?: readonly PoiEditorOption[];
  poiTypes?: readonly PoiEditorOption[];
  restaurantCuisines?: readonly PoiEditorOption[];
  shoppingTypes?: readonly PoiEditorOption[];
}

export interface BasicFieldsProps {
  categoryLocked: boolean;
  dictionaries: BasicFieldsDictionaries;
}

function ValidatedInputField({
  inputMode,
  label,
  name,
}: {
  inputMode?: InputProps["inputMode"];
  label: string;
  name: FieldPath<PoiEditorDraft>;
}) {
  const {
    formState: { errors },
    register,
  } = useFormContext<PoiEditorDraft>();
  const fieldError = get(errors, name) as FieldError | undefined;
  const error =
    typeof fieldError?.message === "string" ? fieldError.message : undefined;

  return (
    <Field error={error} invalid={error !== undefined} label={label}>
      <Input inputMode={inputMode} {...register(name)} />
    </Field>
  );
}

function RepresentativeBrandsField({ brands }: { brands: readonly string[] }) {
  const { setValue } = useFormContext<PoiEditorDraft>();

  return (
    <Field label="代表品牌">
      <Input
        onBlur={() => {
          setValue(
            "categoryDetails.representativeBrands",
            brands.map((brand) => brand.trim()).filter(Boolean),
            { shouldDirty: true, shouldValidate: true },
          );
        }}
        onChange={(event) =>
          setValue(
            "categoryDetails.representativeBrands",
            event.target.value.split(",").map((brand) => brand.trim()),
            { shouldDirty: true, shouldValidate: true },
          )
        }
        value={brands.join(", ")}
      />
    </Field>
  );
}

const categoryOptions = [
  { label: "景点", value: "attraction" },
  { label: "餐厅", value: "restaurant" },
  { label: "博物馆", value: "museum" },
  { label: "商城", value: "shopping" },
  { label: "体验", value: "experience" },
  { label: "大使馆", value: "embassy" },
] as const;

function ControlledSelect({
  label,
  name,
  options,
}: {
  label: string;
  name:
    | "cityId"
    | "categoryDetails.typeId"
    | "categoryDetails.cuisineId"
    | "categoryDetails.shoppingTypeId"
    | "categoryDetails.categoryId";
  options: readonly PoiEditorOption[];
}) {
  const { control } = useFormContext<PoiEditorDraft>();
  return (
    <Controller
      control={control}
      name={name}
      render={({ field }) => (
        <Field label={label}>
          <Select
            onValueChange={field.onChange}
            options={options}
            placeholder={`请选择${label}`}
            value={typeof field.value === "string" ? field.value : ""}
          />
        </Field>
      )}
    />
  );
}

type CategoryBooleanFieldName =
  | "categoryDetails.isHalal"
  | "categoryDetails.isVegetarian"
  | "categoryDetails.hasDiningArea"
  | "categoryDetails.hasParking"
  | "categoryDetails.visaService";

function BooleanField({
  label,
  name,
}: {
  label: string;
  name: CategoryBooleanFieldName;
}) {
  const { control } = useFormContext<PoiEditorDraft>();
  return (
    <Controller
      control={control}
      name={name}
      render={({ field }) => (
        <label className="flex items-center gap-2 text-sm text-[var(--color-text)]">
          <Checkbox
            checked={Boolean(field.value)}
            onCheckedChange={field.onChange}
          />
          {label}
        </label>
      )}
    />
  );
}

export function BasicFields({
  categoryLocked,
  dictionaries,
}: BasicFieldsProps) {
  const { control, register, setValue } = useFormContext<PoiEditorDraft>();
  const categoryDetails = useWatch({ control, name: "categoryDetails" });
  const openingPeriods = useWatch({ control, name: "openingPeriods" });

  return (
    <section aria-labelledby="basic-fields-heading" className="space-y-6">
      <div>
        <h2 className="text-xl font-semibold" id="basic-fields-heading">
          基础信息
        </h2>
        <p className="mt-1 text-sm text-[var(--color-text-secondary)]">
          维护 POI 的归属、位置和六类专属结构。
        </p>
      </div>

      <div className="grid gap-4 md:grid-cols-2">
        <Field
          description={
            categoryLocked ? "创建后主类型不可变更" : "请先选择主类型"
          }
          label="POI 主类型"
        >
          <Select
            disabled={categoryLocked}
            onValueChange={(value) =>
              setValue(
                "categoryDetails",
                createCategoryDetailsDraft(
                  value as PoiEditorDraft["categoryDetails"]["category"],
                ),
                { shouldDirty: true, shouldValidate: true },
              )
            }
            options={categoryOptions}
            placeholder="请选择 POI 主类型"
            value={categoryDetails.category}
          />
        </Field>
        <ControlledSelect
          label="所属城市"
          name="cityId"
          options={dictionaries.cities}
        />
        <ValidatedInputField
          inputMode="decimal"
          label="纬度"
          name="location.latitude"
        />
        <ValidatedInputField
          inputMode="decimal"
          label="经度"
          name="location.longitude"
        />
        <ValidatedInputField inputMode="tel" label="联系电话" name="phone" />
        <ValidatedInputField
          inputMode="decimal"
          label="参考价格"
          name="referencePrice"
        />
        <ValidatedInputField
          inputMode="numeric"
          label="默认排序"
          name="sortOrder"
        />
      </div>

      <div className="space-y-3">
        <div className="flex items-center justify-between gap-3">
          <div>
            <h3 className="font-medium">开放时段</h3>
            <p className="text-sm text-[var(--color-text-secondary)]">
              可保留未完成时段，供后续继续编辑。
            </p>
          </div>
          <Button
            onClick={() =>
              setValue(
                "openingPeriods",
                [
                  ...openingPeriods,
                  {
                    closesAt: "",
                    crossesMidnight: false,
                    opensAt: "",
                    validFrom: "",
                    validUntil: "",
                    weekday: 1,
                  },
                ],
                { shouldDirty: true },
              )
            }
            size="sm"
            type="button"
            variant="outline"
          >
            添加开放时段
          </Button>
        </div>
        {openingPeriods.map((period, index) => (
          <div
            className="grid gap-3 rounded-[var(--radius-md)] border border-[var(--color-border)] p-4 md:grid-cols-2"
            data-testid="opening-period"
            key={index}
          >
            <Field label="周几">
              <Select
                onValueChange={(value) =>
                  setValue(`openingPeriods.${index}.weekday`, Number(value), {
                    shouldDirty: true,
                  })
                }
                options={[
                  { label: "周一", value: "1" },
                  { label: "周二", value: "2" },
                  { label: "周三", value: "3" },
                  { label: "周四", value: "4" },
                  { label: "周五", value: "5" },
                  { label: "周六", value: "6" },
                  { label: "周日", value: "7" },
                ]}
                placeholder="选择日期"
                value={String(period.weekday)}
              />
            </Field>
            <div className="flex items-end justify-end">
              <Button
                aria-label={`移除开放时段 ${index + 1}`}
                onClick={() =>
                  setValue(
                    "openingPeriods",
                    openingPeriods.filter((_, at) => at !== index),
                    { shouldDirty: true },
                  )
                }
                size="sm"
                type="button"
                variant="ghost"
              >
                移除
              </Button>
            </div>
            <Field label="开始时间">
              <Input {...register(`openingPeriods.${index}.opensAt`)} />
            </Field>
            <Field label="结束时间">
              <Input {...register(`openingPeriods.${index}.closesAt`)} />
            </Field>
            <Field label="生效日期">
              <Input
                {...register(`openingPeriods.${index}.validFrom`)}
                type="date"
              />
            </Field>
            <Field label="失效日期">
              <Input
                {...register(`openingPeriods.${index}.validUntil`)}
                type="date"
              />
            </Field>
            <Controller
              control={control}
              name={`openingPeriods.${index}.crossesMidnight`}
              render={({ field }) => (
                <label className="flex items-center gap-2 text-sm">
                  <Checkbox
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                  跨越午夜
                </label>
              )}
            />
          </div>
        ))}
      </div>

      <div
        className="rounded-[var(--radius-md)] border border-[var(--color-border)] p-4"
        data-category={categoryDetails.category}
        data-testid="category-fields"
      >
        <h3 className="mb-4 font-medium">类型专属字段</h3>
        <div className="grid gap-4 md:grid-cols-2">
          {categoryDetails.category === "attraction" ? (
            <>
              <ControlledSelect
                label="景点子类型"
                name="categoryDetails.typeId"
                options={dictionaries.poiTypes ?? []}
              />
              <Field label="建议游览时长">
                <Input
                  inputMode="numeric"
                  {...register("categoryDetails.recommendedDurationMinutes")}
                />
              </Field>
            </>
          ) : null}
          {categoryDetails.category === "restaurant" ? (
            <>
              <ControlledSelect
                label="菜系"
                name="categoryDetails.cuisineId"
                options={dictionaries.restaurantCuisines ?? []}
              />
              <Field label="价格等级">
                <Input
                  inputMode="numeric"
                  {...register("categoryDetails.priceRange")}
                />
              </Field>
              <BooleanField label="清真餐厅" name="categoryDetails.isHalal" />
              <BooleanField
                label="素食选项"
                name="categoryDetails.isVegetarian"
              />
            </>
          ) : null}
          {categoryDetails.category === "museum" ? (
            <ControlledSelect
              label="博物馆子类型"
              name="categoryDetails.typeId"
              options={dictionaries.museumTypes ?? []}
            />
          ) : null}
          {categoryDetails.category === "shopping" ? (
            <>
              <ControlledSelect
                label="商城类型"
                name="categoryDetails.shoppingTypeId"
                options={dictionaries.shoppingTypes ?? []}
              />
              <RepresentativeBrandsField
                brands={categoryDetails.representativeBrands}
              />
              <BooleanField
                label="设有餐饮区"
                name="categoryDetails.hasDiningArea"
              />
              <BooleanField
                label="提供停车场"
                name="categoryDetails.hasParking"
              />
            </>
          ) : null}
          {categoryDetails.category === "experience" ? (
            <>
              <ControlledSelect
                label="体验类别"
                name="categoryDetails.categoryId"
                options={dictionaries.experienceCategories ?? []}
              />
              <Field label="体验时长">
                <Input
                  inputMode="numeric"
                  {...register("categoryDetails.durationMinutes")}
                />
              </Field>
            </>
          ) : null}
          {categoryDetails.category === "embassy" ? (
            <>
              <Field label="国家代码">
                <Input {...register("categoryDetails.countryCode")} />
              </Field>
              <Field label="机构类型">
                <Input {...register("categoryDetails.missionType")} />
              </Field>
              <ValidatedInputField
                inputMode="tel"
                label="主要电话"
                name="categoryDetails.phone"
              />
              <ValidatedInputField
                inputMode="tel"
                label="紧急电话"
                name="categoryDetails.emergencyPhone"
              />
              <ValidatedInputField
                label="官网"
                name="categoryDetails.website"
              />
              <ValidatedInputField label="邮箱" name="categoryDetails.email" />
              <Field label="领事办公时间">
                <Input {...register("categoryDetails.consularHours")} />
              </Field>
              <ValidatedInputField
                label="签证预约网址"
                name="categoryDetails.visaAppointmentUrl"
              />
              <BooleanField
                label="签证服务"
                name="categoryDetails.visaService"
              />
            </>
          ) : null}
        </div>
      </div>
    </section>
  );
}
