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
		if err := repo.GuardarConsultaCobros(ctx, tx, cta1, dominio.ConsultaCobrosOK, tExito); err != nil {
			return err
		}
		return repo.GuardarConsultaCobros(ctx, tx, cta1, dominio.ConsultaCobrosSinConexion, tFalla)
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
