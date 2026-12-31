// `pet find-by-tags --page-size` is an integer flag whose choices are 10, 25 and 50, and it can also
// come from $PETSTORE_PAGE_SIZE. A value that is not one of them is bad user input, whether it is given
// on the command line or by the environment; a flag that is not given is not checked, and the command
// line wins over the environment.
import { test } from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import path from "node:path";

const cli = path.join(path.dirname(fileURLToPath(import.meta.url)), "..", "dist", "index.js");
const { FORCE_COLOR: _forceColor, PETSTORE_PAGE_SIZE: _size, ...baseEnv } = process.env;

function petstore(env, ...args) {
  const r = spawnSync(process.execPath, [cli, ...args], { encoding: "utf8", env: { ...baseEnv, NO_COLOR: "1", ...env } });
  return { code: r.status, out: r.stdout, all: r.stdout + r.stderr };
}

const ok = [
  ["a choice", {}, ["pet", "find-by-tags", "--page-size", "25"], "page-size: 25\n"],
  ["another choice, equals syntax", {}, ["pet", "find-by-tags", "--page-size=50"], "page-size: 50\n"],
  ["from the environment", { PETSTORE_PAGE_SIZE: "10" }, ["pet", "find-by-tags"], "page-size: 10\n"],
  ["the command line wins over a bad environment value", { PETSTORE_PAGE_SIZE: "7" }, ["pet", "find-by-tags", "--page-size", "25"], "page-size: 25\n"],
];
for (const [name, env, args, want] of ok) {
  test(`--page-size: ${name}`, () => {
    const r = petstore(env, ...args);
    assert.equal(r.code, 0, r.all);
    assert.ok(r.out.includes(want), `expected ${JSON.stringify(want)} in ${JSON.stringify(r.out)}`);
  });
}

test("--page-size: not given", () => {
  const r = petstore({}, "pet", "find-by-tags");
  assert.equal(r.code, 0, r.all);
  assert.ok(r.out.includes("invoked") && !r.out.includes("page-size:"), r.all);
});

const bad = [
  ["not a choice", {}, ["pet", "find-by-tags", "--page-size", "7"]],
  ["zero is not a choice", {}, ["pet", "find-by-tags", "--page-size", "0"]],
  ["not a choice, from the environment", { PETSTORE_PAGE_SIZE: "7" }, ["pet", "find-by-tags"]],
];
for (const [name, env, args] of bad) {
  test(`--page-size: ${name}`, () => {
    const r = petstore(env, ...args);
    assert.equal(r.code, 2, r.all);
    assert.ok(r.all.includes("page-size"), r.all);
    assert.ok(!r.out.includes("invoked"), `the action must not run: ${r.all}`);
  });
}
