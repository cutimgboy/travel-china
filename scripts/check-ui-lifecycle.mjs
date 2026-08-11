import assert from "node:assert/strict";
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { basename, join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const allowedStatuses = new Set([
  "needs-triage",
  "needs-info",
  "ready-for-agent",
  "ready-for-human",
  "wontfix",
  "claimed",
  "resolved",
]);

export function parseMapRows(source) {
  return source.split("\n").flatMap((line) => {
    const match = line.match(
      /^\|\s*(\d+)\s*\|\s*\[[^\]]+\]\(issues\/([^)]+)\.md\)\s*\|\s*([^|]+?)\s*\|/,
    );
    if (!match) return [];
    const [, number, ticketId, status] = match;
    assert.ok(number && ticketId && status);
    return [{ number, status: status.trim(), ticketId }];
  });
}

export function parseTicketStatus(source, ticketPath) {
  const lines = source.split("\n");
  assert.match(lines[0] ?? "", /^# /, `${ticketPath} must start with H1`);
  let index = 1;
  while (index < lines.length && !lines[index]?.trim()) index += 1;
  const metadata = [];
  while (index < lines.length && lines[index]?.trim()) {
    metadata.push(lines[index]);
    index += 1;
  }
  assert.ok(metadata.length > 0, `${ticketPath} is missing metadata`);
  const match = metadata[0]?.match(/^Status: (\S+)$/);
  assert.ok(match?.[1], `${ticketPath} first metadata field must be Status`);
  assert.deepEqual(
    metadata.filter((line) => line.startsWith("Status:")),
    [metadata[0]],
    `${ticketPath} must contain one top Status field`,
  );
  assert.ok(
    allowedStatuses.has(match[1]),
    `${ticketPath} has unsupported Status: ${match[1]}`,
  );
  return match[1];
}

export function checkLifecycle(effortDirectory) {
  const mapPath = join(effortDirectory, "map.md");
  const issuesDirectory = join(effortDirectory, "issues");
  assert.ok(existsSync(mapPath), `Missing lifecycle map: ${mapPath}`);
  assert.ok(
    existsSync(issuesDirectory),
    `Missing issues directory: ${issuesDirectory}`,
  );

  const rows = parseMapRows(readFileSync(mapPath, "utf8"));
  const mappedTickets = new Set();
  const mapNumbers = new Set();
  for (const row of rows) {
    assert.ok(
      !mappedTickets.has(`${row.ticketId}.md`),
      `duplicate ticket ID ${row.ticketId}`,
    );
    assert.ok(
      !mapNumbers.has(row.number),
      `duplicate map number ${row.number}`,
    );
    assert.match(
      row.ticketId,
      new RegExp(`^${row.number}-`),
      `Map row ${row.number} links the wrong ticket ${row.ticketId}`,
    );
    assert.ok(
      allowedStatuses.has(row.status),
      `Map row ${row.number} has unsupported status ${row.status}`,
    );
    const ticketPath = join(issuesDirectory, `${row.ticketId}.md`);
    assert.ok(
      existsSync(ticketPath),
      `Map row ${row.number} misses ${ticketPath}`,
    );
    const ticketStatus = parseTicketStatus(
      readFileSync(ticketPath, "utf8"),
      ticketPath,
    );
    assert.equal(
      row.status,
      ticketStatus,
      `Map row ${row.number} is ${row.status}, ticket is ${ticketStatus}`,
    );
    mappedTickets.add(`${row.ticketId}.md`);
    mapNumbers.add(row.number);
  }

  const issueFiles = readdirSync(issuesDirectory).filter((name) =>
    /^\d+-.*\.md$/.test(name),
  );
  assert.deepEqual(
    [...mappedTickets].sort(),
    issueFiles.sort(),
    "Every numbered ticket must have exactly one map row",
  );
  return rows.length;
}

function isMainModule() {
  return (
    process.argv[1] !== undefined &&
    import.meta.url === pathToFileURL(process.argv[1]).href
  );
}

if (isMainModule()) {
  const effortDirectory = process.argv[2] ?? ".scratch/ui-foundation";
  const count = checkLifecycle(effortDirectory);
  console.log(
    `${count} ${basename(effortDirectory)} map rows match ticket lifecycle metadata.`,
  );
}
