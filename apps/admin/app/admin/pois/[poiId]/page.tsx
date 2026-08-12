import { ProductionPoiEditorRoute } from "../../../../lib/api/production-poi-route";

export default async function AdminPoiEditorPage({
  params,
}: {
  params: Promise<{ poiId: string }>;
}) {
  const { poiId } = await params;
  return <ProductionPoiEditorRoute poiId={poiId} />;
}
