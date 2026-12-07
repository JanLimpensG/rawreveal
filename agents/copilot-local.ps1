# Starts the Copilot CLI with one RawReveal agent on the local Ollama model.
# Usage: .\agents\copilot-local.ps1 planner|developer|reviewer [-Model qwen3.5-32k] [-Prompt "..."]
param(
    [Parameter(Mandatory)][ValidateSet("planner", "developer", "reviewer")][string]$Agent,
    [string]$Model = "qwen3.5-32k",
    [string]$Prompt
)

$env:COPILOT_PROVIDERS_CONFIG = Join-Path $PSScriptRoot "providers.json"
Set-Location (Split-Path $PSScriptRoot)

$args = @("--agent", $Agent, "--model", "ollama/$Model")
if ($Prompt) { $args += @("-p", $Prompt) }
copilot @args
