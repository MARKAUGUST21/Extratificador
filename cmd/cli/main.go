package main

import (
	"bufio"
	"errors"
	"extratificador/internal/model"
	"extratificador/internal/service"
	"extratificador/internal/storage"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

const arquivo = "medidas.json"

func main() {
	fmt.Println("----------- Lista de Extratificação ------------")
	fmt.Println("1 - Primeiro dia (cadastrar base)")
	fmt.Println("2 - Segundo dia (1310-1318)")
	fmt.Println("3 - Terceiro dia (1319-1327)")
	fmt.Println("4 - Quarto dia (1301-1309)")
	fmt.Println("5 - Quinto dia (1310-1318)")
	fmt.Println("6 - Sexto dia (1319-1327)")

	dia := lerDia()
	st := storage.NewJSONStorage(arquivo)

	switch dia {
	case model.Dia1:
		medidas := lerMedidasDoUsuario()
		if len(medidas) == 0 {
			fmt.Println("Nenhuma medida informada. Encerrando.")
			return
		}
		if err := st.SaveBase(medidas); err != nil {
			fmt.Println("Erro ao salvar medidas:", err)
			return
		}
		fmt.Printf("Medidas base salvas em %s.\n", arquivo)

	default:
		base, err := st.LoadBase()
		if err != nil {
			fmt.Println("Erro ao carregar base:", err)
			return
		}
		resultado := service.AplicarDesconto(base, dia)
		fmt.Printf("\n--- Medidas (Dia %d) ---\n", dia)
		mostrarInfoDia(dia)
		imprimirOrdenado(resultado)
	}
}

// mostrarInfoDia exibe informações sobre quais códigos são mostrados no dia
func mostrarInfoDia(dia model.CicloDia) {
	switch dia {
	case model.Dia2, model.Dia5:
		fmt.Println("Códigos: 1310 ao 1318")
	case model.Dia3, model.Dia6:
		fmt.Println("Códigos: 1319 ao 1327")
	case model.Dia4:
		fmt.Println("Códigos: 1301 ao 1309")
	}
	fmt.Println()
}

// lerDia lê a opção (1..6) e retorna como model.CicloDia.
func lerDia() model.CicloDia {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Escolha o dia (1..6): ")
		raw, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Erro ao ler entrada:", err)
			continue
		}
		raw = strings.TrimSpace(raw)
		val, err := strconv.Atoi(raw)
		if err == nil && val >= 1 && val <= 6 {
			return model.CicloDia(val)
		}
		fmt.Println("Opção inválida. Tente novamente.")
	}
}

// lerMedidasDoUsuario captura pares (codigo, valor) até digitar 'fim'.
func lerMedidasDoUsuario() model.Medidas {
	reader := bufio.NewReader(os.Stdin)
	medidas := make(model.Medidas)

	fmt.Println("\nDigite as medidas base (código e valor em cm).")
	fmt.Println("Ex.: 1301 192   |   1302 186")
	fmt.Println("Digite 'fim' para encerrar.\n")

	for {
		fmt.Print("Entrada: ")
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Erro ao ler entrada:", err)
			continue
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.EqualFold(line, "fim") {
			break
		}

		cod, val, err := parseEntrada(line)
		if err != nil {
			fmt.Println("Formato inválido. Use: <codigo> <valor>  |  ou 'fim'")
			continue
		}
		medidas[cod] = val
	}
	return medidas
}

func parseEntrada(s string) (codigo string, valor float64, err error) {
	parts := strings.Fields(s)
	if len(parts) != 2 {
		return "", 0, errors.New("esperava 2 campos")
	}
	codigo = parts[0]
	valor, err = strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return "", 0, err
	}
	return codigo, valor, nil
}

// imprimirOrdenado mostra por ordem numérica do código (se possível).
func imprimirOrdenado(m model.Medidas) {
	type kv struct {
		cod string
		val float64
	}
	list := make([]kv, 0, len(m))
	for c, v := range m {
		list = append(list, kv{c, v})
	}

	// Tenta ordenar numericamente pelo código; se falhar, ordena lexicograficamente.
	sort.Slice(list, func(i, j int) bool {
		ni, ei := strconv.Atoi(list[i].cod)
		nj, ej := strconv.Atoi(list[j].cod)
		if ei == nil && ej == nil {
			return ni < nj
		}
		return list[i].cod < list[j].cod
	})

	for _, item := range list {
		fmt.Printf("%s: %.2f\n", item.cod, item.val)
	}
}
