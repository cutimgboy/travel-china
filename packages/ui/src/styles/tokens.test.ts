import { existsSync, readdirSync, readFileSync } from "node:fs";
import { dirname, extname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { expect, test } from "vitest";

const stylesDirectory = dirname(fileURLToPath(import.meta.url));
const sourceDirectory = join(stylesDirectory, "..");

function loadCss(filePath: string): string {
  const css = readFileSync(filePath, "utf8");
  return css.replaceAll(
    /@import\s+["'](.+?\.css)["'];/g,
    (_, importedPath: string) => loadCss(join(dirname(filePath), importedPath)),
  );
}

function readCustomProperties(css: string): Map<string, string> {
  const properties = new Map<string, string>();
  for (const match of css.matchAll(/(--[\w-]+)\s*:\s*([^;{}]+);/g)) {
    const [, name, value] = match;
    if (name && value) properties.set(name, value.trim());
  }
  return properties;
}

function readThemeAliases(css: string): Map<string, string> {
  const themeBlock = css.match(/@theme inline\s*\{([\s\S]*?)\}/)?.[1] ?? "";
  return readCustomProperties(themeBlock);
}

function resolveCustomProperty(
  name: string,
  properties: Map<string, string>,
  seen = new Set<string>(),
): string | undefined {
  if (seen.has(name)) return undefined;
  const value = properties.get(name);
  if (!value) return undefined;

  const referenced = value.match(/^var\((--[\w-]+)\)$/)?.[1];
  if (!referenced) return value;

  seen.add(name);
  return resolveCustomProperty(referenced, properties, seen);
}

function relativeLuminance(hex: string): number {
  const channels = hex
    .slice(1)
    .match(/[\da-f]{2}/gi)
    ?.map((channel) => Number.parseInt(channel, 16) / 255);
  if (!channels || channels.length !== 3)
    throw new Error(`Expected a six-digit hex color, received ${hex}`);

  const [red, green, blue] = channels.map((channel) =>
    channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4,
  );
  if (red === undefined || green === undefined || blue === undefined) {
    throw new Error(`Expected three color channels, received ${hex}`);
  }
  return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
}

function contrast(foreground: string, background: string): number {
  const [lighter, darker] = [
    relativeLuminance(foreground),
    relativeLuminance(background),
  ].sort((a, b) => b - a);
  if (lighter === undefined || darker === undefined)
    throw new Error("Expected two luminance values");
  return (lighter + 0.05) / (darker + 0.05);
}

function componentSources(directory: string): string {
  if (!existsSync(directory)) return "";

  return readdirSync(directory, { withFileTypes: true })
    .flatMap((entry) => {
      const path = join(directory, entry.name);
      if (entry.isDirectory()) return componentSources(path);
      return [".ts", ".tsx"].includes(extname(entry.name))
        ? readFileSync(path, "utf8")
        : [];
    })
    .join("\n");
}

test("public styles expose semantic action tokens", () => {
  const properties = readCustomProperties(
    loadCss(join(sourceDirectory, "styles.css")),
  );

  expect(properties.get("--color-action-primary")).toBeDefined();
  expect(properties.get("--color-on-action-primary")).toBeDefined();
});

test("Tailwind semantic aliases resolve to their public semantic tokens", () => {
  const stylesCss = loadCss(join(sourceDirectory, "styles.css"));
  const properties = readCustomProperties(stylesCss);
  const themeAliases = readThemeAliases(stylesCss);

  const aliases = {
    "--color-action-primary": "--semantic-action-primary",
    "--radius-control": "--semantic-radius-control",
    "--shadow-overlay": "--semantic-shadow-overlay",
  } as const;

  for (const [name, target] of Object.entries(aliases)) {
    expect(
      themeAliases.get(name),
      `${name} must target its semantic intermediate`,
    ).toBe(`var(${target})`);
    expect(resolveCustomProperty(target, properties)).toBeDefined();
  }
});

test("compact density scope contains only the public density variables", () => {
  const densityCss = loadCss(join(stylesDirectory, "density.css"));
  const compactScope =
    densityCss.match(/\[data-density="compact"\]\s*\{([\s\S]*?)\}/)?.[1] ?? "";
  const compactProperties = [...compactScope.matchAll(/(--[\w-]+)\s*:/g)].map(
    ([, name]) => name,
  );

  expect(compactProperties).toEqual([
    "--control-height-sm",
    "--control-height-md",
    "--control-height-lg",
    "--control-padding-x-sm",
    "--control-padding-x-md",
    "--control-padding-x-lg",
    "--table-row-height",
    "--density-gap",
  ]);
});

test("semantic action and status foregrounds meet WCAG AA against their surfaces", () => {
  const properties = readCustomProperties(
    loadCss(join(sourceDirectory, "styles.css")),
  );
  const pairs = [
    ["--color-action-primary", "--color-on-action-primary"],
    ["--color-action-secondary", "--color-on-action-secondary"],
    ["--color-status-success", "--color-on-status-success"],
    ["--color-status-warning", "--color-on-status-warning"],
    ["--color-status-danger", "--color-on-status-danger"],
    ["--color-status-info", "--color-on-status-info"],
  ] as const;

  for (const [backgroundName, foregroundName] of pairs) {
    const background = resolveCustomProperty(backgroundName, properties);
    const foreground = resolveCustomProperty(foregroundName, properties);
    expect(
      background,
      `${backgroundName} must resolve from the public stylesheet`,
    ).toBeDefined();
    expect(
      foreground,
      `${foregroundName} must resolve from the public stylesheet`,
    ).toBeDefined();
    expect(contrast(foreground!, background!)).toBeGreaterThanOrEqual(4.5);
  }
});

test("semantic focus and border indicators remain distinguishable from the canvas", () => {
  const properties = readCustomProperties(
    loadCss(join(sourceDirectory, "styles.css")),
  );
  const canvas = resolveCustomProperty("--color-surface-canvas", properties);

  expect(canvas).toBeDefined();
  for (const name of [
    "--color-focus-ring",
    "--color-border-default",
    "--color-border-strong",
  ]) {
    const indicator = resolveCustomProperty(name, properties);
    expect(
      indicator,
      `${name} must resolve from the public stylesheet`,
    ).toBeDefined();
    expect(contrast(indicator!, canvas!)).toBeGreaterThanOrEqual(3);
  }
});

test("component sources do not bypass semantic tokens", () => {
  const sources = componentSources(join(sourceDirectory, "components"));

  expect(sources).not.toMatch(/#[0-9a-f]{3,8}|var\(--palette-/i);
});
