// `store order delete <id>` declares an integer argument and `pet find-by-status [limit]` an optional
// integer one with the default 10. An integer argument reaches the action as a number, a default has
// the same type, and a value that is not a whole number is bad user input reported before the action
// runs. (The Go examples deliver these as int64; every framework hands the action the argument's type.)
import { test } from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import path from "node:path";

const cli = path.join(path.dirname(fileURLToPath(import.meta.url)), "..", "dist", "index.js");
const { FORCE_COLOR: _forceColor, ...baseEnv } = process.env;

function petstore(...args) {
  const r = spawnSync(process.execPath, [cli, ...args], { encoding: "utf8", env: { ...baseEnv, NO_COLOR: "1" } });
  return { code: r.status, out: r.stdout, all: r.stdout + r.stderr };
}

const ok = [
  ["a required integer argument", ["store", "order", "delete", "42"], "id: 42\n"],
  ["leading zeros are parsed", ["store", "order", "delete", "007"], "id: 7\n"],
  ["zero is a value", ["store", "order", "delete", "0"], "id: 0\n"],
  ["an optional integer argument", ["pet", "find-by-status", "3", "--status", "available"], "limit: 3\n"],
  ["the default has the integer type", ["pet", "find-by-status", "--status", "available"], "limit: 10\n"],
];
for (const [name, args, want] of ok) {
  test(`integer argument: ${name}`, () => {
    const r = petstore(...args);
    assert.equal(r.code, 0, r.all);
    assert.ok(r.out.includes(want), `expected ${JSON.stringify(want)} in ${JSON.stringify(r.out)}`);
  });
}

for (const bad of ["abc", "1.5"]) {
  for (const args of [["store", "order", "delete", bad], ["pet", "find-by-status", bad, "--status", "available"]]) {
    test(`not an integer: ${args.join(" ")}`, () => {
      const r = petstore(...args);
      assert.equal(r.code, 2, r.all);
      assert.ok(r.all.includes(`argument: ${bad} (expected an integer)`), r.all);
      assert.ok(!r.out.includes("invoked"), r.all);
    });
  }
}
