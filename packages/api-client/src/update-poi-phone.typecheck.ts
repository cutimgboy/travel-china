import type { UpdatePoiRequest } from "./generated/admin/model/index.js";

const omitPhone: UpdatePoiRequest = { version: 1 };
const clearPhone: UpdatePoiRequest = { version: 1, phone: null };
const replacePhone: UpdatePoiRequest = { version: 1, phone: "+12125550100" };

void [omitPhone, clearPhone, replacePhone];
