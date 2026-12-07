# Creates 32k-context variants of the local Ollama models.
# Ollama loads models with a 4096-token context by default, which silently
# truncates Copilot's system prompt and tool definitions.
param([string]$BaseUrl = "http://localhost:11434")

$variants = @{
    "qwen3.5-32k"       = "qwen3.5:9b"
    "qwen2.5-coder-32k" = "qwen2.5-coder:14b"
}

foreach ($name in $variants.Keys) {
    $body = @{ model = $name; from = $variants[$name]; parameters = @{ num_ctx = 32768 }; stream = $false } | ConvertTo-Json
    $r = Invoke-RestMethod "$BaseUrl/api/create" -Method Post -Body $body -ContentType application/json
    "$name (from $($variants[$name])): $($r.status)"
}
