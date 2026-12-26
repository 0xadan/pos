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
	MensajePie     *string `json:"mensaje_pie"` // opcional: los archivos viejos no lo tienen
}

// CargarConfigImpresora lee config/impresora.json. Sin archivo, devuelve
// dominio.ConfigImpresoraPorDefecto. Es estricta (ver
// DecodificarConfigImpresora). RF-39 RNF-05.
func CargarConfigImpresora(ruta string) (dominio.ConfigImpresora, error) {
	b, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return dominio.ConfigImpresoraPorDefecto(), nil
	}
	if err != nil {
		return dominio.ConfigImpresora{}, fmt.Errorf("config impresora: %w", err)
	}
	c, err := DecodificarConfigImpresora(b)
	if err != nil {
		return dominio.ConfigImpresora{}, fmt.Errorf("config impresora %s: %w", ruta, err)
	}
	return c, nil
}

// DecodificarConfigImpresora valida el contenido: un campo desconocido,
// faltante o null, datos después del objeto o un valor inválido dan error (y
// el valor cero).
func DecodificarConfigImpresora(b []byte) (dominio.ConfigImpresora, error) {
	var cj impresoraJSON
	if err := decodificarEstricto(b, &cj); err != nil {
		return dominio.ConfigImpresora{}, err
	}
	if cj.Columnas == nil || cj.CajonPin == nil {
		return dominio.ConfigImpresora{}, errors.New("faltan campos o hay campos nulos")
	}
	c := dominio.ConfigImpresora{Columnas: *cj.Columnas, CajonPin: *cj.CajonPin}
	if err := c.Validar(); err != nil {
		return dominio.ConfigImpresora{}, err
	}
	return c, nil
}

// SerializarConfigImpresora arma impresora.json, si la configuración es válida.
func SerializarConfigImpresora(c dominio.ConfigImpresora) ([]byte, error) {
	if err := c.Validar(); err != nil {
		return nil, err
	}
	return serializar(impresoraJSON{Columnas: &c.Columnas, CajonPin: &c.CajonPin})
}

// CargarComercio lee config/comercio.json. Sin archivo, devuelve el comercio
// vacío (sin encabezado). Estricta como CargarConfigImpresora; un texto vacío
// es válido. 11.1.
func CargarComercio(ruta string) (dominio.Comercio, error) {
	b, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return dominio.Comercio{}, nil
	}
	if err != nil {
		return dominio.Comercio{}, fmt.Errorf("config comercio: %w", err)
	}
	c, err := DecodificarComercio(b)
	if err != nil {
		return dominio.Comercio{}, fmt.Errorf("config comercio %s: %w", ruta, err)
	}
	return c, nil
}

// CompletarMensajePie conserva el mensaje al pie vigente cuando el pedido no trae el campo (una pantalla
// vieja no lo borra); con "" se borra.
func CompletarMensajePie(anterior, nuevo []byte, c dominio.Comercio) dominio.Comercio {
	var pedido, previo comercioJSON
	if json.Unmarshal(nuevo, &pedido) == nil && pedido.MensajePie == nil &&
		json.Unmarshal(anterior, &previo) == nil && previo.MensajePie != nil {
		c.MensajePie = *previo.MensajePie
	}
	return c
}

// DecodificarComercio valida el contenido de comercio.json.
func DecodificarComercio(b []byte) (dominio.Comercio, error) {
	var cj comercioJSON
	if err := decodificarEstricto(b, &cj); err != nil {
		return dominio.Comercio{}, err
	}
	if cj.NombreFantasia == nil || cj.Direccion == nil || cj.Telefono == nil {
		return dominio.Comercio{}, errors.New("faltan campos o hay campos nulos")
	}
	c := dominio.Comercio{NombreFantasia: *cj.NombreFantasia, Direccion: *cj.Direccion, Telefono: *cj.Telefono}
	if cj.MensajePie != nil {
		c.MensajePie = *cj.MensajePie
	}
	if err := c.Validar(); err != nil {
		return dominio.Comercio{}, err
	}
	return c, nil
}

// SerializarComercio arma comercio.json, si los datos son válidos.
func SerializarComercio(c dominio.Comercio) ([]byte, error) {
	if err := c.Validar(); err != nil {
		return nil, err
	}
	return serializar(comercioJSON{NombreFantasia: &c.NombreFantasia, Direccion: &c.Direccion, Telefono: &c.Telefono, MensajePie: &c.MensajePie})
}

func serializar(v any) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// decodificarEstricto lee un objeto JSON sin campos desconocidos ni datos de más.
func decodificarEstricto(b []byte, destino any) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("datos después del objeto")
	}
	return nil
}
