package cli

import "github.com/spf13/cobra"

func NewRmCommand(app Application) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rm [spell_name]",
		Short: "Delete spell",
		Long:  "WIP",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()

			return app.DeleteSpell(ctx, args[0])
		},
	}

	return cmd
}
