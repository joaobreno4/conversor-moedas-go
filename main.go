package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	// 1. Tenta ler o arquivo rates.json no diretório atual
	content, err := os.ReadFile("rates.json")
	if err != nil {
		fmt.Println("Erro: O arquivo 'rates.json' não foi encontrado no diretório atual.")
		fmt.Println("Certifique-se de que o arquivo existe antes de executar o conversor.")
		os.Exit(1)
	}

	// 2. Declara o mapa e faz o Unmarshal (converte JSON para Map do Go)
	var rates map[string]float64
	err = json.Unmarshal(content, &rates)
	if err != nil {
		fmt.Println("Erro: O arquivo 'rates.json' possui um formato inválido.")
		os.Exit(1)
	}

	// 3. Verificação de argumentos (Uso correto da CLI)
	if len(os.Args) != 3 {
		fmt.Println("Uso: convert [valor_em_brl] [moeda_destino]")
		
		// Gera a lista de moedas suportadas vinda do JSON
		moedas := make([]string, 0, len(rates))
		for m := range rates {
			moedas = append(moedas, m)
		}
		sort.Strings(moedas)

		fmt.Printf("Moedas suportadas: %s\n", strings.Join(moedas, ", "))
		os.Exit(1)
	}

	// 4. Captura dos argumentos
	valorStr := os.Args[1]
	moedaDestino := strings.ToUpper(os.Args[2])

	// 5. Conversão da string para float64
	valorBRL, err := strconv.ParseFloat(valorStr, 64)
	if err != nil {
		fmt.Printf("Erro: '%s' não é um número válido.\n", valorStr)
		os.Exit(1)
	}

	// 6. Busca a taxa no map carregado do JSON
	taxa, existe := rates[moedaDestino]
	if !existe {
		fmt.Printf("Erro: Moeda '%s' não encontrada no arquivo de taxas.\n", moedaDestino)
		os.Exit(1)
	}

	// 7. Cálculo e exibição do resultado
	resultado := valorBRL * taxa
	fmt.Printf("%.2f\n", resultado)
}
