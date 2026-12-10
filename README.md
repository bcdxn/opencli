[![banner](./web/public/img/opengraph-image.png)](https://opencli.dev)

# OpenCLI Specification

Define your Command Line Interface (CLI) in a declarative, language-agnostic document that can be used to generate documentation and boilerplate code.

_Like OpenAPI Spec, but for your CLIs_

---

[![Go Reference](https://pkg.go.dev/badge/github.com/bcdxn/opencli.svg)](https://pkg.go.dev/github.com/bcdxn/opencli)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/13457/badge)](https://www.bestpractices.dev/projects/13457)
[![OpenCLI Compliant](https://img.shields.io/badge/OpenCLI_Spec-Compliant-brightgreen?link=https%3A%2F%2Fgithub.com%2Fbcdxn%2Fopencli)](https://opencli.dev)
[![CI](https://github.com/bcdxn/opencli/actions/workflows/ci.yaml/badge.svg)](https://github.com/bcdxn/opencli/actions/workflows/ci.yaml)
[![Codecov](https://img.shields.io/codecov/c/github/bcdxn/opencli?t=1783901154)](https://app.codecov.io/github/bcdxn/opencli)
[![Mentioned in Awesome Go](https://awesome.re/mentioned-badge.svg)](https://github.com/avelino/awesome-go)
[![GitHub Repo stars](https://img.shields.io/github/stars/bcdxn/opencli)](https://github.com/bcdxn/opencli/stargazers)

## Install the CLI

### Homebrew

```
$ brew install openclidev/tap # https://github.com/openclidev/homebrew-tap
$ brew trust openclidev/tap
$ brew install ocli
# ...
$ ocli --version
# ocli version 1.1.4
```

### Binary

You can also go to our releases page to download platform specific binaries.

## Table of Contents

- [Overview](#overview)
- [Benefits](#benefits)
- [OpenCLI CLI](#opencli-cli)
- [Live Editor](#live-editor)
- [Examples](#examples)
- [Ecosystem](#ecosystem)
- [The Spec](#the-spec)
- [Releases](#releases)
- [Inspiration](#inspiration)
- [Badges](#badges)

## Overview

OpenCLI specification is a document specification that can be used to describe CLIs. Spec-compliant documents are meant to be human-readable and enable tooling automation.

## Benefits

- Promote contract first development
- Decouple implementation of commands from the CLI Framework
- Automatically generate documentation your CLI
- Automatically generate CLI framework-specific code
- Improve LLM and agent understanding of your CLI

## OpenCLI CLI

Use the CLI to validate specs, generate docs and generate boilerplate code.

- [Markdown Docs](https://github.com/bcdxn/opencli/blob/main/docs/opencli.ocs.md)
- [OpenCLI Spec-compliant Document](https://github.com/bcdxn/opencli/blob/main/ocli.ocs.yaml)

## Live Editor

Try the live [OpenCLI Specification Editor](https://opencli.dev)

[![Editor](./web/public/img/opencli-editor-screenshot.png)](https://opencli.dev/editor)

## Examples

### Pleasantries CLI

Let's describe the following CLI

```sh
$ pleasantries greet John --language=english
# hello John
$ pleasantries farewell Jane --language=spanish
# adios Jane
```

The CLI above can be described using an OpenCLI Specification Document in YAML (or JSON):

```yaml
# cli.yaml

opencliVersion: 1.0.0-alpha.16

info:
  title: Pleasantries
  summary: A fun CLI to greet or bid farewell
  version: 1.0.0
  binary: pleasantries

commands:
  pleasantries {command} <arguments> [flags]:
    kind: group

  pleasantries greet <name> [flags]:
    summary: "Say hello"
    args:
      - name: "name"
        summary: "A name to include the greeting"
        required: true
        type: "string"
    flags:
      - name: "language"
        summary: "The language of the greeting"
        type: "string"
        choices:
          - value: "english"
          - value: "spanish"
        default: "english"

  pleasantries farewell <name> [flags]:
    summary: "Say goodbye"
    args:
      - name: "name"
        summary: "A name to include in the farewell"
        required: true
        type: "string"
    flags:
      - name: "language"
        summary: "The language of the greeting"
        type: "string"
        choices:
          - value: "english"
          - value: "spanish"
        default: "english"
```

### Detailed Examples

You can find more extensive examples in the `/examples` directory at the root of this repository. Both generated documentation files as well as fully generated CLIs based off of the included example OpenCLI spec files.

Look at the `/examples/README.md` file for more information on running the examples

#### Generating Documentation

Currenly supported formats include:

- **Markdown**: clean deterministic markdown docs ready for GitHub or anywhere that renders markdown
- **Man Pages**: Properly formatted `groff` files that can be interpretted by `man`
- **HTML**: Rich, interactive docs as a standalone web page or as an embedded component.

From this OpenCLI document we can generate clean markdown documentation using the follow command:

```sh
ocli gen docs \
  --format markdown \
  --out ./docs \
  ./cli.osc.yaml
```

We can also generate embeddable HTML docs as a script bundle:

```sh
ocli gen docs \
  --format html-embed \
  --out ./docs \
  ./cli.ocs.yaml
```

This writes ./docs/ocli-docs.js. You can then mount it in any page:

```html
<html>
  <head>
    <script src="./assets/ocli-docs.js"></script>
  </head>
  <body>
    <div id="docs"></div>
    <script>
      window.OcliDocs({ containerId: "docs" });
    </script>
  </body>
</html>
```

#### Generating Code

We can also use the specification to generate boilerplate code for common CLI libraries:

```sh
ocli gen cli \
  --framework cobra \
  --out ./internal \
  ./cli.ocs.yaml
```

Check out the /examples directory examples documentation and code generated from OpenCLI documents.

## Packages

Don't want to use the CLI, and instead prefer library integration? You can use the the following packages:

### `codec`

Use this package to marshal and unmarshal OpenCLI Spec compliant documents

```sh
go get github.com/bcdxn/opencli/codec
```

### `validate`

Use this package to validate OpenCLI Spec compliant documents

```sh
go get github.com/bcdxn/opencli/validate
```

### `adapters/*`

Already have a CLI? Use the packages here to generate OpenCLI documents from existing CLI codebases.

**e.g., for urfavecli:**

```sh
go get github.com/bcdxn/opencli/adapters/ourfave
```

Then add the provided `__opencli` command using the package.

```go
func main() {
  // Your existing CLI app
  command := &cli.Command{
    Name:  "pleasantries",
    Usage: "A fun CLI that greets the caller",
    Commands: []*cli.Command{
      // ...
    },
  }

  // Add the hidden __opencli command, plus a visible `docgen` alias
  ourfave.FromCommand(command, ourfave.WithPublicCommand("docgen"))

  app := command.App()
  app.Run(context.Background(), preprocessArgs(os.Args))
}
```

Run the CLI to generate the OpenCLI document.

```sh
pleasantries __opencli
# opencliVersion: 1.0.0-alpha.16
# info:
#   title: pleasantries
#   summary: A fun CLI that greets the caller
# commands:
#   ...
```

`__opencli` is always attached and hidden, so it works as a stable machine-facing
contract. `WithPublicCommand` adds a visible command with the same behaviour so
users (and AI agents reading `--help`) can discover it. Both accept `--format yaml|json`
and `-o/--out <file>`.

The `ocli` CLI accepts a binary in place of a spec file and tries `__opencli`
first, then `docgen`, so it works with CLIs that expose either command:

```sh
ocli check ./pleasantries
ocli gen docs --format markdown --out ./docs ./pleasantries
```
## Ecosystem

Community projects built on the OpenCLI Specification:

- [clidoc](https://github.com/bhouston/clidoc) - TypeScript tooling that generates OpenCLI documents from Yargs, Commander, and oclif CLIs, validates them, and publishes Markdown to Docusaurus and VitePress. Includes an MCP server and a [GitHub Action](https://github.com/bhouston/clidoc-action) for validating specs in CI.

Building on OpenCLI? Open a pull request to add your project here.

## The Spec

The full spec is described by JSON Schema - https://github.com/bcdxn/opencli/tree/main/spec.schema.json

Not all rules can be adequately expressed in JSON Schema alone. Additional validation logical is implemented in the `validate` package.

## Releases

Start using OpenCLI Specification Documents to describe your CLIs. Head over to the [releases page](https://github.com/bcdxn/opencli/releases) to download the CLI for your system.

## Inspiration

- [OpenAPI Specification](https://swagger.io/specification/)
- Code generation tools like:
  - [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen)
  - [ogen](https://ogen.dev)
- Stripe's [amazing looking CLI documentation](https://docs.stripe.com/cli)
- All of the incredible CLI Frameworks
  - [Cobra](https://cobra.dev)
  - [Urfave CLI](https://cli.urfave.org)
  - [Yargs](https://yargs.js.org)
  - [Commander.JS](https://github.com/tj/commander.js/)

## Badges

If you use OpenCLI to document your CLI, show your support by adding the OpenCLI Compliant badge to your README:

[![OpenCLI Compliant](https://img.shields.io/badge/OpenCLI_Spec-Compliant-brightgreen?link=https%3A%2F%2Fgithub.com%2Fbcdxn%2Fopencli)](https://opencli.dev)

To add your badge, copy the code below and add it to your README.md:

```md
[![OpenCLI Compliant](https://img.shields.io/badge/OpenCLI_Spec-Compliant-brightgreen?link=https%3A%2F%2Fgithub.com%2Fbcdxn%2Fopencli)](https://opencli.dev)
```
