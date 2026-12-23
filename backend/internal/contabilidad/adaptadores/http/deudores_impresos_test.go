// RF-71 RF-86 (T-NUE-47): POST /api/clientes/deudores/imprimir.
package http_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"testing"

	contimp "pos/backend/internal/contabilidad/adaptadores/impresora"
	hwdom "pos/backend/internal/hardware/dominio"
)

type imprimidorDeudores struct {
	bytes []byte
	falla error
}

func (i *imprimidorDeudores) ImprimirDeudores(_ context.Context, d hwdom.DatosDeudores) error {
	if i.falla != nil {
		return i.falla
	}
	b, err := hwdom.ImpresoDeudores(d, 42)
	i.bytes = b
	return err
}

func TestHTTP_ImprimirDeudores(t *testing.T) {
	a := nuevaAPIDigital(t) // Juan debe $8.000 y no está vencido
	imp := &imprimidorDeudores{}
	a.svc.FijarImpresoraDeudores(contimp.NuevaDeudores(imp))
	a.post("/api/clientes/deudores/imprimir", `{}`).quiere(t, http.StatusOK)
	for _, texto := range []string{"DEUDORES", "Juan P\x82rez", "$8.000,00", "Total"} {
		if !bytes.Contains(imp.bytes, []byte(texto)) {
			t.Errorf("falta %q en %q", texto, imp.bytes)
		}
	}
	a.post("/api/clientes/deudores/imprimir", `{"filtro":"vencidos"}`).quiere(t, http.StatusOK)
	if !bytes.Contains(imp.bytes, []byte("Nadie te debe nada.")) {
		t.Errorf("vencidos = %q", imp.bytes)
	}
	a.post("/api/clientes/deudores/imprimir", `{"filtro":"otro"}`).quiere(t, http.StatusBadRequest)
	imp.falla = errors.New("sin papel")
	if cod := a.post("/api/clientes/deudores/imprimir", `{}`).quiere(t, http.StatusConflict).codigoError(t); cod != "no_disponible" {
		t.Errorf("falla = %s", cod)
	}
}
