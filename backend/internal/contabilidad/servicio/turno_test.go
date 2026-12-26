// RF-20 (apertura del turno con fondo fijo; no se vende sin turno abierto),
// RF-63 (Más usados calculado y fijado al abrir), RN-21 y RF-46 (apertura
// auditada en la misma transacción), criterio Acepta de T-PC1-09: A1 (sin
// turno no se vende), A2 (apertura auditada), A3 (Más usados solo al abrir);
// confirmaciones C3 (sin PIN), C4 ($0 a $100.000.000), C6 (ventana móvil de
// dias×24 h, desempate) y decisiones 7, 9 y 10 del plan. Integración:
// SQLite temporal, VentasRecientes falso, reloj falso. T-PC1-09.
package servicio_test

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
)

func dineroDe(v int64) dinero.Centavos { return dinero.Centavos(v) }

// RF-20 RN-21 RF-46 A2 C3, decisión 9: turno ABIERTO con fondo $20.000,
// apertura = created_at = reloj (UTC), columnas de cierre en NULL; una fila
// TURNO_ABIERTO del Dueño en «Caja PC», sin autorizante, con el detalle.
func TestAbrirTurno_CreaAbiertoYAudita_A2(t *testing.T) {
	e := nuevoEntorno(t)
	tu := e.abrir(2_000_000)

	if tu.ID <= 0 || tu.Estado != dominio.EstadoAbierto || tu.FondoFijoCentavos != 2_000_000 {
		t.Errorf("turno = %+v; quiero ABIERTO con fondo 2000000", tu)
	}
	if !tu.Apertura.Equal(apertura) || tu.Apertura.Location() != time.UTC {
		t.Errorf("Apertura = %v; quiero %v en UTC", tu.Apertura, apertura)
	}
	if tu.UsuarioID != e.dueno || tu.UsuarioNombre != "Dueño" || tu.DispositivoID != e.caja || tu.DispositivoNombre != "Caja PC" {
		t.Errorf("turno = %+v; quiero el Dueño (%d) en «Caja PC» (%d)", tu, e.dueno, e.caja)
	}

	var (
		usuario, dispositivo, fondo int64
		estado, ap, creado          string
		esperado, contado, dif      *int64
		cierre                      *string
	)
	if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT usuario_id, dispositivo_id, estado,
		fondo_fijo_centavos, esperado_efectivo_centavos, contado_efectivo_centavos, diferencia_centavos,
		apertura, cierre, created_at FROM caja_turno WHERE id = ?`, tu.ID).
		Scan(&usuario, &dispositivo, &estado, &fondo, &esperado, &contado, &dif, &ap, &cierre, &creado); err != nil {
		t.Fatalf("leer el turno: %v", err)
	}
	if usuario != e.dueno || dispositivo != e.caja || estado != "ABIERTO" || fondo != 2_000_000 {
		t.Errorf("fila = usuario %d, dispositivo %d, %s, fondo %d", usuario, dispositivo, estado, fondo)
	}
	if ap != aperturaTexto || creado != aperturaTexto {
		t.Errorf("apertura = %q, created_at = %q; quiero %q las dos", ap, creado, aperturaTexto)
	}
	if esperado != nil || contado != nil || dif != nil || cierre != nil {
		t.Error("con turno ABIERTO las columnas de cierre van en NULL (decisión 9)")
	}
	if n := e.contar("SELECT count(*) FROM caja_turno"); n != 1 {
		t.Errorf("caja_turno tiene %d filas; quiero 1", n)
	}

	// Snapshot: sin ventas, los seis genéricos iniciales (RF-59).
	quiereIDs(t, "snapshot", e.snapshot(tu.ID), e.genericosIniciales())
	if n := e.contar("SELECT count(*) FROM caja_turno_mas_usado WHERE turno_id = ? AND created_at = ?", tu.ID, aperturaTexto); n != 6 {
		t.Errorf("snapshot con created_at de la apertura: %d filas; quiero 6", n)
	}

	var (
		aUsuario, aDispositivo int64
		autorizado, entidadID  *int64
		entidad, detalle       string
		fecha, aCreado         string
	)
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'TURNO_ABIERTO'"); n != 1 {
		t.Fatalf("TURNO_ABIERTO = %d filas; quiero 1", n)
	}
	if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT usuario_id, autorizado_por, dispositivo_id,
		entidad, entidad_id, detalle_json, fecha_hora, created_at FROM log_auditoria WHERE accion = 'TURNO_ABIERTO'`).
		Scan(&aUsuario, &autorizado, &aDispositivo, &entidad, &entidadID, &detalle, &fecha, &aCreado); err != nil {
		t.Fatal(err)
	}
	if aUsuario != e.dueno || aDispositivo != e.caja || autorizado != nil {
		t.Errorf("auditoría: usuario %d, dispositivo %d, autorizante %v; quiero el Dueño, «Caja PC» y sin autorizante (C3)",
			aUsuario, aDispositivo, autorizado)
	}
	if entidad != "caja_turno" || entidadID == nil || *entidadID != tu.ID {
		t.Errorf("auditoría: entidad %q id %v; quiero caja_turno %d", entidad, entidadID, tu.ID)
	}
	if !mismoJSON(detalle, `{"fondo_fijo_centavos":2000000,"mas_usados":6}`) {
		t.Errorf("detalle = %s; quiero {\"fondo_fijo_centavos\":2000000,\"mas_usados\":6}", detalle)
	}
	if fecha != aperturaTexto || aCreado != aperturaTexto {
		t.Errorf("auditoría con fecha %q / %q; quiero la de la apertura %q", fecha, aCreado, aperturaTexto)
	}
}

// RF-20 C4: se abre con $0 y con el tope de $100.000.000.
func TestAbrirTurno_FondoCero_C4(t *testing.T) {
	e := nuevoEntorno(t)
	tu := e.abrir(0)
	if tu.FondoFijoCentavos != 0 || e.contar("SELECT count(*) FROM caja_turno WHERE fondo_fijo_centavos = 0 AND estado = 'ABIERTO'") != 1 {
		t.Errorf("turno con fondo $0 = %+v", tu)
	}
}

func TestAbrirTurno_FondoTope(t *testing.T) {
	e := nuevoEntorno(t)
	tu := e.abrir(10_000_000_000)
	if tu.FondoFijoCentavos != 10_000_000_000 {
		t.Errorf("fondo = %d; quiero 10000000000", tu.FondoFijoCentavos)
	}
}

// RF-20 RNF-12: fuera de rango no escribe nada ni consulta las ventas.
func TestAbrirTurno_FondoInvalidoNoEscribe(t *testing.T) {
	for _, fondo := range []int64{-1, 10_000_000_001} {
		t.Run(fmt.Sprint(fondo), func(t *testing.T) {
			e := nuevoEntorno(t)
			_, err := e.svc.AbrirTurno(conCaja(t), dineroDe(fondo))
			if !errors.Is(err, dominio.ErrFondoInvalido) {
				t.Fatalf("AbrirTurno(%d) = %v; quiero ErrFondoInvalido", fondo, err)
			}
			e.nadaEscrito()
			if n := len(e.ventas.Llamadas()); n != 0 {
				t.Errorf("VentasRecientes se llamó %d veces; quiero 0", n)
			}
		})
	}
}

// RF-20, decisión 9: con un turno abierto no se abre otro.
func TestAbrirTurno_YaAbierto(t *testing.T) {
	e := nuevoEntorno(t)
	primero := e.abrir(2_000_000)
	antes := e.snapshot(primero.ID)
	e.reloj.Avanzar(time.Minute)
	_, err := e.svc.AbrirTurno(conCaja(t), dineroDe(500_000))
	if !errors.Is(err, dominio.ErrTurnoAbierto) {
		t.Fatalf("segunda apertura = %v; quiero ErrTurnoAbierto", err)
	}
	if n := e.contar("SELECT count(*) FROM caja_turno"); n != 1 {
		t.Errorf("caja_turno = %d filas; quiero 1", n)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'TURNO_ABIERTO'"); n != 1 {
		t.Errorf("TURNO_ABIERTO = %d; quiero 1", n)
	}
	quiereIDs(t, "snapshot", e.snapshot(primero.ID), antes)
	if n := e.contar("SELECT count(*) FROM caja_turno_mas_usado"); n != len(antes) {
		t.Errorf("caja_turno_mas_usado = %d filas; quiero %d", n, len(antes))
	}
}

// RF-20, decisión 9, riesgo de concurrencia (doble F o dos pestañas): ocho
// aperturas a la vez sobre la misma base → exactamente una abre y las otras
// siete reciben ErrTurnoAbierto (ni SQLITE_BUSY ni error genérico). Correr
// también con -race.
func TestAbrirTurno_Concurrente(t *testing.T) {
	e := nuevoEntorno(t)
	const n = 8
	var (
		wg     sync.WaitGroup
		listo  = make(chan struct{})
		errs   = make([]error, n)
		turnos = make([]dominio.Turno, n)
	)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-listo
			turnos[i], errs[i] = e.svc.AbrirTurno(conCaja(t), dineroDe(2_000_000))
		}()
	}
	close(listo)
	wg.Wait()

	var ok int
	var ganador int64
	for i, err := range errs {
		switch {
		case err == nil:
			ok++
			ganador = turnos[i].ID
		case errors.Is(err, dominio.ErrTurnoAbierto):
		default:
			t.Errorf("goroutine %d: %v; quiero nil o ErrTurnoAbierto", i, err)
		}
	}
	if ok != 1 {
		t.Fatalf("aperturas exitosas = %d; quiero 1", ok)
	}
	if c := e.contar("SELECT count(*) FROM caja_turno"); c != 1 {
		t.Errorf("caja_turno = %d filas; quiero 1", c)
	}
	if c := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'TURNO_ABIERTO' AND entidad_id = ?", ganador); c != 1 {
		t.Errorf("TURNO_ABIERTO del turno %d = %d; quiero 1", ganador, c)
	}
	if c := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'TURNO_ABIERTO'"); c != 1 {
		t.Errorf("TURNO_ABIERTO = %d; quiero 1", c)
	}
	quiereIDs(t, "snapshot del ganador", e.snapshot(ganador), e.genericosIniciales())
	if c := e.contar("SELECT count(*) FROM caja_turno_mas_usado WHERE turno_id <> ?", ganador); c != 0 {
		t.Errorf("hay %d filas de snapshot de otro turno", c)
	}
	if c := len(e.ventas.Llamadas()); c != 1 {
		t.Errorf("VentasRecientes se llamó %d veces; quiero 1 (los demás cortan antes)", c)
	}
}

// A2, ADR 0005: si falla la lectura de ventas, no queda nada (misma transacción).
func TestAbrirTurno_RollbackSiFallanVentas(t *testing.T) {
	e := nuevoEntorno(t)
	falla := errors.New("ventas: falla de prueba")
	e.ventas.FallarCon(falla)
	_, err := e.svc.AbrirTurno(conCaja(t), dineroDe(2_000_000))
	if !errors.Is(err, falla) {
		t.Fatalf("AbrirTurno = %v; quiero el error de las ventas", err)
	}
	e.nadaEscrito()
}

// A2 RN-21: si la auditoría no acepta TURNO_ABIERTO, no queda ni turno ni snapshot.
func TestAbrirTurno_RollbackSiFallaAuditoria(t *testing.T) {
	sinAccion := slices.DeleteFunc(slices.Clone(servicio.Acciones()), func(a string) bool { return a == servicio.AccionTurnoAbierto })
	e := armar(t, opciones{dueno: duenoConPIN, acciones: sinAccion, cfg: porDefecto})
	_, err := e.svc.AbrirTurno(conCaja(t), dineroDe(2_000_000))
	if !errors.Is(err, auditoria.ErrAccionDesconocida) {
		t.Fatalf("AbrirTurno = %v; quiero auditoria.ErrAccionDesconocida", err)
	}
	e.nadaEscrito()
}

// Decisión 10: el usuario es el Dueño activo con PIN; si no, falta_dueno y
// nada escrito.
func TestAbrirTurno_SinDuenoConPIN(t *testing.T) {
	casos := []struct {
		nombre string
		modo   modoDueno
		ajuste string // SQL sobre el Dueño (id = ?)
	}{
		{"sin Dueño", sinDueno, ""},
		{"Dueño sin PIN (primer arranque)", duenoSinPIN, ""},
		{"Dueño inactivo", duenoConPIN, "UPDATE usuario SET activo = 0 WHERE id = ?"},
		{"Dueño dado de baja", duenoConPIN, "UPDATE usuario SET activo = 0, deleted_at = '2026-11-30T12:00:00.000Z' WHERE id = ?"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := armar(t, opciones{dueno: c.modo, acciones: servicio.Acciones(), cfg: porDefecto})
			if c.ajuste != "" {
				e.exec(c.ajuste, e.dueno)
			}
			_, err := e.svc.AbrirTurno(conCaja(t), dineroDe(2_000_000))
			if !errors.Is(err, dominio.ErrFaltaDueno) {
				t.Fatalf("AbrirTurno = %v; quiero ErrFaltaDueno", err)
			}
			e.nadaEscrito()
		})
	}
}

// Decisión 10, RNF-04: sin el dispositivo de la sesión es un error de armado.
func TestAbrirTurno_SinDispositivoEnContexto(t *testing.T) {
	e := nuevoEntorno(t)
	_, err := e.svc.AbrirTurno(t.Context(), dineroDe(2_000_000))
	if !errors.Is(err, servicio.ErrSinDispositivo) {
		t.Fatalf("AbrirTurno sin sesión = %v; quiero ErrSinDispositivo", err)
	}
	if _, ok := errors.AsType[*dominio.Error](err); ok {
		t.Error("ErrSinDispositivo no es un error de dominio (sale como 500)")
	}
	e.nadaEscrito()
}

// RF-63 C6 10.5: la ventana es [apertura − dias×24 h, apertura), en UTC.
func TestAbrirTurno_VentanaMovil_C6(t *testing.T) {
	for _, c := range []struct {
		dias  int
		desde time.Time
	}{
		{7, apertura.Add(-168 * time.Hour)},
		{3, apertura.Add(-72 * time.Hour)},
	} {
		e := armar(t, opciones{dueno: duenoConPIN, acciones: servicio.Acciones(), cfg: flags.MasUsados{Cantidad: 16, Dias: c.dias}})
		e.abrir(2_000_000)
		ll := e.ventas.Llamadas()
		if len(ll) != 1 {
			t.Fatalf("dias %d: VentasRecientes se llamó %d veces; quiero 1", c.dias, len(ll))
		}
		if !ll[0].Desde.Equal(c.desde) || !ll[0].Hasta.Equal(apertura) {
			t.Errorf("dias %d: ventana [%v, %v); quiero [%v, %v)", c.dias, ll[0].Desde, ll[0].Hasta, c.desde, apertura)
		}
		if ll[0].Desde.Location() != time.UTC || ll[0].Hasta.Location() != time.UTC {
			t.Errorf("dias %d: la ventana tiene que ir en UTC", c.dias)
		}
	}

	// Bordes con el falso filtrando [desde, hasta): entra la venta en desde;
	// no la de desde − 1 ms ni la de hasta.
	e := armar(t, opciones{dueno: duenoConPIN, acciones: servicio.Acciones(), cfg: flags.MasUsados{Cantidad: 3, Dias: 7}})
	enDesde, antes, enHasta := e.suelto("Hielo 2 kg"), e.suelto("Facturas"), e.suelto("Huevo suelto")
	desde := apertura.Add(-168 * time.Hour)
	e.ventas.Fijar(
		dominio.VentaProducto{VentaID: 1, ProductoID: enDesde, Fecha: desde},
		dominio.VentaProducto{VentaID: 2, ProductoID: antes, Fecha: desde.Add(-time.Millisecond)},
		dominio.VentaProducto{VentaID: 3, ProductoID: antes, Fecha: desde.Add(-time.Millisecond)},
		dominio.VentaProducto{VentaID: 4, ProductoID: enHasta, Fecha: apertura},
		dominio.VentaProducto{VentaID: 5, ProductoID: enHasta, Fecha: apertura},
	)
	tu := e.abrir(2_000_000)
	quiereIDs(t, "snapshot", e.snapshot(tu.ID), []int64{enDesde, e.generico("01"), e.generico("02")})
}

// RF-63 A3: la lista queda fija durante el turno aunque cambien las ventas
// o se dé de baja un producto; VentasRecientes se consulta una sola vez.
func TestMasUsados_SoloAlAbrir_A3(t *testing.T) {
	e := nuevoEntorno(t)
	hielo, facturas := e.suelto("Hielo 2 kg"), e.suelto("Facturas")
	e.ventas.Fijar(vendido(1, hielo, time.Hour))
	tu := e.abrir(2_000_000)
	quiero := append([]int64{hielo}, e.genericosIniciales()...)

	// Durante el turno: otras ventas y el hielo dado de baja.
	e.reloj.Avanzar(2 * time.Hour)
	e.ventas.Fijar(vendido(2, facturas, 0), vendido(3, facturas, 0), vendido(4, facturas, 0))
	e.desactivar(hielo)

	for i := range 3 {
		m, err := e.svc.MasUsados(conCaja(t))
		if err != nil {
			t.Fatalf("MasUsados (%d): %v", i+1, err)
		}
		if m.TurnoID != tu.ID {
			t.Errorf("TurnoID = %d; quiero %d", m.TurnoID, tu.ID)
		}
		quiereIDs(t, "Más usados", idsDe(m.Productos), quiero)
		for j, p := range m.Productos {
			if p.Posicion != j+1 {
				t.Errorf("posición %d = %d", j, p.Posicion)
			}
			if p.ProductoID == hielo && p.Activo {
				t.Error("el hielo se dio de baja: tiene que salir con activo = false")
			}
			if p.ProductoID != hielo && !p.Activo {
				t.Errorf("producto %d sale inactivo", p.ProductoID)
			}
		}
	}
	if n := len(e.ventas.Llamadas()); n != 1 {
		t.Errorf("VentasRecientes se llamó %d veces; quiero 1 (solo al abrir)", n)
	}
	quiereIDs(t, "snapshot en la base", e.snapshot(tu.ID), quiero)
}

// RF-63 A3 y solo agregado: la próxima apertura recalcula; la lista del
// turno anterior queda intacta.
func TestMasUsados_RecalculaEnLaSiguienteApertura_A3(t *testing.T) {
	e := nuevoEntorno(t)
	hielo, facturas := e.suelto("Hielo 2 kg"), e.suelto("Facturas")
	e.ventas.Fijar(vendido(1, hielo, time.Hour))
	t1 := e.abrir(2_000_000)
	lista1 := append([]int64{hielo}, e.genericosIniciales()...)

	e.reloj.Avanzar(10 * time.Hour)
	e.cerrar(t1.ID)
	e.reloj.Avanzar(time.Hour)
	ahora := e.reloj.Ahora()
	e.ventas.Fijar(
		dominio.VentaProducto{VentaID: 2, ProductoID: facturas, Fecha: ahora.Add(-time.Hour)},
		dominio.VentaProducto{VentaID: 3, ProductoID: facturas, Fecha: ahora.Add(-2 * time.Hour)},
	)
	t2 := e.abrir(1_500_000)
	if t2.ID == t1.ID {
		t.Fatal("la segunda apertura devolvió el mismo turno")
	}
	m, err := e.svc.MasUsados(conCaja(t))
	if err != nil {
		t.Fatal(err)
	}
	if m.TurnoID != t2.ID {
		t.Errorf("TurnoID = %d; quiero el turno nuevo %d", m.TurnoID, t2.ID)
	}
	quiereIDs(t, "Más usados del turno 2", idsDe(m.Productos), append([]int64{facturas}, e.genericosIniciales()...))
	quiereIDs(t, "snapshot del turno 1", e.snapshot(t1.ID), lista1)
	if n := len(e.ventas.Llamadas()); n != 2 {
		t.Errorf("VentasRecientes se llamó %d veces; quiero 2 (una por apertura)", n)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'TURNO_ABIERTO'"); n != 2 {
		t.Errorf("TURNO_ABIERTO = %d; quiero 2", n)
	}
}

// RF-63 RF-59 opción C con el catálogo real: genéricos 01–06 de 0002 (03 dado
// de baja), 07 nuevo, pesables PLU 300 y 120, un NORMAL con código de barras y
// uno sin código.
func TestMasUsados_ElegiblesDesdeLaBase_OpcionC(t *testing.T) {
	e := nuevoEntorno(t)
	gaseosa := e.suelto("Gaseosa cola 2,25 l")
	e.agregarCodigo(gaseosa, "7790895000997")
	hielo := e.suelto("Hielo 2 kg")
	queso := e.pesable("Queso cremoso", 300)
	jamon := e.pesable("Jamón cocido", 120)
	g07 := e.genericoNuevo("Rotisería", "07")
	e.desactivar(e.generico("03"))

	e.ventas.Fijar(
		vendido(1, gaseosa, time.Hour), vendido(2, gaseosa, time.Hour), vendido(3, gaseosa, time.Hour),
		vendido(4, hielo, 2*time.Hour),
	)
	tu := e.abrir(2_000_000)
	quiero := []int64{
		hielo,
		e.generico("01"), e.generico("02"), e.generico("04"), e.generico("05"), e.generico("06"), g07,
		jamon, queso, // PLU 120 antes que 300
	}
	quiereIDs(t, "snapshot", e.snapshot(tu.ID), quiero)

	m, err := e.svc.MasUsados(conCaja(t))
	if err != nil {
		t.Fatal(err)
	}
	quiereIDs(t, "Más usados", idsDe(m.Productos), quiero)
	if len(m.Productos) != 9 {
		t.Fatalf("len = %d; quiero 9 (hay menos candidatos que 16)", len(m.Productos))
	}
	h, f01, j := m.Productos[0], m.Productos[1], m.Productos[7]
	if h.Nombre != "Hielo 2 kg" || h.Tipo != dominio.TipoNormal || h.CodigoGenerico != nil || h.PLU != nil || !h.Activo {
		t.Errorf("hielo = %+v", h)
	}
	if f01.Nombre != "Fiambres" || f01.Tipo != dominio.TipoPrecioLibre || f01.CodigoGenerico == nil || *f01.CodigoGenerico != "01" || f01.PLU != nil {
		t.Errorf("genérico 01 = %+v", f01)
	}
	if j.Nombre != "Jamón cocido" || j.Tipo != dominio.TipoPesable || j.PLU == nil || *j.PLU != 120 || j.CodigoGenerico != nil {
		t.Errorf("jamón = %+v", j)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'TURNO_ABIERTO' AND json_extract(detalle_json, '$.mas_usados') = 9"); n != 1 {
		t.Error("la auditoría tiene que decir mas_usados = 9")
	}
}

// RF-63 A1: sin turno abierto no hay Más usados.
func TestMasUsados_SinTurno(t *testing.T) {
	e := nuevoEntorno(t)
	if _, err := e.svc.MasUsados(conCaja(t)); !errors.Is(err, dominio.ErrSinTurno) {
		t.Fatalf("MasUsados sin turno = %v; quiero ErrSinTurno", err)
	}
	tu := e.abrir(0)
	e.cerrar(tu.ID)
	if _, err := e.svc.MasUsados(conCaja(t)); !errors.Is(err, dominio.ErrSinTurno) {
		t.Fatalf("MasUsados con el turno CERRADO = %v; quiero ErrSinTurno", err)
	}
}

// RF-20: el turno abierto, con usuario y dispositivo; nil sin turno o cerrado.
func TestTurnoAbierto_SinTurnoYConTurno(t *testing.T) {
	e := nuevoEntorno(t)
	tu, err := e.svc.TurnoAbierto(conCaja(t))
	if err != nil || tu != nil {
		t.Fatalf("sin turno: %+v, %v; quiero nil, nil", tu, err)
	}
	abierto := e.abrir(2_000_000)
	e.reloj.Avanzar(time.Hour)
	tu, err = e.svc.TurnoAbierto(conCaja(t))
	if err != nil || tu == nil {
		t.Fatalf("con turno: %+v, %v", tu, err)
	}
	quiero := dominio.Turno{
		ID: abierto.ID, Estado: dominio.EstadoAbierto, FondoFijoCentavos: 2_000_000, Apertura: apertura,
		UsuarioID: e.dueno, UsuarioNombre: "Dueño", DispositivoID: e.caja, DispositivoNombre: "Caja PC",
	}
	if !tu.Apertura.Equal(apertura) {
		t.Errorf("Apertura = %v; quiero %v", tu.Apertura, apertura)
	}
	tu.Apertura = apertura
	if !abierto.Apertura.Equal(apertura) {
		t.Errorf("AbrirTurno: Apertura = %v; quiero %v", abierto.Apertura, apertura)
	}
	abierto.Apertura = apertura
	if *tu != quiero {
		t.Errorf("TurnoAbierto = %+v; quiero %+v", *tu, quiero)
	}
	if abierto != quiero {
		t.Errorf("AbrirTurno devolvió %+v; quiero %+v", abierto, quiero)
	}
	e.cerrar(abierto.ID)
	tu, err = e.svc.TurnoAbierto(conCaja(t))
	if err != nil || tu != nil {
		t.Errorf("con el turno CERRADO: %+v, %v; quiero nil, nil", tu, err)
	}
}

// RF-20 A1: contrato para T-PC1-10 (no se vende sin turno). Anda con el pool
// de lectura y dentro de una transacción de quien llama.
func TestExigirTurnoAbierto_A1(t *testing.T) {
	e := nuevoEntorno(t)
	exigir := func() []error {
		_, err1 := e.svc.ExigirTurnoAbierto(t.Context(), e.base.Lector())
		var err2 error
		if err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
			_, err2 = e.svc.ExigirTurnoAbierto(t.Context(), tx)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		return []error{err1, err2}
	}
	for _, err := range exigir() {
		if !errors.Is(err, dominio.ErrSinTurno) {
			t.Errorf("sin turno: %v; quiero ErrSinTurno", err)
		}
	}
	tu := e.abrir(2_000_000)
	id, err := e.svc.ExigirTurnoAbierto(t.Context(), e.base.Lector())
	if err != nil || id != tu.ID {
		t.Errorf("con turno: %d, %v; quiero %d, nil", id, err, tu.ID)
	}
	if err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		id, err = e.svc.ExigirTurnoAbierto(t.Context(), tx)
		return err
	}); err != nil || id != tu.ID {
		t.Errorf("con turno, en transacción: %d, %v; quiero %d", id, err, tu.ID)
	}
	e.cerrar(tu.ID)
	for _, err := range exigir() {
		if !errors.Is(err, dominio.ErrSinTurno) {
			t.Errorf("con el turno CERRADO: %v; quiero ErrSinTurno", err)
		}
	}
}

// RF-20, RF-59, RF-63: MasUsadosDeTurno(ctx, q, turnoID) dentro de una
// transacción EnLectura externa respeta el orden de posicion fijado al abrir,
// refleja bajas posteriores (Activo=false) y falla si el turno no coincide o
// está cerrado.
func TestMasUsadosDeTurno_EnLectura_RF63(t *testing.T) {
	e := nuevoEntorno(t)
	ctx := t.Context()

	// Sin turno abierto -> ErrSinTurno.
	if err := e.base.EnLectura(ctx, func(q db.Ejecutor) error {
		_, err := e.svc.MasUsadosDeTurno(ctx, q, 1)
		if !errors.Is(err, dominio.ErrSinTurno) {
			t.Errorf("sin turno = %v; quiero ErrSinTurno", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	hielo := e.suelto("Hielo 2 kg")
	jamon := e.pesable("Jamón cocido", 120)
	e.ventas.Fijar(
		vendido(1, jamon, time.Hour),
		vendido(2, jamon, 2*time.Hour),
		vendido(3, hielo, 3*time.Hour),
	)
	t1 := e.abrir(2_000_000)

	// Baja posterior de Hielo: no sale del snapshot, se refleja Activo=false.
	e.reloj.Avanzar(time.Minute)
	e.desactivar(hielo)

	quiero := append([]int64{jamon, hielo}, e.genericosIniciales()...)
	if err := e.base.EnLectura(ctx, func(q db.Ejecutor) error {
		lista, err := e.svc.MasUsadosDeTurno(ctx, q, t1.ID)
		if err != nil {
			return fmt.Errorf("MasUsadosDeTurno(%d): %w", t1.ID, err)
		}
		quiereIDs(t, "MasUsadosDeTurno orden por posicion", idsDe(lista), quiero)
		for i, p := range lista {
			if p.Posicion != i+1 {
				t.Errorf("ítem %d: posicion=%d; quiero %d", i, p.Posicion, i+1)
			}
		}
		if lista[1].ProductoID != hielo || lista[1].Activo {
			t.Errorf("posición 2 = %+v; quiero hielo (%d) con Activo=false", lista[1], hielo)
		}
		if !lista[0].Activo {
			t.Errorf("jamon debía seguir activo: %+v", lista[0])
		}
		if _, err := e.svc.MasUsadosDeTurno(ctx, q, t1.ID+999); !errors.Is(err, dominio.ErrSinTurno) {
			t.Errorf("turno distinto (%d) = %v; quiero ErrSinTurno", t1.ID+999, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// Cerrado t1 -> falla.
	e.cerrar(t1.ID)
	if err := e.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := e.svc.MasUsadosDeTurno(ctx, q, t1.ID); !errors.Is(err, dominio.ErrSinTurno) {
			t.Errorf("turno cerrado = %v; quiero ErrSinTurno", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// Abierto t2 -> consultar por t1 sigue fallando; consultar por t2 devuelve su propia lista.
	e.reloj.Avanzar(time.Minute)
	t2 := e.abrir(1_000_000)
	if err := e.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := e.svc.MasUsadosDeTurno(ctx, q, t1.ID); !errors.Is(err, dominio.ErrSinTurno) {
			t.Errorf("t1 viejo con t2 abierto = %v; quiero ErrSinTurno", err)
		}
		lista2, err := e.svc.MasUsadosDeTurno(ctx, q, t2.ID)
		if err != nil {
			return err
		}
		quiereIDs(t, "MasUsadosDeTurno(t2)", idsDe(lista2), append([]int64{jamon}, e.genericosIniciales()...))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// RF-63: sin turno la lista se calcula sin guardar nada; con «mas_usados_activo» apagado no sale ninguna.
func TestMasUsadosPrevistos_RF63(t *testing.T) {
	e := nuevoEntorno(t)
	jamon := e.pesable("Jamón cocido", 120)
	e.ventas.Fijar(vendido(1, jamon, time.Hour))
	ctx := t.Context()

	lista, err := e.svc.MasUsadosPrevistos(ctx, e.base.Lector())
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) == 0 || lista[0].ProductoID != jamon {
		t.Fatalf("previstos = %+v; quiero primero el jamón", lista)
	}
	if t1, err := e.svc.TurnoAbierto(ctx); err != nil || t1 != nil {
		t.Fatalf("leer no abre un turno: %+v, %v", t1, err)
	}
	e.svc.ConMasUsadosActivo(func() bool { return false })
	if lista, err = e.svc.MasUsadosPrevistos(ctx, e.base.Lector()); err != nil || len(lista) != 0 {
		t.Fatalf("apagado = %+v, %v; quiero ninguna", lista, err)
	}
}
