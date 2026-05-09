package cli

import (
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

type whichEntry struct {
	Command     string `json:"command"`
	Description string `json:"description"`
	Group       string `json:"group"`
}

type whichMatch struct {
	Entry whichEntry `json:"entry"`
	Score int        `json:"score"`
}

var whichIndex = []whichEntry{
	{Command: "actions list", Description: "List StackStorm actions", Group: "actions"},
	{Command: "executions list", Description: "List StackStorm executions", Group: "executions"},
	{Command: "executions run", Description: "Run a StackStorm action via executions", Group: "executions"},
	{Command: "packs", Description: "List StackStorm packs", Group: "packs"},
	{Command: "doctor", Description: "Check auth and connectivity", Group: "health"},
}

func rankWhich(index []whichEntry, query string, limit int) []whichMatch {
	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" {
		out := make([]whichMatch, 0, len(index))
		for _, entry := range index {
			out = append(out, whichMatch{Entry: entry})
		}
		return out
	}
	qTokens := strings.Fields(q)
	var scored []whichMatch
	for _, entry := range index {
		score := 0
		blob := strings.ToLower(entry.Command + " " + entry.Description + " " + entry.Group)
		for _, token := range qTokens {
			if strings.Contains(blob, token) {
				score++
			}
		}
		if score > 0 {
			scored = append(scored, whichMatch{Entry: entry, Score: score})
		}
	}
	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].Score == scored[j].Score {
			return scored[i].Entry.Command < scored[j].Entry.Command
		}
		return scored[i].Score > scored[j].Score
	})
	if limit > 0 && len(scored) > limit {
		return scored[:limit]
	}
	return scored
}

func newWhichCmd(flags *rootFlags) *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "which [query]",
		Short: "Resolve a natural-language capability query to the best StackStorm command",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := ""
			if len(args) == 1 {
				query = args[0]
			}
			return printJSONCmd(cmd, rankWhich(whichIndex, query, limit))
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 3, "Maximum matches to return")
	return cmd
}
