// The spec gives `pet add`'s optional path-to-req-body argument the default ./pet.json (and omits its
// type, which then defaults to string): the action receives the default when the argument is left out,
// and the value given on the command line otherwise. Help shows the default.
import { test } from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import path from "node:path";

const cli = path.join(path.dirname(fileURLToPath(import.meta.url)), "..", "dist", "index.js");
const { FORCE_COLOR: _forceColor, ...baseEnv } = process.env;
const plainEnv = { ...baseEnv, NO_COLOR: "1" };

function petstore(...args) {
  const result = spawnSync(process.execPath, [cli, ...args], { encoding: "utf8", env: plainEnv });
  return { code: result.status, out: result.stdout, err: result.stderr };
}

const cases = [
  { name: "default applies when the argument is omitted", args: ["pet", "add"], want: ["petstore pet add invoked", "path-to-req-body: ./pet.json"] },
  { name: "a given value replaces the default", args: ["pet", "add", "./rex.json"], want: ["path-to-req-body: ./rex.json"], notWant: ["./pet.json"] },
  { name: "the default applies next to flags", args: ["pet", "add", "--name", "Rex"], want: ["path-to-req-body: ./pet.json"] },
  { name: "an argument without a default stays empty", args: ["pet", "update"], want: ["petstore pet update invoked"], notWant: ["path-to-req-body:"] },
  { name: "help shows the default", args: ["pet", "add", "--help"], want: ["path-to-req-body", '(default "./pet.json")'] },
];

for (const { name, args, want = [], notWant = [] } of cases) {
  test(`argument default: ${name}`, () => {
    const { code, out, err } = petstore(...args);
    assert.equal(code, 0, `exit ${code}; stderr: ${err}; stdout: ${out}`);
    for (const w of want) assert.ok(out.includes(w), `expected ${JSON.stringify(w)} in ${JSON.stringify(out)}`);
    for (const w of notWant) assert.ok(!out.includes(w), `did not expect ${JSON.stringify(w)} in ${JSON.stringify(out)}`);
  });
}
