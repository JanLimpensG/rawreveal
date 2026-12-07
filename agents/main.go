// Command agents runs the RawReveal planner, developer and reviewer agents
// through the Copilot SDK against a local Ollama model.
//
// The agent prompts live in ../.github/agents/*.agent.md, so the Copilot CLI
// and this program share the same definitions.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	copilot "github.com/microsoft/copilot-sdk/go/v2"
	"github.com/microsoft/copilot-sdk/go/v2/rpc"
)

const providerName = "ollama"

type config struct {
	repo      string
	cliPath   string
	baseURL   string
	model     string
	devModel  string
	timeout   time.Duration
	maxRounds int
	promptTok int
	outputTok int
	resume    string
	photo     bool
}

type role struct {
	name       string
	allowShell bool
	allowWrite bool
	coder      bool
}

var (
	planner      = role{name: "planner"}
	developer    = role{name: "developer", allowShell: true, allowWrite: true, coder: true}
	reviewer     = role{name: "reviewer", allowShell: true}
	photographer = role{name: "photographer"}
)

// modelFor returns the Ollama model for a role: coder roles use -dev-model.
func (c config) modelFor(r role) string {
	if r.coder {
		return c.devModel
	}
	return c.model
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("agents", flag.ContinueOnError)
	cfg := config{}
	fs.StringVar(&cfg.repo, "repo", "..", "repository root the agents work in")
	fs.StringVar(&cfg.cliPath, "cli", "", "path to the Copilot CLI native binary (default: $COPILOT_CLI_PATH or the npm install)")
	fs.StringVar(&cfg.baseURL, "base-url", envOr("OLLAMA_BASE_URL", "http://localhost:11434/v1"), "Ollama OpenAI-compatible endpoint")
	fs.StringVar(&cfg.model, "model", envOr("OLLAMA_MODEL", "qwen3.5-32k"), "Ollama model for planner, reviewer and photographer (see setup-ollama.ps1)")
	fs.StringVar(&cfg.devModel, "dev-model", envOr("OLLAMA_DEV_MODEL", "qwen3.5-32k"), "Ollama model for the developer agent (qwen2.5-coder-32k cannot execute tool calls through Ollama)")
	fs.BoolVar(&cfg.photo, "photo", false, "pipeline: run the photographer first and feed its spec to the planner")
	fs.DurationVar(&cfg.timeout, "timeout", 30*time.Minute, "timeout per agent stage")
	fs.IntVar(&cfg.maxRounds, "rounds", 2, "maximum develop/review rounds in pipeline")
	fs.StringVar(&cfg.resume, "resume", "", "session ID to resume (plan|dev|review only); the task text is sent as the follow-up message")
	fs.IntVar(&cfg.promptTok, "max-prompt-tokens", 28000, "prompt token budget; must fit the Ollama context window")
	fs.IntVar(&cfg.outputTok, "max-output-tokens", 4096, "output token budget")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "usage: agents [flags] <plan|dev|review|photo|pipeline> <task text | ->")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() < 2 {
		fs.Usage()
		return errors.New("a command and a task are required")
	}
	command, task := fs.Arg(0), strings.Join(fs.Args()[1:], " ")
	if task == "-" {
		b, err := io.ReadAll(stdin)
		if err != nil {
			return err
		}
		task = string(b)
	}

	repo, err := filepath.Abs(cfg.repo)
	if err != nil {
		return err
	}
	cfg.repo = repo
	if cfg.cliPath == "" {
		cfg.cliPath = findCLI()
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client := copilot.NewClient(&copilot.ClientOptions{
		Mode: copilot.ModeCodingAgent,
		Runtime: copilot.SpawnedStdioConnection{
			Path:             cfg.cliPath,
			WorkingDirectory: cfg.repo,
		},
	})
	if err := client.Start(ctx); err != nil {
		return fmt.Errorf("start Copilot runtime (set -cli or COPILOT_CLI_PATH): %w", err)
	}
	defer client.Stop()

	switch command {
	case "plan":
		_, err = runStage(ctx, client, cfg, planner, task, stdout)
	case "dev":
		_, err = runStage(ctx, client, cfg, developer, task, stdout)
	case "review":
		_, err = runStage(ctx, client, cfg, reviewer, "Review the current uncommitted changes. Context: "+task, stdout)
	case "photo":
		_, err = runStage(ctx, client, cfg, photographer, task, stdout)
	case "pipeline":
		if cfg.resume != "" {
			return errors.New("-resume is not supported with pipeline; resume a single stage instead")
		}
		err = pipeline(ctx, client, cfg, task, stdout)
	default:
		return fmt.Errorf("unknown command %q", command)
	}
	return err
}

func pipeline(ctx context.Context, client *copilot.Client, cfg config, task string, out io.Writer) error {
	planPrompt := "Plan this task:\n" + task
	if cfg.photo {
		spec, err := runStage(ctx, client, cfg, photographer,
			"Specify the photographic behaviour for this task (use your 'specifying an edit' format):\n"+task, out)
		if err != nil {
			return err
		}
		task += "\n\nPhotographic spec (from the photography expert; the implementation must satisfy it):\n" + spec
		planPrompt = "Plan this task:\n" + task
	}
	plan, err := runStage(ctx, client, cfg, planner, planPrompt, out)
	if err != nil {
		return err
	}
	devPrompt := fmt.Sprintf("Implement this plan.\n\nTask: %s\n\nPlan:\n%s", task, plan)
	for round := 1; round <= cfg.maxRounds; round++ {
		if _, err := runStage(ctx, client, cfg, developer, devPrompt, out); err != nil {
			return err
		}
		review, err := runStage(ctx, client, cfg, reviewer,
			fmt.Sprintf("Review the current uncommitted changes against this task and plan.\n\nTask: %s\n\nPlan:\n%s", task, plan), out)
		if err != nil {
			return err
		}
		if approved(review) {
			fmt.Fprintf(out, "\n=== pipeline approved after %d round(s) ===\n", round)
			return nil
		}
		devPrompt = fmt.Sprintf("The reviewer requested changes. Fix every critical and major finding.\n\nTask: %s\n\nReview:\n%s", task, review)
	}
	return fmt.Errorf("reviewer did not approve after %d round(s)", cfg.maxRounds)
}

// runStage runs one agent in a fresh session and returns its final message.
func runStage(ctx context.Context, client *copilot.Client, cfg config, r role, prompt string, out io.Writer) (string, error) {
	fmt.Fprintf(out, "\n=== %s ===\n", r.name)

	session, err := openSession(ctx, client, cfg, r)
	if err != nil {
		return "", fmt.Errorf("%s: open session: %w", r.name, err)
	}
	defer session.Disconnect()
	fmt.Fprintf(out, "  session: %s (resume with -resume %s)\n", session.SessionID, session.SessionID)
	session.On(func(event copilot.SessionEvent) {
		if d, ok := event.Data.(*copilot.ToolExecutionStartData); ok {
			fmt.Fprintf(out, "  [tool] %s\n", d.ToolName)
		}
	})

	ctx, cancel := context.WithTimeout(ctx, cfg.timeout)
	defer cancel()
	resp, err := session.SendAndWait(ctx, copilot.MessageOptions{Prompt: prompt})
	if err != nil {
		return "", fmt.Errorf("%s: %w", r.name, err)
	}
	var text string
	if resp != nil {
		if d, ok := resp.Data.(*copilot.AssistantMessageData); ok {
			text = d.Content
		}
	}
	fmt.Fprintln(out, text)
	return text, nil
}

// openSession creates a session, or resumes cfg.resume when set. Provider
// settings are not persisted with a session, so they are re-supplied on resume.
func openSession(ctx context.Context, client *copilot.Client, cfg config, r role) (*copilot.Session, error) {
	model := providerName + "/" + cfg.modelFor(r)
	github := copilot.SessionGitHubOptions{
		Capi:             &copilot.CapiSessionOptions{Enabled: copilot.Bool(false)},
		TelemetryEnabled: copilot.Bool(false),
	}
	inference := copilot.SessionInferenceOptions{
		Providers: []copilot.NamedProviderConfig{{
			Name:          providerName,
			Type:          "openai",
			BaseURL:       cfg.baseURL,
			ModelProvider: "ollama",
		}},
		Models: []copilot.ProviderModelConfig{{
			ID:              cfg.modelFor(r),
			Provider:        providerName,
			MaxPromptTokens: cfg.promptTok,
			MaxOutputTokens: cfg.outputTok,
		}},
	}
	agents := copilot.SessionAgentOptions{
		Directories: []string{filepath.Join(cfg.repo, ".github", "agents")},
		Selected:    r.name,
	}
	permissions := copilot.SessionPermissionOptions{OnRequest: r.permissions}

	if cfg.resume != "" {
		return client.ResumeSession(ctx, cfg.resume, &copilot.ResumeSessionOptions{
			Model:            model,
			WorkingDirectory: cfg.repo,
			GitHub:           github,
			Inference:        inference,
			Agents:           agents,
			Permissions:      permissions,
		})
	}
	return client.CreateSession(ctx, &copilot.CreateSessionOptions{
		Model:            model,
		WorkingDirectory: cfg.repo,
		GitHub:           github,
		Inference:        inference,
		Agents:           agents,
		Permissions:      permissions,
	})
}

// permissions enforces the role's capabilities on top of the agent's tool list.
func (r role) permissions(req copilot.PermissionRequest, _ copilot.PermissionInvocation) (rpc.PermissionDecision, error) {
	switch req.Kind() {
	case rpc.PermissionRequestKindWrite:
		if !r.allowWrite {
			return reject(r.name + " is read-only"), nil
		}
	case rpc.PermissionRequestKindShell:
		if !r.allowShell {
			return reject(r.name + " may not run commands"), nil
		}
	}
	return &rpc.PermissionDecisionApproveOnce{}, nil
}

func reject(reason string) rpc.PermissionDecision {
	return &rpc.PermissionDecisionReject{Feedback: &reason}
}

// approved reports whether the reviewer's last non-empty line is the approval verdict.
func approved(review string) bool {
	lines := strings.Split(strings.TrimSpace(review), "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	return strings.TrimSpace(strings.Trim(last, "`*")) == "VERDICT: APPROVED"
}

func findCLI() string {
	if p := os.Getenv("COPILOT_CLI_PATH"); p != "" {
		return p
	}
	if appData := os.Getenv("APPDATA"); appData != "" {
		p := filepath.Join(appData, "npm", "node_modules", "@github", "copilot",
			"node_modules", "@github", "copilot-win32-x64", "copilot.exe")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
