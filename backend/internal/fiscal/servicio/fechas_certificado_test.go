package servicio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/registro"
)

// T-NUE-74, RF-09: queda anotado cuándo se cargó el certificado y cuándo ARCA entregó el último ticket de acceso.
func TestFechasDelCertificado_RF09(t *testing.T) {
	e := nuevoFx(t)
	par := fiscaltest.Par(t, fiscaltest.CuitA, 200)
	c, err := e.Svc.CargarCertificado(e.Ctx, fiscaltest.CuitA, par.CertPEM, registro.Secreto(par.ClavePEM), fiscaltest.PIN, false)
	if err != nil {
		t.Fatal(err)
	}
	if c.CertCargadoEn.IsZero() || !c.ProbadoEn.IsZero() {
		t.Fatalf("al cargar: cargado %v, probado %v", c.CertCargadoEn, c.ProbadoEn)
	}
	if _, err := e.Svc.ProbarConexion(e.Ctx, fiscaltest.CuitA); err != nil {
		t.Fatal(err)
	}
	lista, err := e.Svc.ListarFiscal(e.Ctx)
	if err != nil || len(lista) == 0 || !slices.ContainsFunc(lista, func(c dominio.CuitFiscal) bool {
		return c.CUIT == fiscaltest.CuitA && !c.ProbadoEn.IsZero()
	}) {
		t.Fatalf("después de probar = %+v, %v", lista, err)
	}
}
