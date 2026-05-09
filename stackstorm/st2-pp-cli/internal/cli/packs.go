package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newPacksCmd(flags *rootFlags) *cobra.Command {
	var limit int
	var name string
	cmd := &cobra.Command{
		Use:   "packs",
		Short: "List StackStorm packs",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, _, err := flags.newClient()
			if err != nil {
				return err
			}
			data, err := c.Get("/packs", map[string]string{
				"limit": fmt.Sprintf("%d", limit),
				"name":  name,
			})
			if err != nil {
				return err
			}
			return printOutput(cmd, flags, data, []string{"id", "name", "version", "description"})
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "Max packs to return")
	cmd.Flags().StringVar(&name, "name", "", "Filter by pack name")
	return cmd
}
