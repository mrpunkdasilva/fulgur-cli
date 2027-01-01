// Package mcp implements Fulgur's built-in Model Context Protocol (MCP)
// server over stdio (JSON-RPC 2.0), exposing all Opala Consultoria CLI
// operations directly to AI agents.
package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/mrpunkdasilva/fulgur-cli/internal/agents"
	"github.com/mrpunkdasilva/fulgur-cli/internal/checks"
	"github.com/mrpunkdasilva/fulgur-cli/internal/ghlabels"
	"github.com/mrpunkdasilva/fulgur-cli/internal/inspector"
	"github.com/mrpunkdasilva/fulgur-cli/internal/scaffold"
	"github.com/mrpunkdasilva/fulgur-cli/internal/status"
	"github.com/mrpunkdasilva/fulgur-cli/internal/workspace"
)

const protocolVersion = "2024-11-05"

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolSpec struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Handler     func(root string, rawArgs json.RawMessage) (any, error) `json:"-"`
}

// Server serves MCP requests over an io.Reader / io.Writer pair.
type Server struct {
	root  string
	tools map[string]toolSpec
	order []string
}

// NewServer creates an MCP server bound to the Opala Consultoria root.
func NewServer(root string) *Server {
	s := &Server{
		root:  root,
		tools: make(map[string]toolSpec),
	}
	s.registerTools()
	return s
}

// ServeStdio reads newline-delimited JSON-RPC 2.0 messages until EOF.
func (s *Server) ServeStdio(in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(out)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(rpcResponse{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &rpcError{Code: -32700, Message: "parse error: " + err.Error()},
			})
			continue
		}

		// Notifications have no id and require no response.
		if len(req.ID) == 0 || string(req.ID) == "null" {
			continue
		}

		resp := s.handleRequest(req)
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func (s *Server) handleRequest(req rpcRequest) rpcResponse {
	switch req.Method {
	case "initialize":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": protocolVersion,
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo": map[string]any{
					"name":    "fulgur",
					"version": "0.1.0",
				},
			},
		}
	case "ping":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "tools/list":
		list := make([]toolSpec, 0, len(s.order))
		for _, name := range s.order {
			list = append(list, s.tools[name])
		}
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": list},
		}
	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "invalid params"}}
		}
		spec, ok := s.tools[params.Name]
		if !ok {
			return rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32601, Message: "unknown tool: " + params.Name}}
		}
		root := s.root
		if root == "" {
			root, _ = workspace.FindRoot("")
		}
		res, err := spec.Handler(root, params.Arguments)
		if err != nil {
			return rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]any{
					"content": []map[string]any{{"type": "text", "text": err.Error()}},
					"isError": true,
				},
			}
		}
		encoded, _ := json.MarshalIndent(res, "", "  ")
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": string(encoded)}},
			},
		}
	default:
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "method not found: " + req.Method},
		}
	}
}

func (s *Server) addTool(t toolSpec) {
	s.order = append(s.order, t.Name)
	s.tools[t.Name] = t
}

func (s *Server) registerTools() {
	s.addTool(toolSpec{
		Name:        "opala_sprint_status",
		Description: "Report active fronts, backlog story counts, Ametista/client blockers, and Sprint task progress for one or all Opala projects.",
		InputSchema: schema(map[string]any{
			"target": prop("string", "Project slug, directory path, or 'all' (default: 'all')"),
		}),
		Handler: func(root string, raw json.RawMessage) (any, error) {
			var args struct {
				Target string `json:"target"`
			}
			_ = decodeArgs(raw, &args)
			return status.Collect(root, args.Target)
		},
	})

	s.addTool(toolSpec{
		Name:        "opala_check_ametista",
		Description: "Audit a project's web/ directory for strict @opalacorp/ametista compliance, zero competing UI libs, zero raw <div>, and no stray index.tsx.",
		InputSchema: schema(map[string]any{
			"webDir": prop("string", "Path to the project's web/ directory"),
		}, "webDir"),
		Handler: func(_ string, raw json.RawMessage) (any, error) {
			var args struct {
				WebDir string `json:"webDir"`
			}
			if err := decodeArgs(raw, &args); err != nil {
				return nil, err
			}
			return checks.CheckAmetista(args.WebDir)
		},
	})

	s.addTool(toolSpec{
		Name:        "opala_check_secrets",
		Description: "Scan a repository or project directory for committed .env files and hardcoded secret/token patterns.",
		InputSchema: schema(map[string]any{
			"target": prop("string", "Directory or file path to scan (default: '.')"),
		}),
		Handler: func(root string, raw json.RawMessage) (any, error) {
			var args struct {
				Target string `json:"target"`
			}
			_ = decodeArgs(raw, &args)
			if args.Target == "" {
				if root != "" {
					args.Target = root
				} else {
					args.Target = "."
				}
			}
			return checks.CheckSecrets(args.Target)
		},
	})

	s.addTool(toolSpec{
		Name:        "opala_new_project",
		Description: "Scaffold a new client project from project-spine with stack pruning and placeholder substitution.",
		InputSchema: schema(map[string]any{
			"slug":      prop("string", "Directory name in kebab-case"),
			"name":      prop("string", "Human-readable project name"),
			"web":       prop("string", "next | vite | astro | none (default: next)"),
			"mobile":    prop("string", "flutter | rn | none (default: none)"),
			"api":       prop("string", "nest | next | node | none (default: next)"),
			"ticket":    prop("string", "Approved ticket in BRL (default: [to confirm])"),
			"goal":      prop("string", "Primary business goal / KPI"),
			"targetDir": prop("string", "Optional parent directory override"),
			"dryRun":    prop("boolean", "Preview without writing files"),
		}, "slug", "name"),
		Handler: func(root string, raw json.RawMessage) (any, error) {
			var opts scaffold.ProjectOptions
			if err := decodeArgs(raw, &opts); err != nil {
				return nil, err
			}
			opts.Root = root
			dest, err := scaffold.NewProject(opts)
			if err != nil {
				return nil, err
			}
			return map[string]any{"created": dest, "dryRun": opts.DryRun}, nil
		},
	})

	s.addTool(toolSpec{
		Name:        "opala_new_feature",
		Description: "Scaffold a Duo-style MVVM web feature strictly using @opalacorp/ametista primitives.",
		InputSchema: schema(map[string]any{
			"target":        prop("string", "Parent route directory (e.g., projects/acme/web/src/app/(protected))"),
			"name":          prop("string", "Feature name in kebab-case"),
			"withComponent": prop("boolean", "Generate starter card component (default: true)"),
			"withData":      prop("boolean", "Generate data presets file"),
			"withUtils":     prop("boolean", "Generate utils file"),
			"dryRun":        prop("boolean", "Preview without writing files"),
		}, "target", "name"),
		Handler: func(_ string, raw json.RawMessage) (any, error) {
			opts := scaffold.FeatureOptions{WithComponent: true}
			if err := decodeArgs(raw, &opts); err != nil {
				return nil, err
			}
			dest, err := scaffold.NewFeature(opts)
			if err != nil {
				return nil, err
			}
			return map[string]any{"created": dest, "dryRun": opts.DryRun}, nil
		},
	})

	s.addTool(toolSpec{
		Name:        "opala_new_api_module",
		Description: "Scaffold a Clean Architecture API resource module (route, controller, service, strategies, mapper, repository).",
		InputSchema: schema(map[string]any{
			"target": prop("string", "Parent API directory"),
			"name":   prop("string", "Singular resource name in kebab-case"),
			"mode":   prop("string", "next | generic (default: next)"),
			"dryRun": prop("boolean", "Preview without writing files"),
		}, "target", "name"),
		Handler: func(_ string, raw json.RawMessage) (any, error) {
			var opts scaffold.APIOptions
			if err := decodeArgs(raw, &opts); err != nil {
				return nil, err
			}
			dest, err := scaffold.NewAPIModule(opts)
			if err != nil {
				return nil, err
			}
			return map[string]any{"created": dest, "dryRun": opts.DryRun}, nil
		},
	})

	s.addTool(toolSpec{
		Name:        "opala_new_sprint",
		Description: "Create the next numbered sprint-XX.md and matching retro-XX.md in <project>/spec/scrum/.",
		InputSchema: schema(map[string]any{
			"project": prop("string", "Project directory path"),
			"goal":    prop("string", "Sprint goal"),
			"days":    prop("integer", "Sprint duration in days (default: 7)"),
		}, "project"),
		Handler: func(_ string, raw json.RawMessage) (any, error) {
			var opts scaffold.SprintOptions
			if err := decodeArgs(raw, &opts); err != nil {
				return nil, err
			}
			sprintFile, retroFile, err := scaffold.NewSprint(opts)
			if err != nil {
				return nil, err
			}
			return map[string]any{"sprint": sprintFile, "retro": retroFile}, nil
		},
	})

	s.addTool(toolSpec{
		Name:        "opala_new_adr",
		Description: "Create the next numbered ADR file in <project>/spec/architecture/.",
		InputSchema: schema(map[string]any{
			"project": prop("string", "Project directory path"),
			"title":   prop("string", "Decision title"),
			"story":   prop("string", "Linked story ID (default: [to confirm])"),
		}, "project", "title"),
		Handler: func(_ string, raw json.RawMessage) (any, error) {
			var opts scaffold.ADROptions
			if err := decodeArgs(raw, &opts); err != nil {
				return nil, err
			}
			adrFile, err := scaffold.NewADR(opts)
			if err != nil {
				return nil, err
			}
			return map[string]any{"created": adrFile}, nil
		},
	})

	s.addTool(toolSpec{
		Name:        "opala_new_case_study",
		Description: "Create a dated, LGPD-gated case study and 4-channel content draft in <project>/spec/growth/.",
		InputSchema: schema(map[string]any{
			"project": prop("string", "Project directory path"),
			"title":   prop("string", "Optional case study headline"),
		}, "project"),
		Handler: func(_ string, raw json.RawMessage) (any, error) {
			var opts scaffold.CaseStudyOptions
			if err := decodeArgs(raw, &opts); err != nil {
				return nil, err
			}
			outFile, err := scaffold.NewCaseStudy(opts)
			if err != nil {
				return nil, err
			}
			return map[string]any{"created": outFile}, nil
		},
	})

	s.addTool(toolSpec{
		Name:        "opala_setup_github_labels",
		Description: "Create or update Opala Consultoria's standard GitHub labels on <owner>/<repo> via gh CLI.",
		InputSchema: schema(map[string]any{
			"repo":   prop("string", "GitHub repository in <owner>/<repo> format"),
			"dryRun": prop("boolean", "Preview gh commands without executing"),
		}, "repo"),
		Handler: func(_ string, raw json.RawMessage) (any, error) {
			var args struct {
				Repo   string `json:"repo"`
				DryRun bool   `json:"dryRun"`
			}
			if err := decodeArgs(raw, &args); err != nil {
				return nil, err
			}
			logs, err := ghlabels.Apply(args.Repo, args.DryRun)
			if err != nil {
				return nil, err
			}
			return map[string]any{"applied": len(logs), "logs": logs}, nil
		},
	})

	s.addTool(toolSpec{
		Name:        "opala_inspect_project",
		Description: "Inspect a project's detected stack, Ametista version, Git state, spec completeness, ADRs, and [to confirm] count.",
		InputSchema: schema(map[string]any{
			"project": prop("string", "Project directory path"),
		}, "project"),
		Handler: func(_ string, raw json.RawMessage) (any, error) {
			var args struct {
				Project string `json:"project"`
			}
			if err := decodeArgs(raw, &args); err != nil {
				return nil, err
			}
			return inspector.InspectProject(args.Project), nil
		},
	})

	s.addTool(toolSpec{
		Name:        "opala_check_doctor",
		Description: "Run full Spec, Writerside XML/TOC, [to confirm], and Git hygiene health check on a project directory.",
		InputSchema: schema(map[string]any{
			"project": prop("string", "Project directory path"),
		}, "project"),
		Handler: func(_ string, raw json.RawMessage) (any, error) {
			var args struct {
				Project string `json:"project"`
			}
			if err := decodeArgs(raw, &args); err != nil {
				return nil, err
			}
			return checks.CheckProjectDoctor(args.Project)
		},
	})

	s.addTool(toolSpec{
		Name:        "opala_fleet_audit",
		Description: "Audit every active project under projects/ across Ametista compliance, Secrets hygiene, Spec completeness, and Git status.",
		InputSchema: schema(map[string]any{}),
		Handler: func(root string, _ json.RawMessage) (any, error) {
			return checks.FleetAudit(root)
		},
	})

	s.addTool(toolSpec{
		Name:        "opala_squads",
		Description: "Return Opala Consultoria's 5 canonical named squads (games/movies/cartoons) and fantasy/sci-fi book lead agents.",
		InputSchema: schema(map[string]any{}),
		Handler: func(_ string, _ json.RawMessage) (any, error) {
			return map[string]any{
				"squads": agents.DefaultSquads(),
				"roster": agents.DefaultRoster(),
			}, nil
		},
	})

	s.addTool(toolSpec{
		Name:        "opala_bootstrap_specs",
		Description: "Non-destructively backfill missing AGENTS.md, Makefile, and spec/** templates into an existing project.",
		InputSchema: schema(map[string]any{
			"project": prop("string", "Project directory path"),
			"dryRun":  prop("boolean", "Preview missing files without writing"),
		}, "project"),
		Handler: func(root string, raw json.RawMessage) (any, error) {
			var opts scaffold.BootstrapSpecsOptions
			if err := decodeArgs(raw, &opts); err != nil {
				return nil, err
			}
			opts.Root = root
			added, err := scaffold.BootstrapSpecs(opts)
			if err != nil {
				return nil, err
			}
			return map[string]any{"added": added, "count": len(added), "dryRun": opts.DryRun}, nil
		},
	})
}

func decodeArgs(raw json.RawMessage, target any) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("invalid arguments: %w", err)
	}
	return nil
}

func schema(props map[string]any, required ...string) map[string]any {
	m := map[string]any{
		"type":       "object",
		"properties": props,
	}
	if len(required) > 0 {
		m["required"] = required
	}
	return m
}

func prop(typ, desc string) map[string]any {
	return map[string]any{
		"type":        typ,
		"description": desc,
	}
}
