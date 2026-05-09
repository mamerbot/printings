package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newActionsCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "actions", Short: "Manage StackStorm actions"}
	cmd.AddCommand(newActionsListCmd(flags))
	return cmd
}

func newActionsListCmd(flags *rootFlags) *cobra.Command {
	var limit int
	var pack string
	var ref string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List actions",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, _, err := flags.newClient()
			if err != nil {
				return err
			}
			data, err := c.Get("/actions", map[string]string{
				"limit": fmt.Sprintf("%d", limit),
				"pack":  pack,
				"ref":   ref,
			})
			if err != nil {
				return err
			}
			return printOutput(cmd, flags, data, []string{"id", "ref", "pack", "description"})
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "Max actions to return")
	cmd.Flags().StringVar(&pack, "pack", "", "Filter by pack")
	cmd.Flags().StringVar(&ref, "ref", "", "Filter by action ref")
	return cmd
}
