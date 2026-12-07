package main

import (
	"fmt"
	"github.com/Isaastnb/TidyBox/internal/config"
	"os"
)

func main() {
	cfg, err := config.Load("config.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Não foi possivel carregar a configuração: %v", err)
		os.Exit(1)
	}

	fmt.Printf("Configuração carregada!\n")
	fmt.Printf("formato de data ativo: %v\n", cfg.DateFormat)
	fmt.Printf("Regras de extensão carregadas: %v\n", len(cfg.Extensions))
}
