// Package fiscaltest arma el entorno de las pruebas de integración del módulo
// fiscal: base SQLite temporal, Dueño con PIN, reloj falso, WSAA falso y
// certificados generados en la prueba. Solo lo importan archivos _test.go.
package fiscaltest

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/falso"
	"pos/backend/internal/fiscal/adaptadores/sqlite"
	fiscalusuarios "pos/backend/internal/fiscal/adaptadores/usuarios"
	"pos/backend/internal/fiscal/certprueba"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

// Datos de referencia (los CUIT tienen dígito verificador válido).
const (
	PIN          = registro.Secreto("7391")
	CuitA        = "20123456786"
	CuitB        = "27123456780"
	EntornoFalso = "falso"
)

// Ahora es la hora inicial del reloj falso.
var Ahora = time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)

// Entorno es todo lo que las pruebas necesitan.
type Entorno struct {
	T     testing.TB
	Ctx   context.Context // con dispositivo de sesión (Caja PC)
	Base  *db.Base
	Repo  *sqlite.Repositorio
	Cif   *cifrado.Cifrador
	Reloj *reloj.Falso
	Aud   *auditoria.Servicio
	Usu   *usuarios.Servicio
	WSAA  *falso.WSAA
	TA    *servicio.ProveedorTA
	Svc   *servicio.Servicio
	Dueno int64
	Logs  *bytes.Buffer // slog por defecto durante la prueba
}

// Nuevo arma el entorno completo con el WSAA falso y entorno "falso".
func Nuevo(t testing.TB) *Entorno {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	e := &Entorno{T: t, Base: b, Logs: &bytes.Buffer{},
		Ctx: sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"})}

	logger, err := registro.Nuevo(e.Logs, "json", slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}
	anterior := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() { slog.SetDefault(anterior) })

	e.Reloj = reloj.NuevoFalso(Ahora)
	e.Aud = auditoria.NuevoServicio(e.Reloj, b, append(servicio.Acciones(), usuarios.Acciones()...)...)
	e.Usu = usuarios.NuevoServicio(b, e.Reloj, usuarios.NuevoHasheador(cifrado.ClaveAleatoria(),
		cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1}), e.Aud)
	u, _, err := e.Usu.AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	e.Dueno = u.ID
	if err := e.Usu.FijarPINDueno(t.Context(), PIN, 1); err != nil {
		t.Fatal(err)
	}
	if e.Cif, err = cifrado.NuevoCifrador(cifrado.ClaveAleatoria()); err != nil {
		t.Fatal(err)
	}
	e.Repo = sqlite.NuevoRepositorio(b, e.Cif)
	e.WSAA = falso.NuevoWSAA(e.Reloj)
	e.TA = servicio.NuevoProveedorTA(b, e.Repo, e.WSAA, e.Reloj, EntornoFalso)
	e.Svc = servicio.Nuevo(b, e.Repo, fiscalusuarios.Nuevo(e.Usu), e.Reloj, e.Aud).ConTA(e.TA)
	return e
}

// Sembrar inserta un CUIT de monotributo (el alta real vive en pagos).
func (e *Entorno) Sembrar(cuit string, activo bool) {
	e.T.Helper()
	f := db.Fecha(e.Reloj.Ahora())
	baja := any(nil)
	act := 1
	if !activo {
		baja, act = f, 0
	}
	e.SQL(`INSERT INTO cuit_monotributo (cuit, razon_social, activo, created_at, updated_at, deleted_at)
		VALUES (?, 'Almacén de prueba', ?, ?, ?, ?)`, cuit, act, f, f, baja)
}

// SQL ejecuta una escritura en una transacción.
func (e *Entorno) SQL(q string, args ...any) {
	e.T.Helper()
	if err := e.Base.EnTransaccion(e.T.Context(), func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(e.T.Context(), q, args...)
		return err
	}); err != nil {
		e.T.Fatalf("%s: %v", q, err)
	}
}

// Contar ejecuta un SELECT count(*).
func (e *Entorno) Contar(q string, args ...any) int {
	e.T.Helper()
	var n int
	if err := e.Base.Lector().QueryRowContext(e.T.Context(), q, args...).Scan(&n); err != nil {
		e.T.Fatalf("%s: %v", q, err)
	}
	return n
}

// Par genera un par de prueba para el CUIT que vence a los dias días de Ahora.
func Par(t testing.TB, cuit string, dias int) certprueba.Par {
	t.Helper()
	p, err := certprueba.Generar(cuit, Ahora.AddDate(0, 0, dias))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// GuardarPar guarda el par directamente por el repositorio (sin PIN ni auditoría).
func (e *Entorno) GuardarPar(cuit string, p certprueba.Par) {
	e.T.Helper()
	if err := e.Base.EnTransaccion(e.T.Context(), func(tx db.Ejecutor) error {
		return e.Repo.GuardarCertificado(e.T.Context(), tx, cuit, p.CertPEM, registro.Secreto(p.ClavePEM), p.NotAfter, e.Reloj.Ahora())
	}); err != nil {
		e.T.Fatalf("guardar par: %v", err)
	}
}

// ConCertificado siembra el CUIT activo con un par que vence a los 200 días.
func (e *Entorno) ConCertificado(cuit string) certprueba.Par {
	e.T.Helper()
	e.Sembrar(cuit, true)
	p := Par(e.T, cuit, 200)
	e.GuardarPar(cuit, p)
	return p
}

// DatosComprobante son los datos de un comprobante de fixture; el cero toma el valor por defecto
// (monto $1.500,00, Consumidor Final: doc 99 / 0, condición IVA 5).
type DatosComprobante struct {
	Monto     dinero.Centavos
	DocTipo   int
	DocNro    int64
	Condicion int
}

// NuevoComprobante inserta venta Confirmada, pago TRANSFERENCIA y un comprobante tipo 11 PendienteCAE
// sin número (T-PC3-03, RN-04). Usa el punto de venta que el CUIT tenga guardado (si no hay, falla la prueba)
// y devuelve el id del comprobante. Abre el turno de caja la primera vez.
func (e *Entorno) NuevoComprobante(cuit string, d DatosComprobante) int64 {
	e.T.Helper()
	if d.Monto == 0 {
		d.Monto = 150000
	}
	if d.DocTipo == 0 {
		d.DocTipo = 99
	}
	if d.Condicion == 0 {
		d.Condicion = 5
	}
	var pv int
	if err := e.Base.Lector().QueryRowContext(e.T.Context(),
		`SELECT punto_venta FROM cuit_monotributo WHERE cuit = ? AND punto_venta IS NOT NULL`, cuit).Scan(&pv); err != nil {
		e.T.Fatalf("el CUIT %s necesita punto_venta: %v", cuit, err)
	}
	f := db.Fecha(e.Reloj.Ahora())
	var id int64
	err := e.Base.EnTransaccion(e.T.Context(), func(tx db.Ejecutor) error {
		ctx := e.T.Context()
		var disp, turno int64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM dispositivo WHERE tipo = 'CAJA' ORDER BY id LIMIT 1`).Scan(&disp); err != nil {
			return err
		}
		err := tx.QueryRowContext(ctx, `SELECT id FROM caja_turno WHERE estado = 'ABIERTO'`).Scan(&turno)
		if err != nil {
			r, err := tx.ExecContext(ctx, `INSERT INTO caja_turno (usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
				VALUES (?, ?, 'ABIERTO', 0, ?, ?)`, e.Dueno, disp, f, f)
			if err != nil {
				return err
			}
			if turno, err = r.LastInsertId(); err != nil {
				return err
			}
		}
		var ticket int64
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(numero_ticket), 0) + 1 FROM venta`).Scan(&ticket); err != nil {
			return err
		}
		r, err := tx.ExecContext(ctx, `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (?, ?, ?, ?, ?, ?, 0, ?, 'Confirmada', 0, ?)`, ticket, turno, e.Dueno, disp, f, int64(d.Monto), int64(d.Monto), f)
		if err != nil {
			return err
		}
		venta, _ := r.LastInsertId()
		r, err = tx.ExecContext(ctx, `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, created_at)
			VALUES (?, ?, 'TRANSFERENCIA', ?, ?)`, venta, turno, int64(d.Monto), f)
		if err != nil {
			return err
		}
		pago, _ := r.LastInsertId()
		r, err = tx.ExecContext(ctx, `INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
			condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
			VALUES (?, ?, ?, ?, 11, ?, ?, ?, ?, 'PendienteCAE', 0, ?, ?)`,
			venta, pago, cuit, pv, d.DocTipo, fmt.Sprint(d.DocNro), d.Condicion, int64(d.Monto), f, f)
		if err != nil {
			return err
		}
		id, _ = r.LastInsertId()
		return nil
	})
	if err != nil {
		e.T.Fatalf("nuevo comprobante: %v", err)
	}
	return id
}

// NuevaNC inserta una Nota de Crédito C (tipo 13) PendienteCAE contra la factura dada, por monto: copia CUIT, punto de
// venta, venta (o cobro recibido) y receptor del asociado, y no lleva pago (T-PC3-07, RF-38). Devuelve el id de la NC.
func (e *Entorno) NuevaNC(asociado int64, monto dinero.Centavos) int64 {
	e.T.Helper()
	f := db.Fecha(e.Reloj.Ahora())
	var id int64
	err := e.Base.EnTransaccion(e.T.Context(), func(tx db.Ejecutor) error {
		r, err := tx.ExecContext(e.T.Context(), `INSERT INTO comprobante_fiscal (venta_id, cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
			condicion_iva_receptor, monto_centavos, cbte_asociado_id, estado, intentos, created_at, updated_at)
			SELECT venta_id, cobro_recibido_id, cuit, punto_venta, 13, doc_tipo, doc_nro, condicion_iva_receptor, ?, id, 'PendienteCAE', 0, ?, ?
			FROM comprobante_fiscal WHERE id = ?`, int64(monto), f, f, asociado)
		if err != nil {
			return err
		}
		id, err = r.LastInsertId()
		return err
	})
	if err != nil {
		e.T.Fatalf("nueva NC de %d por %d: %v", asociado, monto, err)
	}
	return id
}

// Facturar lleva un comprobante PendienteCAE a FacturadaCAE como lo hace la emisión (primero el número, después el CAE),
// con la fecha del reloj y un CAE de prueba.
func (e *Entorno) Facturar(id, numero int64) {
	e.T.Helper()
	f := dominio.FechaCbte(e.Reloj.Ahora()) // AAAAMMDD en Buenos Aires, como la emisión real
	e.SQL(`UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = ? WHERE id = ?`, numero, f[:4]+"-"+f[4:6]+"-"+f[6:], id)
	e.SQL(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = ?, cae_vto = '2026-12-21' WHERE id = ?`, fmt.Sprintf("7012345678%04d", numero), id)
}

// --- T-PC3-04: fixtures de la política de facturación (RN-01, RN-04, RN-16, CP-07, CP-35, CP-47) ---

// PagoFx describe un pago de una venta de fixture. Cuit vacío = sin cuenta (efectivo, fiado).
type PagoFx struct {
	Medio string // EFECTIVO, TRANSFERENCIA, QR, TARJETA o FIADO
	Monto dinero.Centavos
	Cuit  string
}

// VentaFx es la venta creada: ids de la venta y de sus pagos, en el orden dado.
type VentaFx struct {
	ID    int64
	Pagos []int64
}

// PuntoVenta fija el punto de venta de un CUIT sembrado.
func (e *Entorno) PuntoVenta(cuit string, pv int) {
	e.T.Helper()
	e.SQL(`UPDATE cuit_monotributo SET punto_venta = ? WHERE cuit = ?`, pv, cuit)
}

// SinPuntoVenta borra el punto de venta de un CUIT (lo deja pendiente de configurar).
func (e *Entorno) SinPuntoVenta(cuit string) {
	e.T.Helper()
	e.SQL(`UPDATE cuit_monotributo SET punto_venta = NULL WHERE cuit = ?`, cuit)
}

// CuentaCobro da de alta una cuenta Manual del CUIT (ya sembrado) y devuelve su id.
func (e *Entorno) CuentaCobro(cuit string) int64 {
	e.T.Helper()
	f := db.Fecha(e.Reloj.Ahora())
	var id int64
	err := e.Base.EnTransaccion(e.T.Context(), func(tx db.Ejecutor) error {
		r, err := tx.ExecContext(e.T.Context(), `INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, admite_qr, admite_tarjeta, created_at, updated_at)
			VALUES (?, 'MANUAL', ?, 1, 1, 1, ?, ?)`, cuit, "Cuenta "+cuit, f, f)
		if err != nil {
			return err
		}
		id, err = r.LastInsertId()
		return err
	})
	if err != nil {
		e.T.Fatalf("cuenta de cobro: %v", err)
	}
	return id
}

// turnoYDispositivo abre el turno de caja la primera vez y devuelve sus ids.
func (e *Entorno) turnoYDispositivo(tx db.Ejecutor) (turno, disp int64, err error) {
	ctx := e.T.Context()
	f := db.Fecha(e.Reloj.Ahora())
	if err = tx.QueryRowContext(ctx, `SELECT id FROM dispositivo WHERE tipo = 'CAJA' ORDER BY id LIMIT 1`).Scan(&disp); err != nil {
		return 0, 0, err
	}
	if err = tx.QueryRowContext(ctx, `SELECT id FROM caja_turno WHERE estado = 'ABIERTO'`).Scan(&turno); err == nil {
		return turno, disp, nil
	}
	r, err := tx.ExecContext(ctx, `INSERT INTO caja_turno (usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
		VALUES (?, ?, 'ABIERTO', 0, ?, ?)`, e.Dueno, disp, f, f)
	if err != nil {
		return 0, 0, err
	}
	turno, err = r.LastInsertId()
	return turno, disp, err
}

// NuevaVentaConPagos inserta una venta Confirmada con sus pagos (monto ya con recargo y neto de vuelto, como
// los guarda el cobro). Los pagos con Cuit llevan la cuenta Manual de ese CUIT (se crea una por CUIT).
func (e *Entorno) NuevaVentaConPagos(ps ...PagoFx) VentaFx {
	e.T.Helper()
	cuentas := map[string]int64{}
	for _, p := range ps {
		if p.Cuit != "" && cuentas[p.Cuit] == 0 {
			cuentas[p.Cuit] = e.cuentaDe(p.Cuit)
		}
	}
	var total dinero.Centavos
	for _, p := range ps {
		total += p.Monto
	}
	f := db.Fecha(e.Reloj.Ahora())
	out := VentaFx{}
	err := e.Base.EnTransaccion(e.T.Context(), func(tx db.Ejecutor) error {
		ctx := e.T.Context()
		turno, disp, err := e.turnoYDispositivo(tx)
		if err != nil {
			return err
		}
		var ticket int64
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(numero_ticket), 0) + 1 FROM venta`).Scan(&ticket); err != nil {
			return err
		}
		r, err := tx.ExecContext(ctx, `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (?, ?, ?, ?, ?, ?, 0, ?, 'Confirmada', 0, ?)`, ticket, turno, e.Dueno, disp, f, int64(total), int64(total), f)
		if err != nil {
			return err
		}
		out.ID, _ = r.LastInsertId()
		for _, p := range ps {
			var cuenta any
			if p.Cuit != "" {
				cuenta = cuentas[p.Cuit]
			}
			r, err := tx.ExecContext(ctx, `INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, created_at)
				VALUES (?, ?, ?, ?, ?, ?)`, out.ID, turno, cuenta, p.Medio, int64(p.Monto), f)
			if err != nil {
				return err
			}
			id, _ := r.LastInsertId()
			out.Pagos = append(out.Pagos, id)
		}
		return nil
	})
	if err != nil {
		e.T.Fatalf("nueva venta con pagos: %v", err)
	}
	return out
}

// NuevoPagoCC inserta un cliente con un cargo de 800.000 y un abono PAGO digital de monto (Alt+W Manual, CP-47) en la
// cuenta Manual del CUIT; devuelve el id del pago (con movimiento_cc_id, sin venta).
func (e *Entorno) NuevoPagoCC(cuit string, monto dinero.Centavos) int64 {
	e.T.Helper()
	cuenta := e.cuentaDe(cuit)
	f := db.Fecha(e.Reloj.Ahora())
	var pago int64
	err := e.Base.EnTransaccion(e.T.Context(), func(tx db.Ejecutor) error {
		ctx := e.T.Context()
		turno, _, err := e.turnoYDispositivo(tx)
		if err != nil {
			return err
		}
		r, err := tx.ExecContext(ctx, `INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at) VALUES ('Juan Pérez', 0, 1, ?, ?)`, f, f)
		if err != nil {
			return err
		}
		cli, _ := r.LastInsertId()
		r, err = tx.ExecContext(ctx, `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
			VALUES (?, ?, ?, 'PAGO', ?, 0, ?, ?)`, cli, turno, e.Dueno, -int64(monto), f, f)
		if err != nil {
			return err
		}
		mov, _ := r.LastInsertId()
		r, err = tx.ExecContext(ctx, `INSERT INTO pago (movimiento_cc_id, turno_id, cuenta_cobro_id, medio, monto_centavos, aprobado_manual, created_at)
			VALUES (?, ?, ?, 'QR', ?, 1, ?)`, mov, turno, cuenta, int64(monto), f)
		if err != nil {
			return err
		}
		pago, _ = r.LastInsertId()
		return nil
	})
	if err != nil {
		e.T.Fatalf("pago de cuenta corriente: %v", err)
	}
	return pago
}

// NuevoPagoCCEfectivo es un cobro de cuenta en efectivo con la factura pedida para ese CUIT (ADR 0096).
func (e *Entorno) NuevoPagoCCEfectivo(cuit string, monto dinero.Centavos) int64 {
	e.T.Helper()
	e.cuentaDe(cuit) // el CUIT dado de alta, con punto de venta
	f := db.Fecha(e.Reloj.Ahora())
	var pago int64
	err := e.Base.EnTransaccion(e.T.Context(), func(tx db.Ejecutor) error {
		ctx := e.T.Context()
		turno, _, err := e.turnoYDispositivo(tx)
		if err != nil {
			return err
		}
		r, err := tx.ExecContext(ctx, `INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at) VALUES ('Juan Pérez', 0, 1, ?, ?)`, f, f)
		if err != nil {
			return err
		}
		cli, _ := r.LastInsertId()
		r, err = tx.ExecContext(ctx, `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
			VALUES (?, ?, ?, 'PAGO', ?, 0, ?, ?)`, cli, turno, e.Dueno, -int64(monto), f, f)
		if err != nil {
			return err
		}
		mov, _ := r.LastInsertId()
		r, err = tx.ExecContext(ctx, `INSERT INTO pago (movimiento_cc_id, turno_id, medio, monto_centavos, created_at)
			VALUES (?, ?, 'EFECTIVO', ?, ?)`, mov, turno, int64(monto), f)
		if err != nil {
			return err
		}
		pago, _ = r.LastInsertId()
		_, err = tx.ExecContext(ctx, `INSERT INTO cobro_cc_factura (pago_id, cuit_factura, created_at) VALUES (?, ?, ?)`, pago, cuit, f)
		return err
	})
	if err != nil {
		e.T.Fatalf("pago de cuenta corriente: %v", err)
	}
	return pago
}

// CobroRecibidoFacturado vincula el pago a un cobro recibido que ya tiene un comprobante PendienteCAE (RN-23.3).
func (e *Entorno) CobroRecibidoFacturado(pago int64, cuit string) {
	e.T.Helper()
	var cuenta int64
	if err := e.Base.Lector().QueryRowContext(e.T.Context(), `SELECT id FROM cuenta_cobro WHERE cuit = ? ORDER BY id LIMIT 1`, cuit).Scan(&cuenta); err != nil {
		e.T.Fatal(err)
	}
	var pv int
	if err := e.Base.Lector().QueryRowContext(e.T.Context(), `SELECT punto_venta FROM cuit_monotributo WHERE cuit = ?`, cuit).Scan(&pv); err != nil {
		e.T.Fatal(err)
	}
	f := db.Fecha(e.Reloj.Ahora())
	e.SQL(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, pago_id, created_at)
		VALUES (?, 'mp:fixture-1', 1300000, ?, 'TRANSFERENCIA_CVU', 'AFacturar', ?, ?)`, cuenta, f, pago, f)
	e.SQL(`INSERT INTO comprobante_fiscal (cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at)
		VALUES ((SELECT id FROM cobro_recibido WHERE pago_id = ?), ?, ?, 11, 99, '0', 5, 1300000, 'PendienteCAE', 0, ?, ?)`, pago, cuit, pv, f, f)
}

// cuentaDe devuelve la cuenta Manual del CUIT, creándola si no existe.
func (e *Entorno) cuentaDe(cuit string) int64 {
	e.T.Helper()
	if e.Contar(`SELECT count(*) FROM cuenta_cobro WHERE cuit = ?`, cuit) == 0 {
		return e.CuentaCobro(cuit)
	}
	var id int64
	if err := e.Base.Lector().QueryRowContext(e.T.Context(), `SELECT id FROM cuenta_cobro WHERE cuit = ? ORDER BY id LIMIT 1`, cuit).Scan(&id); err != nil {
		e.T.Fatal(err)
	}
	return id
}
