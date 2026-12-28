// Integration tests for the global, count-typed `--verbose` / `-v` flag. They drive the built CLI
// (`npm run build` first, or just `npm test`) the way a user would and check what the actions print.
import { test } from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import path from "node:path";

const cli = path.join(path.dirname(fileURLToPath(import.meta.url)), "..", "dist", "index.js");

// Help output is asserted as plain text, so keep a color setting in the caller's environment (e.g.:
// FORCE_COLOR, which `node --test` and some IDE runners set) from wrapping it in ANSI escape codes.
const { FORCE_COLOR: _forceColor, ...baseEnv } = process.env;
const plainEnv = { ...baseEnv, NO_COLOR: "1" };

function petstore(...args) {
  const result = spawnSync(process.execPath, [cli, ...args], { encoding: "utf8", env: plainEnv });
  return { code: result.status, out: result.stdout, err: result.stderr };
}

const cases = [
  { name: "absent is zero", args: ["store", "inventory"], verbosity: 0, invoked: "petstore store inventory invoked" },
  { name: "short once", args: ["-v", "store", "inventory"], verbosity: 1, invoked: "petstore store inventory invoked" },
  { name: "short repeated as a cluster", args: ["-vvv", "store", "inventory"], verbosity: 3, invoked: "petstore store inventory invoked" },
  { name: "short repeated separately", args: ["-v", "-v", "store", "inventory"], verbosity: 2, invoked: "petstore store inventory invoked" },
  { name: "long once", args: ["--verbose", "store", "inventory"], verbosity: 1, invoked: "petstore store inventory invoked" },
  { name: "long repeated", args: ["--verbose", "--verbose", "--verbose", "store", "inventory"], verbosity: 3, invoked: "petstore store inventory invoked" },
  { name: "short and long mixed", args: ["-v", "--verbose", "-v", "store", "inventory"], verbosity: 3, invoked: "petstore store inventory invoked" },
  { name: "after the subcommand", args: ["store", "inventory", "-vv"], verbosity: 2, invoked: "petstore store inventory invoked" },
  { name: "split around the subcommand", args: ["-v", "store", "inventory", "--verbose"], verbosity: 2, invoked: "petstore store inventory invoked" },
  { name: "top level command", args: ["-vv", "list"], verbosity: 2, invoked: "petstore list invoked" },
  { name: "command with a required flag", args: ["-vv", "pet", "find-by-status", "--status", "available"], verbosity: 2, invoked: "petstore pet find-by-status invoked" },
  { name: "command with a required positional arg", args: ["-vv", "store", "order", "delete", "7"], verbosity: 2, invoked: "petstore store order delete invoked" },
  { name: "nested command with optional positional arg", args: ["pet", "add", "-vvv", "./rex.json"], verbosity: 3, invoked: "petstore pet add invoked" },
  { name: "alongside a short value flag", args: ["pet", "add", "-n", "Rex", "-vv"], verbosity: 2, invoked: "petstore pet add invoked" },
  { name: "alongside a long value flag", args: ["pet", "add", "--name", "Rex", "--verbose", "-v"], verbosity: 2, invoked: "petstore pet add invoked" },
  { name: "alongside a variadic flag", args: ["pet", "add", "-p", "a.png", "-p", "b.png", "-vv"], verbosity: 2, invoked: "petstore pet add invoked" },
];

for (const c of cases) {
  test(`verbose count: ${c.name}`, () => {
    const { code, out, err } = petstore(...c.args);
    assert.equal(code, 0, `exit code ${code}; stderr: ${err}`);
    assert.ok(out.includes(c.invoked), `expected "${c.invoked}" in ${JSON.stringify(out)}`);

    if (c.verbosity === 0) {
      assert.ok(!out.includes("verbosity:"), `expected no verbosity output, got ${JSON.stringify(out)}`);
      return;
    }
    assert.ok(out.includes(`verbosity: ${c.verbosity}\n`), `expected verbosity ${c.verbosity} in ${JSON.stringify(out)}`);
    // higher levels switch on additional detail
    assert.equal(out.includes("request details enabled"), c.verbosity >= 2);
    assert.equal(out.includes("request and response bodies enabled"), c.verbosity >= 3);
  });
}
