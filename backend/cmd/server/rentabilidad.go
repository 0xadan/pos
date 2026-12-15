package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	posdom "pos/backend/internal/pos/dominio"
)

// T-PC5-06 (RF-22): config/rentabilidad.json con los umbrales del mapa de productos.
// Sin el archivo rigen los valores iniciales; uno inválido corta el arranque.
func cargarConfigRentabilidad(ruta string) (posdom.ConfigRentabilidad, error) {
	b, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return posdom.ConfigRentabilidadPorDefecto(), nil
	}
	if err != nil {
		return posdom.ConfigRentabilidad{}, fmt.Errorf("config rentabilidad: %w", err)
	}
	return posdom.LeerConfigRentabilidad(b)
}
