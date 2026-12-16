package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

// configJSON es una configuración de config/*.json: se valida sola.
type configJSON interface{ Validar() error }

// decodificarJSON lee un objeto sobre los valores por defecto: los campos ausentes los conservan, uno
// desconocido, inválido o con datos de más corta el arranque (PC-5 H7).
func decodificarJSON[T configJSON](b []byte, archivo string, porDefecto T) (T, error) {
	cfg := porDefecto
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("%s no es válido: %w", archivo, err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return cfg, fmt.Errorf("%s tiene datos después del objeto", archivo)
	}
	return cfg, cfg.Validar()
}

// cargarJSON lee ruta con decodificarJSON; sin archivo rige el valor por defecto. nombre va en el error de lectura.
func cargarJSON[T configJSON](ruta, nombre, archivo string, porDefecto T) (T, error) {
	b, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return porDefecto, nil
	}
	if err != nil {
		var cero T
		return cero, fmt.Errorf("config %s: %w", nombre, err)
	}
	return decodificarJSON(b, archivo, porDefecto)
}
