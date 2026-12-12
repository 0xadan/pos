// RF-11 RF-70 RN-02 @PC-3 (T-PC3-09, tanda 2): consultas del tope anual sobre SQLite real (migración 0029).
//
// Contrato fijado (sqlite.Repositorio, también en servicio.Repositorio):
//
//	ListarTopes(ctx, q db.Ejecutor) ([]dominio.TopeMonotributo, error)           // por categoría y vigencia_desde
//	InsertarTope(ctx, q db.Ejecutor, t dominio.TopeMonotributo, ahora time.Time) (dominio.TopeMonotributo, error)
//	    // devuelve la fila con ID; duplicado (categoría, vigencia) -> dominio.ErrTopeDuplicado
//	ActualizarTope(ctx, q db.Ejecutor, id int64, tope dinero.Centavos, vigenciaDesde string, ahora time.Time) (dominio.TopeMonotributo, error)
//	    // id inexistente -> dominio.ErrTopeNoExiste; nueva vigencia repetida -> dominio.ErrTopeDuplicado
//	FacturadoPorCuit(ctx, q db.Ejecutor, desdeExclusivo, hasta string) (map[string]dominio.AcumuladoCuit, error)
//	dominio.AcumuladoCuit{Facturado, EnTramite dinero.Centavos; PrimeraFactura string /* AAAA-MM-DD o "" */}
//	    // un CUIT sin comprobantes en la ventana no aparece (o viene en cero).
package sqlite_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// entornoTope arma dos CUIT con punto de venta y un contador de números de comprobante.
type entornoTope struct {
	*fiscaltest.Entorno
	n int64
}

func nuevoEntornoTope(t *testing.T) *entornoTope {
	e := &entornoTope{Entorno: fiscaltest.Nuevo(t)}
	for _, c := range []string{fiscaltest.CuitA, fiscaltest.CuitB} {
		e.Sembrar(c, true)
		e.PuntoVenta(c, 2)
	}
	return e
}

// emitir lleva el comprobante a FacturadaCAE con la fecha indicada (AAAA-MM-DD), como la emisión real.
func (e *entornoTope) emitir(id int64, fecha string) {
	e.T.Helper()
	e.n++
	e.SQL(`UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = ? WHERE id = ?`, e.n, fecha, id)
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = ?, cae_vto = '2027-01-10' WHERE id = ?`, fmt.Sprintf("7012345678%04d", e.n), id)
}

func (e *entornoTope) factura(cuit string, monto dinero.Centavos, fecha string) int64 {
	e.T.Helper()
	id := e.NuevoComprobante(cuit, fiscaltest.DatosComprobante{Monto: monto})
	e.emitir(id, fecha)
	return id
}

func (e *entornoTope) ncConCAE(factura int64, monto dinero.Centavos, fecha string) int64 {
	e.T.Helper()
	id := e.NuevaNC(factura, monto)
	e.emitir(id, fecha)
	return id
}

func (e *entornoTope) acumulado(desde, hasta string) map[string]dominio.AcumuladoCuit {
	e.T.Helper()
	var m map[string]dominio.AcumuladoCuit
	if err := e.Base.EnLectura(e.T.Context(), func(q db.Ejecutor) (err error) {
		m, err = e.Repo.FacturadoPorCuit(e.T.Context(), q, desde, hasta)
		return err
	}); err != nil {
		e.T.Fatal(err)
	}
	return m
}

// RN-02 RF-11 RF-70: qué suma y qué resta el acumulado de los últimos 12 meses (ventana (2025-12-11, 2026-12-11]).
func TestFacturadoPorCuit(t *testing.T) {
	const desde, hasta = "2025-12-11", "2026-12-11"
	e := nuevoEntornoTope(t) // reloj en 2026-12-11 15:00 UTC: los comprobantes sin número nacen dentro de la ventana

	// CUIT A.
	f1 := e.factura(fiscaltest.CuitA, 150_000, "2026-03-10") // suma 1.500
	f2 := e.factura(fiscaltest.CuitA, 200_000, "2026-06-01") // suma 2.000 y su NC con CAE resta 500
	e.ncConCAE(f2, 50_000, "2026-06-02")                     // factura -> ConNCParcial
	f3 := e.factura(fiscaltest.CuitA, 80_000, "2026-07-01")  // AnuladaConNC: suma 800 y la NC resta 800 = 0
	e.ncConCAE(f3, 80_000, "2026-07-02")                     //
	e.NuevaNC(f1, 40_000)                                    // NC PendienteCAE: no resta hasta su CAE
	e.factura(fiscaltest.CuitA, 11_000, "2025-12-12")        // primer día dentro (desde es exclusivo)
	e.factura(fiscaltest.CuitA, 12_000, "2026-12-11")        // último día dentro (hasta inclusive)
	e.factura(fiscaltest.CuitA, 500_000, "2025-12-11")       // justo en el borde exclusivo: no suma
	e.factura(fiscaltest.CuitA, 13_000, "2026-12-12")        // posterior a hoy: no suma
	rech := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 999_000})
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, rech)
	desc := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 888_000})
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, desc)
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'Descartado' WHERE id = ?`, desc)
	pend := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 70_000}) // con número en vuelo
	e.SQL(`UPDATE comprobante_fiscal SET numero = 900, fecha_cbte = '2026-12-01' WHERE id = ?`, pend)
	e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 30_000}) // sin número: sin fecha_cbte, entra por created_at

	// CUIT B: una factura dentro, una fuera de ventana con su NC con CAE dentro (no resta) y una dentro con NC pendiente.
	fb := e.factura(fiscaltest.CuitB, 400_000, "2026-05-05")
	fuera := e.factura(fiscaltest.CuitB, 300_000, "2025-06-01")
	e.ncConCAE(fuera, 100_000, "2026-02-01")
	e.NuevaNC(fb, 10_000)

	m := e.acumulado(desde, hasta)

	// 1.500 + (2.000 − 500) + (800 − 800) + 110 + 120 = 3.230 → 323.000 centavos.
	a := m[fiscaltest.CuitA]
	if a.Facturado != 323_000 {
		t.Errorf("A facturado = %d; quiero 323000 (CAE suma, NC con CAE resta, AnuladaConNC+NC = 0, NC pendiente no, rechazada/descartada no, bordes de ventana)", a.Facturado)
	}
	if a.EnTramite != 100_000 {
		t.Errorf("A en trámite = %d; quiero 100000 (la que tiene número + la que no tiene, por created_at)", a.EnTramite)
	}
	if a.PrimeraFactura != "2025-12-12" {
		t.Errorf("A primera factura = %q; quiero 2025-12-12", a.PrimeraFactura)
	}

	// La NC con CAE de B cuya factura quedó fuera de ventana no resta, y su fecha no es la primera factura.
	b := m[fiscaltest.CuitB]
	if b.Facturado != 400_000 || b.EnTramite != 0 {
		t.Errorf("B = %+v; quiero facturado 400000 y en trámite 0", b)
	}
	if b.PrimeraFactura != "2026-05-05" {
		t.Errorf("B primera factura = %q; quiero 2026-05-05 (MIN solo de facturas, no de NC ni de facturas fuera de ventana)", b.PrimeraFactura)
	}

	// Una ventana corta cambia lo que cuenta; un CUIT sin movimientos no suma nada.
	corta := e.acumulado("2026-05-31", "2026-06-30") // desde es exclusivo
	if c := corta[fiscaltest.CuitA]; c.Facturado != 200_000-50_000 || c.PrimeraFactura != "2026-06-01" {
		t.Errorf("A en junio = %+v; quiero facturado 150000 desde 2026-06-01", c)
	}
	if c := corta[fiscaltest.CuitB]; c.Facturado != 0 || c.PrimeraFactura != "" {
		t.Errorf("B en junio = %+v; quiero cero", c)
	}
}

// RN-02: una factura rechazada nunca cuenta, ni en trámite ni facturada; cuando se reintenta y sale, suma.
func TestFacturadoPorCuit_RechazadaYReintento(t *testing.T) {
	e := nuevoEntornoTope(t)
	id := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 250_000})
	if a := e.acumulado("2025-12-11", "2026-12-11")[fiscaltest.CuitA]; a.Facturado != 0 || a.EnTramite != 250_000 {
		t.Fatalf("pendiente: %+v; quiero en trámite 250000", a)
	}
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, id)
	if a := e.acumulado("2025-12-11", "2026-12-11")[fiscaltest.CuitA]; a.Facturado != 0 || a.EnTramite != 0 {
		t.Fatalf("rechazada: %+v; quiero todo en cero", a)
	}
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'PendienteCAE' WHERE id = ?`, id)
	e.emitir(id, "2026-12-11")
	if a := e.acumulado("2025-12-11", "2026-12-11")[fiscaltest.CuitA]; a.Facturado != 250_000 || a.EnTramite != 0 {
		t.Fatalf("con CAE: %+v; quiero facturado 250000", a)
	}
}

// RF-11: alta, listado ordenado, edición y duplicado de la tabla de topes por categoría.
func TestTopes_InsertarListarActualizar(t *testing.T) {
	e := nuevoEntornoTope(t)
	ctx, ahora := t.Context(), e.Reloj.Ahora()
	var c, d1, d2 dominio.TopeMonotributo
	err := e.Base.EnTransaccion(ctx, func(tx db.Ejecutor) (err error) {
		if d1, err = e.Repo.InsertarTope(ctx, tx, dominio.TopeMonotributo{Categoria: "D", TopeAnualCentavos: 2_000_000_000, VigenciaDesde: "2026-01-01"}, ahora); err != nil {
			return err
		}
		if c, err = e.Repo.InsertarTope(ctx, tx, dominio.TopeMonotributo{Categoria: "C", TopeAnualCentavos: 1_500_000_000, VigenciaDesde: "2026-01-01"}, ahora); err != nil {
			return err
		}
		d2, err = e.Repo.InsertarTope(ctx, tx, dominio.TopeMonotributo{Categoria: "D", TopeAnualCentavos: 2_400_000_000, VigenciaDesde: "2026-08-01"}, ahora)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.ID == 0 || d1.ID == 0 || d2.ID == 0 || c.ID == d1.ID {
		t.Fatalf("ids = %d %d %d; quiero distintos y > 0", c.ID, d1.ID, d2.ID)
	}
	var lista []dominio.TopeMonotributo
	leer := func() {
		t.Helper()
		if err := e.Base.EnLectura(ctx, func(q db.Ejecutor) (err error) { lista, err = e.Repo.ListarTopes(ctx, q); return err }); err != nil {
			t.Fatal(err)
		}
	}
	leer()
	if len(lista) != 3 || lista[0].ID != c.ID || lista[1].ID != d1.ID || lista[2].ID != d2.ID {
		t.Fatalf("lista = %+v; quiero C 2026-01-01, D 2026-01-01, D 2026-08-01", lista)
	}

	// Duplicado de (categoría, vigencia): error de dominio y la transacción no deja nada.
	err = e.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := e.Repo.InsertarTope(ctx, tx, dominio.TopeMonotributo{Categoria: "C", TopeAnualCentavos: 1, VigenciaDesde: "2026-01-01"}, ahora)
		return err
	})
	if !errors.Is(err, dominio.ErrTopeDuplicado) {
		t.Fatalf("duplicado: %v; quiero ErrTopeDuplicado", err)
	}

	// Edición: monto y vigencia; el id no existe; la vigencia nueva no pisa otra fila.
	err = e.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		got, err := e.Repo.ActualizarTope(ctx, tx, c.ID, 1_600_000_000, "2026-02-01", ahora)
		if err != nil {
			return err
		}
		if got.ID != c.ID || got.Categoria != "C" || got.TopeAnualCentavos != 1_600_000_000 || got.VigenciaDesde != "2026-02-01" {
			t.Errorf("editado = %+v", got)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	err = e.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := e.Repo.ActualizarTope(ctx, tx, 9999, 1, "2026-02-01", ahora)
		return err
	})
	if !errors.Is(err, dominio.ErrTopeNoExiste) {
		t.Errorf("id inexistente: %v; quiero ErrTopeNoExiste", err)
	}
	err = e.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := e.Repo.ActualizarTope(ctx, tx, d2.ID, 2_400_000_000, "2026-01-01", ahora)
		return err
	})
	if !errors.Is(err, dominio.ErrTopeDuplicado) {
		t.Errorf("vigencia repetida: %v; quiero ErrTopeDuplicado", err)
	}
	leer()
	if len(lista) != 3 || lista[0].TopeAnualCentavos != 1_600_000_000 || lista[0].VigenciaDesde != "2026-02-01" {
		t.Errorf("lista tras editar = %+v", lista)
	}
}

// RN-02: una pendiente sin número entra por created_at (UTC) llevado a Buenos Aires con UTC−3 fijo; a las 02:30Z todavía es
// el día anterior. Probamos los dos bordes de la ventana (2025-12-11, 2026-12-11].
func TestFacturadoPorCuit_PendienteSinNumeroBordeUTC(t *testing.T) {
	casos := []struct {
		creada string
		entra  bool
	}{
		{"2025-12-12T02:30:00.000Z", false}, // BA 2025-12-11 23:30: es el día excluido
		{"2025-12-12T03:00:00.000Z", true},  // BA 2025-12-12 00:00: primer día de la ventana
		{"2026-12-12T02:30:00.000Z", true},  // BA 2026-12-11 23:30: último día de la ventana
		{"2026-12-12T03:00:00.000Z", false}, // BA 2026-12-12: fuera
	}
	for _, c := range casos {
		e := nuevoEntornoTope(t)
		creada, err := time.Parse(time.RFC3339, c.creada)
		if err != nil {
			t.Fatal(err)
		}
		e.Reloj.Avanzar(creada.Sub(e.Reloj.Ahora())) // created_at sale del reloj y no se puede editar
		e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 70_000})
		a := e.acumulado("2025-12-11", "2026-12-11")[fiscaltest.CuitA]
		if c.entra && a.EnTramite != 70_000 || !c.entra && a.EnTramite != 0 {
			t.Errorf("creada %s: en trámite %d; entra=%v", c.creada, a.EnTramite, c.entra)
		}
	}
}
