// Integration tests for the flag information in generated help: the global flags section, required
// flags and alternative sources. They drive the built CLI (`npm run build` first, or just `npm test`).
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
  {
    name: "root help lists global flags",
    args: ["--help"],
    want: ["GLOBAL FLAGS", "-v, --verbose count", "increase output verbosity"],
  },
  { name: "group help lists global flags", args: ["pet", "--help"], want: ["GLOBAL FLAGS", "--verbose"] },
  {
    name: "a required flag is marked required",
    args: ["pet", "get", "--help"],
    want: ["--id integer", "(required)", "GLOBAL FLAGS"],
  },
  {
    name: "alternative sources are listed",
    args: ["user", "login", "--help"],
    want: ["[env: PETSTORE_USER, file: $.auth.user]", "[env: PETSTORE_PASS, file: $.auth.pass]"],
  },
];

for (const c of cases) {
  test(`help: ${c.name}`, () => {
    const { out } = petstore(...c.args);
    for (const want of c.want) {
      assert.ok(out.includes(want), `expected "${want}" in ${JSON.stringify(out)}`);
    }
  });
}

test("help: a flag without notes gets none, and the global section appears once", () => {
  const { out } = petstore("pet", "delete", "--help");
  // The global `--include` flag declares an alternative source, so only the command's own flags
  // (the text above the global section) are checked.
  const [commandFlags] = out.split("GLOBAL FLAGS");
  assert.ok(!commandFlags.includes("[env:"), `unexpected alternative sources in ${JSON.stringify(out)}`);
  assert.equal(out.split("GLOBAL FLAGS").length - 1, 1);
});

test("usage after a bad invocation lists global flags too", () => {
  const { err, out } = petstore("pet", "get");
  const text = out + err;
  assert.ok(text.includes("GLOBAL FLAGS"), `expected the global flags in ${JSON.stringify(text)}`);
});
