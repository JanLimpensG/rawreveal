# RawReveal agents

Four agents (planner, developer, reviewer, photographer) defined once in [`.github/agents/`](../.github/agents) and run on a local Ollama model, either from the Copilot CLI or from a standalone Go program using the Copilot SDK.

| Agent | Tools | Role |
|-------|-------|------|
| planner | read, search | Produces an ordered task plan. Read-only. |
| developer | all | Implements the plan, runs build/tests. |
| reviewer | read, search, execute | Reviews `git diff`, runs build/tests, ends with `VERDICT: APPROVED` or `VERDICT: CHANGES_REQUESTED`. |
| photographer | read, search | Photography/RAW expert. Specifies what an edit should look like (EV stops, linear vs display space, expected values) or reviews an implementation photographically, ending with `VERDICT: ACCURATE` or `VERDICT: NEEDS_WORK`. Read-only; it cannot see images, so it reasons in numbers. |

## One-time setup

```powershell
.\agents\setup-ollama.ps1
```

Ollama loads models with a 4096-token context, which truncates Copilot's system prompt and tools so the model never calls them. The script creates `qwen3.5-32k` and `qwen2.5-coder-32k` (32k context) from your existing models. Ollama may run in WSL; `localhost:11434` is reachable from Windows.

**Model choice:** `qwen2.5-coder` writes tool calls as plain text instead of structured calls, so agents cannot use tools with it through Ollama; it is not used by default. `qwen3.5-32k` does call tools and is the default for every agent. The standalone runner can use a different model for the developer only: `-dev-model` / `OLLAMA_DEV_MODEL` (the others use `-model` / `OLLAMA_MODEL`). In the CLI script use `-Model`.

## Copilot CLI

```powershell
.\agents\copilot-local.ps1 planner                       # interactive
.\agents\copilot-local.ps1 reviewer -Prompt "Review my changes"
```

The script sets `COPILOT_PROVIDERS_CONFIG` to [`providers.json`](./providers.json) and runs `copilot --agent <name> --model ollama/<model>`.

## Standalone (Copilot SDK for Go)

```powershell
cd agents
go build -o agents.exe .
.\agents.exe plan "Add a horizontal flip to cmd/imageproc"
.\agents.exe dev "<task or plan>"
.\agents.exe review "<context>"
.\agents.exe photo "Specify how an exposure slider should behave"   # or: "Review exposure.go photographically"
.\agents.exe pipeline "<task>"            # plan -> (develop -> review) x rounds, stops on APPROVED
.\agents.exe -photo pipeline "<task>"     # photographer writes a spec first, the planner and developer follow it
```

Use `-` as the task to read it from stdin. Flags: `-model`, `-dev-model`, `-photo`, `-base-url`, `-cli`, `-repo` (default `..`, so run from `agents/` or pass `-repo .` from the repo root), `-rounds`, `-timeout`, `-resume`. The runtime binary comes from `-cli`, `$COPILOT_CLI_PATH`, or the npm-installed Copilot CLI. The program enforces permissions per role: planner and photographer cannot write or run commands, reviewer cannot write.

### Resuming a stage

Each stage prints its session ID. If a stage times out or fails, continue it with its full history (single stages only, not `pipeline`):

```powershell
.\agents.exe -resume <session-id> -timeout 45m dev "Continue where you left off and finish the task."
```

Sessions live in `~/.copilot/session-state/<id>`; the one you want is usually the most recently modified. Files the agent already edited stay on disk either way.
