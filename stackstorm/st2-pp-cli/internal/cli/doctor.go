package cli

import (
	"github.com/spf13/cobra"
)

func newDoctorCmd(flags *rootFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check StackStorm CLI health",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, cfg, err := flags.newClient()
			if err != nil {
				return err
			}
			report := map[string]any{
				"config_path": cfg.Path,
				"base_url":    cfg.BaseURL,
			}
			name, _ := cfg.AuthHeader()
			if name == "" {
				report["auth"] = "not configured"
			} else {
				report["auth"] = name
			}
			_, probeErr := c.Get("/actions", map[string]string{"limit": "1"})
			if probeErr != nil {
				report["api"] = "error"
				report["error"] = probeErr.Error()
			} else {
				report["api"] = "reachable"
			}
			return printJSONCmd(cmd, report)
		},
	}
}
