export function configuredPoiApiOrigin(
  environment: Readonly<Record<string, string | undefined>> = process.env,
  required = environment.NODE_ENV === "production",
): string | undefined {
  const configured = environment.TRAVEL_CHINA_API_ORIGIN?.trim();
  if (configured === undefined || configured === "") {
    if (required) {
      throw new Error(
        "TRAVEL_CHINA_API_ORIGIN is required for the Admin production deployment.",
      );
    }
    return undefined;
  }

  let url: URL;
  try {
    url = new URL(configured);
  } catch {
    throw new Error("TRAVEL_CHINA_API_ORIGIN must be an absolute HTTP(S) URL.");
  }
  if (
    (url.protocol !== "http:" && url.protocol !== "https:") ||
    url.username !== "" ||
    url.password !== "" ||
    url.pathname !== "/" ||
    url.search !== "" ||
    url.hash !== ""
  ) {
    throw new Error(
      "TRAVEL_CHINA_API_ORIGIN must contain only an HTTP(S) origin.",
    );
  }
  return url.origin;
}
