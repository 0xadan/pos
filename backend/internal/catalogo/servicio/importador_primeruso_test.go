package servicio_test

import (
	"context"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// T-NUE-67, RF-49: traer StarPOS avisa una vez lo que importó (dentro de la transacción); repetirlo sin novedades no.
func TestImportarStarPOS_AvisaLoImportado(t *testing.T) {
	e := nuevoEntorno(t, true)
	var avisos []dominio.TotalesImportacion
	e.svc.AlImportarStarPOS(func(_ context.Context, _ db.Ejecutor, tot dominio.TotalesImportacion) error {
		avisos = append(avisos, tot)
		return nil
	})
	raw := leerCSVRepo(t, "ARTICULOS1.csv")
	for range 2 {
		if _, err := e.svc.ImportarStarPOS(conCaja(t), raw, dominio.OpcionesImportacion{}); err != nil {
			t.Fatal(err)
		}
	}
	if len(avisos) != 1 || avisos[0].Importados == 0 {
		t.Fatalf("avisos = %+v", avisos)
	}
}
