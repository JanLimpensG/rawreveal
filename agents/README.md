# RawReveal agents

Three agents (planner, developer, reviewer) defined once in [`.github/agents/`](../.github/agents) and run on a local Ollama model, either from the Copilot CLI or from a standalone Go program using the Copilot SDK.

| Agent | Tools | Role |
|-------|-------|------|
| planner | read, search | Produces an ordered task plan. Read-only. |
| developer | all | Implements the plan, runs build/tests. |
| reviewer | read, search, execute | Reviews `git diff`, runs build/tests, ends with `VERDICT: APPROVED` or `VERDICT: CHANGES_REQUESTED`. |

## One-time setup

```powershell
.\agents\setup-ollama.ps1
```

Ollama loads models with a 4096-token context, which truncates Copilot's system prompt and tools so the model never calls them. The script creates `qwen3.5-32k` and `qwen2.5-coder-32k` (32k context) from your existing models. Ollama may run in WSL; `localhost:11434` is reachable from Windows.

**Model choice:** `qwen2.5-coder` writes tool calls as plain text instead of structured calls, so agents cannot use tools with it through Ollama. `qwen3.5-32k` is the default and does call tools. Switch with `-Model` / `-model` / `OLLAMA_MODEL`.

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
.\agents.exe pipeline "<task>"     # plan -> (develop -> review) x rounds, stops on APPROVED
```

Use `-` as the task to read it from stdin. Flags: `-model`, `-base-url`, `-cli`, `-repo`, `-rounds`, `-timeout`. The runtime binary comes from `-cli`, `$COPILOT_CLI_PATH`, or the npm-installed Copilot CLI. The program enforces permissions per role: planner cannot write or run commands, reviewer cannot write.
