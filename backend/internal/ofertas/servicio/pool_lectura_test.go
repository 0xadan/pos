package servicio_test

import (
	"context"
	"testing"
	"time"

	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
)

// tomarLectoras ocupa n conexiones del pool de lectura hasta el final de la prueba.
func tomarLectoras(t *testing.T, b *db.Base, n int) {
	t.Helper()
	for range n {
		c, err := b.Lector().Conn(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
	}
}

// RNF-01, AUDITORIA-PC-6 H1: armar las partes de un cartel, el lote de carteles y activar una oferta
// usan una sola conexión de lectura aunque el producto no tenga margen propio (margen de su
// categoría, RN-17). Con 3 de las 4 conexiones ocupadas, cada pedido tiene que terminar: si la
// categoría se leyera con otra conexión del pool, quedaría esperando la quinta hasta el plazo.
func TestOfertas_UnaSolaConexionDeLectura_H1(t *testing.T) {
	e := nuevoEntorno(t)
	vigente := e.crear(e.yogures("2 yogures")) // yogur sin margen propio: lee la categoría
	pb := e.combo(250000)                      // hamburguesa y pan, tampoco tienen margen propio
	pb.Estado = servicio.EstadoBorrador
	borrador := e.crear(pb)
	tomarLectoras(t, e.base, 3)

	casos := []struct {
		nombre string
		correr func(ctx context.Context) error
	}{
		{"PartesCartel", func(ctx context.Context) error { _, err := e.svc.PartesCartel(ctx, vigente.ID); return err }},
		{"CartelesPorIDs", func(ctx context.Context) error { _, err := e.svc.CartelesPorIDs(ctx, []int64{vigente.ID}); return err }},
		{"Activar", func(ctx context.Context) error {
			_, err := e.svc.Activar(ctx, borrador.ID, servicio.Forzado{})
			return err
		}},
	}
	for _, c := range casos {
		ctx, cancelar := context.WithTimeout(e.ctx, 3*time.Second)
		err := c.correr(ctx)
		cancelar()
		if err != nil {
			t.Errorf("%s con 1 conexión de lectura libre: %v; quiero que termine sin esperar otra", c.nombre, err)
		}
	}
}
