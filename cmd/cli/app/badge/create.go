// SPDX-FileCopyrightText: Copyright 2026 The Minder Authors
// SPDX-License-Identifier: Apache-2.0

package badge

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/mindersec/minder/cmd/cli/app"
	"github.com/mindersec/minder/internal/util/cli"
	"github.com/mindersec/minder/internal/util/cli/table"
	"github.com/mindersec/minder/internal/util/cli/table/layouts"
	minderv1 "github.com/mindersec/minder/pkg/api/protobuf/go/minder/v1"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a public status badge for a profile",
	Long: `Create a public SVG status badge for a profile.

The badge is served unauthenticated from the Minder server, so it can be
embedded in a README. Use --entity-id to scope the badge to a single entity;
otherwise it reflects the status of the whole profile.`,
	Args: cobra.NoArgs,
	PreRunE: func(cmd *cobra.Command, _ []string) error {
		if err := viper.BindPFlags(cmd.Flags()); err != nil {
			return fmt.Errorf("error binding flags: %w", err)
		}

		return app.IsOutputFormatSupported(viper.GetString("output"))
	},
	RunE: createCommand,
}

func createCommand(cmd *cobra.Command, _ []string) error {
	cmd.SilenceUsage = true

	project := viper.GetString("project")
	profileName := viper.GetString("profile")
	entityID := viper.GetString("entity-id")
	format := viper.GetString("output")

	req := &minderv1.CreateBadgeRequest{
		Context:     &minderv1.Context{Project: &project},
		ProfileName: profileName,
	}
	if entityID != "" {
		req.EntityId = &entityID
	}

	client, closeConn, err := cli.GetCLIClient(cmd, minderv1.NewBadgeServiceClient)
	if err != nil {
		return cli.MessageAndError("Error connecting to server", err)
	}
	defer closeConn()

	resp, err := client.CreateBadge(cmd.Context(), req)
	if err != nil {
		return cli.MessageAndError("Error creating badge", err)
	}

	switch format {
	case app.JSON, app.YAML:
		return cli.PrintProto(cmd, format, resp)
	case app.Table:
		b := resp.GetBadge()
		t := table.New(
			table.Simple,
			layouts.Default,
			cmd.OutOrStdout(),
			[]string{"ID", "Profile", "Entity", "URL"},
		)
		t.AddRowWithColor(
			layouts.NoColor(b.GetId()),
			layouts.NoColor(b.GetProfileName()),
			layouts.NoColor(entityLabel(b.GetEntityName())),
			layouts.NoColor(BadgeURL(b.GetBadgeUrl())),
		)
		t.Render()
	}

	cmd.PrintErrln("Successfully created badge")
	return nil
}

// entityLabel returns a readable label for an optional entity name.
func entityLabel(name string) string {
	if name == "" {
		return "(all entities)"
	}
	return name
}

func init() {
	BadgeCmd.AddCommand(createCmd)

	createCmd.Flags().String("profile", "", "Name of the profile whose status is exported")
	createCmd.Flags().String("entity-id", "", "Optional ID of the entity to scope the badge to")
	createCmd.Flags().StringP(
		"output",
		"o",
		app.Table,
		fmt.Sprintf("Output format (one of %s)", strings.Join(app.SupportedOutputFormats(), ",")),
	)

	if err := createCmd.MarkFlagRequired("profile"); err != nil {
		panic(err)
	}
}
