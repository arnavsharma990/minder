// SPDX-FileCopyrightText: Copyright 2026 The Minder Authors
// SPDX-License-Identifier: Apache-2.0

package badge

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/mindersec/minder/internal/util/cli"
	minderv1 "github.com/mindersec/minder/pkg/api/protobuf/go/minder/v1"
)

var deleteCmd = &cobra.Command{
	Use:   "delete <badge-id>",
	Short: "Delete (revoke) a status badge",
	Long: `Delete a public status badge.

The badge URL stops working immediately, so this also revokes access to the
shared status.`,
	Args: cobra.ExactArgs(1),
	PreRunE: func(cmd *cobra.Command, _ []string) error {
		return viper.BindPFlags(cmd.Flags())
	},
	RunE: deleteCommand,
}

func deleteCommand(cmd *cobra.Command, args []string) error {
	cmd.SilenceUsage = true

	project := viper.GetString("project")

	client, closeConn, err := cli.GetCLIClient(cmd, minderv1.NewBadgeServiceClient)
	if err != nil {
		return cli.MessageAndError("Error connecting to server", err)
	}
	defer closeConn()

	if _, err := client.DeleteBadge(cmd.Context(), &minderv1.DeleteBadgeRequest{
		Context: &minderv1.Context{Project: &project},
		Id:      args[0],
	}); err != nil {
		return cli.MessageAndError("Error deleting badge", err)
	}

	cmd.PrintErrln(fmt.Sprintf("Successfully deleted badge %s", args[0]))
	return nil
}

func init() {
	BadgeCmd.AddCommand(deleteCmd)
}
