package cmd

import (
	"os"

	"github.com/mrpunkdasilva/opala-consultoria/fulgur/internal/mcp"
	"github.com/spf13/cobra"
)

func init() {
	mcpCmd := &cobra.Command{
		Use:   "mcp",
		Short: "Start the built-in Fulgur MCP server over stdio (JSON-RPC 2.0)",
		Run: func(cmd *cobra.Command, args []string) {
			root, _ := resolveRoot()
			srv := mcp.NewServer(root)
			if err := srv.ServeStdio(os.Stdin, os.Stdout); err != nil {
				failCmd(err)
			}
		},
	}

	rootCmd.AddCommand(mcpCmd)
}
