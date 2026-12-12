package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	catalogobalanza "pos/backend/internal/catalogo/adaptadores/balanza"
	catalogodom "pos/backend/internal/catalogo/dominio"
	catalogo "pos/backend/internal/catalogo/servicio"
	posdom "pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/configuracion"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/outbox"
)

// T-PC4-01 (RF-03, 10.4, ADR 0025): config/balanza.json y el cableado de la
// exportación de PLU. Sin el archivo rigen los valores por defecto.

type configBalanzaJSON struct {
	ArchivoPLU string `json:"archivo_plu"`
	FormatoPLU string `json:"formato_plu"`
}

func configBalanzaPorDefecto() catalogodom.ConfigBalanza {
	return catalogodom.ConfigBalanza{FormatoPLU: catalogodom.FormatoPLUGenerico1}
}

func decodificarConfigBalanza(b []byte) (catalogodom.ConfigBalanza, error) {
	var j configBalanzaJSON
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&j); err != nil {
		return catalogodom.ConfigBalanza{}, err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return catalogodom.ConfigBalanza{}, errors.New("hay datos después del objeto JSON")
	}
	c := catalogodom.ConfigBalanza{ArchivoPLU: j.ArchivoPLU, FormatoPLU: catalogodom.FormatoPLU(j.FormatoPLU)}
	if err := c.Validar(); err != nil {
		return catalogodom.ConfigBalanza{}, err
	}
	return c, nil
}

func serializarConfigBalanza(c catalogodom.ConfigBalanza) ([]byte, error) {
	if err := c.Validar(); err != nil {
		return nil, err
	}
	b, err := json.MarshalIndent(configBalanzaJSON{ArchivoPLU: c.ArchivoPLU, FormatoPLU: string(c.FormatoPLU)}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// cargarConfigBalanza lee balanza.json; sin archivo, los valores por defecto.
func cargarConfigBalanza(ruta string) (catalogodom.ConfigBalanza, error) {
	b, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return configBalanzaPorDefecto(), nil
	}
	if err != nil {
		return catalogodom.ConfigBalanza{}, fmt.Errorf("config balanza: %w", err)
	}
	c, err := decodificarConfigBalanza(b)
	if err != nil {
		return catalogodom.ConfigBalanza{}, fmt.Errorf("config balanza %s: %w", ruta, err)
	}
	return c, nil
}

// efectivaBalanza completa la ruta vacía con <dirDatos>/balanza/plu.csv.
func efectivaBalanza(c catalogodom.ConfigBalanza, dirDatos string) catalogodom.ConfigBalanza {
	if c.ArchivoPLU == "" {
		c.ArchivoPLU = filepath.Join(dirDatos, "balanza", "plu.csv")
	}
	return c
}

// conectarBalanza cablea la exportación de PLU del catálogo (destino real,
// outbox y manejador) y devuelve el formato de etiquetas para la caja.
func conectarBalanza(ctx context.Context, svc *catalogo.Servicio, cola *outbox.Outbox, c catalogodom.ConfigBalanza, dirDatos string) error {
	svc.FijarBalanza(catalogobalanza.NuevoArchivo(), cola, efectivaBalanza(c, dirDatos))
	cola.Registrar(catalogo.EventoPLUBalanzaExportacionPedida, svc.ManejadorPLU(), catalogo.PoliticaPLU)
	// Una exportación al arrancar: el archivo queda al día aunque no cambie ningún pesable.
	return svc.PedirExportacionPLU(ctx)
}

// verificarRutaBalanza rechaza un archivo_plu dentro de la carpeta de secretos
// o de config (RN-21, ADR 0025): ahí la exportación no puede escribir.
func verificarRutaBalanza(c catalogodom.ConfigBalanza, dirSecretos, dirConfig string) error {
	if c.ArchivoPLU == "" {
		return nil
	}
	for _, d := range []string{dirSecretos, dirConfig} {
		if rutaBajoDir(c.ArchivoPLU, d) {
			return catalogodom.DatosInvalidos("Esa carpeta no se puede usar para el archivo de la balanza.")
		}
	}
	return nil
}

func rutaBajoDir(ruta, dir string) bool {
	if dir == "" {
		return false
	}
	rel, err := filepath.Rel(filepath.Clean(dir), ruta)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// formatoBalanzaDe pasa balanza_ean de features al formato de la caja.
func formatoBalanzaDe(f flags.BalanzaEAN) posdom.FormatoBalanza {
	return posdom.FormatoBalanza{
		Prefijos: f.Prefijos, PLUDigitos: f.PLUDigitos, Valor: f.Valor,
		ValorDigitos: f.ValorDigitos, Decimales: f.Decimales,
	}
}

// seccionBalanza es balanza.json en Configuración; rige al instante.
func seccionBalanza(svc *catalogo.Servicio, cola *outbox.Outbox, dirDatos, dirSecretos, dirConfig string) (configuracion.Seccion, error) {
	porDefecto, err := serializarConfigBalanza(configBalanzaPorDefecto())
	return configuracion.Seccion{
		Nombre:     "balanza",
		Archivo:    "balanza.json",
		PorDefecto: porDefecto,
		Validar: func(_, nuevo []byte) ([]byte, error) {
			c, err := decodificarConfigBalanza(nuevo)
			if err != nil {
				return nil, err
			}
			if err := verificarRutaBalanza(c, dirSecretos, dirConfig); err != nil {
				return nil, err
			}
			return serializarConfigBalanza(c)
		},
		Aplicar: func(b []byte) error {
			c, err := decodificarConfigBalanza(b)
			if err != nil {
				return err
			}
			svc.FijarBalanza(catalogobalanza.NuevoArchivo(), cola, efectivaBalanza(c, dirDatos))
			return svc.PedirExportacionPLU(context.Background())
		},
	}, err
}
