package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/mrpunkdasilva/fulgur-cli/internal/agents"
	"github.com/spf13/cobra"
)

func init() {
	var (
		flagRole    string
		flagProject string
		flagModel   string
	)

	agentsCmd := &cobra.Command{
		Use:   "agents",
		Short: "Monitor and dispatch Antigravity agents (PO -> Architect -> Devs)",
		Long:  "Interact with the local Antigravity ConversationService API (or local test mode when run outside an Antigravity shell) to list active agents and dispatch tasks.",
	}

	lsCmd := &cobra.Command{
		Use:   "ls",
		Short: "List active agent conversations",
		Run: func(cmd *cobra.Command, args []string) {
			client := agents.NewClientFromEnv()
			var list []agents.Conversation
			var mode string
			if client.Available() {
				var err error
				list, err = client.ListConversations(30)
				if err != nil {
					failCmd(err)
				}
				mode = "LIVE"
			} else {
				root, _ := resolveRoot()
				st := agents.LoadLocalState(root)
				list = st.Conversations
				mode = "LOCAL"
			}
			if flagJSON {
				_ = printJSON(map[string]any{"mode": mode, "conversations": list})
				return
			}
			fmt.Printf("Mode: %s (%d conversation(s))\n", mode, len(list))
			for _, c := range list {
				role := c.Role
				if role == "" {
					role = "-"
				}
				proj := c.Project
				if proj == "" {
					proj = "-"
				}
				fmt.Printf("  %-20s %-14s %-18s %s\n", c.RunState, role, proj, c.Title)
			}
		},
	}

	dispatch := func(role string, args []string) {
		task := strings.TrimSpace(strings.Join(args, " "))
		if task == "" {
			failCmd(fmt.Errorf("task text is required"))
		}
		client := agents.NewClientFromEnv()
		req := agents.CreateRequest{
			Role:    role,
			Project: flagProject,
			Model:   flagModel,
			Task:    task,
		}
		if client.Available() {
			conv, err := client.CreateConversation(req)
			if err != nil {
				failCmd(err)
			}
			if flagJSON {
				_ = printJSON(conv)
				return
			}
			fmt.Printf("Dispatched (LIVE): %s [%s] %s\n", conv.ID, conv.RunState, conv.Title)
			return
		}
		// Local test fallback when outside an Antigravity shell
		root, _ := resolveRoot()
		st := agents.LoadLocalState(root)
		now := time.Now().Format("15:04:05")
		conv := agents.Conversation{
			ID:         fmt.Sprintf("local-%d", time.Now().UnixNano()),
			Title:      fmt.Sprintf("[%s] %s", agents.FindRole(role).Short, task),
			Role:       role,
			Project:    flagProject,
			Model:      flagModel,
			Prompt:     task,
			Summary:    agents.BuildPrompt(role, flagProject, task),
			RunState:   "RUN_STATE_RUNNING",
			UpdateTime: time.Now().Format(time.RFC3339),
			LocalOnly:  true,
		}
		if role == "product-owner" {
			conv.RoutedTo = agents.SuggestRoutes(task)
		}
		st.Conversations = append([]agents.Conversation{conv}, st.Conversations...)
		st.Feed = append([]agents.FeedEvent{{
			Time: now,
			Kind: "info",
			Text: fmt.Sprintf("[%s] %s (%s): %s", role, flagProject, flagModel, task),
		}}, st.Feed...)
		if err := agents.SaveLocalState(root, st); err != nil {
			failCmd(err)
		}
		if flagJSON {
			_ = printJSON(conv)
			return
		}
		fmt.Printf("Dispatched (LOCAL TEST MODE): %s -> %s\n", role, conv.Title)
		if len(conv.RoutedTo) > 0 {
			fmt.Printf("Suggested PO routes: %s\n", strings.Join(conv.RoutedTo, ", "))
		}
	}

	runCmd := &cobra.Command{
		Use:   "run <task>",
		Short: "Dispatch a task to any agent role",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			dispatch(flagRole, args)
		},
	}
	runCmd.Flags().StringVar(&flagRole, "role", "product-owner", "Agent role skill ID")
	runCmd.Flags().StringVar(&flagProject, "project", "", "Project slug under projects/")
	runCmd.Flags().StringVar(&flagModel, "model", "flash", "Model tier (flash_lite|flash|pro)")

	poCmd := &cobra.Command{
		Use:   "po <task>",
		Short: "Send work to the Product Owner to break down and route",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			dispatch("product-owner", args)
		},
	}
	poCmd.Flags().StringVar(&flagProject, "project", "", "Project slug under projects/")
	poCmd.Flags().StringVar(&flagModel, "model", "pro", "Model tier (flash_lite|flash|pro)")

	archCmd := &cobra.Command{
		Use:   "arch <question>",
		Short: "Consult the Software Architect",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			dispatch("architect", args)
		},
	}
	archCmd.Flags().StringVar(&flagProject, "project", "", "Project slug under projects/")
	archCmd.Flags().StringVar(&flagModel, "model", "pro", "Model tier (flash_lite|flash|pro)")

	squadsCmd := &cobra.Command{
		Use:   "squads",
		Short: "List the 5 named Opala squads (games/movies/cartoons) and fantasy/sci-fi agents",
		Run: func(cmd *cobra.Command, args []string) {
			squads := agents.DefaultSquads()
			if flagJSON {
				_ = printJSON(map[string]any{"squads": squads, "roster": agents.DefaultRoster()})
				return
			}
			fmt.Printf("Opala Named Squads (%d):\n", len(squads))
			for _, sq := range squads {
				fmt.Printf("  %-26s | %-22s | %-24s | %s\n", sq.Name, sq.LeadAgent, sq.Label, sq.RoleFocus)
			}
		},
	}

	agentsCmd.AddCommand(lsCmd, squadsCmd, runCmd, poCmd, archCmd)
	rootCmd.AddCommand(agentsCmd)
}
