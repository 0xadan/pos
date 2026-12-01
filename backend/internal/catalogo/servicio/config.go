package servicio

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"

	"pos/backend/internal/catalogo/dominio"
)

type equivalenciasJSON struct {
	Prefijos map[string]string `json:"prefijos"`
	Exactos  map[string]string `json:"exactos"`
}

type configImportadorJSON struct {
	Equivalencias        equivalenciasJSON `json:"equivalencias"`
	SumarIVAAlCosto      bool              `json:"sumar_iva_al_costo"`
	IncluirInactivos     bool              `json:"incluir_inactivos"`
	ActualizarExistentes bool              `json:"actualizar_existentes"`
	ReferenciaInicial    int64             `json:"referencia_inicial"`
	MaxArchivoBytes      int64             `json:"max_archivo_bytes"`
}

// CargarConfigImportador lee y valida de forma estricta la configuración del
// importador StarPOS (RF-49). Rechaza campos desconocidos, faltantes o nulos.
func CargarConfigImportador(ruta string) (dominio.ConfigImportador, error) {
	b, err := os.ReadFile(ruta)
	if err != nil {
		return dominio.ConfigImportador{}, fmt.Errorf("config importador: %w", err)
	}

	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var cj configImportadorJSON
	if err := dec.Decode(&cj); err != nil {
		return dominio.ConfigImportador{}, fmt.Errorf("config importador %s: %w", ruta, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return dominio.ConfigImportador{}, fmt.Errorf("config importador %s: datos después del objeto", ruta)
	}

	if err := exigirCamposConfig(b, reflect.TypeFor[configImportadorJSON](), ""); err != nil {
		return dominio.ConfigImportador{}, fmt.Errorf("config importador %s: %w", ruta, err)
	}

	cfg := dominio.ConfigImportador{
		Equivalencias: dominio.EquivalenciasGenericos{
			Prefijos: cj.Equivalencias.Prefijos,
			Exactos:  cj.Equivalencias.Exactos,
		},
		SumarIVAAlCosto:      cj.SumarIVAAlCosto,
		IncluirInactivos:     cj.IncluirInactivos,
		ActualizarExistentes: cj.ActualizarExistentes,
		ReferenciaInicial:    cj.ReferenciaInicial,
		MaxArchivoBytes:      cj.MaxArchivoBytes,
	}
	if err := dominio.ValidarConfigImportador(cfg); err != nil {
		return dominio.ConfigImportador{}, fmt.Errorf("config importador %s: %w", ruta, err)
	}
	return cfg, nil
}

func exigirCamposConfig(crudo []byte, tipo reflect.Type, ruta string) error {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(crudo, &m); err != nil {
		return err
	}
	if m == nil {
		raiz := strings.Trim(ruta, ".")
		if raiz == "" {
			raiz = "el archivo"
		}
		return fmt.Errorf("%s: se esperaba un objeto", raiz)
	}
	for i := range tipo.NumField() {
		campo := tipo.Field(i)
		clave := campo.Tag.Get("json")
		valor, ok := m[clave]
		if !ok || string(bytes.TrimSpace(valor)) == "null" {
			return fmt.Errorf("falta el campo %s", ruta+clave)
		}
		if campo.Type.Kind() == reflect.Struct {
			if err := exigirCamposConfig(valor, campo.Type, ruta+clave+"."); err != nil {
				return err
			}
		}
	}
	return nil
}
