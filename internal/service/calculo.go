package service

import (
	"extratificador/internal/model"
	"strconv"
)

// DescontoPorDia define a regra do ciclo 6x2:
// Dia 2 e 3 -> 5 cm
// Dia 4, 5 e 6 -> 7 cm
// Dia 1 não aplica desconto (é a base).
func DescontoPorDia(dia model.CicloDia) float64 {
	switch dia {
	case model.Dia2, model.Dia3:
		return 5
	case model.Dia4, model.Dia5, model.Dia6:
		return 7
	default:
		return 0
	}
}

// FiltrarMedidasPorDia retorna apenas as medidas do dia especificado
func FiltrarMedidasPorDia(base model.Medidas, dia model.CicloDia) model.Medidas {
	filtradas := make(model.Medidas)

	for codigo, valor := range base {
		if incluirNoDia(codigo, dia) {
			filtradas[codigo] = valor
		}
	}

	return filtradas
}

// incluirNoDia verifica se o código deve ser incluído no dia especificado
func incluirNoDia(codigo string, dia model.CicloDia) bool {
	// Converte o código para número
	num, err := strconv.Atoi(codigo)
	if err != nil {
		return false
	}

	switch dia {
	case model.Dia2, model.Dia5:
		// Dia 2 e 5: 1310 ao 1318
		return num >= 1310 && num <= 1318
	case model.Dia3, model.Dia6:
		// Dia 3 e 6: 1319 ao 1327
		return num >= 1319 && num <= 1327
	case model.Dia4:
		// Dia 4: 1301 ao 1309
		return num >= 1301 && num <= 1309
	default:
		// Dia 1: todas as medidas
		return true
	}
}

// AplicarDesconto aplica a regra para o dia informado.
func AplicarDesconto(base model.Medidas, dia model.CicloDia) model.Medidas {
	// Primeiro filtra as medidas para o dia
	medidasFiltradas := FiltrarMedidasPorDia(base, dia)

	// Depois aplica o desconto
	desconto := DescontoPorDia(dia)
	if desconto == 0 {
		return medidasFiltradas
	}
	return medidasFiltradas.ComDesconto(desconto)
}
