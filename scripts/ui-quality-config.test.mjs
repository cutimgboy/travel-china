import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import {
  canonicalizeSddTraceReference,
  closedTraceSddReferences,
  isIgnoredSddPath,
  isTrackedSddTraceReference,
} from "./ui-quality-config.mjs";

const repoRoot = fileURLToPath(new URL("../", import.meta.url));
const reviewPackage = fileURLToPath(
  new URL("./sdd-helpers/v1/review-package", import.meta.url),
);

function workflowPaths(source, event) {
  const eventStart = source.indexOf(`  ${event}:\n`);
  assert.notEqual(eventStart, -1, `missing ${event} event`);
  const nextEvent = source.indexOf("  push:\n", eventStart + 1);
  const permissions = source.indexOf("\npermissions:\n", eventStart + 1);
  const end = event === "pull_request" ? nextEvent : permissions;
  assert.notEqual(end, -1, `missing end of ${event} event`);
  return [
    ...source.slice(eventStart, end).matchAll(/^      - "([^"]+)"$/gm),
  ].map(([, path]) => path);
}

function git(cwd, args) {
  const result = spawnSync("git", args, { cwd, encoding: "utf8" });
  assert.equal(
    result.status,
    0,
    `git ${args.join(" ")} failed: ${result.stderr}`,
  );
  return result.stdout;
}

function withTemporaryGitRepository(run) {
  const repository = mkdtempSync(join(tmpdir(), "travel-china-sdd-roundtrip-"));
  try {
    git(repository, ["init"]);
    git(repository, ["config", "user.email", "quality@example.test"]);
    git(repository, ["config", "user.name", "Quality Test"]);

    const plan = "docs/superpowers/plans/roundtrip.md";
    mkdirSync(join(repository, "docs/superpowers/plans"), { recursive: true });
    writeFileSync(join(repository, plan), "# Roundtrip\n", "utf8");
    git(repository, ["add", plan]);
    git(repository, ["commit", "-m", "test: add roundtrip plan"]);

    run({
      repository,
      plan,
      commit: git(repository, ["rev-parse", "HEAD"]).trim(),
    });
  } finally {
    rmSync(repository, { recursive: true, force: true });
  }
}

test("uses one CI retry so on-first-retry tracing can produce an artifact", () => {
  const config = readFileSync(
    new URL("../playwright.config.ts", import.meta.url),
    "utf8",
  );

  assert.match(config, /retries:\s*process\.env\.CI\s*\?\s*1\s*:\s*0/);
  assert.match(config, /trace:\s*"on-first-retry"/);
});

test("runs the UI workflow when any gate-owning root or script path changes", () => {
  const workflow = readFileSync(
    new URL("../.github/workflows/ui.yml", import.meta.url),
    "utf8",
  );
  const requiredPaths = [
    "apps/**",
    "packages/**",
    "patches/**",
    "scripts/**",
    ".github/workflows/ui.yml",
    ".gitignore",
    ".scratch/ui-foundation/**",
    ".trace/ui-foundation/**",
    ".superpowers/sdd/**",
    ".prettierignore",
    "eslint.config.mjs",
    "package.json",
    "playwright.config.ts",
    "pnpm-lock.yaml",
    "pnpm-workspace.yaml",
    "prettier.config.mjs",
    "tsconfig.json",
    "turbo.json",
    "Makefile",
  ];

  for (const event of ["pull_request", "push"]) {
    const paths = workflowPaths(workflow, event);
    for (const path of requiredPaths) {
      assert.ok(paths.includes(path), `${event} paths omit ${path}`);
    }
  }
});

test("keeps durable trace sources tracked while standard SDD artifacts stay ignored", () => {
  const sddIgnore = readFileSync(
    new URL("../.superpowers/sdd/.gitignore", import.meta.url),
    "utf8",
  );
  assert.equal(sddIgnore, "*\n");

  const references = closedTraceSddReferences(repoRoot);
  assert.ok(references.length > 0, "closed traces must reference SDD sources");
  for (const reference of references) {
    assert.doesNotThrow(
      () => readFileSync(resolve(repoRoot, reference), "utf8"),
      reference,
    );
    assert.ok(
      isTrackedSddTraceReference(reference, repoRoot),
      `${reference} must be Git tracked`,
    );
  }

  for (const temporaryPath of [
    ".superpowers/sdd/2026-08-09-ui-component-library/progress.md",
    ".superpowers/sdd/2026-08-10-data-table-visual-refinement/review-example.diff",
  ]) {
    assert.ok(
      isIgnoredSddPath(temporaryPath, repoRoot),
      `${temporaryPath} must remain ignored`,
    );
  }
});

test("executes the versioned SDD review-package roundtrip in an isolated Git repository", () => {
  withTemporaryGitRepository(({ repository, plan, commit }) => {
    const before = git(repository, ["status", "--porcelain"]);
    const result = spawnSync(reviewPackage, [plan, commit, commit], {
      cwd: repository,
      encoding: "utf8",
    });

    assert.equal(result.status, 0, result.stderr);
    const workspace = join(repository, ".superpowers/sdd/roundtrip");
    const review = join(
      workspace,
      `review-${commit.slice(0, 7)}..${commit.slice(0, 7)}.diff`,
    );
    assert.equal(
      readFileSync(join(repository, ".superpowers/sdd/.gitignore"), "utf8"),
      "*\n",
    );
    assert.ok(existsSync(review), "review-package must produce its artifact");
    assert.equal(
      spawnSync("git", ["check-ignore", "-q", "--", review], {
        cwd: repository,
      }).status,
      0,
      "generated review artifact must remain ignored",
    );
    assert.equal(git(repository, ["status", "--porcelain"]), before);
  });
});

test("rejects unsafe closed-trace SDD source references before Git pathspec checks", () => {
  for (const reference of [
    ".superpowers/sdd/../outside.md",
    "./.superpowers/sdd/2026-08-09-ui-component-library/task-1-brief.md",
    ".superpowers/sdd/2026-08-09-ui-component-library/[task]-brief.md",
  ]) {
    assert.throws(
      () => canonicalizeSddTraceReference(reference, repoRoot),
      /canonical|pathspec|\.superpowers\/sdd/i,
      reference,
    );
  }
});

test("runs boundary mutations before the workspace scan without changing ui:check", () => {
  const manifest = JSON.parse(
    readFileSync(new URL("../package.json", import.meta.url), "utf8"),
  );

  assert.equal(
    manifest.scripts["check:boundaries"],
    "node --test scripts/check-frontend-boundaries.test.mjs scripts/ui-compiled-css.test.mjs scripts/ui-lifecycle.test.mjs scripts/ui-quality-config.test.mjs && node scripts/check-frontend-boundaries.mjs && node scripts/check-ui-lifecycle.mjs",
  );
  assert.equal(
    manifest.scripts["ui:check"],
    "pnpm format:check && pnpm check:boundaries && pnpm lint && pnpm typecheck && pnpm test && pnpm --filter @travel-china/ui build-storybook && pnpm build && pnpm test:visual",
  );
});

test("regenerates ignored Next declarations before isolated typechecking", () => {
  const gitignore = readFileSync(
    new URL("../.gitignore", import.meta.url),
    "utf8",
  );
  assert.match(gitignore, /^next-env\.d\.ts$/m);

  for (const app of ["web", "admin"]) {
    const manifest = JSON.parse(
      readFileSync(
        new URL(`../apps/${app}/package.json`, import.meta.url),
        "utf8",
      ),
    );
    const tsconfig = JSON.parse(
      readFileSync(new URL(`../apps/${app}/tsconfig.json`, import.meta.url)),
    );
    assert.equal(manifest.scripts.typecheck, "next typegen && tsc --noEmit");
    assert.ok(tsconfig.exclude.includes(".next/dev/**"));
  }

  const trackedDeclarations = spawnSync(
    "git",
    ["ls-files", "apps/web/next-env.d.ts", "apps/admin/next-env.d.ts"],
    { encoding: "utf8" },
  );
  assert.equal(trackedDeclarations.status, 0);
  const deletedDeclarations = spawnSync(
    "git",
    [
      "diff",
      "HEAD",
      "--name-only",
      "--diff-filter=D",
      "--",
      "apps/web/next-env.d.ts",
      "apps/admin/next-env.d.ts",
    ],
    { encoding: "utf8" },
  );
  assert.equal(deletedDeclarations.status, 0);
  const deleted = new Set(deletedDeclarations.stdout.trim().split("\n"));
  for (const tracked of trackedDeclarations.stdout.trim().split("\n")) {
    if (tracked) {
      assert.ok(deleted.has(tracked), `${tracked} remains tracked`);
    }
  }
});

test("pins lockfile generation and preserves the declared Radix patch", () => {
  const manifest = JSON.parse(
    readFileSync(new URL("../package.json", import.meta.url), "utf8"),
  );
  const prettierIgnore = readFileSync(
    new URL("../.prettierignore", import.meta.url),
    "utf8",
  );
  const lockfile = readFileSync(
    new URL("../pnpm-lock.yaml", import.meta.url),
    "utf8",
  );
  const patch = readFileSync(
    new URL("../patches/@radix-ui__react-select@2.3.7.patch", import.meta.url),
  );
  const patchHash = createHash("sha256").update(patch).digest("hex");

  assert.equal(manifest.packageManager, "pnpm@11.21.0");
  assert.match(prettierIgnore, /^pnpm-lock\.yaml$/m);
  assert.match(
    lockfile,
    new RegExp(`"@radix-ui/react-select@2\\.3\\.7": ${patchHash}`),
  );
});
