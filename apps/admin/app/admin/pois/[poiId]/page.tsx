import { PoiEditorRoute } from "../../../../features/poi-management";

export default async function AdminPoiEditorPage({
  params,
}: {
  params: Promise<{ poiId: string }>;
}) {
  const { poiId } = await params;
  return <PoiEditorRoute poiId={poiId} />;
}
