import { spawnSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { isAbsolute, relative, resolve, sep } from "node:path";

function git(repository, args) {
  return spawnSync("git", args, { cwd: repository, encoding: "utf8" });
}

function repositoryRelativePath(path) {
  return path.split(sep).join("/");
}

function isOutside(base, candidate) {
  const pathFromBase = relative(base, candidate);
  return (
    !pathFromBase ||
    pathFromBase === ".." ||
    pathFromBase.startsWith(`..${sep}`) ||
    isAbsolute(pathFromBase)
  );
}

function hasGitPathspecMetacharacter(reference) {
  return [...reference].some((character) => "*?[]\\:".includes(character));
}

export function canonicalizeSddTraceReference(reference, repoRoot) {
  if (typeof reference !== "string" || !reference) {
    throw new Error("SDD source reference must be a non-empty string");
  }
  if (
    isAbsolute(reference) ||
    reference.includes("\0") ||
    hasGitPathspecMetacharacter(reference)
  ) {
    throw new Error(`unsafe Git pathspec reference: ${reference}`);
  }

  const root = resolve(repoRoot);
  const candidate = resolve(root, reference);
  const sddRoot = resolve(root, ".superpowers/sdd");
  if (isOutside(sddRoot, candidate)) {
    throw new Error(`SDD source must be below .superpowers/sdd: ${reference}`);
  }

  const canonical = repositoryRelativePath(relative(root, candidate));
  if (canonical !== reference) {
    throw new Error(`non-canonical SDD source reference: ${reference}`);
  }
  return canonical;
}

function traceReferenceValues(task) {
  return [
    ...task.source.references,
    ...task.requirements.flatMap((requirement) => requirement.sourceRefs),
  ];
}

function isSddTraceReferenceCandidate(reference) {
  if (typeof reference !== "string") return false;
  const normalizedSeparators = reference
    .replaceAll("\\", "/")
    .replace(/\/+/g, "/");
  const segments = normalizedSeparators.split("/");
  if (
    segments.some(
      (segment, index) =>
        segment === ".superpowers" && segments[index + 1] === "sdd",
    )
  ) {
    return true;
  }
  return /(?:^|\/)\.superpowers\/sdd[*?\[]/.test(reference);
}

export function closedTraceSddReferences(repoRoot) {
  const taskFiles = git(repoRoot, [
    "--literal-pathspecs",
    "ls-files",
    "--",
    ".trace/ui-foundation",
  ]);
  if (taskFiles.status !== 0) {
    throw new Error(taskFiles.stderr || "could not list UI trace tasks");
  }

  const references = new Set();
  for (const taskFile of taskFiles.stdout.trim().split("\n")) {
    if (!taskFile.endsWith("/task.json")) continue;
    const task = JSON.parse(readFileSync(resolve(repoRoot, taskFile), "utf8"));
    if (task.status !== "closed") continue;
    for (const reference of traceReferenceValues(task)) {
      if (isSddTraceReferenceCandidate(reference)) {
        references.add(canonicalizeSddTraceReference(reference, repoRoot));
      }
    }
  }
  return [...references].sort();
}

export function isTrackedSddTraceReference(reference, repoRoot) {
  const canonical = canonicalizeSddTraceReference(reference, repoRoot);
  return (
    git(repoRoot, [
      "--literal-pathspecs",
      "ls-files",
      "--error-unmatch",
      "--",
      canonical,
    ]).status === 0
  );
}

export function isIgnoredSddPath(reference, repoRoot) {
  const canonical = canonicalizeSddTraceReference(reference, repoRoot);
  return git(repoRoot, ["check-ignore", "-q", "--", canonical]).status === 0;
}
