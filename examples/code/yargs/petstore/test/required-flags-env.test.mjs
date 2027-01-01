// `petstore pet get` declares a required --id flag that can also come from $PETSTORE_PET_ID. The
// environment variable satisfies the requirement, with these rules: a value of 0 is a value, an empty
// variable is the same as an unset one, a value that does not parse is an error, and the command line
// wins over the environment. (yargs words the missing-flag error differently from the Go examples.)
import { test } from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import path from "node:path";

const cli = path.join(path.dirname(fileURLToPath(import.meta.url)), "..", "dist", "index.js");
const { FORCE_COLOR: _forceColor, PETSTORE_PET_ID: _petId, ...baseEnv } = process.env;

function petstore(env, ...args) {
  const result = spawnSync(process.execPath, [cli, ...args], {
    encoding: "utf8",
    env: { ...baseEnv, NO_COLOR: "1", ...env },
  });
  return { code: result.status, out: result.stdout, err: result.stderr, all: result.stdout + result.stderr };
}

test("the environment variable alone satisfies the flag", () => {
  const r = petstore({ PETSTORE_PET_ID: "7" }, "pet", "get");
  assert.equal(r.code, 0, r.all);
  assert.ok(r.out.includes("petstore pet get invoked"), r.all);
});

test("a value of 0 counts as given", () => {
  // The example action rejects ID 0 itself (exit code 65). Reaching it proves the requirement was met
  // by the environment value, not reported as missing (exit code 2).
  const r = petstore({ PETSTORE_PET_ID: "0" }, "pet", "get");
  assert.equal(r.code, 65, r.all);
  assert.ok(r.out.includes("the pet ID must be a positive integer"), r.all);
});

test("an empty variable is not given", () => {
  const r = petstore({ PETSTORE_PET_ID: "" }, "pet", "get");
  assert.equal(r.code, 2, r.all);
  assert.ok(r.all.includes("Missing required arguments: --id"), r.all);
  assert.ok(!r.out.includes("invoked"), r.all);
});

test("an unset variable is not given", () => {
  const r = petstore({}, "pet", "get");
  assert.equal(r.code, 2, r.all);
  assert.ok(r.all.includes("Missing required arguments: --id"), r.all);
});

test("a value that does not parse is an error: abc", () => {
  const r = petstore({ PETSTORE_PET_ID: "abc" }, "pet", "get");
  assert.equal(r.code, 2, r.all);
  assert.ok(r.all.includes("invalid value for --id from $PETSTORE_PET_ID (expected integer)"), r.all);
  assert.ok(!r.out.includes("invoked"), r.all);
});

// An integer flag rejects a fractional value from the environment, as it does on the command line,
// and the error says "integer" (not "number") like the Go examples.
test("a fractional value for an integer flag is an error: 1.5", () => {
  const r = petstore({ PETSTORE_PET_ID: "1.5" }, "pet", "get");
  assert.equal(r.code, 2, r.all);
  assert.ok(r.all.includes("invalid value for --id from $PETSTORE_PET_ID (expected integer)"), r.all);
  assert.ok(!r.out.includes("invoked"), r.all);
});

test("the command line wins over the environment", () => {
  const r = petstore({ PETSTORE_PET_ID: "abc" }, "pet", "get", "--id", "9");
  assert.equal(r.code, 0, r.all);
  assert.ok(r.out.includes("petstore pet get invoked"), r.all);
});
