# Starts the Copilot CLI with one RawReveal agent on a local Ollama model.
# Usage: .\agents\copilot-local.ps1 planner|developer|reviewer|photographer [-Model <name>] [-Prompt "..."]
# Default model: qwen3.5-32k. Override per run with -Model (e.g. a different developer model).
param(
    [Parameter(Mandatory)][ValidateSet("planner", "developer", "reviewer", "photographer")][string]$Agent,
    [string]$Model = "qwen3.5-32k",
    [string]$Prompt
)

$env:COPILOT_PROVIDERS_CONFIG = Join-Path $PSScriptRoot "providers.json"
Set-Location (Split-Path $PSScriptRoot)

$args = @("--agent", $Agent, "--model", "ollama/$Model")
if ($Prompt) { $args += @("-p", $Prompt) }
copilot @args
