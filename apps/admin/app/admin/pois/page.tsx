import {
  parsePoiListQuery,
  PoiListRoute,
} from "../../../features/poi-management";

export default async function AdminPoiListPage({
  searchParams,
}: {
  searchParams: Promise<
    Readonly<Record<string, string | string[] | undefined>>
  >;
}) {
  const query = parsePoiListQuery(await searchParams);
  return <PoiListRoute query={query} />;
}
