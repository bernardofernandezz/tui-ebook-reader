package cli

import (
	"strings"

	"github.com/bernardofernandezz/tui-ebook-reader/internal/store"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/ui"
	"github.com/spf13/cobra"
)

var comicsCmd = &cobra.Command{
	Use:   "comics [título]",
	Short: "Busca, baixa e abre HQs do Internet Archive",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := store.LoadConfig()

		path, err := ui.RunCatalog(strings.Join(args, " "), cfg)
		if err != nil || path == "" {
			return err
		}
		return readFile(path, cfg, store.LoadState())
	},
}

func init() {
	rootCmd.AddCommand(comicsCmd)
}
