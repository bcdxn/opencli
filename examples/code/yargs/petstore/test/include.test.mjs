// The global, repeatable `--include` flag takes string choices (tags, category) and may also come from
// $PETSTORE_INCLUDE. It is a list of the generated PetstoreInclude enum: every value is checked, whether
// it comes from the command line or the environment, and a bad one is a user input error. The flag is
// given after the subcommand: yargs reads a repeatable (array) option greedily, so placed before it,
// the option would swallow the subcommand words as values.
import { test } from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import path from "node:path";

const cli = path.join(path.dirname(fileURLToPath(import.meta.url)), "..", "dist", "index.js");
const { FORCE_COLOR: _forceColor, PETSTORE_INCLUDE: _include, ...baseEnv } = process.env;

function petstore(env, ...args) {
  const result = spawnSync(process.execPath, [cli, ...args], {
    encoding: "utf8",
    env: { ...baseEnv, NO_COLOR: "1", ...env },
  });
  return { code: result.status, out: result.stdout, all: result.stdout + result.stderr };
}

const cases = [
  { name: "no value", env: {}, args: ["store", "inventory"], code: 0, include: "" },
  { name: "single value", env: {}, args: ["store", "inventory", "--include", "tags"], code: 0, include: "include: tags" },
  { name: "repeated, in order", env: {}, args: ["store", "inventory", "--include", "tags", "--include", "category"], code: 0, include: "include: tags,category" },
  { name: "equals syntax", env: {}, args: ["store", "inventory", "--include=category"], code: 0, include: "include: category" },
  { name: "top level command", env: {}, args: ["list", "--include", "tags"], code: 0, include: "include: tags" },
  { name: "from the environment", env: { PETSTORE_INCLUDE: "tags" }, args: ["store", "inventory"], code: 0, include: "include: tags" },
  { name: "command line wins over the environment", env: { PETSTORE_INCLUDE: "tags" }, args: ["store", "inventory", "--include", "category"], code: 0, include: "include: category" },
  { name: "invalid value", env: {}, args: ["store", "inventory", "--include", "bogus"], code: 2, message: "bogus" },
  { name: "one invalid value among valid ones", env: {}, args: ["store", "inventory", "--include", "tags", "--include", "bogus"], code: 2, message: "bogus" },
  { name: "invalid value from the environment", env: { PETSTORE_INCLUDE: "bogus" }, args: ["store", "inventory"], code: 2, message: "invalid value for --include flag: bogus" },
];

for (const { name, env, args, code, include, message } of cases) {
  test(`--include: ${name}`, () => {
    const r = petstore(env, ...args);
    assert.equal(r.code, code, r.all);
    if (code !== 0) {
      assert.ok(!r.out.includes("invoked"), `the action must not run: ${r.all}`);
      assert.ok(r.all.includes(message), `expected ${JSON.stringify(message)} in ${JSON.stringify(r.all)}`);
    } else if (include) {
      assert.ok(r.out.includes(include + "\n"), `expected ${JSON.stringify(include)} in ${JSON.stringify(r.out)}`);
    } else {
      assert.ok(!r.out.includes("include:"), r.out);
    }
  });
}
