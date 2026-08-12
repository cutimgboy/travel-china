import { parsePoiListQuery } from "../../../../features/poi-management";
import { ProductionPoiEditorRoute } from "../../../../lib/api/production-poi-route";

export default async function NewAdminPoiPage({
  searchParams,
}: {
  searchParams: Promise<
    Readonly<Record<string, string | string[] | undefined>>
  >;
}) {
  const query = parsePoiListQuery(await searchParams);
  return (
    <ProductionPoiEditorRoute
      {...(query.category === undefined ? {} : { category: query.category })}
      {...(query.cityId === undefined ? {} : { cityId: query.cityId })}
    />
  );
}
