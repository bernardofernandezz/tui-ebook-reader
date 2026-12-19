package cli

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "tbook [arquivo|nome]",
	Short: "Leitor de EPUB e HQs no terminal",
	Long: `Leitor de EPUB e HQs no terminal.

Sem argumentos, abre a estante da biblioteca. Com um arquivo ou nome,
abre direto o livro ou a HQ.`,
	Args:         cobra.MaximumNArgs(1),
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return runShelf()
		}
		return runReader(args[0])
	},
}

func Execute(version string) {
	appVersion = version
	rootCmd.Version = version
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1) // o cobra já imprime o erro
	}
}
