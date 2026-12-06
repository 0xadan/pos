// Package servicio orquesta la impresora y el cajón (T-PC1-17).
package servicio

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"pos/backend/internal/hardware/dominio"
)

// impresoraJSON usa punteros para distinguir un campo que falta o es null.
type impresoraJSON struct {
	Columnas *int `json:"columnas"`
	CajonPin *int `json:"cajon_pin"`
}

type comercioJSON struct {
	NombreFantasia *string `json:"nombre_fantasia"`
	Direccion      *string `json:"direccion"`
	Telefono       *string `json:"telefono"`
}

// CargarConfigImpresora lee config/impresora.json. Sin archivo, devuelve
// dominio.ConfigImpresoraPorDefecto. Es estricta: un campo desconocido,
// faltante o null, datos después del objeto o un valor inválido dan error
// (y el valor cero). RF-39 RNF-05.
func CargarConfigImpresora(ruta string) (dominio.ConfigImpresora, error) {
	var cj impresoraJSON
	existe, err := decodificarEstricto(ruta, &cj)
	if err != nil {
		return dominio.ConfigImpresora{}, fmt.Errorf("config impresora: %w", err)
	}
	if !existe {
		return dominio.ConfigImpresoraPorDefecto(), nil
	}
	if cj.Columnas == nil || cj.CajonPin == nil {
		return dominio.ConfigImpresora{}, fmt.Errorf("config impresora %s: faltan campos o hay campos nulos", ruta)
	}
	c := dominio.ConfigImpresora{Columnas: *cj.Columnas, CajonPin: *cj.CajonPin}
	if err := c.Validar(); err != nil {
		return dominio.ConfigImpresora{}, fmt.Errorf("config impresora %s: %w", ruta, err)
	}
	return c, nil
}

// CargarComercio lee config/comercio.json. Sin archivo, devuelve el comercio
// vacío (sin encabezado). Estricta como CargarConfigImpresora; un texto vacío
// es válido. 11.1.
func CargarComercio(ruta string) (dominio.Comercio, error) {
	var cj comercioJSON
	existe, err := decodificarEstricto(ruta, &cj)
	if err != nil {
		return dominio.Comercio{}, fmt.Errorf("config comercio: %w", err)
	}
	if !existe {
		return dominio.Comercio{}, nil
	}
	if cj.NombreFantasia == nil || cj.Direccion == nil || cj.Telefono == nil {
		return dominio.Comercio{}, fmt.Errorf("config comercio %s: faltan campos o hay campos nulos", ruta)
	}
	c := dominio.Comercio{NombreFantasia: *cj.NombreFantasia, Direccion: *cj.Direccion, Telefono: *cj.Telefono}
	if err := c.Validar(); err != nil {
		return dominio.Comercio{}, fmt.Errorf("config comercio %s: %w", ruta, err)
	}
	return c, nil
}

// decodificarEstricto lee un objeto JSON sin campos desconocidos ni datos de
// más. Devuelve false (sin error) si el archivo no existe.
func decodificarEstricto(ruta string, destino any) (bool, error) {
	b, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return false, fmt.Errorf("%s: %w", ruta, err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return false, fmt.Errorf("%s: datos después del objeto", ruta)
	}
	return true, nil
}
