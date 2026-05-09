---
name: pp-stackstorm
description: "Printing Press CLI for StackStorm. Minimal StackStorm API surface for smoke testing actions, executions, and packs."
author: "Mark Mercado"
license: "Apache-2.0"
argument-hint: "<command> [args]"
allowed-tools: "Read Bash"
---

# StackStorm — Printing Press CLI

This skill drives the repo-local `st2-pp-cli` binary in `stackstorm/st2-pp-cli`.

## Prerequisites

From `stackstorm/st2-pp-cli`:

```bash
go build ./cmd/st2-pp-cli
./st2-pp-cli --help
```

## Auth

Set one of:

```bash
export ST2_API_KEY="<api-key>"
# or
export ST2_AUTH_TOKEN="<token>"
```

Set the API base URL explicitly when needed:

```bash
export ST2_API_URL="https://stackstorm.example.com/api/v1"
```

## Commands

- `st2-pp-cli doctor`
- `st2-pp-cli actions list --agent`
- `st2-pp-cli executions list --agent`
- `st2-pp-cli executions run --agent --action core.local --param cmd='echo hello'`
- `st2-pp-cli packs --agent`
- `st2-pp-cli which "run an action"`

## Mock-backed smoke test

```bash
python3 scripts/smoke_test.py
```