// Command pr-af is the Go PR-AF review node (the port of src/pr_af/app.py's
// main()). It builds the agent from the environment, registers the 17-reasoner
// surface (design §B.1), and serves the SDK handler plus the custom
// /webhook/github route until SIGINT/SIGTERM.
//
// Defaults: NODE_ID "pr-af", PORT 8007. NODE_ID / PORT env vars override;
// docker-compose.go.yml does so when both implementations coexist.
//
// Boot env (T4.3 e2e / production):
//
//	AGENTFIELD_SERVER   control-plane base URL (default http://localhost:8080)
//	AGENTFIELD_API_KEY  control-plane bearer token
//	AGENT_CALLBACK_URL  base URL the CP uses to reach this node (else localhost)
//	NODE_ID             node id (default pr-af)
//	PORT                listen port (default 8007)
//	PR_AF_PROVIDER      harness provider (default aforge; accepts opencode rollback)
//	PR_AF_MODEL         harness model (env wins over the code default)
//	PR_AF_HARNESS_BIN   optional executable override for every harness provider
//	OPENROUTER_API_KEY  LLM key — required for the .ai() gates; AIConfig is only
//	                    attached when set (SDK rejects an empty key)
//	GH_TOKEN            GitHub token for FetchPR/clone/PostReview (optional —
//	                    public repos review anonymously; needed for private
//	                    repos and posting reviews)
//	GITHUB_WEBHOOK_SECRET  HMAC secret for /webhook/github (skip verify if unset)
//	PR_AF_BOT_MENTION   webhook trigger mention (default @pr-af)
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/Agent-Field/pr-af/go/internal/node"
)

const usage = `Usage: pr-af [-h | --help | --version]

Starts the PR-AF review node: registers with the AgentField control plane
(AGENTFIELD_SERVER, default http://localhost:8080) and serves on PORT
(default 8007) until SIGINT/SIGTERM. All configuration is read from the
environment (NODE_ID, PORT, AGENTFIELD_SERVER, AGENTFIELD_API_KEY,
AGENT_CALLBACK_URL, PR_AF_PROVIDER, PR_AF_MODEL, PR_AF_HARNESS_BIN,
OPENROUTER_API_KEY, GH_TOKEN, GITHUB_WEBHOOK_SECRET, PR_AF_BOT_MENTION).

Options:
  -h, --help   print this help and exit
  --version    print the version and exit
`

// handleArgs processes the command-line arguments before anything is started.
// It reports exit=true (with the exit code) when the process must stop without
// building or serving the node: help and version requests, and any argument the
// node does not understand. No arguments returns exit=false.
func handleArgs(args []string, stdout, stderr io.Writer) (code int, exit bool) {
	for _, arg := range args {
		switch arg {
		case "-h", "-help", "--help":
			fmt.Fprint(stdout, usage)
			return 0, true
		case "-version", "--version":
			fmt.Fprintf(stdout, "pr-af %s\n", node.Version)
			return 0, true
		}
	}
	if len(args) > 0 {
		fmt.Fprintf(stderr, "pr-af: unknown argument %q\n\n%s", args[0], usage)
		return 2, true
	}
	return 0, false
}

func main() {
	if code, exit := handleArgs(os.Args[1:], os.Stdout, os.Stderr); exit {
		os.Exit(code)
	}

	n, err := node.BuildAgent(
		"pr-af",
		"8007",
		"AI-Native Pull Request Review Agent",
	)
	if err != nil {
		log.Fatalf("pr-af: build agent: %v", err)
	}

	n.RegisterAll()

	if err := n.Serve(context.Background()); err != nil {
		log.Fatalf("pr-af: serve: %v", err)
	}
}
