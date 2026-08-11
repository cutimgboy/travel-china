export type AdminSessionState =
  { kind: "ready" } | { kind: "unauthorized" } | { kind: "forbidden" };
