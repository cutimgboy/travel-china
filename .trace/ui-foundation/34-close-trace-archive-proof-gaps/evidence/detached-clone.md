# No-hardlinks detached-clone evidence

Evidence revision: `ca07d54f627fe1562df85dfc258590de56ad7fae`

Command:

```sh
set -e; export PATH="/Users/zhengwei/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin:$PATH"; clone_dir=$(mktemp -d); cleanup() { find "$clone_dir" -depth -delete; }; trap cleanup EXIT; git clone --no-hardlinks --no-checkout . "$clone_dir"; git -C "$clone_dir" checkout --detach HEAD; cd "$clone_dir"; validator_count=0; for trace_dir in .trace/ui-foundation/*/; do python3 .agents/skills/tracing-code-changes/scripts/validate_trace.py "$trace_dir" --repo-root . --check-git; validator_count=$((validator_count + 1)); done; test "$validator_count" -eq 34; pnpm dlx pnpm@11.21.0 install --frozen-lockfile; pnpm format:check; pnpm check:boundaries; pnpm ui:check; git diff --check; test -z "$(git status --short)"; printf 'detached_validator_count=%s\n' "$validator_count"
```

Exit code: `0`

Result: the clone detached at `ca07d54`; all 34 validators passed; focused policy ran through `check:boundaries`; frozen install, formatting, boundary checks, full `ui:check` (96 UI tests and 2 visual tests), diff check, and clean status passed. Final output: `detached_validator_count=34`.
