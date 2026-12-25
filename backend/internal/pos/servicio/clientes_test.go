// RF-21 (asignar cliente W al ticket EnCurso), RF-71 (resumen de deuda/límite
// en Venta), RF-02 (F3/Q conserva cliente_id e hidrata saldo vigente), RF-20
// (turno abierto), RNF-07, RNF-08, RNF-10 (fiado_enabled), RNF-14, 7.4: pruebas
// del servicio pos para AsignarCliente con dobles falsos y adaptador real.
// Plan T-PC1-15.
//
// Contrato que asumen estas pruebas (backend/internal/pos + contabilidad):
//
//	pos/dominio:
//		var (
//			ErrFiadoDeshabilitado = &Error{"no_disponible", ...}
//			ErrClienteInactivo    = &Error{"cliente_inactivo", ...}
//			ErrClienteNoExiste    = &Error{"no_existe", ...}
//		)
//		type ClienteVenta struct {
//			ID             int64
//			Nombre         string
//			Telefono       *string
//			LimiteCentavos dinero.Centavos
//			SaldoCentavos  dinero.Centavos
//			EstadoDeuda    string
//		}
//		// Venta suma: Cliente *ClienteVenta
//		func (v *Venta) AsignarCliente(clienteID *int64) error
//
//	pos/servicio:
//		type Clientes interface {
//			ObtenerCliente(ctx context.Context, q db.Ejecutor, clienteID int64) (dominio.ClienteVenta, bool, error)
//		}
//		func NuevoConClientes(b *db.Base, repo Repositorio, turno VerificadorTurno, cat Catalogo,
//			clientes Clientes, r reloj.Reloj, aud *auditoria.Servicio, agruparEscaneos, fiadoEnabled bool) *Servicio
//		func (s *Servicio) AsignarCliente(ctx context.Context, clienteID *int64) (*dominio.Venta, error)
//
//	pos/adaptadores/falso:
//		func NuevoClientes() *Clientes
//		func (c *Clientes) FijarCliente(cli dominio.ClienteVenta, activo bool)
//		func (c *Clientes) FallarCon(err error)
//
//	pos/adaptadores/sqlite:
//		func (r *Repositorio) ActualizarClienteVenta(ctx context.Context, tx db.Ejecutor, ventaID int64, clienteID *int64) error
package servicio_test

import (
	"errors"
	"path/filepath"
	"testing"

	contsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	contdominio "pos/backend/internal/contabilidad/dominio"
	contservicio "pos/backend/internal/contabilidad/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	posfalso "pos/backend/internal/pos/adaptadores/falso"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

func nuevoEntornoFalsoClientes(t *testing.T, fiadoEnabled bool) (*db.Base, *servicio.Servicio, *posfalso.Turno, *posfalso.Catalogo, *posfalso.Clientes) {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	r := reloj.NuevoFalso(fechaRef)
	aud := auditoria.NuevoServicio(r, b, servicio.Acciones()...)
	u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	fStr := db.Fecha(fechaRef)
	if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", u.ID); err != nil {
		t.Fatal(err)
	}
	resT, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO caja_turno
		(usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
		VALUES (?, 1, 'ABIERTO', 2000000, ?, ?)`, u.ID, fStr, fStr)
	if err != nil {
		t.Fatal(err)
	}
	turnoID, _ := resT.LastInsertId()

	turnoFalso := posfalso.NuevoTurno(turnoID)
	catFalso := posfalso.NuevoCatalogo()
	precio := dinero.Centavos(150_000)
	catFalso.AgregarCodigoBarra("7790895000997", dominio.ProductoTicket{
		ProductoID: 1, RubroID: 1, Nombre: "Coca-Cola 2.25L", Tipo: "NORMAL",
		PrecioVentaCentavos: &precio, CostoCentavos: 95_000, CostoReal: true, UnidadesPorPack: 1,
	})
	clientesFalso := posfalso.NuevoClientes()

	svc := servicio.NuevoConClientes(b, possqlite.NuevoRepositorio(b), turnoFalso, catFalso, clientesFalso, r, aud, true, fiadoEnabled)
	return b, svc, turnoFalso, catFalso, clientesFalso
}

// RF-21, RF-71, RF-02, RNF-07, RNF-08, RNF-14, 7.4: W con 0 ítems crea EnCurso
// con cliente_id; escaneo posterior lo conserva; quitar con nil; F3 rechaza
// vacía y Q cancela vacía sin borrar filas.
func TestPOS_AsignarCliente_TicketVacioConItemsYQuitar(t *testing.T) {
	b, svc, _, _, clientesFalso := nuevoEntornoFalsoClientes(t, true)
	fStr := db.Fecha(fechaRef)

	// Sembrar filas cliente en SQLite para satisfacer trigger referencial mientras pos usa falso.Clientes.
	for _, c := range []struct {
		id     int64
		nombre string
		saldo  dinero.Centavos
		estado string
	}{
		{1, "Juan Pérez", 1_500_000, "dentro_limite"},
		{2, "María Límite", 2_000_000, "limite_superado"},
	} {
		if _, err := b.Escritor().ExecContext(t.Context(),
			`INSERT INTO cliente (id, nombre, limite_centavos, activo, created_at, updated_at) VALUES (?, ?, 2000000, 1, ?, ?)`,
			c.id, c.nombre, fStr, fStr); err != nil {
			t.Fatal(err)
		}
		clientesFalso.FijarCliente(dominio.ClienteVenta{
			ID:             c.id,
			Nombre:         c.nombre,
			LimiteCentavos: 2_000_000,
			SaldoCentavos:  c.saldo,
			EstadoDeuda:    c.estado,
		}, true)
	}

	// 1) Quitar cliente cuando ni siquiera existe EnCurso -> devuelve nil, nil sin crear venta.
	vNil, err := svc.AsignarCliente(conCaja(t), nil)
	if err != nil || vNil != nil {
		t.Fatalf("AsignarCliente(nil) sin EnCurso = %+v, %v; quiero nil, nil", vNil, err)
	}

	// 2) W en ticket vacío (0 ítems): crea venta EnCurso con cliente_id asignado.
	v1, err := svc.AsignarCliente(conCaja(t), ptr(int64(1)))
	if err != nil || v1 == nil {
		t.Fatalf("AsignarCliente(1) en ticket vacío: %+v, %v", v1, err)
	}
	if v1.Estado != dominio.VentaEnCurso || len(v1.Items) != 0 ||
		v1.ClienteID == nil || *v1.ClienteID != 1 ||
		v1.Cliente == nil || v1.Cliente.Nombre != "Juan Pérez" || v1.Cliente.SaldoCentavos != 1_500_000 {
		t.Errorf("v1 = %+v (Cliente=%+v)", v1, v1.Cliente)
	}

	// F3 con ticket vacío + cliente sigue rechazando con ErrTicketVacio.
	if _, err := svc.PausarTicketEnCurso(conCaja(t)); !errors.Is(err, dominio.ErrTicketVacio) {
		t.Errorf("Pausar con cliente y 0 ítems = %v; quiero ErrTicketVacio", err)
	}

	// 3) Escanear un producto reutiliza esa misma venta y conserva al cliente.
	vScan, err := svc.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if vScan.ID != v1.ID || vScan.ClienteID == nil || *vScan.ClienteID != 1 || vScan.Cliente == nil {
		t.Errorf("escaneo perdió cliente_id o creó otra venta: %+v", vScan)
	}

	// 4) Cambiar de cliente y quitar cliente con nil.
	v2, err := svc.AsignarCliente(conCaja(t), ptr(int64(2)))
	if err != nil || v2 == nil || v2.ID != v1.ID || v2.ClienteID == nil || *v2.ClienteID != 2 ||
		v2.Cliente == nil || v2.Cliente.EstadoDeuda != "limite_superado" {
		t.Fatalf("cambiar a cliente 2 = %+v, %v", v2, err)
	}
	vQuitar, err := svc.AsignarCliente(conCaja(t), nil)
	if err != nil || vQuitar == nil || vQuitar.ClienteID != nil || vQuitar.Cliente != nil {
		t.Fatalf("quitar cliente = %+v, %v", vQuitar, err)
	}

	// 5) Pausar ticket con ítem para probar Q con una EnCurso vacía con cliente asignado:
	// retomar debe cancelar la vacía con cliente sin borrar filas.
	if _, err := svc.PausarTicketEnCurso(conCaja(t)); err != nil {
		t.Fatal(err)
	}
	vVacia2, err := svc.AsignarCliente(conCaja(t), ptr(int64(1)))
	if err != nil || vVacia2 == nil {
		t.Fatal(err)
	}
	ret, err := svc.RetomarTicketEnEspera(conCaja(t), v1.ID)
	if err != nil {
		t.Fatalf("Retomar sobre EnCurso vacía con cliente: %v", err)
	}
	if ret.AutoPausada != nil || ret.Venta.ID != v1.ID {
		t.Errorf("ret = %+v", ret)
	}
	var estVacia string
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT estado FROM venta WHERE id = ?", vVacia2.ID).Scan(&estVacia); err != nil {
		t.Fatal(err)
	}
	if estVacia != "Cancelada" {
		t.Errorf("estado de EnCurso vacía con cliente tras Q = %q; quiero Cancelada", estVacia)
	}

	// Falla programada en puerto Clientes se propaga.
	falla := errors.New("clientes: falla simulada")
	clientesFalso.FallarCon(falla)
	if _, err := svc.AsignarCliente(conCaja(t), ptr(int64(1))); !errors.Is(err, falla) {
		t.Errorf("FallarCon = %v; quiero falla", err)
	}
}

// RF-21, RF-71, RF-20, RNF-07, RNF-08, RNF-10, 7.4: integración con adaptador real
// contabilidad, conservación en F3/Q con saldo hidratado al retomar, y rechazos
// por sin turno, fiado_enabled=false, cliente inactivo/inexistente y estados finales.
func TestPOS_AsignarCliente_EsperaEstadosYAdaptadorReal(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.cont.ConOutbox(posfalso.NuevoPublicadorOutbox())

	// Sin turno abierto -> ErrSinTurno.
	if _, err := e.pos.AsignarCliente(conCaja(t), ptr(int64(1))); !errors.Is(err, dominio.ErrSinTurno) {
		t.Fatalf("AsignarCliente sin turno = %v; quiero ErrSinTurno", err)
	}

	turnoID := e.abrirTurno()
	e.sembrarNormal("Coca-Cola 2.25L", nil, 150_000, 95_000, "7790895000997")

	juan, err := e.cont.CrearCliente(conCaja(t), contdominio.DatosCliente{
		Nombre:               "Juan Pérez",
		Telefono:             ptr("11-5555-1234"),
		LimiteCentavos:       2_000_000,
		SaldoInicialCentavos: 1_500_000,
	})
	if err != nil {
		t.Fatal(err)
	}
	inactivo, err := e.cont.CrearCliente(conCaja(t), contdominio.DatosCliente{Nombre: "Dado de baja"})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.cont.DarDeBajaCliente(conCaja(t), inactivo.ID); err != nil {
		t.Fatal(err)
	}

	// Sin dispositivo en contexto -> ErrSinDispositivo.
	if _, err := e.pos.AsignarCliente(t.Context(), ptr(juan.ID)); !errors.Is(err, servicio.ErrSinDispositivo) {
		t.Errorf("sin dispositivo = %v; quiero ErrSinDispositivo", err)
	}
	// ID <= 0 -> datos_invalidos.
	if _, err := e.pos.AsignarCliente(conCaja(t), ptr(int64(0))); err == nil {
		t.Error("cliente_id = 0 debió fallar")
	}
	// Cliente inexistente -> ErrClienteNoExiste; inactivo -> ErrClienteInactivo.
	if _, err := e.pos.AsignarCliente(conCaja(t), ptr(int64(999_999))); !errors.Is(err, dominio.ErrClienteNoExiste) {
		t.Errorf("inexistente = %v; quiero ErrClienteNoExiste", err)
	}
	if _, err := e.pos.AsignarCliente(conCaja(t), ptr(inactivo.ID)); !errors.Is(err, dominio.ErrClienteInactivo) {
		t.Errorf("inactivo = %v; quiero ErrClienteInactivo", err)
	}

	// Asignar Juan ($15.000), escanear producto y pausar con F3.
	if _, err := e.pos.AsignarCliente(conCaja(t), ptr(juan.ID)); err != nil {
		t.Fatal(err)
	}
	v, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{
		Codigo: "7790895000997", Origen: dominio.OrigenLector, Multiplicador: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if v.Cliente == nil || v.Cliente.SaldoCentavos != 1_500_000 {
		t.Fatalf("ticket antes de F3 = %+v", v.Cliente)
	}
	if _, err := e.pos.PausarTicketEnCurso(conCaja(t)); err != nil {
		t.Fatal(err)
	}

	// Mientras está pausado, Juan paga $10.000 -> su saldo baja a $5.000.
	if _, err := e.cont.CobrarCuentaCorriente(conCaja(t), juan.ID, contdominio.PedidoCobroCC{
		MontoCentavos: 1_000_000,
	}); err != nil {
		t.Fatal(err)
	}

	// ListarTicketsEnEspera y RetomarTicketEnEspera deben hidratar el saldo vigente ($5.000).
	espera, err := e.pos.ListarTicketsEnEspera(conCaja(t))
	if err != nil || len(espera) != 1 {
		t.Fatalf("ListarTicketsEnEspera = %+v, %v", espera, err)
	}
	if espera[0].Cliente == nil || espera[0].Cliente.SaldoCentavos != 500_000 {
		t.Errorf("cliente en espera no reflejó saldo vigente $5.000: %+v", espera[0].Cliente)
	}
	ret, err := e.pos.RetomarTicketEnEspera(conCaja(t), v.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ret.Venta.Cliente == nil || ret.Venta.Cliente.SaldoCentavos != 500_000 {
		t.Errorf("cliente retomado no reflejó saldo vigente $5.000: %+v", ret.Venta.Cliente)
	}

	// Guardia 7.4 en dominio y repositorio SQLite: Pausada / EsperandoPago / Confirmada rechazan AsignarCliente / ActualizarClienteVenta.
	repo := possqlite.NuevoRepositorio(e.base)
	for _, est := range []dominio.EstadoVenta{dominio.VentaPausada, dominio.VentaEsperandoPago, dominio.VentaConfirmada} {
		vt := dominio.Venta{Estado: est}
		if err := vt.AsignarCliente(ptr(juan.ID)); !errors.Is(err, dominio.ErrTransicionInvalida) {
			t.Errorf("dominio.Venta.AsignarCliente en %s = %v; quiero ErrTransicionInvalida", est, err)
		}
		fStr := db.Fecha(fechaRef)
		resV, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO venta
			(numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (?, ?, ?, 1, ?, 0, 0, 0, ?, 0, ?)`, 800+int64(len(est)), turnoID, e.dueno, fStr, string(est), fStr)
		if err != nil {
			t.Fatal(err)
		}
		vid, _ := resV.LastInsertId()
		if err := repo.ActualizarClienteVenta(t.Context(), e.base.Escritor(), vid, ptr(juan.ID)); !errors.Is(err, dominio.ErrTransicionInvalida) {
			t.Errorf("ActualizarClienteVenta en %s = %v; quiero ErrTransicionInvalida", est, err)
		}
	}

	// Con fiado_enabled = false el cliente se puede elegir igual (RF-21): ya no lo frena el flag.
	contOff, err := contservicio.NuevoConFlags(e.base, contsqlite.NuevoRepositorio(e.base), contsqlite.NuevoVentas(),
		e.reloj, e.aud, flags.MasUsados{Cantidad: 16, Dias: 7}, false)
	if err != nil {
		t.Fatal(err)
	}
	posOff := servicio.NuevoConClientes(e.base, repo, poscont.Nuevo(contOff), poscat.Nuevo(e.cat), poscont.Nuevo(contOff), e.reloj, e.aud, true, false)
	if _, err := posOff.AsignarCliente(conCaja(t), ptr(juan.ID)); errors.Is(err, dominio.ErrFiadoDeshabilitado) {
		t.Errorf("AsignarCliente con fiado_enabled=false = %v; no tiene que rechazarlo por el fiado", err)
	}
}
