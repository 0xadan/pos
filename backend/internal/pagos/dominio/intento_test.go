// RF-08, RN-03, 7.4: intento de cobro con QR (T-PC2-03, tanda 1).
package dominio_test

import (
	"errors"
	"regexp"
	"testing"

	"pos/backend/internal/pagos/dominio"
)

var estadosIntento = []dominio.EstadoIntento{
	dominio.IntentoCreado, dominio.IntentoEsperandoPago, dominio.IntentoAprobado,
	dominio.IntentoRechazado, dominio.IntentoVencido, dominio.IntentoCancelado,
	dominio.IntentoTimeout,
}

// RF-08 RN-03 7.4 D2: se prueban los 49 pares; solo los listados son válidos
// (los finales no cambian y Creado no pasa a Cancelado).
func TestIntento_Transiciones_RN03(t *testing.T) {
	type par struct{ de, a dominio.EstadoIntento }
	validas := map[par]bool{
		{dominio.IntentoCreado, dominio.IntentoEsperandoPago}:    true,
		{dominio.IntentoCreado, dominio.IntentoRechazado}:        true,
		{dominio.IntentoCreado, dominio.IntentoTimeout}:          true,
		{dominio.IntentoEsperandoPago, dominio.IntentoAprobado}:  true,
		{dominio.IntentoEsperandoPago, dominio.IntentoVencido}:   true,
		{dominio.IntentoEsperandoPago, dominio.IntentoCancelado}: true,
		{dominio.IntentoEsperandoPago, dominio.IntentoRechazado}: true,
		{dominio.IntentoEsperandoPago, dominio.IntentoTimeout}:   true,
		{dominio.IntentoTimeout, dominio.IntentoAprobado}:        true,
		{dominio.IntentoTimeout, dominio.IntentoCancelado}:       true,
	}
	for _, de := range estadosIntento {
		for _, a := range estadosIntento {
			t.Run(string(de)+"_a_"+string(a), func(t *testing.T) {
				got, err := de.CambiarA(a)
				if validas[par{de, a}] {
					if err != nil || got != a {
						t.Fatalf("CambiarA = %q, %v; quiero %q", got, err, a)
					}
					return
				}
				if !errors.Is(err, dominio.ErrTransicionIntento) {
					t.Fatalf("error = %v; quiero ErrTransicionIntento", err)
				}
			})
		}
	}
}

// 7.2 7.4: los nombres se guardan en la base. "Abierto" define el único intento
// por venta y por cuenta (RN-03).
func TestIntento_NombresYAbiertos_RN03(t *testing.T) {
	casos := []struct {
		estado  dominio.EstadoIntento
		texto   string
		abierto bool
	}{
		{dominio.IntentoCreado, "Creado", true},
		{dominio.IntentoEsperandoPago, "EsperandoPago", true},
		{dominio.IntentoTimeout, "Timeout", true},
		{dominio.IntentoAprobado, "Aprobado", false},
		{dominio.IntentoRechazado, "Rechazado", false},
		{dominio.IntentoVencido, "Vencido", false},
		{dominio.IntentoCancelado, "Cancelado", false},
	}
	for _, c := range casos {
		if string(c.estado) != c.texto {
			t.Errorf("estado = %q; quiero %q", c.estado, c.texto)
		}
		if got := c.estado.Abierto(); got != c.abierto {
			t.Errorf("%s.Abierto() = %v; quiero %v", c.texto, got, c.abierto)
		}
	}
}

// RF-08 CP-05 CP-36 D4: estado de la orden de MP. Lo no resuelto sigue pendiente.
func TestResultadoOrdenMP_CP05(t *testing.T) {
	casos := []struct {
		status   string
		quiere   dominio.EstadoIntento
		resuelta bool
	}{
		{"processed", dominio.IntentoAprobado, true},
		{"failed", dominio.IntentoRechazado, true},
		{"expired", dominio.IntentoVencido, true},
		{"canceled", dominio.IntentoCancelado, true},
		{"refunded", dominio.IntentoRechazado, true},
		{"created", "", false},
		{"at_terminal", "", false},
		{"action_required", "", false},
		{"algo_nuevo", "", false},
		{"", "", false},
	}
	for _, c := range casos {
		got, resuelta := dominio.ResultadoOrdenMP(c.status)
		if got != c.quiere || resuelta != c.resuelta {
			t.Errorf("ResultadoOrdenMP(%q) = %q, %v; quiero %q, %v", c.status, got, resuelta, c.quiere, c.resuelta)
		}
	}
}

// RN-03 CP-36: cada intento lleva su referencia.
func TestReferenciaExterna_CP36(t *testing.T) {
	casos := []struct {
		venta  int64
		numero int
		quiere string
	}{
		{15, 1, "venta-15-1"},
		{15, 2, "venta-15-2"},
		{1234567, 11, "venta-1234567-11"},
	}
	for _, c := range casos {
		if got := dominio.ReferenciaExterna(c.venta, c.numero); got != c.quiere {
			t.Errorf("ReferenciaExterna(%d, %d) = %q; quiero %q", c.venta, c.numero, got, c.quiere)
		}
	}
}

// RN-03 CP-36: la cancelación usa una clave propia, derivada (UUIDv5) y estable.
func TestClaveCancelacion_RN03(t *testing.T) {
	const a = "3f2b8c1e-9a4d-4e6f-8b2a-1c5d7e9f0a12"
	const b = "7d1e4a90-2c3b-4f5a-9e8d-6b0c1a2f3d45"
	ca := dominio.ClaveCancelacion(a)
	uuidv5 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-5[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if !uuidv5.MatchString(ca) {
		t.Fatalf("clave = %q; quiero un UUIDv5", ca)
	}
	if otra := dominio.ClaveCancelacion(a); otra != ca {
		t.Errorf("no es estable: %q y %q", ca, otra)
	}
	if ca == a {
		t.Error("es igual a la clave del intento")
	}
	if dominio.ClaveCancelacion(b) == ca {
		t.Error("dos intentos comparten clave de cancelación")
	}
}

// RF-53, RN-03: constante MedioIntentoPoint distinta a QR y TRANSFERENCIA.
func TestMedioIntentoPoint_RN03(t *testing.T) {
	if dominio.MedioIntentoPoint != "POINT" {
		t.Fatalf("MedioIntentoPoint = %q; quiero POINT", dominio.MedioIntentoPoint)
	}
	if dominio.MedioIntentoPoint == dominio.MedioIntentoQR || dominio.MedioIntentoPoint == dominio.MedioIntentoTransferencia {
		t.Error("MedioIntentoPoint choca con otro medio")
	}
}
