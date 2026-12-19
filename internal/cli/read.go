package cli

import (
	"github.com/bernardofernandezz/tui-ebook-reader/internal/comic"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/core"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/epub"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/store"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/ui"
	"github.com/spf13/cobra"
)

var readCmd = &cobra.Command{
	Use:   "read <arquivo|nome>",
	Short: "Abre um livro ou uma HQ no terminal",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runReader(args[0])
	},
}

func runReader(name string) error {
	cfg := store.LoadConfig()

	path, err := resolveBook(name, cfg.LibraryDir)
	if err != nil {
		return err
	}
	return readFile(path, cfg, store.LoadState())
}

// readFile abre o leitor certo para o arquivo: HQ ou EPUB.
func readFile(path string, cfg *store.Config, st *store.State) error {
	if comic.IsComic(path) {
		c, err := comic.Open(path)
		if err != nil {
			return err
		}
		defer c.Close()
		return ui.RunComic(core.New(c, st), cfg)
	}

	book, err := epub.Open(path)
	if err != nil {
		return err
	}
	return ui.Run(core.New(book, st), cfg)
}

func init() {
	rootCmd.AddCommand(readCmd)
}
