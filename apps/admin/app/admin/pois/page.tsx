import { parsePoiListQuery } from "../../../features/poi-management";
import { ProductionPoiListRoute } from "../../../lib/api/production-poi-route";

export default async function AdminPoiListPage({
  searchParams,
}: {
  searchParams: Promise<
    Readonly<Record<string, string | string[] | undefined>>
  >;
}) {
  const query = parsePoiListQuery(await searchParams);
  return <ProductionPoiListRoute query={query} />;
}
