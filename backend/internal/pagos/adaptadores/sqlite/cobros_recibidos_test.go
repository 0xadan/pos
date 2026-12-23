// RF-80, RN-23, RNF-03, RNF-12, Acepta @PC-2: persistencia SQLite de cobros
// recibidos, estado de consulta offline y flags de monitoreo por cuenta.
// T-PC2-09, tanda 2.
//
// Contrato esperado en pagos/adaptadores/sqlite:
//
//	func (r *Repositorio) InsertarCobroRecibido(ctx context.Context, tx db.Ejecutor, c dominio.CobroRecibido) (guardado dominio.CobroRecibido, creado bool, err error)
//	func (r *Repositorio) ListarCobrosRecibidos(ctx context.Context, q db.Ejecutor, cuentaID int64, estado dominio.EstadoCobroRecibido, limite int) ([]dominio.CobroRecibido, error)
//	func (r *Repositorio) PagoDeIntentoCaja(ctx context.Context, q db.Ejecutor, externalRef, orderID string) (bool, error)
//	func (r *Repositorio) GuardarConsultaCobros(ctx context.Context, tx db.Ejecutor, cuentaID int64, estado dominio.EstadoConsultaCobros, intentoEn time.Time) error
//	func (r *Repositorio) ListarEstadosConsultaCobros(ctx context.Context, q db.Ejecutor) ([]dominio.EstadoConsultaCuenta, error)
//	func (r *Repositorio) ConfigurarCobrosCuenta(ctx context.Context, tx db.Ejecutor, id int64, verCobros, sonidoCobros bool, ahora time.Time) (dominio.CuentaCobro, error)
//	QuitarMP apaga ver_cobros = 0; ObtenerCuenta/ListarCuentas leen VerCobros y SonidoCobros.
package sqlite_test

import (
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/pagos/adaptadores/sqlite"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/migrations"
)

func sembrarCuentasMP(t *testing.T, b *db.Base, repo *sqlite.Repositorio, ahora time.Time) (int64, int64) {
	t.Helper()
	ctx := t.Context()
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	repo.ConCifrador(cif)
	var id1, id2 int64
	err = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := repo.InsertarCuit(ctx, tx, dominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: "Almacén"}, ahora); err != nil {
			return err
		}
		for i, nom := range []string{"MP Caja", "MP Secundaria"} {
			c, err := repo.InsertarCuenta(ctx, tx, dominio.DatosCuentaCobro{
				CUIT: "20123456786", Tipo: dominio.TipoCuentaManual, Nombre: nom, AdmiteTransferencia: true, AdmiteQR: true,
			}, ahora)
			if err != nil {
				return err
			}
			u := "100001"
			if i == 1 {
				u = "200002"
			}
			d := c.DatosCuentaCobro
			d.Tipo, d.MPUserID = dominio.TipoCuentaMP, &u
			if _, err := repo.ConectarMP(ctx, tx, c.ID, d, "TEST-tok", ahora); err != nil {
				return err
			}
			if i == 0 {
				id1 = c.ID
			} else {
				id2 = c.ID
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return id1, id2
}

// RF-80, RN-23, RNF-12: inserción idempotente (UNIQUE id_externo) y listado
// filtrado por cuenta, estado y límite.
func TestCobrosRecibidosSQLite_InsertarIdempotenteYListar(t *testing.T) {
	b, repo := abrirBasePagos(t)
	ctx := t.Context()
	ahora := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	cta1, cta2 := sembrarCuentasMP(t, b, repo, ahora)

	cobros := []dominio.CobroRecibido{
		{
			CuentaCobroID: cta1, IDExterno: "mp:9001", OperacionID: "9001",
			Monto: 1_250_00, FechaPago: ahora.Add(-3 * time.Minute),
			Tipo: dominio.TipoCobroTransferenciaCVU, Estado: dominio.CobroRecibidoRecibido,
			E2EFin: "8901AB", CreatedAt: ahora,
		},
		{
			CuentaCobroID: cta1, IDExterno: "mp:9002", OperacionID: "9002",
			Monto: 450_50, FechaPago: ahora.Add(-2 * time.Minute),
			Tipo: dominio.TipoCobroOtroIngreso, Estado: dominio.CobroRecibidoARevisar,
			CreatedAt: ahora,
		},
		{
			CuentaCobroID: cta2, IDExterno: "mp:9003", OperacionID: "9003",
			Monto: 890_00, FechaPago: ahora.Add(-1 * time.Minute),
			Tipo: dominio.TipoCobroEnvioMP, Estado: dominio.CobroRecibidoRecibido,
			CreatedAt: ahora,
		},
	}

	var primeroID int64
	err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		for i, c := range cobros {
			g, creado, err := repo.InsertarCobroRecibido(ctx, tx, c)
			if err != nil || !creado || g.ID <= 0 {
				t.Fatalf("insertar[%d] = (%+v, %v, %v); quiero creado=true", i, g, creado, err)
			}
			if i == 0 {
				primeroID = g.ID
			}
		}
		// Reinsertar mismo id_externo: no duplica ni falla.
		dup, creado, err := repo.InsertarCobroRecibido(ctx, tx, cobros[0])
		if err != nil {
			t.Fatalf("reinserción idempotente devolvió error: %v", err)
		}
		if creado {
			t.Errorf("reinserción devolvió creado=true; quiero false")
		}
		if dup.ID != primeroID {
			t.Errorf("reinserción ID = %d; quiero %d", dup.ID, primeroID)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// Todos: orden fecha_pago DESC, con CuentaNombre.
	todos, err := repo.ListarCobrosRecibidos(ctx, b.Lector(), 0, "", 50)
	if err != nil || len(todos) != 3 {
		t.Fatalf("todos = %d, %v; quiero 3", len(todos), err)
	}
	if todos[0].IDExterno != "mp:9003" || todos[0].CuentaNombre != "MP Secundaria" ||
		todos[2].IDExterno != "mp:9001" || todos[2].E2EFin != "8901AB" || todos[2].OperacionID != "9001" {
		t.Errorf("orden o campos = %+v", todos)
	}

	// Filtro por cuenta y estado.
	deCta1, err := repo.ListarCobrosRecibidos(ctx, b.Lector(), cta1, dominio.CobroRecibidoRecibido, 50)
	if err != nil || len(deCta1) != 1 || deCta1[0].IDExterno != "mp:9001" {
		t.Errorf("filtro cuenta1+Recibido = %+v, %v", deCta1, err)
	}

	// Límite.
	lim, err := repo.ListarCobrosRecibidos(ctx, b.Lector(), 0, "", 2)
	if err != nil || len(lim) != 2 || lim[0].IDExterno != "mp:9003" || lim[1].IDExterno != "mp:9002" {
		t.Errorf("limite 2 = %+v, %v", lim, err)
	}
}

// RF-80, RN-12: exclusión de pagos ya usados en pago(id_externo) y de órdenes
// registradas en intento_cobro (external_reference o mp_order_id).
func TestCobrosRecibidosSQLite_ExcluyePagosEIntentosDeCaja(t *testing.T) {
	b, repo := abrirBasePagos(t)
	ctx := t.Context()
	ahora := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	cta1, _ := sembrarCuentasMP(t, b, repo, ahora)

	if _, err := b.Escritor().ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, id_externo, created_at)
			VALUES (1, 1, ?, 'TRANSFERENCIA', 150000, 'APROBADO', 'mp:555001', ?)`, cta1, db.Fecha(ahora)); err != nil {
			return err
		}
		i, err := repo.InsertarIntento(ctx, tx, dominio.IntentoCobro{
			VentaID: 2, Numero: 1, Medio: dominio.MedioIntentoQR, CuentaCobroID: cta1, Monto: 250000,
			ClaveIdempotencia: "uuid-1", ReferenciaExterna: "venta-2-1",
			Estado: dominio.IntentoCreado, VenceEn: ahora.Add(10 * time.Minute), CreadoEn: ahora,
		})
		if err != nil {
			return err
		}
		return repo.CambiarIntento(ctx, tx, i.ID, dominio.IntentoCreado, dominio.IntentoEsperandoPago, "ORD-9988", "")
	})
	if err != nil {
		t.Fatal(err)
	}

	usado, err := repo.PagoExternoUsado(ctx, b.Lector(), "mp:555001")
	if err != nil || !usado {
		t.Errorf("PagoExternoUsado(mp:555001) = %v, %v; quiero true", usado, err)
	}
	noUsado, err := repo.PagoExternoUsado(ctx, b.Lector(), "mp:999999")
	if err != nil || noUsado {
		t.Errorf("PagoExternoUsado(mp:999999) = %v, %v; quiero false", noUsado, err)
	}

	casos := []struct {
		nombre  string
		extRef  string
		orderID string
		quiero  bool
	}{
		{"coincide external_reference", "venta-2-1", "", true},
		{"coincide mp_order_id", "", "ORD-9988", true},
		{"ambos vacíos no coincide", "", "", false},
		{"otros valores no coincide", "venta-99-1", "ORD-OTRA", false},
	}
	for _, k := range casos {
		got, err := repo.PagoDeIntentoCaja(ctx, b.Lector(), k.extRef, k.orderID)
		if err != nil || got != k.quiero {
			t.Errorf("%s: PagoDeIntentoCaja(%q, %q) = %v, %v; quiero %v", k.nombre, k.extRef, k.orderID, got, err, k.quiero)
		}
	}
}

// RNF-03, Acepta: cobro_recibido_consulta guarda ultima_consulta_en tras éxito,
// la conserva intacta ante SIN_CONEXION / TOKEN_RECHAZADO y sobrevive reinicio.
func TestCobrosRecibidosSQLite_PersistenciaConsultaOffline(t *testing.T) {
	ctx := t.Context()
	ruta := filepath.Join(t.TempDir(), "pos.db")
	ahora := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)

	b, err := db.Abrir(ctx, ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	repo := sqlite.NuevoRepositorio(b)
	cta1, _ := sembrarCuentasMP(t, b, repo, ahora)

	tExito := ahora.Add(2 * time.Minute)
	tFalla := ahora.Add(5 * time.Minute)

	if err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := repo.GuardarConsultaCobros(ctx, tx, cta1, dominio.ConsultaCobrosOK, tExito, tExito); err != nil {
			return err
		}
		return repo.GuardarConsultaCobros(ctx, tx, cta1, dominio.ConsultaCobrosSinConexion, tFalla, tFalla)
	}); err != nil {
		t.Fatal(err)
	}
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b2, err := db.Abrir(ctx, ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b2.Cerrar() })
	repo2 := sqlite.NuevoRepositorio(b2)

	estados, err := repo2.ListarEstadosConsultaCobros(ctx, b2.Lector())
	if err != nil {
		t.Fatal(err)
	}
	var e1 *dominio.EstadoConsultaCuenta
	for i := range estados {
		if estados[i].CuentaCobroID == cta1 {
			e1 = &estados[i]
			break
		}
	}
	if e1 == nil {
		t.Fatalf("no vino estado para cuenta %d en %+v", cta1, estados)
	}
	if e1.Estado != dominio.ConsultaCobrosSinConexion {
		t.Errorf("Estado = %q; quiero SIN_CONEXION", e1.Estado)
	}
	if e1.UltimaConsultaEn == nil || !e1.UltimaConsultaEn.Equal(tExito) {
		t.Errorf("UltimaConsultaEn = %v; quiero %v (conservada)", e1.UltimaConsultaEn, tExito)
	}
	if !e1.UltimoIntentoEn.Equal(tFalla) {
		t.Errorf("UltimoIntentoEn = %v; quiero %v", e1.UltimoIntentoEn, tFalla)
	}
}

// RF-80: ConfigurarCobrosCuenta actualiza ver_cobros y sonido_cobros, los leen
// ObtenerCuenta/ListarCuentas, y QuitarMP apaga ver_cobros = 0.
func TestCobrosRecibidosSQLite_FlagsCuentaYQuitarMP(t *testing.T) {
	b, repo := abrirBasePagos(t)
	ctx := t.Context()
	ahora := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	cta1, _ := sembrarCuentasMP(t, b, repo, ahora)

	c, ok, err := repo.ObtenerCuenta(ctx, b.Lector(), cta1)
	if err != nil || !ok {
		t.Fatalf("ObtenerCuenta = %+v, %v, %v", c, ok, err)
	}
	if c.VerCobros || !c.SonidoCobros {
		t.Errorf("defaults iniciales = Ver:%v Sonido:%v; quiero Ver:false Sonido:true", c.VerCobros, c.SonidoCobros)
	}

	var mod dominio.CuentaCobro
	if err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		mod, err = repo.ConfigurarCobrosCuenta(ctx, tx, cta1, true, false, ahora.Add(time.Minute))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if !mod.VerCobros || mod.SonidoCobros {
		t.Errorf("tras configurar = Ver:%v Sonido:%v; quiero Ver:true Sonido:false", mod.VerCobros, mod.SonidoCobros)
	}

	lista, err := repo.ListarCuentas(ctx, b.Lector(), false, "")
	if err != nil || len(lista) < 1 {
		t.Fatal(err)
	}
	if !lista[0].VerCobros || lista[0].SonidoCobros {
		t.Errorf("ListarCuentas no refleja flags: %+v", lista[0])
	}

	// QuitarMP debe apagar ver_cobros = 0.
	var quitada dominio.CuentaCobro
	if err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		quitada, err = repo.QuitarMP(ctx, tx, cta1, ahora.Add(2*time.Minute))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if quitada.VerCobros {
		t.Errorf("QuitarMP dejó ver_cobros=true; debe apagarse")
	}
}

// --- T-PC2-07, Tanda 2a: vínculo de la transferencia manual con el cobro recibido ---
//
// Firmas esperadas (repositorio):
//
//	func (r *Repositorio) PagosTransferenciaManualPendientes(ctx, q db.Ejecutor, cuentaID int64) ([]dominio.PagoTransferenciaManual, error)
//	func (r *Repositorio) VincularCobroRecibido(ctx, tx db.Ejecutor, pagoID, cobroID int64, idExterno string) error
//	func (r *Repositorio) VincularTransferenciaManual(ctx, tx db.Ejecutor, pagoID int64, v dominio.VentanaVinculo) (dominio.ResultadoVinculo, error)
//	func (r *Repositorio) AnotarCobroRecibidoIntegrado(ctx, tx db.Ejecutor, pagoID int64) (bool, error)
//	dominio.CobroRecibido suma VentaNumeroTicket *int64 (ListarCobrosRecibidos lo llena por pago_id -> venta).

func sinFK(t *testing.T, b *db.Base) {
	t.Helper()
	if _, err := b.Escritor().ExecContext(t.Context(), "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
}

func ejecutarSQL(t *testing.T, b *db.Base, q string, args ...any) {
	t.Helper()
	if err := b.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(t.Context(), q, args...)
		return err
	}); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

func sembrarVentaTicket(t *testing.T, b *db.Base, id, ticket int64, en time.Time) {
	t.Helper()
	ejecutarSQL(t, b, `INSERT INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, created_at)
		VALUES (?, ?, 1, 1, 1, ?, 'EsperandoPago', ?)`, id, ticket, db.Fecha(en), db.Fecha(en))
}

// sembrarPagoTransf inserta un PAGO de venta (ventaID) o de cuenta corriente (movCC) sin id_externo.
func sembrarPagoTransf(t *testing.T, b *db.Base, id int64, ventaID, movCC any, cuenta int64, medio string, monto int64, manual int, creado time.Time) {
	t.Helper()
	ejecutarSQL(t, b, `INSERT INTO pago (id, venta_id, movimiento_cc_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, created_at)
		VALUES (?, ?, ?, 1, ?, ?, ?, 'APROBADO', ?, ?)`, id, ventaID, movCC, cuenta, medio, monto, manual, db.Fecha(creado))
}

func sembrarCobro(t *testing.T, b *db.Base, repo *sqlite.Repositorio, cuenta int64, op string, monto int64, fecha time.Time, tipo dominio.TipoCobroRecibido, estado dominio.EstadoCobroRecibido) dominio.CobroRecibido {
	t.Helper()
	var g dominio.CobroRecibido
	if err := b.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		var err error
		g, _, err = repo.InsertarCobroRecibido(t.Context(), tx, dominio.CobroRecibido{
			CuentaCobroID: cuenta, IDExterno: "mp:" + op, OperacionID: op, Monto: dinero.Centavos(monto),
			FechaPago: fecha, Tipo: tipo, Estado: estado, CreatedAt: fecha,
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return g
}

func cobroPorID(t *testing.T, b *db.Base, repo *sqlite.Repositorio, id int64) dominio.CobroRecibido {
	t.Helper()
	todos, err := repo.ListarCobrosRecibidos(t.Context(), b.Lector(), 0, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range todos {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("cobro %d no está en la lista", id)
	return dominio.CobroRecibido{}
}

// RN-03, RN-23, CU-01, CP-06: los pendientes son solo PAGO de venta, TRANSFERENCIA,
// aprobado a mano y sin id_externo; el inicio es el primer intento (o el propio pago).
// VincularCobroRecibido deja id_externo + pago_id + ARevisar y la lista expone el ticket.
func TestCobrosRecibidosSQLite_VinculoManualPendientesYLista(t *testing.T) {
	b, repo := abrirBasePagos(t)
	ctx := t.Context()
	ahora := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	cta1, _ := sembrarCuentasMP(t, b, repo, ahora)
	sinFK(t, b)
	sembrarVentaTicket(t, b, 1, 41, ahora)
	sembrarVentaTicket(t, b, 2, 42, ahora)
	sembrarPagoTransf(t, b, 1, 1, nil, cta1, "TRANSFERENCIA", 350_000, 1, ahora) // candidato, con intento
	sembrarPagoTransf(t, b, 2, 2, nil, cta1, "TRANSFERENCIA", 120_000, 1, ahora) // candidato, sin intento
	sembrarPagoTransf(t, b, 3, nil, 7, cta1, "TRANSFERENCIA", 350_000, 1, ahora) // cobro de deuda (Alt+W): también (ADR 0040, desvío 10)
	sembrarPagoTransf(t, b, 4, 1, nil, cta1, "TRANSFERENCIA", 99_000, 0, ahora)  // integrada: no
	sembrarPagoTransf(t, b, 5, 1, nil, cta1, "QR", 99_000, 1, ahora)             // otro medio: no
	ejecutarSQL(t, b, `INSERT INTO pago (id, venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, id_externo, created_at)
		VALUES (6, 1, 1, ?, 'TRANSFERENCIA', 80000, 'APROBADO', 1, 'mp:5', ?)`, cta1, db.Fecha(ahora)) // ya vinculado: no
	if err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := repo.InsertarIntento(ctx, tx, dominio.IntentoCobro{
			VentaID: 1, Numero: 1, Medio: "TRANSFERENCIA", CuentaCobroID: cta1, Monto: 350_000, ClaveIdempotencia: "k1",
			ReferenciaExterna: "venta-1-1", Estado: dominio.IntentoCancelado, VenceEn: ahora, CreadoEn: ahora.Add(-2 * time.Minute),
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	pend, err := repo.PagosTransferenciaManualPendientes(ctx, b.Lector(), cta1)
	if err != nil || len(pend) != 3 {
		t.Fatalf("pendientes = %+v, %v; quiero 3 (pagos 1, 2 y 3)", pend, err)
	}
	if p := pend[0]; p.ID != 1 || p.CuentaCobroID != cta1 || p.Monto != 350_000 || !p.InicioCobro.Equal(ahora.Add(-2*time.Minute)) || !p.CreadoEn.Equal(ahora) {
		t.Errorf("pendiente[0] = %+v; quiero inicio = primer intento (14:58)", p)
	}
	if p := pend[1]; p.ID != 2 || p.Monto != 120_000 || !p.InicioCobro.Equal(ahora) {
		t.Errorf("pendiente[1] = %+v; sin intentos el inicio es el propio pago", p)
	}

	if p := pend[2]; p.ID != 3 || p.Monto != 350_000 || !p.InicioCobro.Equal(ahora) {
		t.Errorf("pendiente[2] = %+v; en un cobro de deuda el inicio es el propio pago", p)
	}

	cobro := sembrarCobro(t, b, repo, cta1, "2001", 350_000, ahora.Add(-4*time.Minute), dominio.TipoCobroTransferenciaCVU, dominio.CobroRecibidoRecibido)
	if err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		return repo.VincularCobroRecibido(ctx, tx, 1, cobro.ID, "mp:2001")
	}); err != nil {
		t.Fatalf("VincularCobroRecibido: %v", err)
	}
	var idExt string
	if err := b.Lector().QueryRowContext(ctx, "SELECT id_externo FROM pago WHERE id = 1").Scan(&idExt); err != nil || idExt != "mp:2001" {
		t.Errorf("pago.id_externo = %q, %v; quiero mp:2001", idExt, err)
	}
	c := cobroPorID(t, b, repo, cobro.ID)
	if c.Estado != dominio.CobroRecibidoARevisar || c.PagoID == nil || *c.PagoID != 1 || c.VentaNumeroTicket == nil || *c.VentaNumeroTicket != 41 {
		t.Errorf("cobro vinculado = %+v; quiero ARevisar, pago_id 1, ticket 41", c)
	}
	if otro := cobroPorID(t, b, repo, sembrarCobro(t, b, repo, cta1, "2002", 10_000, ahora, dominio.TipoCobroEnvioMP, dominio.CobroRecibidoRecibido).ID); otro.VentaNumeroTicket != nil {
		t.Errorf("cobro sin vínculo expone ticket %v; quiero nil", *otro.VentaNumeroTicket)
	}
	if pend, _ := repo.PagosTransferenciaManualPendientes(ctx, b.Lector(), cta1); len(pend) != 2 || pend[0].ID != 2 || pend[1].ID != 3 {
		t.Errorf("tras vincular, pendientes = %+v; quiero los pagos 2 y 3", pend)
	}
}

// RN-03, RN-23, CU-01, CP-06 (sentido b): el PAGO manual llega después del cobro.
// 1 candidato Recibido -> vínculo + ARevisar; 2+ -> todos ARevisar y ningún vínculo.
func TestVincularTransferenciaManual_OrdenInvertido(t *testing.T) {
	ventana := dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute}
	ahora := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	armar := func(t *testing.T) (*db.Base, *sqlite.Repositorio, int64) {
		b, repo := abrirBasePagos(t)
		cta1, _ := sembrarCuentasMP(t, b, repo, ahora)
		sinFK(t, b)
		sembrarVentaTicket(t, b, 1, 41, ahora)
		sembrarPagoTransf(t, b, 1, 1, nil, cta1, "TRANSFERENCIA", 350_000, 1, ahora)
		return b, repo, cta1
	}
	vincular := func(t *testing.T, b *db.Base, repo *sqlite.Repositorio) dominio.ResultadoVinculo {
		var res dominio.ResultadoVinculo
		if err := b.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
			var err error
			res, err = repo.VincularTransferenciaManual(t.Context(), tx, 1, ventana)
			return err
		}); err != nil {
			t.Fatalf("VincularTransferenciaManual: %v", err)
		}
		return res
	}

	t.Run("un candidato vincula", func(t *testing.T) {
		b, repo, cta := armar(t)
		ok := sembrarCobro(t, b, repo, cta, "2001", 350_000, ahora.Add(-2*time.Minute), dominio.TipoCobroTransferenciaCVU, dominio.CobroRecibidoRecibido)
		sembrarCobro(t, b, repo, cta, "2002", 350_000, ahora.Add(-30*time.Minute), dominio.TipoCobroTransferenciaCVU, dominio.CobroRecibidoRecibido) // fuera de ventana
		sembrarCobro(t, b, repo, cta, "2003", 350_001, ahora, dominio.TipoCobroTransferenciaCVU, dominio.CobroRecibidoRecibido)                      // otro monto
		res := vincular(t, b, repo)
		if len(res.Pares) != 1 || res.Pares[0] != (dominio.ParVinculo{PagoID: 1, CobroID: ok.ID}) || len(res.ARevisar) != 0 {
			t.Fatalf("resultado = %+v; quiero un par (1, %d)", res, ok.ID)
		}
		c := cobroPorID(t, b, repo, ok.ID)
		if c.Estado != dominio.CobroRecibidoARevisar || c.PagoID == nil || *c.PagoID != 1 {
			t.Errorf("cobro = %+v; quiero ARevisar con pago_id 1", c)
		}
		var idExt string
		if err := b.Lector().QueryRowContext(t.Context(), "SELECT id_externo FROM pago WHERE id = 1").Scan(&idExt); err != nil || idExt != "mp:2001" {
			t.Errorf("pago.id_externo = %q, %v; quiero mp:2001", idExt, err)
		}
	})
	t.Run("dos candidatos van todos a ARevisar sin vínculo", func(t *testing.T) {
		b, repo, cta := armar(t)
		a := sembrarCobro(t, b, repo, cta, "2001", 350_000, ahora.Add(-2*time.Minute), dominio.TipoCobroTransferenciaCVU, dominio.CobroRecibidoRecibido)
		c2 := sembrarCobro(t, b, repo, cta, "2002", 350_000, ahora.Add(time.Minute), dominio.TipoCobroEnvioMP, dominio.CobroRecibidoRecibido)
		res := vincular(t, b, repo)
		if len(res.Pares) != 0 || len(res.ARevisar) != 2 || res.ARevisar[0] != a.ID || res.ARevisar[1] != c2.ID {
			t.Fatalf("resultado = %+v; quiero 2 ARevisar sin pares", res)
		}
		for _, id := range []int64{a.ID, c2.ID} {
			if c := cobroPorID(t, b, repo, id); c.Estado != dominio.CobroRecibidoARevisar || c.PagoID != nil {
				t.Errorf("cobro %d = %+v; quiero ARevisar sin pago_id", id, c)
			}
		}
		var nulo bool
		if err := b.Lector().QueryRowContext(t.Context(), "SELECT id_externo IS NULL FROM pago WHERE id = 1").Scan(&nulo); err != nil || !nulo {
			t.Errorf("pago.id_externo debe seguir NULL (%v, %v)", nulo, err)
		}
	})
	t.Run("un ARevisar previo compite y no se vincula", func(t *testing.T) {
		b, repo, cta := armar(t)
		prev := sembrarCobro(t, b, repo, cta, "2001", 350_000, ahora.Add(-2*time.Minute), dominio.TipoCobroTransferenciaCVU, dominio.CobroRecibidoARevisar)
		rec := sembrarCobro(t, b, repo, cta, "2002", 350_000, ahora.Add(-time.Minute), dominio.TipoCobroTransferenciaCVU, dominio.CobroRecibidoRecibido)
		res := vincular(t, b, repo)
		if len(res.Pares) != 0 || len(res.ARevisar) != 1 || res.ARevisar[0] != rec.ID {
			t.Fatalf("resultado = %+v; quiero solo el Recibido (%d) a ARevisar", res, rec.ID)
		}
		if c := cobroPorID(t, b, repo, prev.ID); c.PagoID != nil || c.Estado != dominio.CobroRecibidoARevisar {
			t.Errorf("el ARevisar previo cambió: %+v", c)
		}
	})
	t.Run("sin candidatos no toca nada", func(t *testing.T) {
		b, repo, cta := armar(t)
		c := sembrarCobro(t, b, repo, cta, "2001", 350_000, ahora.Add(-20*time.Minute), dominio.TipoCobroTransferenciaCVU, dominio.CobroRecibidoRecibido)
		if res := vincular(t, b, repo); len(res.Pares) != 0 || len(res.ARevisar) != 0 {
			t.Errorf("resultado = %+v; quiero vacío", res)
		}
		if g := cobroPorID(t, b, repo, c.ID); g.Estado != dominio.CobroRecibidoRecibido || g.PagoID != nil {
			t.Errorf("cobro = %+v; quiero Recibido sin pago_id", g)
		}
	})
}

// RN-12, RN-23, CP-06: AnotarCobroRecibidoIntegrado solo escribe pago_id (por id_externo
// del PAGO), conserva Recibido, ARevisar o NoEsVenta, y no hace nada si el cobro no existe.
func TestAnotarCobroRecibidoIntegrado_SinCambiarEstado(t *testing.T) {
	b, repo := abrirBasePagos(t)
	ctx := t.Context()
	ahora := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	cta1, _ := sembrarCuentasMP(t, b, repo, ahora)
	sinFK(t, b)
	sembrarVentaTicket(t, b, 1, 41, ahora)
	casos := []struct {
		op     string
		estado dominio.EstadoCobroRecibido
		pagoID int64
	}{
		{"11", dominio.CobroRecibidoRecibido, 1},
		{"12", dominio.CobroRecibidoARevisar, 2},
		{"13", dominio.CobroRecibidoNoEsVenta, 3},
	}
	for _, c := range casos {
		sembrarCobro(t, b, repo, cta1, c.op, 350_000, ahora.Add(-time.Minute), dominio.TipoCobroTransferenciaCVU, c.estado)
		ejecutarSQL(t, b, `INSERT INTO pago (id, venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, id_externo, created_at)
			VALUES (?, 1, 1, ?, 'TRANSFERENCIA', 350000, 'APROBADO', 0, ?, ?)`, c.pagoID, cta1, "mp:"+c.op, db.Fecha(ahora))
	}
	ejecutarSQL(t, b, `INSERT INTO pago (id, venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, id_externo, created_at)
		VALUES (4, 1, 1, ?, 'TRANSFERENCIA', 5000, 'APROBADO', 0, 'mp:99', ?)`, cta1, db.Fecha(ahora))
	for _, c := range casos {
		var anotado bool
		if err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
			var err error
			anotado, err = repo.AnotarCobroRecibidoIntegrado(ctx, tx, c.pagoID)
			return err
		}); err != nil || !anotado {
			t.Fatalf("pago %d: anotado=%v, %v; quiero true", c.pagoID, anotado, err)
		}
	}
	todos, err := repo.ListarCobrosRecibidos(ctx, b.Lector(), 0, "", 100)
	if err != nil || len(todos) != 3 {
		t.Fatalf("lista = %d, %v", len(todos), err)
	}
	for _, g := range todos {
		for _, c := range casos {
			if g.OperacionID == c.op && (g.Estado != c.estado || g.PagoID == nil || *g.PagoID != c.pagoID) {
				t.Errorf("cobro %s = %+v; quiero estado %s con pago_id %d", c.op, g, c.estado, c.pagoID)
			}
		}
	}
	var anotado bool
	if err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		anotado, err = repo.AnotarCobroRecibidoIntegrado(ctx, tx, 4)
		return err
	}); err != nil || anotado {
		t.Errorf("sin cobro: anotado=%v, %v; quiero false y sin error", anotado, err)
	}
}

// RN-12, RN-03, RN-23, RF-80, CP-06 @PC-2, ronda 2 (mutación p3): un cobro Recibido sin pago_id cuyo
// id_externo ya está en el PAGO de otra venta no es candidato. La guarda NOT EXISTS lo saca de la lista:
// el resultado viene vacío y sin error (no depende del índice único pago_id_externo).
func TestVincularTransferenciaManual_CobroConIdExternoYaEnOtroPago_NoEsCandidato_Ronda2(t *testing.T) {
	b, repo := abrirBasePagos(t)
	ctx := t.Context()
	ahora := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	cta1, _ := sembrarCuentasMP(t, b, repo, ahora)
	sinFK(t, b)
	sembrarVentaTicket(t, b, 1, 41, ahora)
	sembrarVentaTicket(t, b, 2, 42, ahora)
	cobro := sembrarCobro(t, b, repo, cta1, "3001", 350_000, ahora, dominio.TipoCobroTransferenciaCVU, dominio.CobroRecibidoRecibido)
	// La venta 1 ya se cobró con ese pago de MP (sin intento Aprobado que lo explique).
	ejecutarSQL(t, b, `INSERT INTO pago (id, venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, id_externo, created_at)
		VALUES (1, 1, 1, ?, 'QR', 350000, 'APROBADO', 0, 'mp:3001', ?)`, cta1, db.Fecha(ahora))
	// La venta 2 tiene un PAGO manual candidato por cuenta, monto y ventana.
	sembrarPagoTransf(t, b, 2, 2, nil, cta1, "TRANSFERENCIA", 350_000, 1, ahora)

	var res dominio.ResultadoVinculo
	if err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		res, err = repo.VincularTransferenciaManual(ctx, tx, 2, dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute})
		return err
	}); err != nil {
		t.Fatalf("VincularTransferenciaManual: %v; quiero sin error (el cobro no es candidato)", err)
	}
	if len(res.Pares) != 0 || len(res.ARevisar) != 0 {
		t.Errorf("resultado = %+v; quiero vacío", res)
	}
	if c := cobroPorID(t, b, repo, cobro.ID); c.Estado != dominio.CobroRecibidoRecibido || c.PagoID != nil {
		t.Errorf("cobro = %+v; quiero Recibido sin pago_id", c)
	}
	var idExt *string
	if err := b.Lector().QueryRowContext(ctx, "SELECT id_externo FROM pago WHERE id = 2").Scan(&idExt); err != nil || idExt != nil {
		t.Errorf("pago 2 id_externo = %v, %v; quiero NULL", idExt, err)
	}
}

// M17: ListarCobrosEntre toma [desde, hasta), del más nuevo al más viejo, con su tope.
func TestListarCobrosEntre(t *testing.T) {
	ctx := t.Context()
	b, err := db.Abrir(ctx, filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	repo := sqlite.NuevoRepositorio(b)
	ahora := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	cta, _ := sembrarCuentasMP(t, b, repo, ahora)
	for i, id := range []string{"A", "B", "C", "D"} {
		if err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
			_, _, err := repo.InsertarCobroRecibido(ctx, tx, dominio.CobroRecibido{CuentaCobroID: cta, IDExterno: id, Monto: 100,
				FechaPago: ahora.Add(time.Duration(i) * time.Hour), Tipo: dominio.TipoCobroTransferenciaCVU, Estado: dominio.CobroRecibidoRecibido, CreatedAt: ahora})
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.ListarCobrosEntre(ctx, b.Lector(), ahora.Add(time.Hour), ahora.Add(3*time.Hour), 10)
	if err != nil || len(got) != 2 || got[0].IDExterno != "C" || got[1].IDExterno != "B" {
		t.Fatalf("ListarCobrosEntre = %+v, %v; quiero C y B", got, err)
	}
	if got, err = repo.ListarCobrosEntre(ctx, b.Lector(), ahora, ahora.Add(10*time.Hour), 1); err != nil || len(got) != 1 || got[0].IDExterno != "D" {
		t.Errorf("con tope 1 = %+v, %v; quiero D", got, err)
	}
}
