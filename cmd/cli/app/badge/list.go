// SPDX-FileCopyrightText: Copyright 2026 The Minder Authors
// SPDX-License-Identifier: Apache-2.0

package badge

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/mindersec/minder/cmd/cli/app"
	"github.com/mindersec/minder/internal/util/cli"
	"github.com/mindersec/minder/internal/util/cli/table"
	"github.com/mindersec/minder/internal/util/cli/table/layouts"
	minderv1 "github.com/mindersec/minder/pkg/api/protobuf/go/minder/v1"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List status badges",
	Long:  `List the public status badges of a Minder project.`,
	Args:  cobra.NoArgs,
	PreRunE: func(cmd *cobra.Command, _ []string) error {
		if err := viper.BindPFlags(cmd.Flags()); err != nil {
			return fmt.Errorf("error binding flags: %w", err)
		}

		return app.IsOutputFormatSupported(viper.GetString("output"))
	},
	RunE: listCommand,
}

func listCommand(cmd *cobra.Command, _ []string) error {
	cmd.SilenceUsage = true

	project := viper.GetString("project")
	format := viper.GetString("output")

	client, closeConn, err := cli.GetCLIClient(cmd, minderv1.NewBadgeServiceClient)
	if err != nil {
		return cli.MessageAndError("Error creating gRPC client", err)
	}
	defer closeConn()

	resp, err := client.ListBadges(cmd.Context(), &minderv1.ListBadgesRequest{
		Context: &minderv1.Context{Project: &project},
	})
	if err != nil {
		return cli.MessageAndError("Error listing badges", err)
	}

	switch format {
	case app.JSON, app.YAML:
		return cli.PrintProto(cmd, format, resp)

	case app.Table:
		t := table.New(
			table.Simple,
			layouts.Default,
			cmd.OutOrStdout(),
			[]string{"ID", "Profile", "Entity", "Created At", "URL"},
		)

		for _, b := range resp.GetBadges() {
			t.AddRowWithColor(
				layouts.NoColor(b.GetId()),
				layouts.NoColor(b.GetProfileName()),
				layouts.NoColor(entityLabel(b.GetEntityName())),
				layouts.NoColor(formatTimestamp(b.GetCreatedAt())),
				layouts.NoColor(BadgeURL(b.GetBadgeUrl())),
			)
		}

		t.Render()
	}

	if len(resp.GetBadges()) == 0 {
		cmd.PrintErrln("No badges found")
	}
	return nil
}

// formatTimestamp renders a protobuf timestamp for tables.
func formatTimestamp(ts *timestamppb.Timestamp) string {
	if ts == nil {
		return ""
	}
	return ts.AsTime().Format(time.RFC3339)
}

func init() {
	BadgeCmd.AddCommand(listCmd)

	listCmd.Flags().StringP(
		"output",
		"o",
		app.Table,
		fmt.Sprintf("Output format (one of %s)", strings.Join(app.SupportedOutputFormats(), ",")),
	)
}
