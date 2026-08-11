import assert from "node:assert/strict";
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";

import { checkLifecycle } from "./check-ui-lifecycle.mjs";

async function createEffort(status = "claimed") {
  const root = await mkdtemp(join(tmpdir(), "travel-china-lifecycle-"));
  const effort = join(root, ".scratch/ui-foundation");
  await mkdir(join(effort, "issues"), { recursive: true });
  await writeFile(
    join(effort, "map.md"),
    `| 编号 | Ticket | 状态 | 依赖 |\n|---|---|---|---|\n| 28 | [修正](issues/28-correct.md) | ${status} | 27 |\n`,
  );
  await writeFile(
    join(effort, "issues/28-correct.md"),
    "# 修正\n\nStatus: claimed\n\nType: bugfix\n",
  );
  return { effort, root };
}

test("accepts claimed work and resolved tickets when map metadata agrees", async (t) => {
  const active = await createEffort();
  t.after(() => rm(active.root, { force: true, recursive: true }));
  assert.equal(checkLifecycle(active.effort), 1);

  await writeFile(
    join(active.effort, "map.md"),
    "| 编号 | Ticket | 状态 | 依赖 |\n|---|---|---|---|\n| 28 | [修正](issues/28-correct.md) | resolved | 27 |\n",
  );
  await writeFile(
    join(active.effort, "issues/28-correct.md"),
    "# 修正\n\nStatus: resolved\n\nType: bugfix\n",
  );
  assert.equal(checkLifecycle(active.effort), 1);
});

test("rejects a map row whose status differs from its ticket", async (t) => {
  const fixture = await createEffort("resolved");
  t.after(() => rm(fixture.root, { force: true, recursive: true }));

  assert.throws(
    () => checkLifecycle(fixture.effort),
    /Map row 28 is resolved, ticket is claimed/,
  );
});

test("rejects a duplicate ticket ID even when every numbered ticket is mapped", async (t) => {
  const fixture = await createEffort();
  t.after(() => rm(fixture.root, { force: true, recursive: true }));
  await writeFile(
    join(fixture.effort, "map.md"),
    "| 编号 | Ticket | 状态 | 依赖 |\n|---|---|---|---|\n| 28 | [修正](issues/28-correct.md) | claimed | 27 |\n| 28 | [重复](issues/28-correct.md) | claimed | 27 |\n",
  );

  assert.throws(
    () => checkLifecycle(fixture.effort),
    /duplicate ticket ID 28-correct/,
  );
});

test("rejects a duplicate map number when ticket IDs are distinct", async (t) => {
  const fixture = await createEffort();
  t.after(() => rm(fixture.root, { force: true, recursive: true }));
  await writeFile(
    join(fixture.effort, "issues/28-second.md"),
    "# 第二修正\n\nStatus: claimed\n\nType: bugfix\n",
  );
  await writeFile(
    join(fixture.effort, "map.md"),
    "| 编号 | Ticket | 状态 | 依赖 |\n|---|---|---|---|\n| 28 | [修正](issues/28-correct.md) | claimed | 27 |\n| 28 | [第二修正](issues/28-second.md) | claimed | 27 |\n",
  );

  assert.throws(
    () => checkLifecycle(fixture.effort),
    /duplicate map number 28/,
  );
});

test("does not accept a body Status line in place of top metadata", async (t) => {
  const fixture = await createEffort();
  t.after(() => rm(fixture.root, { force: true, recursive: true }));
  await writeFile(
    join(fixture.effort, "issues/28-correct.md"),
    "# 修正\n\nType: bugfix\n\n## Notes\n\nStatus: claimed\n",
  );

  assert.throws(
    () => checkLifecycle(fixture.effort),
    /first metadata field must be Status/,
  );
});
