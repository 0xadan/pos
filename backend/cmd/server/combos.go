package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	ofdom "pos/backend/internal/ofertas/dominio"
)

// T-PC5-12 (RF-85 a): config/combos.json con los umbrales de los combos sugeridos. Sin el archivo
// rigen los valores iniciales; los campos ausentes toman el valor inicial y uno inválido o
// desconocido corta el arranque.
func decodificarConfigCombos(b []byte) (ofdom.ConfigCombos, error) {
	cfg := ofdom.ConfigCombosPorDefecto()
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("combos.json no es válido: %w", err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return cfg, errors.New("combos.json tiene datos después del objeto")
	}
	return cfg, cfg.Validar()
}

func cargarConfigCombos(ruta string) (ofdom.ConfigCombos, error) {
	b, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return ofdom.ConfigCombosPorDefecto(), nil
	}
	if err != nil {
		return ofdom.ConfigCombos{}, fmt.Errorf("config combos: %w", err)
	}
	return decodificarConfigCombos(b)
}
