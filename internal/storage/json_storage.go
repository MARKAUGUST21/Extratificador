package storage

import (
	"encoding/json"
	"errors"
	"extratificador/internal/model"
	"os"
)

// JSONStorage salva/carrega as medidas base em um arquivo JSON.
type JSONStorage struct {
	Path string
}

func NewJSONStorage(path string) *JSONStorage {
	return &JSONStorage{Path: path}
}

func (s *JSONStorage) SaveBase(m model.Medidas) error {
	f, err := os.Create(s.Path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(m)
}

func (s *JSONStorage) LoadBase() (model.Medidas, error) {
	f, err := os.Open(s.Path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("arquivo de medidas base não encontrado; cadastre no Dia 1")
		}
		return nil, err
	}
	defer f.Close()

	var m model.Medidas
	if err := json.NewDecoder(f).Decode(&m); err != nil {
		return nil, err
	}
	return m, nil
}
