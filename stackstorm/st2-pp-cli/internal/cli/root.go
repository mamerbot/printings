package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"st2-pp-cli/internal/client"
	"st2-pp-cli/internal/config"
)

var version = "0.1.0"

type rootFlags struct {
	asJSON     bool
	compact    bool
	dryRun     bool
	agent      bool
	configPath string
	timeout    time.Duration
}

func Execute() error {
	var flags rootFlags
	return newRootCmd(&flags).Execute()
}

func ExitCode(err error) int {
	var apiErr *client.APIError
	if As(err, &apiErr) {
		switch apiErr.StatusCode {
		case 401, 403:
			return 4
		default:
			return 5
		}
	}
	return 1
}

func newRootCmd(flags *rootFlags) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:          "st2-pp-cli",
		Short:        "Manage StackStorm resources via the StackStorm API",
		SilenceUsage: true,
		Version:      version,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if flags.agent {
				flags.asJSON = true
				if !cmd.Flags().Changed("compact") {
					flags.compact = true
				}
			}
			return nil
		},
	}
	rootCmd.SetVersionTemplate("st2-pp-cli {{ .Version }}\n")
	rootCmd.PersistentFlags().BoolVar(&flags.asJSON, "json", false, "Output as JSON")
	rootCmd.PersistentFlags().BoolVar(&flags.compact, "compact", false, "Return only key fields for minimal token usage")
	rootCmd.PersistentFlags().BoolVar(&flags.dryRun, "dry-run", false, "Show request without sending")
	rootCmd.PersistentFlags().BoolVar(&flags.agent, "agent", false, "Set agent-friendly defaults (--json --compact)")
	rootCmd.PersistentFlags().StringVar(&flags.configPath, "config", "", "Config file path")
	rootCmd.PersistentFlags().DurationVar(&flags.timeout, "timeout", 30*time.Second, "Request timeout")

	rootCmd.AddCommand(newDoctorCmd(flags))
	rootCmd.AddCommand(newActionsCmd(flags))
	rootCmd.AddCommand(newExecutionsCmd(flags))
	rootCmd.AddCommand(newPacksCmd(flags))
	rootCmd.AddCommand(newWhichCmd(flags))
	return rootCmd
}

func (f *rootFlags) newClient() (*client.Client, *config.Config, error) {
	cfg, err := config.Load(f.configPath)
	if err != nil {
		return nil, nil, err
	}
	c := client.New(cfg, f.timeout)
	c.DryRun = f.dryRun
	return c, cfg, nil
}

func printJSON(out *os.File, value any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func printJSONCmd(cmd *cobra.Command, value any) error {
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func printOutput(cmd *cobra.Command, flags *rootFlags, raw json.RawMessage, columns []string) error {
	if flags.asJSON {
		var v any
		if err := json.Unmarshal(raw, &v); err != nil {
			return err
		}
		if flags.compact {
			v = compactValue(v, columns)
		}
		return printJSONCmd(cmd, v)
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), string(raw))
	return err
}

func compactValue(v any, columns []string) any {
	if len(columns) == 0 {
		return v
	}
	items, ok := v.([]any)
	if !ok {
		return v
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		row := map[string]any{}
		for _, col := range columns {
			if val, exists := m[col]; exists {
				row[col] = val
			}
		}
		out = append(out, row)
	}
	return out
}

func parseKeyValuePairs(values []string) (map[string]string, error) {
	result := map[string]string{}
	for _, value := range values {
		parts := strings.SplitN(value, "=", 2)
		if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" {
			return nil, fmt.Errorf("invalid key=value pair: %q", value)
		}
		result[parts[0]] = parts[1]
	}
	return result, nil
}
