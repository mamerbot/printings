# StackStorm Printing Press smoke-test CLI

Path: `stackstorm/st2-pp-cli`

This is the first StackStorm printing in `mamerbot/printings`: a minimal Printing Press-style CLI scaffold grounded in real StackStorm API surfaces.

Implemented API shape
- Base path: `/api/v1`
- Auth headers:
  - `St2-Api-Key: <key>`
  - `X-Auth-Token: <token>`
- Resources:
  - `GET /actions`
  - `GET /executions`
  - `POST /executions`
  - `GET /packs`

## Verified local commands

From `stackstorm/st2-pp-cli`:

```bash
go test ./...
go build ./cmd/st2-pp-cli
./st2-pp-cli --help
python3 scripts/mock_stackstorm_api.py --once --port 19101 &
ST2_API_URL=http://127.0.0.1:19101/api/v1 ST2_API_KEY=test-key ./st2-pp-cli doctor
ST2_API_URL=http://127.0.0.1:19101/api/v1 ST2_API_KEY=test-key ./st2-pp-cli actions list --agent
ST2_API_URL=http://127.0.0.1:19101/api/v1 ST2_API_KEY=test-key ./st2-pp-cli executions list --agent --status succeeded
ST2_API_URL=http://127.0.0.1:19101/api/v1 ST2_API_KEY=test-key ./st2-pp-cli executions run --agent --action core.local --param cmd='echo hello'
```

## Smoke harness

Use the included mock server to exercise the CLI surface without live StackStorm credentials:

```bash
python3 scripts/smoke_test.py
```

The smoke test boots a local mock API, builds the CLI, and verifies help, doctor, actions list, executions list, executions run, and packs list.

## Live auth

For a real StackStorm API, set one of:

```bash
export ST2_API_URL="https://stackstorm.example.com/api/v1"
export ST2_API_KEY="<api-key>"
# or
export ST2_AUTH_TOKEN="<token>"
```

Then run:

```bash
./st2-pp-cli doctor
./st2-pp-cli actions list --agent --limit 10
./st2-pp-cli executions run --agent --action core.local --param cmd='hostname'
```