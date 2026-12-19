package cli

import (
	"errors"
	"io/fs"

	"github.com/bernardofernandezz/tui-ebook-reader/internal/store"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/ui"
	"github.com/spf13/cobra"
)

var libraryCmd = &cobra.Command{
	Use:   "library",
	Short: "Abre a estante com capas, progresso e busca",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runShelf()
	},
}

// runShelf alterna entre a estante e o leitor: fechar o livro (ou desistir
// da busca de HQs) volta para a estante, até o usuário sair dela.
func runShelf() error {
	cfg := store.LoadConfig()
	st := store.LoadState()

	var opts ui.LibraryOpts
	for {
		paths, err := listBooks(cfg.LibraryDir)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}

		choice, err := ui.RunLibrary(paths, cfg, st, opts)
		if err != nil {
			return err
		}

		path := choice.Path
		switch choice.Action {
		case ui.LibraryOpen:
		case ui.LibraryCatalog:
			if path, err = ui.RunCatalog("", cfg); err != nil {
				return err
			}
		default:
			return nil
		}

		opts = choice.Resume
		opts.Focus = path
		if path == "" {
			continue
		}
		if err := readFile(path, cfg, st); err != nil {
			opts.Notice = err.Error()
		}
	}
}

func init() {
	rootCmd.AddCommand(libraryCmd)
}
