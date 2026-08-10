import {
  CityManagementScreen,
  type CityManagementState,
} from "../../../features/city-management/city-management-screen";
import { managedCities } from "../../../features/city-management/cities.fixture";

interface AdminCitiesPageProps {
  searchParams: Promise<{ state?: string | string[] }>;
}

function cityManagementState(
  state: string | string[] | undefined,
): CityManagementState {
  if (state === "loading") return { kind: "loading" };
  if (state === "empty") return { kind: "empty" };
  if (state === "error") {
    return { kind: "error", message: "城市数据暂时不可用，请稍后再试。" };
  }

  return { kind: "ready", cities: managedCities };
}

export default async function AdminCitiesPage({
  searchParams,
}: AdminCitiesPageProps) {
  const query = await searchParams;

  return (
    <main className="mx-auto max-w-7xl px-6 py-8">
      <CityManagementScreen state={cityManagementState(query.state)} />
    </main>
  );
}
