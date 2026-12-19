package cli

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/bernardofernandezz/tui-ebook-reader/internal/update"
	"github.com/spf13/cobra"
)

// appVersion é a versão do binário, gravada no build (ver Execute).
var appVersion = "dev"

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Atualiza o tbook para a versão mais recente",
	Long: `Baixa a última release do GitHub, confere o checksum e troca o binário atual.

Com --check, só mostra se há uma versão nova.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		check, _ := cmd.Flags().GetBool("check")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		client := &http.Client{Timeout: 2 * time.Minute}

		if appVersion == "dev" {
			return fmt.Errorf("esta é uma versão de desenvolvimento; instale uma release com o install.sh")
		}

		fmt.Println("verificando a última versão...")
		rel, err := update.Latest(ctx, client)
		if err != nil {
			return err
		}
		newer, err := update.Newer(appVersion, rel.Tag)
		if err != nil {
			return err
		}
		if !newer {
			fmt.Printf("tbook %s já está na versão mais recente\n", appVersion)
			return nil
		}
		if check {
			fmt.Printf("nova versão disponível: %s (atual: %s)\nrode: tbook update\n", rel.Tag, appVersion)
			return nil
		}

		exe, err := os.Executable()
		if err != nil {
			return err
		}
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}

		fmt.Printf("atualizando %s → %s (%s/%s)...\n", appVersion, rel.Tag, runtime.GOOS, runtime.GOARCH)
		if err := update.Apply(ctx, client, rel, runtime.GOOS, runtime.GOARCH, exe); err != nil {
			return err
		}
		fmt.Printf("tbook %s instalado em %s\n", rel.Tag, exe)
		return nil
	},
}

func init() {
	updateCmd.Flags().Bool("check", false, "só verifica se há uma versão nova")
	rootCmd.AddCommand(updateCmd)
}
