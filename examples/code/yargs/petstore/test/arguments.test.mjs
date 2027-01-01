// Integration tests for positional arguments in the generated yargs CLI: which ones are mandatory,
// and how arguments after `--` reach the action. They drive the built CLI (`npm test` builds it).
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

// BadUserInput exit code from the spec's global exit codes.
const BAD_USER_INPUT = 2;

// The spec marks these positional arguments `required: false`, so the command must run without them.
test("optional positional arguments may be omitted", () => {
  for (const args of [["list"], ["pet", "add"], ["pet", "update"], ["user", "create"], ["store", "order", "place"]]) {
    const { code, out, err } = petstore(...args);
    assert.equal(code, 0, `petstore ${args.join(" ")}: exit ${code}; stderr: ${err}; stdout: ${out}`);
    assert.ok(out.includes(`petstore ${args.join(" ")} invoked`), `petstore ${args.join(" ")}: ${JSON.stringify(out)}`);
  }
});

test("optional positional arguments may be supplied", () => {
  const { code, out } = petstore("pet", "add", "./rex.json", "--name", "Rex");
  assert.equal(code, 0);
  assert.ok(out.includes("petstore pet add invoked"));
});

// Required positional arguments are enforced by the generated handler (yargs would check them before
// reading the values after `--`), reported through the usage output with the BadUserInput exit code.
test("required positional arguments are enforced", () => {
  for (const args of [["store", "order", "delete"], ["pet", "upload-image", "--id", "1"], ["user", "create-with-list"]]) {
    const { code, out } = petstore(...args);
    assert.equal(code, BAD_USER_INPUT, `petstore ${args.join(" ")} should exit ${BAD_USER_INPUT}, got ${code}`);
    assert.ok(!out.includes("invoked"), `the action must not run when a required argument is missing: ${JSON.stringify(out)}`);
    assert.ok(out.includes("missing required argument"), `expected the missing argument message in ${JSON.stringify(out)}`);
  }
  const ok = petstore("store", "order", "delete", "7");
  assert.equal(ok.code, 0);
  assert.ok(ok.out.includes("petstore store order delete invoked"));
});

// `list` declares a passthrough argument: everything after `--`, handed to the action untouched.
test("passthrough arguments are collected after --", () => {
  const { code, out } = petstore("list", "--", "--foo", "bar");
  assert.equal(code, 0);
  assert.ok(out.includes('passthrough: ["--foo","bar"]'), JSON.stringify(out));
});

test("passthrough arguments are literal strings", () => {
  // numeric-looking values must not be coerced: "007" stays "007", "1e3" stays "1e3"
  const { out } = petstore("list", "--", "007", "1e3", "0x10", "-n", "9", "true");
  assert.ok(out.includes('passthrough: ["007","1e3","0x10","-n","9","true"]'), JSON.stringify(out));
});

test("passthrough arguments do not swallow flags before --", () => {
  const { code, out } = petstore("-vv", "list", "--", "-v");
  assert.equal(code, 0);
  assert.ok(out.includes("verbosity: 2\n"), `flags before -- are parsed: ${JSON.stringify(out)}`);
  assert.ok(out.includes('passthrough: ["-v"]'), `flags after -- are not: ${JSON.stringify(out)}`);
});

// The action decides whether passthrough arguments are required: the generated code only reports what
// was given (an empty list when nothing was), so custom validation in the action is never pre-empted.
test("no passthrough arguments reach the action as an empty list", () => {
  const { code, out } = petstore("list");
  assert.equal(code, 0);
  assert.ok(!out.includes("passthrough:"), JSON.stringify(out));
});

// ---------------------------------------------------------------------------------------------
// `petstore pet tag <id> <tags...> -- <arguments>` declares every kind of positional argument: a
// required one, a required variadic one that collects every remaining positional value, and a
// passthrough one that collects everything after `--`. The Go examples run the same scenarios.

// What the action printed, minus the "<command> invoked" line and the verbosity details.
function argumentLines(out) {
  return out
    .trim()
    .split("\n")
    .filter((l) => l && !l.endsWith(" invoked") && !l.startsWith("verbosity:") && !l.startsWith("request "));
}

const kinds = [
  { name: "required and one variadic value", args: ["pet", "tag", "7", "a"], want: ["id: 7", 'tags: ["a"]'] },
  { name: "variadic collects every remaining value", args: ["pet", "tag", "7", "a", "b", "c"], want: ["id: 7", 'tags: ["a","b","c"]'] },
  { name: "passthrough after --", args: ["pet", "tag", "7", "a", "b", "c", "--", "--timeout", "5s"], want: ["id: 7", 'tags: ["a","b","c"]', 'passthrough: ["--timeout","5s"]'] },
  { name: "passthrough values stay literal", args: ["pet", "tag", "7", "a", "--", "007", "1e3", "0x10", "-v", "true"], want: ["id: 7", 'tags: ["a"]', 'passthrough: ["007","1e3","0x10","-v","true"]'] },
  { name: "a second -- is a literal passthrough value", args: ["pet", "tag", "7", "a", "--", "--", "z"], want: ["id: 7", 'tags: ["a"]', 'passthrough: ["--","z"]'] },
  { name: "nothing after --", args: ["pet", "tag", "7", "a", "--"], want: ["id: 7", 'tags: ["a"]'] },
  { name: "only passthrough, no positionals", args: ["list", "--", "--foo", "bar"], want: ['passthrough: ["--foo","bar"]'] },
  { name: "no arguments at all", args: ["list"], want: [] },
  // flags are parsed up to `--` and left alone after it; variadic values may sit among the flags
  { name: "flags before the command", args: ["-vv", "pet", "tag", "7", "a", "b"], want: ["id: 7", 'tags: ["a","b"]'], verbosity: 2 },
  { name: "flags between positional values", args: ["pet", "tag", "7", "-v", "a", "b"], want: ["id: 7", 'tags: ["a","b"]'], verbosity: 1 },
  { name: "flags after the positional values", args: ["pet", "tag", "7", "a", "b", "-vvv"], want: ["id: 7", 'tags: ["a","b"]'], verbosity: 3 },
  { name: "flags after -- are passthrough values", args: ["-vv", "pet", "tag", "7", "a", "b", "--", "-v"], want: ["id: 7", 'tags: ["a","b"]', 'passthrough: ["-v"]'], verbosity: 2 },
  { name: "--verbose after -- is not parsed either", args: ["pet", "tag", "7", "a", "--", "--verbose"], want: ["id: 7", 'tags: ["a"]', 'passthrough: ["--verbose"]'], verbosity: 0 },
];

for (const k of kinds) {
  test(`argument kinds: ${k.name}`, () => {
    const { code, out, err } = petstore(...k.args);
    assert.equal(code, 0, `exit code ${code}; stderr: ${err}; stdout: ${out}`);
    assert.deepEqual(argumentLines(out), k.want, `output: ${JSON.stringify(out)}`);
    if (k.verbosity) {
      assert.ok(out.includes(`verbosity: ${k.verbosity}\n`), `expected verbosity ${k.verbosity} in ${JSON.stringify(out)}`);
    } else if (k.verbosity === 0) {
      assert.ok(!out.includes("verbosity:"), JSON.stringify(out));
    }
  });
}

// yargs enforces the <id> and <tags..> in the command string itself (a missing required positional is
// reported with the usage text and the BadUserInput exit code); `minItems` and passthrough
// requirements are left to the action.
test("a missing required variadic argument is enforced by yargs", () => {
  for (const args of [["pet", "tag"], ["pet", "tag", "7"]]) {
    const { code, out } = petstore(...args);
    assert.equal(code, BAD_USER_INPUT, `petstore ${args.join(" ")}: exit ${code}`);
    assert.ok(!out.includes("invoked"), JSON.stringify(out));
  }
});

// A required flag is enforced by yargs' demandOption, or by the generated handler when the flag has an
// alternative source (`pet get --id` can come from $PETSTORE_PET_ID). yargs words that error "Missing
// required argument: id" for one flag and "Missing required arguments: ..." for several, and both are
// user input errors. The handler checks for unknown arguments first, so an unknown flag is reported
// ahead of a missing one.
test("missing required flags exit with the BadUserInput code", () => {
  const cases = [
    [["pet", "get"], /Missing required argument/],
    [["-v", "pet", "get"], /Missing required argument/],
    [["pet", "get", "--help-me"], /Unknown arguments?: help-me/],
  ];
  for (const [args, message] of cases) {
    const { code, out } = petstore(...args);
    assert.equal(code, BAD_USER_INPUT, `petstore ${args.join(" ")} should exit ${BAD_USER_INPUT}, got ${code}`);
    assert.ok(!out.includes("invoked"), `the action must not run when a required flag is missing: ${JSON.stringify(out)}`);
    assert.ok(message.test(out), `expected ${message} in ${JSON.stringify(out)}`);
  }
  const ok = petstore("pet", "get", "--id", "7");
  assert.equal(ok.code, 0);
  assert.ok(ok.out.includes("petstore pet get invoked"));
});

// yargs' own validation failures all reach the generated fail handler without an Error object, and
// every one of them is a user mistake: a value outside a flag's choices ("Invalid values"), too few
// positional arguments and a missing group subcommand, as well as a missing required flag.
test("yargs validation failures exit with the BadUserInput code", () => {
  const cases = [
    [["pet", "add", "--status", "bogus"], "Invalid values"],
    [["pet", "find-by-status", "--status", "nope"], "Invalid values"],
    [["pet", "tag", "7"], "missing required argument"],
    [["pet"], "Not enough non-option arguments"],
    [["pet", "get"], "Missing required argument"],
  ];
  for (const [args, message] of cases) {
    const { code, out } = petstore(...args);
    assert.equal(code, BAD_USER_INPUT, `petstore ${args.join(" ")} should exit ${BAD_USER_INPUT}, got ${code}`);
    assert.ok(out.includes(message), `petstore ${args.join(" ")}: expected ${JSON.stringify(message)} in ${JSON.stringify(out)}`);
    assert.ok(!out.includes("invoked"), `the action must not run: ${JSON.stringify(out)}`);
  }
});

// Generated yargs CLIs are strict by default (`ocli gen cli --strict`, on unless `--strict=false`): input
// yargs would otherwise ignore is a user mistake, as it is in the cobra and urfave/cli CLIs.
test("unknown flags, unknown commands and non-numeric numbers are user input errors", () => {
  const cases = [
    [["pet", "get", "--id", "7", "--bogus"], "Unknown argument"],
    [["pet", "get", "--id", "7", "-x"], "Unknown argument"],
    [["nosuchcommand"], "unknown command"],
    [["pet", "nosuch"], "unknown command"],
    [["pet", "get", "--id", "abc"], "expected an integer"],
    [["pet", "get", "--id", "1.5"], "expected an integer"],
  ];
  for (const [args, message] of cases) {
    const { code, out } = petstore(...args);
    assert.equal(code, BAD_USER_INPUT, `petstore ${args.join(" ")} should exit ${BAD_USER_INPUT}, got ${code}`);
    assert.ok(out.includes(message), `petstore ${args.join(" ")}: expected ${JSON.stringify(message)} in ${JSON.stringify(out)}`);
    assert.ok(!out.includes("invoked"), `the action must not run: ${JSON.stringify(out)}`);
  }
});

// Strict mode must not reject valid input: values
// after `--` are never parsed, and global flags work around the command.
test("strict mode accepts valid input", () => {
  for (const args of [
    ["pet", "tag", "7", "a", "--", "--not-a-flag", "x"],
    ["-vv", "pet", "get", "--id", "7"],
    ["pet", "get", "--id=7", "-v"],
    ["pet", "get", "--id", "7", "--help"],
  ]) {
    const { code, out, err } = petstore(...args);
    assert.equal(code, 0, `petstore ${args.join(" ")}: exit ${code}; stderr: ${err}; stdout: ${out}`);
  }
});

// A mistyped subcommand names the bad token and prints the usage of the group it was typed under.
test("an unknown subcommand is reported by name", () => {
  for (const [args, token, usage] of [
    [["pett"], 'unknown command "pett"', "AVAILABLE COMMANDS"],
    [["pet", "nope"], 'unknown command "nope"', "petstore pet {command}"],
  ]) {
    const { code, out } = petstore(...args);
    assert.equal(code, BAD_USER_INPUT, `petstore ${args.join(" ")}: ${JSON.stringify(out)}`);
    assert.ok(out.includes(token), `petstore ${args.join(" ")}: ${JSON.stringify(out)}`);
    assert.ok(out.includes(usage), `petstore ${args.join(" ")}: ${JSON.stringify(out)}`);
  }
});

// A value no positional argument can take is an unknown argument; the action never runs.
test("extra positional values are rejected", () => {
  for (const args of [
    ["list", "foo"],
    ["list", "foo"],
    ["store", "order", "delete", "7", "extra"],
    ["store", "inventory", "extra"],
    ["pet", "get", "--id", "7", "extra"],
    ["pet", "upload-image", "f.png", "more", "--id", "7"],
  ]) {
    const { code, out } = petstore(...args);
    assert.equal(code, BAD_USER_INPUT, `petstore ${args.join(" ")}: ${JSON.stringify(out)}`);
    assert.ok(out.includes("unknown argument"), `petstore ${args.join(" ")}: ${JSON.stringify(out)}`);
    assert.ok(!out.includes("invoked"), `the action must not run: ${JSON.stringify(out)}`);
  }
});

// `--help` after `--` is data for the passthrough argument, not a request for help, so it must not hide
// an unknown argument; as a flag it still wins.
test("--help after -- does not print help", () => {
  const bad = petstore("list", "extra", "--", "--help");
  assert.equal(bad.code, BAD_USER_INPUT, JSON.stringify(bad.out));
  assert.ok(bad.out.includes('unknown argument "extra"'), JSON.stringify(bad.out));
  const help = petstore("list", "extra", "--help");
  assert.equal(help.code, 0, JSON.stringify(help.out));
  assert.ok(!help.out.includes("unknown argument"), JSON.stringify(help.out));
});

// `--` only ends the options: for a command without a passthrough argument, the values after it are
// positional values, so a file name that looks like a flag can still be given.
test("values after -- bind to positionals when there is no passthrough argument", () => {
  for (const args of [["pet", "add", "--", "-rex.json"], ["pet", "add", "-n", "Rex", "--", "-rex.json"]]) {
    const { code, out } = petstore(...args);
    assert.equal(code, 0, JSON.stringify(out));
    assert.ok(out.includes("path-to-req-body: -rex.json"), JSON.stringify(out));
  }
  const extra = petstore("pet", "add", "--", "a.json", "b.json");
  assert.equal(extra.code, BAD_USER_INPUT, JSON.stringify(extra.out));
  assert.ok(extra.out.includes('unknown argument "b.json"'), JSON.stringify(extra.out));
});

// A required positional given only after `--` still counts as given.
test("a required positional may follow --", () => {
  const { code, out } = petstore("store", "order", "delete", "--", "7");
  assert.equal(code, 0, JSON.stringify(out));
  assert.ok(out.includes("petstore store order delete invoked"), JSON.stringify(out));
});

// The whole unknown value is quoted, even when it contains a space.
test("an unknown subcommand with a space is quoted whole", () => {
  const { code, out } = petstore("no such");
  assert.equal(code, BAD_USER_INPUT, JSON.stringify(out));
  assert.ok(out.includes('unknown command "no such"'), JSON.stringify(out));
});

// An unknown argument is quoted as the user typed it: yargs would otherwise turn `1e3` into 1000.
test("an unknown argument keeps its typed form", () => {
  const { code, out } = petstore("store", "inventory", "1e3");
  assert.equal(code, BAD_USER_INPUT, JSON.stringify(out));
  assert.ok(out.includes('unknown argument "1e3"'), JSON.stringify(out));
  // and a string argument keeps leading zeros
  const bound = petstore("pet", "add", "--", "007");
  assert.ok(bound.out.includes("path-to-req-body: 007"), JSON.stringify(bound.out));
});

// A positional argument is not an option: giving its name as a flag does not supply it.
test("a positional argument cannot be given as a flag", () => {
  for (const args of [["store", "order", "delete", "--id=7"], ["store", "order", "delete", "--id", "7"], ["pet", "add", "--path-to-req-body=x.json"]]) {
    const { code, out } = petstore(...args);
    assert.equal(code, BAD_USER_INPUT, `petstore ${args.join(" ")}: ${JSON.stringify(out)}`);
    assert.ok(!out.includes("invoked"), `the action must not run: ${JSON.stringify(out)}`);
  }
  const ok = petstore("store", "order", "delete", "-1");
  assert.equal(ok.code, 0, JSON.stringify(ok.out));
});

// Help is detected in the tokens given to run(), not in the host process's own arguments: an embedded
// invocation with bad input must fail even when the process was started with --help.
test("the host process's --help does not hide an embedded run's error", () => {
  const dist = path.join(path.dirname(cli), "gencli", "run.gen.js");
  const actions = path.join(path.dirname(cli), "actions.js");
  const code = `
    import { run } from ${JSON.stringify(dist)};
    import { Actions } from ${JSON.stringify(actions)};
    await run(["node", "petstore", "store", "order", "delete", "7", "extra"], new Actions());
  `;
  const result = spawnSync(process.execPath, ["--input-type=module", "-e", code, "--", "--help"], { encoding: "utf8", env: plainEnv });
  assert.equal(result.status, BAD_USER_INPUT, `${result.stdout}${result.stderr}`);
  assert.ok(result.stdout.includes('unknown argument "extra"'), result.stdout);
});

// An integer positional rejects a fractional value, with or without `--`, as an integer flag does.
test("an integer positional argument must be an integer", () => {
  for (const args of [["store", "order", "delete", "1.5"], ["store", "order", "delete", "--", "1.5"], ["store", "order", "delete", "abc"]]) {
    const { code, out } = petstore(...args);
    assert.equal(code, BAD_USER_INPUT, `petstore ${args.join(" ")}: ${JSON.stringify(out)}`);
    assert.ok(out.includes("expected an integer"), `petstore ${args.join(" ")}: ${JSON.stringify(out)}`);
    assert.ok(!out.includes("invoked"), `the action must not run: ${JSON.stringify(out)}`);
  }
  for (const args of [["store", "order", "delete", "7"], ["store", "order", "delete", "-1"]]) {
    assert.equal(petstore(...args).code, 0, args.join(" "));
  }
});
