// SPDX-FileCopyrightText: Copyright 2026 The Minder Authors
// SPDX-License-Identifier: Apache-2.0

// Package badge provides CLI commands for managing public status badges.
package badge

import (
	"github.com/spf13/cobra"

	"github.com/mindersec/minder/cmd/cli/app"
)

// BadgeCmd is the root command for the badge subcommands.
var BadgeCmd = &cobra.Command{
	Use:   "badge",
	Short: "Manage public status badges",
	Long: `Create, list and delete public SVG status badges for profiles.

Badges are served unauthenticated from the Minder server so they can be
embedded in a README. Delete a badge to revoke it.`,
	RunE: func(cmd *cobra.Command, _ []string) error {
		return cmd.Usage()
	},
}

func init() {
	app.RootCmd.AddCommand(BadgeCmd)
	BadgeCmd.PersistentFlags().StringP("project", "j", "", "ID of the project")
	BadgeCmd.PersistentFlags().String("base-url", "", "Base URL of the Minder HTTP server (defaults to the gRPC host)")
}
