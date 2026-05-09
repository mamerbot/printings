package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newExecutionsCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{Use: "executions", Short: "Manage StackStorm executions"}
	cmd.AddCommand(newExecutionsListCmd(flags))
	cmd.AddCommand(newExecutionsRunCmd(flags))
	return cmd
}

func newExecutionsListCmd(flags *rootFlags) *cobra.Command {
	var limit int
	var status string
	var action string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List executions",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, _, err := flags.newClient()
			if err != nil {
				return err
			}
			data, err := c.Get("/executions", map[string]string{
				"limit":  fmt.Sprintf("%d", limit),
				"status": status,
				"action": action,
			})
			if err != nil {
				return err
			}
			return printOutput(cmd, flags, data, []string{"id", "action", "status", "start_timestamp"})
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "Max executions to return")
	cmd.Flags().StringVar(&status, "status", "", "Filter by execution status")
	cmd.Flags().StringVar(&action, "action", "", "Filter by action ref")
	return cmd
}

func newExecutionsRunCmd(flags *rootFlags) *cobra.Command {
	var action string
	var params []string
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Start an execution",
		RunE: func(cmd *cobra.Command, args []string) error {
			if action == "" {
				return fmt.Errorf("--action is required")
			}
			parsed, err := parseKeyValuePairs(params)
			if err != nil {
				return err
			}
			c, _, err := flags.newClient()
			if err != nil {
				return err
			}
			data, err := c.Post("/executions", map[string]any{
				"action":     action,
				"parameters": parsed,
			})
			if err != nil {
				return err
			}
			return printOutput(cmd, flags, data, nil)
		},
	}
	cmd.Flags().StringVar(&action, "action", "", "StackStorm action ref, e.g. core.local")
	cmd.Flags().StringArrayVar(&params, "param", nil, "Action parameter in key=value form (repeatable)")
	return cmd
}
