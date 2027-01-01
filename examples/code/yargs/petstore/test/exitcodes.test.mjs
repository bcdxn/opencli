// The spec names three extra exit codes under global.exitCodes (PET_NOT_FOUND, RATE_LIMITED and
// INVALID_PET_ID). The generator turns each into an `ExitCode` entry, and `pet get` throws them for a
// few stand-in IDs, so the process really exits with the named code.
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
  { args: ["pet", "get", "--id", "404"], code: 3, message: "no pet exists with ID 404" },
  { args: ["pet", "get", "--id", "429"], code: 4, message: "rate limit exceeded" },
  { args: ["pet", "get", "--id", "0"], code: 65, message: "the pet ID must be a positive integer" },
  { args: ["pet", "get", "--id=-5"], code: 65, message: "the pet ID must be a positive integer" },
  // INVALID_PET_ID shares BAD_USER_INPUT_ERROR with the built-in code 2, which generated validation
  // keeps using.
  { args: ["pet", "get", "--id", "abc"], code: 2, message: "" },
  { args: ["pet", "get", "--id", "7"], code: 0, message: "petstore pet get invoked" },
];

for (const { args, code, message } of cases) {
  test(`petstore ${args.join(" ")} exits ${code}`, () => {
    const result = petstore(...args);
    assert.equal(result.code, code, `stdout: ${result.out}; stderr: ${result.err}`);
    assert.ok(result.out.includes(message), `expected ${JSON.stringify(message)} in ${JSON.stringify(result.out)}`);
  });
}
