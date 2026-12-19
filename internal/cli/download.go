package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/bernardofernandezz/tui-ebook-reader/internal/fetch"
	"github.com/bernardofernandezz/tui-ebook-reader/internal/store"
	"github.com/spf13/cobra"
)

var downloadCmd = &cobra.Command{
	Use:   "download <id>",
	Short: "Baixa um EPUB do Project Gutenberg para a biblioteca",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("id inválido: %q (use o número do Project Gutenberg, ex.: 1342)", args[0])
		}

		book, err := fetchGutenberg(id)
		if err != nil {
			return err
		}
		src, err := book.epubURL()
		if err != nil {
			return err
		}

		cfg := store.LoadConfig()
		if err := os.MkdirAll(cfg.LibraryDir, 0o755); err != nil {
			return err
		}

		name := fetch.SafeName(book.Title)
		if name == "" {
			name = fmt.Sprintf("gutenberg-%d", book.ID)
		}
		dest := filepath.Join(cfg.LibraryDir, name+".epub")
		if _, err := os.Stat(dest); err == nil {
			fmt.Printf("já existe: %s\n", dest)
			return nil
		}

		fmt.Printf("baixando %s (%s)...\n", book.Title, book.author())
		if err := fetch.ToFile(cmd.Context(), gutenbergClient, src, dest, nil); err != nil {
			return err
		}
		fmt.Printf("salvo em %s\n", dest)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(downloadCmd)
}
