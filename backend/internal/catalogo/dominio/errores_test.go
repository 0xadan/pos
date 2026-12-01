// Errores del catálogo con código de API y mensaje para el cajero (plan
// T-PC1-05, "API": 400 datos_invalidos, 404 no_existe, 409 …; resolución 1:
// falta_dueno). Mensajes en rioplatense, cortos y sin jerga (CLAUDE.md).
// RN-21 RF-37. T-PC1-05 (a).
package dominio_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"pos/backend/internal/catalogo/dominio"
)

func TestErrores_CodigosYMensajes(t *testing.T) {
	casos := []struct {
		err *dominio.Error
		cod string
	}{
		{dominio.ErrNoExiste, "no_existe"},
		{dominio.ErrReferenciaRepetida, "referencia_repetida"},
		{dominio.ErrCodigoGenericoRepetido, "codigo_generico_repetido"},
		{dominio.ErrPLURepetido, "plu_repetido"},
		{dominio.ErrNombreRepetido, "nombre_repetido"},
		{dominio.ErrTieneActivos, "tiene_activos"},
		{dominio.ErrPadreInactivo, "padre_inactivo"},
		{dominio.ErrFaltaDueno, "falta_dueno"},
		{dominio.ErrCodigoBarraRepetido, "codigo_barra_repetido"}, // T-PC1-05 (b), RF-34
	}
	jerga := []string{"sql", "constraint", "unique", "null", "foreign", "error:", "tx", "check"}
	vistos := map[string]bool{}
	for _, c := range casos {
		t.Run(c.cod, func(t *testing.T) {
			if c.err == nil {
				t.Fatal("error nil")
			}
			if c.err.Codigo != c.cod {
				t.Errorf("Codigo = %q; quiero %q", c.err.Codigo, c.cod)
			}
			m := c.err.Mensaje
			if m == "" || utf8.RuneCountInString(m) > 80 {
				t.Errorf("Mensaje %q: vacío o largo (más de 80)", m)
			}
			if r, _ := utf8.DecodeRuneInString(m); !unicode.IsUpper(r) {
				t.Errorf("Mensaje %q no empieza con mayúscula", m)
			}
			for _, p := range jerga {
				if strings.Contains(strings.ToLower(m), p) {
					t.Errorf("Mensaje %q con jerga técnica (%q)", m, p)
				}
			}
			if vistos[m] {
				t.Errorf("Mensaje %q repetido entre códigos", m)
			}
			vistos[m] = true
			// Se reconoce envuelto, como lo devuelve el servicio.
			envuelto := fmt.Errorf("modificar producto 7: %w", c.err)
			if !errors.Is(envuelto, c.err) || codigo(envuelto) != c.cod {
				t.Errorf("envuelto con %%w no se reconoce: Is=%v codigo=%q", errors.Is(envuelto, c.err), codigo(envuelto))
			}
		})
	}
}

// Resolución 1: «Primero configurá el PIN del Dueño».
func TestErrores_FaltaDueno(t *testing.T) {
	if m := dominio.ErrFaltaDueno.Mensaje; !strings.HasPrefix(m, "Primero configurá el PIN del Dueño") {
		t.Errorf("Mensaje = %q; quiero «Primero configurá el PIN del Dueño»", m)
	}
}

// Las validaciones dan datos_invalidos con un mensaje que dice qué corregir.
func TestErrores_DatosInvalidos(t *testing.T) {
	d := normal()
	d.PrecioVentaCentavos = nil
	_, err := dominio.ValidarProducto(d)
	e, ok := errors.AsType[*dominio.Error](err)
	if !ok {
		t.Fatalf("err = %v; quiero *dominio.Error", err)
	}
	if e.Codigo != "datos_invalidos" || e.Mensaje == "" {
		t.Errorf("err = %+v; quiero datos_invalidos con mensaje", e)
	}
	if e.Error() == "" {
		t.Error("Error() vacío")
	}
}
