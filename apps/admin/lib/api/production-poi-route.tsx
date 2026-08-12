"use client";

import type { PoiAdminGateway } from "../../features/poi-management/poi-admin-gateway";
import {
  PoiEditorRoute,
  type PoiEditorRouteProps,
  PoiListRoute,
  type PoiListRouteProps,
} from "../../features/poi-management/poi-route-entry";
import { GeneratedPoiAdminGateway } from "./generated-poi-admin-gateway";

const productionGateway: PoiAdminGateway = new GeneratedPoiAdminGateway();

export function ProductionPoiListRoute(
  props: Omit<PoiListRouteProps, "gateway">,
) {
  return <PoiListRoute {...props} gateway={productionGateway} />;
}

export function ProductionPoiEditorRoute(
  props: Omit<PoiEditorRouteProps, "gateway">,
) {
  return <PoiEditorRoute {...props} gateway={productionGateway} />;
}
