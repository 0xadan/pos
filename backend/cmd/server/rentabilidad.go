package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	posdom "pos/backend/internal/pos/dominio"
)

// T-PC5-06 (RF-22): config/rentabilidad.json con los umbrales del mapa de productos.
// Sin el archivo rigen los valores iniciales; los campos ausentes toman el valor
// inicial y uno inválido o desconocido corta el arranque.
func decodificarConfigRentabilidad(b []byte) (posdom.ConfigRentabilidad, error) {
	cfg := posdom.ConfigRentabilidadPorDefecto()
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("rentabilidad.json no es válido: %w", err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return cfg, errors.New("rentabilidad.json tiene datos después del objeto")
	}
	return cfg, cfg.Validar()
}

func cargarConfigRentabilidad(ruta string) (posdom.ConfigRentabilidad, error) {
	b, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return posdom.ConfigRentabilidadPorDefecto(), nil
	}
	if err != nil {
		return posdom.ConfigRentabilidad{}, fmt.Errorf("config rentabilidad: %w", err)
	}
	return decodificarConfigRentabilidad(b)
}
