import {
  parsePoiListQuery,
  PoiEditorRoute,
} from "../../../../features/poi-management";

export default async function NewAdminPoiPage({
  searchParams,
}: {
  searchParams: Promise<
    Readonly<Record<string, string | string[] | undefined>>
  >;
}) {
  const query = parsePoiListQuery(await searchParams);
  return (
    <PoiEditorRoute
      {...(query.category === undefined ? {} : { category: query.category })}
      {...(query.cityId === undefined ? {} : { cityId: query.cityId })}
    />
  );
}
