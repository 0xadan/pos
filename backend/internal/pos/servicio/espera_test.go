// RF-02 (tickets en espera en SQLite), RF-05 (offline / persistencia en cada
// cambio), RF-20 (turno abierto y supervivencia entre turnos), RF-68 (unidades
// y último ítem destacado), RN-21 (sin PIN ni auditoría nueva), RNF-03,
// RNF-08 (máquina de estados 7.4), RNF-12 (enteros en centavos), RNF-14 (solo
// agregado, synchronous=FULL), RNF-15 (UTC), CP-30 y @PC-1 HU-03: pruebas de
// integración de tickets en espera con SQLite temporal y reloj falso. Plan
// T-PC1-14.
//
// Contrato que asumen estas pruebas (backend/internal/pos/servicio):
//
//	Repositorio suma:
//		LeerPorID(ctx context.Context, q db.Ejecutor, dispositivoID, ventaID int64) (*dominio.Venta, error)
//		ListarPausadas(ctx context.Context, q db.Ejecutor, dispositivoID int64) ([]dominio.Venta, error)
//		ContarPausadas(ctx context.Context, q db.Ejecutor, dispositivoID int64) (int, error)
//		ActualizarEstadoVenta(ctx context.Context, tx db.Ejecutor, v dominio.Venta, estadoEsperado dominio.EstadoVenta) error
//
//	type ResultadoPausa struct {
//		Pausada  dominio.Venta
//		EnEspera int
//	}
//	type ResultadoRetoma struct {
//		Venta       dominio.Venta
//		AutoPausada *dominio.Venta
//		EnEspera    int
//	}
//	func (s *Servicio) PausarTicketEnCurso(ctx context.Context) (ResultadoPausa, error)
//	func (s *Servicio) ListarTicketsEnEspera(ctx context.Context) ([]dominio.Venta, error)
//	func (s *Servicio) RetomarTicketEnEspera(ctx context.Context, ventaID int64) (ResultadoRetoma, error)
package servicio_test

import (
	"errors"
	"testing"
	"time"

	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	contsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	contservicio "pos/backend/internal/contabilidad/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/sesion"
	"pos/backend/migrations"
)

// RF-02, RF-20: PausarTicketEnCurso, ListarTicketsEnEspera y RetomarTicketEnEspera
// exigen turno abierto (ErrSinTurno) y dispositivo en contexto (ErrSinDispositivo).
func TestEspera_ExigeTurnoAbierto_Y_Dispositivo(t *testing.T) {
	e := nuevoEntorno(t, true)

	// Sin dispositivo en el contexto → ErrSinDispositivo.
	if _, err := e.pos.PausarTicketEnCurso(t.Context()); !errors.Is(err, servicio.ErrSinDispositivo) {
		t.Errorf("Pausar sin dispositivo = %v; quiero ErrSinDispositivo", err)
	}
	if _, err := e.pos.ListarTicketsEnEspera(t.Context()); !errors.Is(err, servicio.ErrSinDispositivo) {
		t.Errorf("Listar sin dispositivo = %v; quiero ErrSinDispositivo", err)
	}
	if _, err := e.pos.RetomarTicketEnEspera(t.Context(), 1); !errors.Is(err, servicio.ErrSinDispositivo) {
		t.Errorf("Retomar sin dispositivo = %v; quiero ErrSinDispositivo", err)
	}

	verificarSinTurno := func(caso string) {
		t.Run(caso, func(t *testing.T) {
			if _, err := e.pos.PausarTicketEnCurso(conCaja(t)); !errors.Is(err, dominio.ErrSinTurno) {
				t.Errorf("Pausar = %v; quiero ErrSinTurno", err)
			}
			if _, err := e.pos.ListarTicketsEnEspera(conCaja(t)); !errors.Is(err, dominio.ErrSinTurno) {
				t.Errorf("Listar = %v; quiero ErrSinTurno", err)
			}
			if _, err := e.pos.RetomarTicketEnEspera(conCaja(t), 1); !errors.Is(err, dominio.ErrSinTurno) {
				t.Errorf("Retomar = %v; quiero ErrSinTurno", err)
			}
		})
	}

	verificarSinTurno("sin turno")

	turnoID := e.abrirTurno()
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		"UPDATE caja_turno SET estado = 'CERRADO', cierre = ?, esperado_efectivo_centavos = 0, contado_efectivo_centavos = 0, diferencia_centavos = 0 WHERE id = ?", db.Fecha(fechaRef), turnoID); err != nil {
		t.Fatal(err)
	}
	verificarSinTurno("con turno CERRADO")
}

// RF-02, 7.4: pausar sin ticket EnCurso o con un ticket vaciado por Supr
// devuelve ErrTicketVacio sin crear filas Pausada.
func TestEspera_PausarTicketVacio_Rechaza(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")

	// Sin venta EnCurso todavía.
	if _, err := e.pos.PausarTicketEnCurso(conCaja(t)); !errors.Is(err, dominio.ErrTicketVacio) {
		t.Fatalf("Pausar sin EnCurso = %v; quiero ErrTicketVacio", err)
	}

	// Ticket vaciado por Supr (la fila venta queda EnCurso con 0 ítems activos).
	v, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.SuprimirItem(conCaja(t), v.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.PausarTicketEnCurso(conCaja(t)); !errors.Is(err, dominio.ErrTicketVacio) {
		t.Fatalf("Pausar tras Supr = %v; quiero ErrTicketVacio", err)
	}
	if n := e.contar("SELECT count(*) FROM venta WHERE estado = 'Pausada'"); n != 0 {
		t.Errorf("ventas Pausada = %d; quiero 0", n)
	}
}

// RF-02, RF-05, RF-68, RN-21, RNF-03, RNF-12, RNF-15, 7.4, @PC-1 HU-03:
// Pausar un ticket con 4 ítems (normal, pack, genérico 02, pesable 101),
// atender otra venta, listar ordenado por fecha_hora DESC, id DESC (carga batch
// excluyendo ítems en 0) y retomar restaurando los 4 ítems sin escribir auditoría.
func TestEspera_PausarYRetomar_HU03(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")
	cerveza := e.sembrarNormal("Cerveza lata", nil, 100_000, 60_000)
	if _, err := e.cat.AgregarCodigo(conCaja(t), cerveza.ID, "7790002000002", catdominio.DatosCodigoBarra{
		UnidadesPorPack: 6, PrecioPackCentavos: cent(500_000),
	}); err != nil {
		t.Fatal(err)
	}
	e.sembrarNormal("Galletitas", nil, 80_000, 40_000, "7790005000001")
	jamon := e.sembrarPesable("Jamón cocido", 101, 1_200_000, 750_000, e.categoriaPorNombre("Fiambrería", "Fiambrería"))

	// Ticket 1: 4 ítems + 1 ítem suprimido a 0 para verificar que ListarPausadas no traiga ítems en 0.
	if _, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenTeclado, Multiplicador: 2,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790002000002", Origen: dominio.OrigenLector, Multiplicador: 1,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "02", Origen: dominio.OrigenTeclado, Multiplicador: 1, ImporteCentavos: cent(150_000),
	}); err != nil {
		t.Fatal(err)
	}
	vSup, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790005000001", Origen: dominio.OrigenLector, Multiplicador: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.SuprimirItem(conCaja(t), vSup.Items[3].ID); err != nil {
		t.Fatal(err)
	}
	gramos250 := dinero.Milesimas(250)
	v1, err := e.pos.AgregarPesable(conCaja(t), servicio.AgregarPesablePedido{
		ProductoID: jamon.ID, GramosMilesimas: &gramos250,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Total: Coca x2 ($3.000) + Pack ($5.000, 6 u) + Pan ($1.500) + Jamón 250 g ($3.000) = $12.500, 10 u.
	if len(v1.Items) != 4 || v1.TotalFinalCentavos != 1_250_000 || v1.Unidades() != 10 {
		t.Fatalf("ticket 1 inicial = %+v", v1)
	}
	idDestacado := *v1.UltimoItemID

	e.reloj.Avanzar(2 * time.Second)
	p1, err := e.pos.PausarTicketEnCurso(conCaja(t))
	if err != nil {
		t.Fatalf("PausarTicketEnCurso 1: %v", err)
	}
	if p1.Pausada.ID != v1.ID || p1.Pausada.Estado != dominio.VentaPausada || p1.EnEspera != 1 || len(p1.Pausada.Items) != 4 {
		t.Fatalf("p1 = %+v", p1)
	}
	if p1.Pausada.FechaHora.Location() != time.UTC {
		t.Errorf("FechaHora sin UTC: %v", p1.Pausada.FechaHora)
	}
	if actual, err := e.pos.TicketEnCurso(conCaja(t)); err != nil || actual != nil {
		t.Errorf("TicketEnCurso tras pausar = %+v, %v; quiero nil", actual, err)
	}

	// Segundo y tercer ticket con distinta y misma fecha_hora para probar orden fecha_hora DESC, id DESC.
	e.reloj.Avanzar(5 * time.Second)
	v2, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790005000001", Origen: dominio.OrigenLector, Multiplicador: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	p2, err := e.pos.PausarTicketEnCurso(conCaja(t))
	if err != nil || p2.EnEspera != 2 {
		t.Fatalf("p2 = %+v, %v", p2, err)
	}

	// Ticket 3 pausado en el mismo instante que Ticket 2 → desempata id DESC.
	v3, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	p3, err := e.pos.PausarTicketEnCurso(conCaja(t))
	if err != nil || p3.EnEspera != 3 {
		t.Fatalf("p3 = %+v, %v", p3, err)
	}

	lista, err := e.pos.ListarTicketsEnEspera(conCaja(t))
	if err != nil {
		t.Fatalf("ListarTicketsEnEspera: %v", err)
	}
	if len(lista) != 3 || lista[0].ID != v3.ID || lista[1].ID != v2.ID || lista[2].ID != v1.ID {
		t.Fatalf("orden = [%d, %d, %d]; quiero [%d, %d, %d]",
			lista[0].ID, lista[1].ID, lista[2].ID, v3.ID, v2.ID, v1.ID)
	}
	if len(lista[2].Items) != 4 || lista[2].TotalFinalCentavos != 1_250_000 || lista[2].Unidades() != 10 {
		t.Errorf("items/totales de ticket 1 en lista (debe excluir suprimidos en 0): %+v", lista[2])
	}

	// Retoma Ticket 1 con los 4 ítems, centavos, unidades y destacado intactos.
	e.reloj.Avanzar(3 * time.Second)
	ret, err := e.pos.RetomarTicketEnEspera(conCaja(t), v1.ID)
	if err != nil {
		t.Fatalf("RetomarTicketEnEspera: %v", err)
	}
	if ret.AutoPausada != nil || ret.EnEspera != 2 || ret.Venta.ID != v1.ID || ret.Venta.Estado != dominio.VentaEnCurso {
		t.Fatalf("ret = %+v", ret)
	}
	if len(ret.Venta.Items) != 4 || ret.Venta.TotalFinalCentavos != 1_250_000 || ret.Venta.Unidades() != 10 ||
		ret.Venta.UltimoItemID == nil || *ret.Venta.UltimoItemID != idDestacado {
		t.Errorf("venta retomada = %+v", ret.Venta)
	}

	// RN-21: pausar/listar/retomar no escriben filas nuevas en log_auditoria
	// (solo quedan TURNO_ABIERTO, PRECIO_PACK_CAMBIADO al sembrar el pack y ITEM_BORRADO).
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion NOT IN ('TURNO_ABIERTO', 'PRECIO_PACK_CAMBIADO', 'ITEM_BORRADO')"); n != 0 {
		t.Errorf("log_auditoria tiene %d filas inesperadas", n)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'ITEM_BORRADO'"); n != 1 {
		t.Errorf("ITEM_BORRADO = %d; quiero 1", n)
	}
}

// RF-02, RNF-08, RNF-14, 7.4: al retomar un ticket cuando hay otro EnCurso con
// ítems activos, la misma transacción auto-pausa el actual y retoma el elegido
// respetando venta_en_curso_dispositivo.
func TestEspera_RetomarConEnCursoActivo_AutoPausa(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")
	e.sembrarNormal("Galletitas", nil, 80_000, 40_000, "7790005000001")

	v1, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.PausarTicketEnCurso(conCaja(t)); err != nil {
		t.Fatal(err)
	}

	e.reloj.Avanzar(2 * time.Second)
	v2, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790005000001", Origen: dominio.OrigenLector, Multiplicador: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	e.reloj.Avanzar(2 * time.Second)
	ret, err := e.pos.RetomarTicketEnEspera(conCaja(t), v1.ID)
	if err != nil {
		t.Fatalf("Retomar con EnCurso activo: %v", err)
	}
	if ret.Venta.ID != v1.ID || ret.Venta.Estado != dominio.VentaEnCurso || ret.Venta.TotalFinalCentavos != 300_000 {
		t.Errorf("venta retomada = %+v", ret.Venta)
	}
	if ret.AutoPausada == nil || ret.AutoPausada.ID != v2.ID || ret.AutoPausada.Estado != dominio.VentaPausada {
		t.Errorf("AutoPausada = %+v; quiero v2 (%d) Pausada", ret.AutoPausada, v2.ID)
	}
	if ret.EnEspera != 1 {
		t.Errorf("EnEspera = %d; quiero 1", ret.EnEspera)
	}

	actual, err := e.pos.TicketEnCurso(conCaja(t))
	if err != nil || actual == nil || actual.ID != v1.ID {
		t.Errorf("TicketEnCurso = %+v, %v; quiero %d", actual, err, v1.ID)
	}
	lista, err := e.pos.ListarTicketsEnEspera(conCaja(t))
	if err != nil || len(lista) != 1 || lista[0].ID != v2.ID {
		t.Errorf("ListarTicketsEnEspera = %+v, %v; quiero [%d]", lista, err, v2.ID)
	}
}

// RF-02, RNF-14, 7.4: si el ticket EnCurso quedó vacío tras Supr, al retomar
// otro ticket pasa a Cancelada con motivo_cancelacion IS NULL sin hacer DELETE
// físico en venta ni en item_venta.
func TestEspera_RetomarConEnCursoVacioTrasSupr_SinBorrarFilas(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.abrirTurno()
	e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")
	e.sembrarNormal("Galletitas", nil, 80_000, 40_000, "7790005000001")

	v1, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.PausarTicketEnCurso(conCaja(t)); err != nil {
		t.Fatal(err)
	}

	v2, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790005000001", Origen: dominio.OrigenLector, Multiplicador: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.SuprimirItem(conCaja(t), v2.Items[0].ID); err != nil {
		t.Fatal(err)
	}

	ventasAntes := e.contar("SELECT count(*) FROM venta")
	itemsAntes := e.contar("SELECT count(*) FROM item_venta")

	ret, err := e.pos.RetomarTicketEnEspera(conCaja(t), v1.ID)
	if err != nil {
		t.Fatalf("Retomar con EnCurso vacío tras Supr: %v", err)
	}
	if ret.AutoPausada != nil || ret.Venta.ID != v1.ID || ret.Venta.Estado != dominio.VentaEnCurso || ret.EnEspera != 0 {
		t.Errorf("ret = %+v; quiero AutoPausada=nil, EnEspera=0, venta=%d", ret, v1.ID)
	}

	if n := e.contar("SELECT count(*) FROM venta"); n != ventasAntes {
		t.Errorf("conteo físico venta = %d; quiero %d (sin DELETE)", n, ventasAntes)
	}
	if n := e.contar("SELECT count(*) FROM item_venta"); n != itemsAntes {
		t.Errorf("conteo físico item_venta = %d; quiero %d (sin DELETE)", n, itemsAntes)
	}

	var estV2 string
	var motivo *string
	if err := e.base.Lector().QueryRowContext(t.Context(),
		"SELECT estado, motivo_cancelacion FROM venta WHERE id = ?", v2.ID).Scan(&estV2, &motivo); err != nil {
		t.Fatal(err)
	}
	if estV2 != "Cancelada" || motivo != nil {
		t.Errorf("v2 tras retomar = estado:%q motivo:%v; quiero Cancelada y nil", estV2, motivo)
	}
}

// RF-02, RNF-08, 7.4: retomar valida id <= 0 (datos_invalidos), inexistente o
// de otro dispositivo (ErrNoExiste) y estado != Pausada (ErrTransicionInvalida)
// sin alterar el ticket EnCurso vigente.
func TestEspera_RetomarErroresYAislamientoDispositivo(t *testing.T) {
	e := nuevoEntorno(t, true)
	turnoID := e.abrirTurno()
	e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")

	res, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO dispositivo (nombre, tipo, activo, created_at, updated_at)
		VALUES ('PWA Celu', 'PWA', 1, ?, ?)`, db.Fecha(fechaRef), db.Fecha(fechaRef))
	if err != nil {
		t.Fatal(err)
	}
	pwaID, _ := res.LastInsertId()
	ctxPWA := sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: pwaID, Nombre: "PWA Celu", Tipo: "PWA"})

	// Ticket pausado en otro dispositivo.
	if _, err := e.pos.EscanearCodigo(ctxPWA, servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 1,
	}); err != nil {
		t.Fatal(err)
	}
	pPWA, err := e.pos.PausarTicketEnCurso(ctxPWA)
	if err != nil {
		t.Fatal(err)
	}

	// Venta Cancelada en Caja PC.
	if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO venta
		(numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
		VALUES (900, ?, ?, ?, ?, 0, 0, 0, 'Cancelada', 0, ?)`,
		turnoID, e.dueno, e.caja, db.Fecha(fechaRef), db.Fecha(fechaRef)); err != nil {
		t.Fatal(err)
	}
	var idCancelada int64
	if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT id FROM venta WHERE numero_ticket = 900").Scan(&idCancelada); err != nil {
		t.Fatal(err)
	}

	// Ticket EnCurso vigente en Caja PC.
	vActual, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 2,
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, id := range []int64{0, -1} {
		_, err := e.pos.RetomarTicketEnEspera(conCaja(t), id)
		if de, ok := errors.AsType[*dominio.Error](err); !ok || de.Codigo != dominio.CodigoDatosInvalidos {
			t.Errorf("Retomar(%d) = %v; quiero datos_invalidos", id, err)
		}
	}
	for _, id := range []int64{999_999, pPWA.Pausada.ID} {
		if _, err := e.pos.RetomarTicketEnEspera(conCaja(t), id); !errors.Is(err, dominio.ErrNoExiste) {
			t.Errorf("Retomar(%d) = %v; quiero ErrNoExiste", id, err)
		}
	}
	for _, id := range []int64{vActual.ID, idCancelada} {
		if _, err := e.pos.RetomarTicketEnEspera(conCaja(t), id); !errors.Is(err, dominio.ErrTransicionInvalida) {
			t.Errorf("Retomar(%d) = %v; quiero ErrTransicionInvalida", id, err)
		}
	}

	// El ticket EnCurso de Caja PC y el Pausada de PWA quedaron intactos.
	actual, err := e.pos.TicketEnCurso(conCaja(t))
	if err != nil || actual == nil || actual.ID != vActual.ID || actual.TotalFinalCentavos != 300_000 {
		t.Errorf("EnCurso de Caja PC alterado: %+v, %v", actual, err)
	}
	listaPWA, err := e.pos.ListarTicketsEnEspera(ctxPWA)
	if err != nil || len(listaPWA) != 1 || listaPWA[0].ID != pPWA.Pausada.ID {
		t.Errorf("espera de PWA alterada: %+v, %v", listaPWA, err)
	}
}

// CP-30, RF-02, RF-05, RNF-03, RNF-14: con 2 tickets pausados en SQLite con
// synchronous=FULL, cerrar la base, reabrir el archivo y armar un servicio nuevo;
// ambos tickets siguen listados intactos y se pueden retomar.
func TestEspera_CorteDeLuz_CP30(t *testing.T) {
	e := nuevoEntorno(t, true)
	var syncMode int
	if err := e.base.Lector().QueryRowContext(t.Context(), "PRAGMA synchronous").Scan(&syncMode); err != nil {
		t.Fatal(err)
	}
	if syncMode != 2 {
		t.Errorf("PRAGMA synchronous = %d; quiero 2 (FULL)", syncMode)
	}

	e.abrirTurno()
	e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")
	jamon := e.sembrarPesable("Jamón cocido", 101, 1_200_000, 750_000, e.categoriaPorNombre("Fiambrería", "Fiambrería"))

	v1, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenTeclado, Multiplicador: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.PausarTicketEnCurso(conCaja(t)); err != nil {
		t.Fatal(err)
	}

	e.reloj.Avanzar(4 * time.Second)
	if _, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "02", Origen: dominio.OrigenTeclado, Multiplicador: 1, ImporteCentavos: cent(150_000),
	}); err != nil {
		t.Fatal(err)
	}
	gramos250 := dinero.Milesimas(250)
	v2, err := e.pos.AgregarPesable(conCaja(t), servicio.AgregarPesablePedido{
		ProductoID: jamon.ID, GramosMilesimas: &gramos250,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.PausarTicketEnCurso(conCaja(t)); err != nil {
		t.Fatal(err)
	}

	// Simula corte / reinicio cerrando SQLite y armando un servicio nuevo sobre el mismo archivo.
	if err := e.base.Cerrar(); err != nil {
		t.Fatal(err)
	}
	b2, err := db.Abrir(t.Context(), e.rutaDB, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b2.Cerrar() })
	e.base = b2

	aud2 := auditoria.NuevoServicio(e.reloj, b2, append(append(catservicio.Acciones(), contservicio.Acciones()...), servicio.Acciones()...)...)
	cat2 := catservicio.Nuevo(b2, catsqlite.NuevoRepositorio(b2), e.reloj, aud2)
	cont2, err := contservicio.Nuevo(b2, contsqlite.NuevoRepositorio(b2), contsqlite.NuevoVentas(), e.reloj, aud2, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	pos2 := servicio.Nuevo(b2, possqlite.NuevoRepositorio(b2), poscont.Nuevo(cont2), poscat.Nuevo(cat2), e.reloj, aud2, true)

	lista, err := pos2.ListarTicketsEnEspera(conCaja(t))
	if err != nil {
		t.Fatalf("ListarTicketsEnEspera tras reapertura: %v", err)
	}
	if len(lista) != 2 || lista[0].ID != v2.ID || lista[1].ID != v1.ID {
		t.Fatalf("lista tras reapertura = %+v; quiero [v2=%d, v1=%d]", lista, v2.ID, v1.ID)
	}
	if lista[0].TotalFinalCentavos != 450_000 || lista[0].Unidades() != 2 || len(lista[0].Items) != 2 ||
		lista[1].TotalFinalCentavos != 450_000 || lista[1].Unidades() != 3 || len(lista[1].Items) != 1 {
		t.Errorf("datos alterados tras reapertura: %+v", lista)
	}

	ret1, err := pos2.RetomarTicketEnEspera(conCaja(t), v1.ID)
	if err != nil || ret1.Venta.ID != v1.ID || ret1.EnEspera != 1 {
		t.Fatalf("retomar v1 = %+v, %v", ret1, err)
	}
	ret2, err := pos2.RetomarTicketEnEspera(conCaja(t), v2.ID)
	if err != nil || ret2.Venta.ID != v2.ID || ret2.AutoPausada == nil || ret2.AutoPausada.ID != v1.ID || ret2.EnEspera != 1 {
		t.Fatalf("retomar v2 = %+v, %v", ret2, err)
	}
}

// RF-20, RF-02, RNF-14: los tickets en espera sobreviven al cierre de turno y
// siguen disponibles en Q en el turno siguiente sin filtrar por turno_id ni
// usuario_id, manteniendo inmutables turno_id, usuario_id, dispositivo_id y created_at.
func TestEspera_MultiTurnoYMultiUsuario_RF20(t *testing.T) {
	e := nuevoEntorno(t, true)
	turno1 := e.abrirTurno()
	coca := e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")

	// Otro usuario (Cajero) en turno 1 con ticket pausado en el mismo dispositivo.
	creadoStr := db.Fecha(fechaRef)
	resU, err := e.base.Escritor().ExecContext(t.Context(),
		`INSERT INTO usuario (nombre, rol, activo, created_at, updated_at)
		 VALUES ('Cajero 1', 'CAJERO', 1, ?, ?)`, creadoStr, creadoStr)
	if err != nil {
		t.Fatal(err)
	}
	cajeroID, _ := resU.LastInsertId()

	resV, err := e.base.Escritor().ExecContext(t.Context(),
		`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
		 total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
		 VALUES (50, ?, ?, ?, ?, 150000, 0, 150000, 'Pausada', 0, ?)`,
		turno1, cajeroID, e.caja, creadoStr, creadoStr)
	if err != nil {
		t.Fatal(err)
	}
	ventaCajeroID, _ := resV.LastInsertId()
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		`INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion, cantidad_milesimas,
		 unidades_por_pack, precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
		 VALUES (?, ?, ?, 'PRODUCTO', 'Coca-Cola 2.25L', 1000, 1, 150000, 150000, 95000, 0, 0, ?)`,
		ventaCajeroID, coca.ID, e.rubroPorNombre("Almacén"), creadoStr); err != nil {
		t.Fatal(err)
	}

	// Cerrar turno 1 y abrir turno 2.
	e.reloj.Avanzar(1 * time.Hour)
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		"UPDATE caja_turno SET estado = 'CERRADO', cierre = ?, esperado_efectivo_centavos = 0, contado_efectivo_centavos = 0, diferencia_centavos = 0 WHERE id = ?", db.Fecha(e.reloj.Ahora()), turno1); err != nil {
		t.Fatal(err)
	}
	turno2 := e.abrirTurno()
	if turno2 == turno1 {
		t.Fatalf("turno2 = %d igual a turno1", turno2)
	}

	lista, err := e.pos.ListarTicketsEnEspera(conCaja(t))
	if err != nil {
		t.Fatalf("Listar en turno 2: %v", err)
	}
	if len(lista) != 1 || lista[0].ID != ventaCajeroID {
		t.Fatalf("espera en turno 2 = %+v; quiero venta %d del turno 1 / cajero", lista, ventaCajeroID)
	}

	ret, err := e.pos.RetomarTicketEnEspera(conCaja(t), ventaCajeroID)
	if err != nil {
		t.Fatalf("Retomar venta de turno 1 en turno 2: %v", err)
	}
	if ret.Venta.TurnoID != turno1 || ret.Venta.UsuarioID != cajeroID ||
		ret.Venta.DispositivoID != e.caja || !ret.Venta.CreatedAt.Equal(fechaRef) {
		t.Errorf("identidad alterada al retomar en turno 2: %+v (quiero turno=%d, usuario=%d, disp=%d, created=%v)",
			ret.Venta, turno1, cajeroID, e.caja, fechaRef)
	}
}

// CP-45 RF-20 (T-PC1-18 tanda 2, supuesto 8): un ticket pausado en el turno 1
// sobrevive al Cierre Z, aparece en Q del turno 2, se retoma y se cobra en
// efectivo. venta.turno_id sigue siendo 1 y PAGO.turno_id es 2: el esperado
// del turno 2 lo incluye y el Z del turno 1 no.
func TestEspera_CobrarPausadaDeTurnoAnterior_CP45(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.cont.ConOutbox(e.outbox)
	turno1, err := e.cont.TurnoAbierto(t.Context())
	if err != nil || turno1 == nil {
		t.Fatalf("turno 1 = %v, %v", turno1, err)
	}
	e.prepararProducto("Yerba Playadito 1 kg", 450_000, "7790387000019")
	e.escanear("7790387000019", 1)
	pausa, err := e.pos.PausarTicketEnCurso(conCaja(t))
	if err != nil {
		t.Fatalf("Pausar: %v", err)
	}

	// Z del turno 1 con el fondo justo: avisa 1 ticket en espera.
	e.reloj.Avanzar(time.Hour)
	z, err := e.cont.CerrarZ(conCaja(t), 2_000_000, 2_000_000)
	if err != nil {
		t.Fatalf("CerrarZ: %v", err)
	}
	if z.TicketsEnEspera != 1 || z.Resumen.CantidadVentas != 0 {
		t.Fatalf("Z = en espera %d, ventas %d; quiero 1 y 0", z.TicketsEnEspera, z.Resumen.CantidadVentas)
	}

	// F: turno 2. Q la muestra; se retoma y se cobra en efectivo.
	e.reloj.Avanzar(10 * time.Hour)
	turno2, err := e.cont.AbrirTurno(conCaja(t), 3_000_000)
	if err != nil {
		t.Fatal(err)
	}
	lista, err := e.pos.ListarTicketsEnEspera(conCaja(t))
	if err != nil || len(lista) != 1 || lista[0].ID != pausa.Pausada.ID {
		t.Fatalf("Q en turno 2 = %+v, %v; quiero la venta %d", lista, err, pausa.Pausada.ID)
	}
	if _, err := e.pos.RetomarTicketEnEspera(conCaja(t), pausa.Pausada.ID); err != nil {
		t.Fatalf("Retomar: %v", err)
	}
	res, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: 450_000, EfectivoRecibidoCentavos: cent(500_000)},
	}})
	if err != nil {
		t.Fatalf("CobrarTicket de un pausado del turno anterior: %v", err)
	}
	if res.Venta.ID != pausa.Pausada.ID || res.Venta.Estado != dominio.VentaConfirmada || res.Venta.TurnoID != turno1.ID {
		t.Fatalf("venta = id %d estado %s turno %d; quiero %d Confirmada del turno %d", res.Venta.ID, res.Venta.Estado, res.Venta.TurnoID, pausa.Pausada.ID, turno1.ID)
	}
	if n := e.contar("SELECT count(*) FROM pago WHERE venta_id = ? AND turno_id = ? AND medio = 'EFECTIVO' AND monto_centavos = 450000", res.Venta.ID, turno2.ID); n != 1 {
		t.Fatalf("pagos en el turno 2 = %d; quiero 1", n)
	}

	esp, err := e.cont.EfectivoEsperadoTurnoAbierto(t.Context())
	if err != nil || esp.TurnoID != turno2.ID || esp.EsperadoEfectivoCentavos != dinero.Centavos(3_450_000) {
		t.Fatalf("esperado turno 2 = %+v, %v; quiero 3450000 (30.000 + 4.500)", esp, err)
	}
	cierres, err := e.cont.ListarCierres(t.Context(), 10)
	if err != nil || len(cierres) != 1 || cierres[0].TurnoID != turno1.ID || cierres[0].EsperadoCentavos != 2_000_000 {
		t.Fatalf("Z del turno 1 = %+v, %v; quiero esperado 2000000 (sin la venta cobrada después)", cierres, err)
	}
	imp, err := e.cont.ImpresionCierre(t.Context(), turno1.ID, nil)
	if err != nil || imp.Resumen.CantidadVentas != 0 || imp.Resumen.Componentes.PagosEfectivoVentasCentavos != 0 {
		t.Fatalf("resumen del turno 1 = %+v, %v; quiero sin ventas", imp.Resumen, err)
	}
}
