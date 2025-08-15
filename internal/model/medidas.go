package model

import "maps"

// Medidas representa o mapa de códigos (1301..1327) para valores em cm.
type Medidas map[string]float64

// CicloDia representa o dia do ciclo 6x2 (1..6).
type CicloDia int

const (
	Dia1 CicloDia = 1
	Dia2 CicloDia = 2
	Dia3 CicloDia = 3
	Dia4 CicloDia = 4
	Dia5 CicloDia = 5
	Dia6 CicloDia = 6
)

// Clone retorna uma cópia independente das medidas.
func (m Medidas) Clone() Medidas {
	return maps.Clone(m)
}

// ComDesconto devolve um novo map com o desconto aplicado a todos os itens.
func (m Medidas) ComDesconto(desconto float64) Medidas {
	out := make(Medidas, len(m))
	for codigo, valor := range m {
		out[codigo] = valor - desconto
	}
	return out
}
