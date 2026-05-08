# printings
CLI Printing Press smoke tests and generated printings for mamerbot

## AWX smoke test printing

Path: `awx/awx-pp-cli`

This repository now includes an AWX / Ansible Tower Printing Press smoke-test CLI scaffold generated under `awx/awx-pp-cli` plus a rerunnable verification path.

### Verified local commands

From `awx/awx-pp-cli`:

```bash
go test ./...
go build ./cmd/awx-pp-cli
./awx-pp-cli --help
./awx-pp-cli awx-smoke-jobs list --dry-run --agent
```

What these prove:
- Go packages compile and tests pass
- the generated CLI binary builds successfully
- the command surface is wired and discoverable
- the AWX smoke-jobs path resolves to the expected `/api/v2/jobs/` request shape in dry-run mode without requiring live credentials

### Live-auth follow-up

For a live API check, provide AWX credentials and then run:

```bash
export AWX_SMOKE_BASIC_AUTH='<user:password-or-token>'
./awx-pp-cli doctor
./awx-pp-cli awx-smoke-jobs list --agent --select id,name,status
```

If live auth is unavailable, the dry-run command above is the canonical mock-backed smoke harness for this printing.
