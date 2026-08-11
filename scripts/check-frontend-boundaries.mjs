import assert from "node:assert/strict";
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { basename, dirname, join, relative, resolve, sep } from "node:path";
import ts from "typescript";

const workspacePackages = [
  ["packages/config/package.json", "@travel-china/config"],
  ["apps/web/package.json", "@travel-china/web"],
  ["apps/admin/package.json", "@travel-china/admin"],
];
const appDirectories = [
  ["apps/web", "@travel-china/admin", "apps/admin"],
  ["apps/admin", "@travel-china/web", "apps/web"],
];
const uiComponentDirectory = "packages/ui/src/components";
const sourceExtensions = new Set([
  ".cjs",
  ".cts",
  ".js",
  ".jsx",
  ".mjs",
  ".mts",
  ".ts",
  ".tsx",
]);
const ignoredDirectories = new Set([
  ".git",
  ".next",
  ".turbo",
  "coverage",
  "node_modules",
  "playwright-report",
  "storybook-static",
  "test-results",
]);
const importSpecifierPattern =
  /\b(?:import|export)\s+(?:[^"']*?\s+from\s*)?["']([^"']+)["']|\bimport\s*\(\s*["']([^"']+)["']\s*\)|\brequire\s*\(\s*["']([^"']+)["']\s*\)/g;
const componentDomainPattern = /(city|poi|hotel|route|publish)/i;
const allowedUiDependencyImports = new Map([
  ["@radix-ui/react-slot", "packages/ui/src/components/button/button.tsx"],
  ["@radix-ui/react-dialog", "packages/ui/src/components/dialog/dialog.tsx"],
  ["@radix-ui/react-select", "packages/ui/src/components/select/select.tsx"],
  [
    "@tanstack/react-table",
    "packages/ui/src/components/data-table/data-table.tsx",
  ],
]);
const viteArtifactNames = new Set([
  "app.jsx",
  "app.tsx",
  "index.html",
  "main.jsx",
  "main.tsx",
  "vite-env.d.ts",
]);

function requiredFile(path) {
  assert.ok(existsSync(path), `Missing required path: ${path}`);
  return readFileSync(path, "utf8");
}

function collectFiles(directory, predicate) {
  const files = [];

  for (const entry of readdirSync(directory, { withFileTypes: true })) {
    const path = join(directory, entry.name);
    if (entry.isDirectory()) {
      if (!ignoredDirectories.has(entry.name)) {
        files.push(...collectFiles(path, predicate));
      }
    } else if (predicate(entry.name)) {
      files.push(path);
    }
  }

  return files;
}

function collectSourceFiles(directory) {
  return collectFiles(directory, (name) =>
    sourceExtensions.has(name.slice(name.lastIndexOf("."))),
  );
}

function importSpecifiers(source) {
  return [...source.matchAll(importSpecifierPattern)].map(
    ([, staticSpecifier, dynamicSpecifier, requireSpecifier]) =>
      staticSpecifier ?? dynamicSpecifier ?? requireSpecifier,
  );
}

function formatViolation(path, detail) {
  return `${relative(process.cwd(), path)}: ${detail}`;
}

function findCrossAppImports(directory, forbiddenImport, forbiddenDirectory) {
  const forbiddenRoot = resolve(forbiddenDirectory);
  return collectSourceFiles(directory).flatMap((path) => {
    const imports = importSpecifiers(readFileSync(path, "utf8"));
    return imports
      .filter((specifier) => {
        if (
          specifier === forbiddenImport ||
          specifier.startsWith(`${forbiddenImport}/`)
        ) {
          return true;
        }
        if (!specifier.startsWith(".")) return false;
        const target = resolve(dirname(path), specifier);
        return (
          target === forbiddenRoot ||
          target.startsWith(`${forbiddenRoot}${sep}`)
        );
      })
      .map((specifier) => formatViolation(path, specifier));
  });
}

function findDeepUiImports() {
  return ["apps", "packages"].flatMap((directory) =>
    collectSourceFiles(directory).flatMap((path) => {
      const imports = importSpecifiers(readFileSync(path, "utf8"));
      return imports
        .filter(
          (specifier) =>
            specifier.startsWith("@travel-china/ui/") &&
            specifier !== "@travel-china/ui/styles.css",
        )
        .map((specifier) => formatViolation(path, specifier));
    }),
  );
}

function findThirdPartyImplementationLeaks() {
  return ["apps", "packages"].flatMap((directory) =>
    collectSourceFiles(directory).flatMap((path) => {
      const imports = importSpecifiers(readFileSync(path, "utf8"));
      return imports.flatMap((specifier) => {
        if (
          !specifier.startsWith("@radix-ui/") &&
          !specifier.startsWith("@tanstack/")
        ) {
          return [];
        }

        const expectedOwner = allowedUiDependencyImports.get(specifier);
        const normalizedPath = relative(process.cwd(), path);
        return expectedOwner === normalizedPath
          ? []
          : [formatViolation(path, specifier)];
      });
    }),
  );
}

function findHardcodedComponentTokens() {
  const hexPattern = /#(?:[\da-f]{3,4}|[\da-f]{6}|[\da-f]{8})\b/i;
  return collectFiles(uiComponentDirectory, (name) => {
    const extension = name.slice(name.lastIndexOf("."));
    return extension === ".css" || sourceExtensions.has(extension);
  }).flatMap((path) => {
    const source = readFileSync(path, "utf8");
    const violations = [];
    if (hexPattern.test(source))
      violations.push(formatViolation(path, "hex color"));
    if (source.includes("var(--palette-")) {
      violations.push(formatViolation(path, "primitive palette variable"));
    }
    return violations;
  });
}

function exportedIdentifiers(path, source) {
  const sourceFile = ts.createSourceFile(
    path,
    source,
    ts.ScriptTarget.Latest,
    true,
    path.endsWith(".tsx") || path.endsWith(".jsx")
      ? ts.ScriptKind.TSX
      : ts.ScriptKind.TS,
  );
  const identifiers = [];
  const hasExportModifier = (node) =>
    node.modifiers?.some(
      (modifier) => modifier.kind === ts.SyntaxKind.ExportKeyword,
    ) ?? false;
  const addBindingName = (name) => {
    if (ts.isIdentifier(name)) {
      identifiers.push(name.text);
      return;
    }
    for (const element of name.elements ?? []) {
      if (!ts.isOmittedExpression(element)) addBindingName(element.name);
    }
  };

  for (const statement of sourceFile.statements) {
    if (ts.isExportDeclaration(statement)) {
      const clause = statement.exportClause;
      if (clause !== undefined) {
        if (ts.isNamedExports(clause)) {
          identifiers.push(
            ...clause.elements.map((element) => element.name.text),
          );
        } else {
          identifiers.push(clause.name.text);
        }
      }
      continue;
    }
    if (ts.isExportAssignment(statement)) {
      if (ts.isIdentifier(statement.expression)) {
        identifiers.push(statement.expression.text);
      }
      continue;
    }
    if (!hasExportModifier(statement)) continue;
    if (ts.isVariableStatement(statement)) {
      for (const declaration of statement.declarationList.declarations) {
        addBindingName(declaration.name);
      }
    } else if ("name" in statement && statement.name !== undefined) {
      if (
        ts.isIdentifier(statement.name) ||
        ts.isStringLiteral(statement.name)
      ) {
        identifiers.push(statement.name.text);
      }
    }
  }

  return identifiers;
}

function findUiDomainLeaks() {
  return collectSourceFiles(uiComponentDirectory).flatMap((path) => {
    const violations = [];
    const fileStem = basename(path, path.slice(path.lastIndexOf(".")));
    if (componentDomainPattern.test(fileStem)) {
      violations.push(
        formatViolation(path, "domain term in component filename"),
      );
    }

    const source = readFileSync(path, "utf8");
    for (const identifier of exportedIdentifiers(path, source)) {
      if (componentDomainPattern.test(identifier)) {
        violations.push(
          formatViolation(
            path,
            `domain term in exported identifier ${identifier}`,
          ),
        );
      }
    }
    return violations;
  });
}

function findUiApplicationImports() {
  return collectSourceFiles("packages/ui").flatMap((path) => {
    const imports = importSpecifiers(readFileSync(path, "utf8"));
    return imports
      .filter(
        (specifier) =>
          specifier.startsWith("@travel-china/web") ||
          specifier.startsWith("@travel-china/admin") ||
          specifier.includes("/apps/"),
      )
      .map((specifier) => formatViolation(path, specifier));
  });
}

function isVitestFile(path) {
  return /\.test\.[cm]?[jt]sx?$/.test(path);
}

function findAdminFixtureImports() {
  const directories = [
    ["apps/admin/app", false],
    ["apps/admin/features", true],
    ["apps/admin/lib", true],
  ];

  return directories.flatMap(([directory, allowVitestFiles]) => {
    if (!existsSync(directory)) return [];

    return collectSourceFiles(directory).flatMap((path) => {
      if (allowVitestFiles && isVitestFile(path)) return [];

      return importSpecifiers(readFileSync(path, "utf8"))
        .filter((specifier) => specifier.includes("/tests/fixtures/"))
        .map((specifier) => formatViolation(path, specifier));
    });
  });
}

function findViteArtifacts() {
  const isViteArtifact = (name) => {
    const lowerName = name.toLowerCase();
    return (
      lowerName.startsWith("vite.config.") || viteArtifactNames.has(lowerName)
    );
  };
  const rootArtifacts = readdirSync(".", { withFileTypes: true })
    .filter((entry) => entry.isFile() && isViteArtifact(entry.name))
    .map((entry) => formatViolation(entry.name, entry.name));

  return rootArtifacts.concat(
    ["apps", "packages"].flatMap((directory) =>
      collectFiles(directory, (name) => {
        return isViteArtifact(name);
      }).map((path) => formatViolation(path, basename(path))),
    ),
  );
}

for (const [path, expectedName] of workspacePackages) {
  const manifest = JSON.parse(requiredFile(path));
  assert.equal(
    manifest.name,
    expectedName,
    `Unexpected package name in ${path}`,
  );
}

for (const [path] of workspacePackages.slice(1)) {
  const configPath = join(path.replace("package.json", ""), "next.config.ts");
  const config = requiredFile(configPath);
  assert.match(
    config,
    /transpilePackages\s*:\s*\[\s*["']@travel-china\/ui["']\s*\]/,
    `Missing @travel-china/ui transpilation in ${configPath}`,
  );
}

const boundaries = [
  [
    "cross-app imports",
    appDirectories.flatMap(([directory, forbiddenImport, forbiddenDirectory]) =>
      findCrossAppImports(directory, forbiddenImport, forbiddenDirectory),
    ),
  ],
  ["deep UI imports", findDeepUiImports()],
  ["third-party implementation leaks", findThirdPartyImplementationLeaks()],
  ["hardcoded UI tokens", findHardcodedComponentTokens()],
  ["UI domain leaks", findUiDomainLeaks()],
  ["UI application imports", findUiApplicationImports()],
  ["Admin fixture isolation", findAdminFixtureImports()],
  ["Vite artifacts", findViteArtifacts()],
];

const boundaryFailures = boundaries.flatMap(([label, violations]) =>
  violations.length === 0
    ? []
    : [`${label} (${violations.length}):\n${violations.join("\n")}`],
);
assert.equal(boundaryFailures.length, 0, boundaryFailures.join("\n"));

console.log(
  `${workspacePackages.length} valid workspace packages; ${boundaries
    .map(([label, violations]) => `${label}: ${violations.length}`)
    .join("; ")}.`,
);
