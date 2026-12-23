// RF-07, RF-46, RF-77, RN-16, RN-21, RNF-04 @PC-2: conexión de cuentas de cobro
// con Mercado Pago. T-PC2-02, tanda 2.
//
// Contrato:
//
//	func (s *Servicio) ConMercadoPago(p dominio.CuentasMP) *Servicio
//	type ResultadoMP struct { Cuenta dominio.CuentaCobro; Avisos []string }
//	const AvisoSinCaja = "sin_caja"; AvisoCajaSinPDV = "caja_sin_pdv"; AvisoCuitDistinto = "cuit_distinto"
//	ConectarMP(ctx, id, token registro.Secreto, pin) (ResultadoMP, error) // también reemplaza
//	VerificarMP(ctx, id) (ResultadoMP, error)                             // sin PIN
//	SucursalesMP(ctx, id) ([]dominio.SucursalMP, error)
//	CajasMP(ctx, id) ([]dominio.CajaMP, error)
//	ElegirCajaMP(ctx, id, sucursalID, externalPosID string, pin) (ResultadoMP, error)
//	ListarTerminalesMP(ctx, id) ([]dominio.TerminalMP, error)            // sin PIN, lee token fuera de tx
//	GuardarTerminalMP(ctx, id, terminalID string, pin) (dominio.CuentaCobro, error)
//	QuitarMP(ctx, id, pin) (dominio.CuentaCobro, error)
//	dominio.ErrCuentaMPRepetida {datos_invalidos, "Esa cuenta de Mercado Pago ya está conectada en otra."}
//	dominio.ErrCuentaSinMP      {datos_invalidos, "Esa cuenta no está conectada a Mercado Pago."}
//	dominio.ErrCajaMPNoValida   {datos_invalidos, "Esa sucursal o caja no es de esta cuenta."}
package servicio_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/pagos/adaptadores/sqlite"
	pagosusuarios "pos/backend/internal/pagos/adaptadores/usuarios"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

const (
	pin    = registro.Secreto("7391")
	token  = registro.Secreto("TEST-centinela-uno")
	token2 = registro.Secreto("TEST-centinela-dos")
	cuit1  = "20123456786"
)

// mpDoble es un puerto CuentasMP programable.
type mpDoble struct {
	usuario            dominio.UsuarioMP
	err                error
	sucursales         []dominio.SucursalMP
	cajas              []dominio.CajaMP
	terminales         []dominio.TerminalMP
	llamadas           int
	ultimoToken        registro.Secreto
	alVerificar        func()
	alListarTerminales func()
}

func (m *mpDoble) llamar(t registro.Secreto) error { m.llamadas++; m.ultimoToken = t; return m.err }

func (m *mpDoble) VerificarToken(_ context.Context, t registro.Secreto) (dominio.UsuarioMP, error) {
	if m.alVerificar != nil {
		m.alVerificar()
	}
	if err := m.llamar(t); err != nil {
		return dominio.UsuarioMP{}, err
	}
	return m.usuario, nil
}

func (m *mpDoble) ListarSucursales(_ context.Context, t registro.Secreto, _ string) ([]dominio.SucursalMP, error) {
	if err := m.llamar(t); err != nil {
		return nil, err
	}
	return m.sucursales, nil
}

func (m *mpDoble) ListarCajas(_ context.Context, t registro.Secreto) ([]dominio.CajaMP, error) {
	if err := m.llamar(t); err != nil {
		return nil, err
	}
	return m.cajas, nil
}

func (m *mpDoble) ListarTerminales(_ context.Context, t registro.Secreto) ([]dominio.TerminalMP, error) {
	if m.alListarTerminales != nil {
		m.alListarTerminales()
	}
	if err := m.llamar(t); err != nil {
		return nil, err
	}
	return m.terminales, nil
}

type repoDoble struct {
	*sqlite.Repositorio
	conCobros bool
}

func (r *repoDoble) CuentaTienePagos(context.Context, db.Ejecutor, int64) (bool, error) {
	return r.conCobros, nil
}

type pinDoble struct {
	servicio.VerificadorPIN
	antes func()
}

func (p *pinDoble) VerificarDueno(ctx context.Context, accion string, op, disp int64, clave registro.Secreto) (int64, error) {
	if f := p.antes; f != nil {
		p.antes = nil
		f()
	}
	return p.VerificadorPIN.VerificarDueno(ctx, accion, op, disp, clave)
}

type entorno struct {
	t    *testing.T
	ctx  context.Context
	base *db.Base
	repo *repoDoble
	pin  *pinDoble
	mp   *mpDoble
	svc  *servicio.Servicio
	logs bytes.Buffer
}

func nuevo(t *testing.T) *entorno {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	e := &entorno{t: t, base: b, ctx: sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"})}

	logger, err := registro.Nuevo(&e.logs, "json", slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}
	anterior := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() { slog.SetDefault(anterior) })

	r := reloj.NuevoFalso(time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC))
	aud := auditoria.NuevoServicio(r, b, append(servicio.Acciones(), usuarios.Acciones()...)...)
	usu := usuarios.NuevoServicio(b, r, usuarios.NuevoHasheador(cifrado.ClaveAleatoria(),
		cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1}), aud)
	if _, _, err := usu.AsegurarDueno(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := usu.FijarPINDueno(t.Context(), pin, 1); err != nil {
		t.Fatal(err)
	}
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	e.repo = &repoDoble{Repositorio: sqlite.NuevoRepositorio(b).ConCifrador(cif)}
	e.pin = &pinDoble{VerificadorPIN: pagosusuarios.Nuevo(usu)}
	e.mp = &mpDoble{
		usuario:    dominio.UsuarioMP{ID: "100001"},
		sucursales: []dominio.SucursalMP{{ID: "S1", Nombre: "Almacén"}, {ID: "S2", Nombre: "Depósito"}},
		cajas: []dominio.CajaMP{
			{ExternalID: "CAJA1", SucursalID: "S1", UsuarioID: "100001", Modo: "pdv"},
			{ExternalID: "CAJA2", SucursalID: "S2", UsuarioID: "100001", Modo: "standalone"},
			{ExternalID: "AJENA", SucursalID: "S1", UsuarioID: "999", Modo: "pdv"},
		},
		terminales: []dominio.TerminalMP{
			{ID: "TERM-1", SucursalID: "S1", Modo: "PDV"},
			{ID: "TERM-2", SucursalID: "S2", Modo: "STANDALONE"},
		},
	}
	e.svc = servicio.Nuevo(b, e.repo, e.pin, r, aud).ConMercadoPago(e.mp)
	if _, err := e.svc.CrearCuit(e.ctx, dominio.DatosCuitMonotributo{CUIT: cuit1, RazonSocial: "Almacén"}, pin); err != nil {
		t.Fatal(err)
	}
	return e
}

func datos(nombre string) dominio.DatosCuentaCobro {
	alias := "almacen.mp"
	return dominio.DatosCuentaCobro{CUIT: cuit1, Tipo: dominio.TipoCuentaManual, Nombre: nombre, Alias: &alias,
		AdmiteTransferencia: true, AdmiteQR: true}
}

func (e *entorno) cuenta(nombre string) dominio.CuentaCobro {
	e.t.Helper()
	c, err := e.svc.CrearCuenta(e.ctx, datos(nombre), pin)
	if err != nil {
		e.t.Fatal(err)
	}
	return c
}

func (e *entorno) conectada(nombre string) dominio.CuentaCobro {
	e.t.Helper()
	r, err := e.svc.ConectarMP(e.ctx, e.cuenta(nombre).ID, token, pin)
	if err != nil {
		e.t.Fatal(err)
	}
	return r.Cuenta
}

// foto resume la fila y cuántas auditorías de configuración hay.
func (e *entorno) foto(id int64) string {
	e.t.Helper()
	var s string
	if err := e.base.Lector().QueryRowContext(e.ctx, `SELECT concat_ws('|', cuit, tipo, nombre, activo,
		ifnull(mp_user_id,'-'), ifnull(mp_store_id,'-'), ifnull(mp_external_pos_id,'-'), ifnull(token_cifrado,'-'),
		(SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'))
		FROM cuenta_cobro WHERE id = ?`, id).Scan(&s); err != nil {
		e.t.Fatal(err)
	}
	return s
}

func (e *entorno) ultimaAuditoria() (detalle string, autorizada bool) {
	e.t.Helper()
	if err := e.base.Lector().QueryRowContext(e.ctx, `SELECT detalle_json, autorizado_por IS NOT NULL FROM log_auditoria
		WHERE accion IN ('CONFIGURACION_CAMBIADA', 'CUENTA_COBRO_CONECTADA') ORDER BY id DESC LIMIT 1`).Scan(&detalle, &autorizada); err != nil {
		e.t.Fatal(err)
	}
	return detalle, autorizada
}

func (e *entorno) auditado(accion string) {
	e.t.Helper()
	if d, aut := e.ultimaAuditoria(); !strings.Contains(d, `"`+accion+`"`) || !aut {
		e.t.Errorf("auditoría = %s (autorizada %v); quiero %s con PIN", d, aut, accion)
	}
}

func (e *entorno) sql(q string, args ...any) {
	e.t.Helper()
	ctx, cancelar := context.WithTimeout(e.t.Context(), 2*time.Second)
	defer cancelar()
	if err := e.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(ctx, q, args...)
		return err
	}); err != nil {
		e.t.Fatalf("escritura de la prueba (¿la consulta a MP corre dentro de una transacción?): %v", err)
	}
}

func valor(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func codigo(err error) string {
	var d *dominio.Error
	if errors.As(err, &d) {
		return d.Codigo
	}
	return fmt.Sprint(err)
}

func TestConectarMP_RF07_RN21(t *testing.T) {
	e := nuevo(t)
	c := e.cuenta("MP Mostrador")
	e.mp.alVerificar = func() { e.sql(`UPDATE cuenta_cobro SET updated_at = updated_at WHERE id = ?`, c.ID) }
	r, err := e.svc.ConectarMP(e.ctx, c.ID, token, pin)
	if err != nil {
		t.Fatal(err)
	}
	got := r.Cuenta
	if got.ID != c.ID || got.Tipo != dominio.TipoCuentaMP || valor(got.MPUserID) != "100001" || got.Nombre != c.Nombre ||
		valor(got.Alias) != "almacen.mp" || !got.CreatedAt.Equal(c.CreatedAt) || !got.AdmiteTransferencia {
		t.Errorf("cuenta = %+v", got)
	}
	if e.mp.ultimoToken != token {
		t.Error("no verificó el token ingresado")
	}
	if !slices.Contains(r.Avisos, servicio.AvisoSinCaja) || slices.Contains(r.Avisos, servicio.AvisoCuitDistinto) {
		t.Errorf("avisos = %v", r.Avisos)
	}
	e.auditado("mp_conectada")
}

// RF-07 RN-16 (T-NUE-85): la clave de otro CUIT se rechaza sin guardar; verificar una ya guardada solo avisa.
func TestConectarMP_CuitDistintoSeRechaza_RF07(t *testing.T) {
	e := nuevo(t)
	id := e.cuenta("A").ID
	e.mp.usuario.CUIT = "27123456780"
	_, err := e.svc.ConectarMP(e.ctx, id, token, pin)
	var de *dominio.Error
	if !errors.As(err, &de) || de.Codigo != "cuit_distinto" || de.Mensaje != "Esa clave es de otro CUIT (27-12345678-0)." {
		t.Fatalf("err = %v", err)
	}
	if _, err := e.svc.VerificarMP(e.ctx, id); !errors.Is(err, dominio.ErrCuentaSinMP) {
		t.Errorf("quedó conectada: %v", err)
	}
	e.mp.usuario.CUIT = cuit1
	if _, err := e.svc.ConectarMP(e.ctx, id, token, pin); err != nil {
		t.Fatal(err)
	}
	e.mp.usuario.CUIT = "27123456780"
	r, err := e.svc.VerificarMP(e.ctx, id)
	if err != nil || !slices.Contains(r.Avisos, servicio.AvisoCuitDistinto) {
		t.Errorf("verificar = %+v, %v", r, err)
	}
}

func TestConectarMP_FallasNoCambianNada_RN21(t *testing.T) {
	casos := []struct {
		nombre string
		token  registro.Secreto
		pin    registro.Secreto
		errMP  error
		quiero string
	}{
		{"sin PIN", token, "", nil, dominio.CodigoPINRequerido},
		{"PIN malo", token, "0000", nil, dominio.CodigoPINIncorrecto},
		{"token vacío", "  ", pin, nil, dominio.CodigoDatosInvalidos},
		{"token rechazado", token, pin, dominio.ErrMPTokenRechazado, "mp_token_rechazado"},
		{"sin conexión", token, pin, dominio.ErrMPSinConexion, dominio.CodigoNoDisponible},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevo(t)
			cta := e.cuenta("A")
			antes := e.foto(cta.ID)
			e.mp.err = c.errMP
			_, err := e.svc.ConectarMP(e.ctx, cta.ID, c.token, c.pin)
			if codigo(err) != c.quiero {
				t.Errorf("error = %v; quiero %s", err, c.quiero)
			}
			if despues := e.foto(cta.ID); despues != antes {
				t.Errorf("cambió: %s -> %s", antes, despues)
			}
		})
	}
}

func TestConectarMP_CuentaInexistenteOInactiva(t *testing.T) {
	e := nuevo(t)
	if _, err := e.svc.ConectarMP(e.ctx, 999, token, pin); !errors.Is(err, dominio.ErrCuentaNoExiste) {
		t.Errorf("inexistente = %v", err)
	}
	c := e.cuenta("A")
	if _, err := e.svc.BajaCuenta(e.ctx, c.ID, pin); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.ConectarMP(e.ctx, c.ID, token, pin); !errors.Is(err, dominio.ErrCuentaInactiva) {
		t.Errorf("inactiva = %v", err)
	}
}

func TestConectarMP_Repetida_RN16(t *testing.T) {
	e := nuevo(t)
	a := e.conectada("A")
	b := e.cuenta("B")
	antes := e.foto(b.ID)
	if _, err := e.svc.ConectarMP(e.ctx, b.ID, token2, pin); !errors.Is(err, dominio.ErrCuentaMPRepetida) {
		t.Errorf("repetida = %v", err)
	}
	if e.foto(b.ID) != antes {
		t.Error("la cuenta repetida cambió")
	}
	// Con la primera dada de baja se puede; después no se puede reactivar.
	if _, err := e.svc.BajaCuenta(e.ctx, a.ID, pin); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.ConectarMP(e.ctx, b.ID, token2, pin); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.ReactivarCuenta(e.ctx, a.ID, pin); !errors.Is(err, dominio.ErrCuentaMPRepetida) {
		t.Errorf("reactivar = %v; quiero ErrCuentaMPRepetida", err)
	}
}

func TestConectarMP_RevalidaEnLaTransaccion_RN16(t *testing.T) {
	casos := []struct {
		nombre string
		cambio func(e *entorno, id, otra int64)
		quiero error
	}{
		{"la dieron de baja", func(e *entorno, id, _ int64) {
			e.sql(`UPDATE cuenta_cobro SET activo = 0, deleted_at = updated_at WHERE id = ?`, id)
		}, dominio.ErrCuentaInactiva},
		{"otra tomó el usuario", func(e *entorno, _, otra int64) {
			e.sql(`UPDATE cuenta_cobro SET tipo = 'MP', mp_user_id = '100001', token_cifrado = 'v1:x' WHERE id = ?`, otra)
		}, dominio.ErrCuentaMPRepetida},
		{"entró un cobro con otro usuario", func(e *entorno, id, _ int64) {
			e.sql(`UPDATE cuenta_cobro SET mp_user_id = '555' WHERE id = ?`, id)
			e.repo.conCobros = true
		}, dominio.ErrCuentaMPConCobros},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevo(t)
			cta, otra := e.cuenta("A"), e.cuenta("B")
			var despuesDelCambio string
			e.pin.antes = func() { c.cambio(e, cta.ID, otra.ID); despuesDelCambio = e.foto(cta.ID) }
			if _, err := e.svc.ConectarMP(e.ctx, cta.ID, token, pin); !errors.Is(err, c.quiero) {
				t.Errorf("error = %v; quiero %v", err, c.quiero)
			}
			if got := e.foto(cta.ID); got != despuesDelCambio {
				t.Errorf("cambió: %s -> %s", despuesDelCambio, got)
			}
		})
	}
}

func TestReemplazarToken_RN16_RN21(t *testing.T) {
	e := nuevo(t)
	c := e.conectada("A")
	if _, err := e.svc.ElegirCajaMP(e.ctx, c.ID, "S1", "CAJA1", pin); err != nil {
		t.Fatal(err)
	}
	r, err := e.svc.ConectarMP(e.ctx, c.ID, token2, pin)
	if err != nil || valor(r.Cuenta.MPExternalPosID) != "CAJA1" || valor(r.Cuenta.MPStoreID) != "S1" {
		t.Fatalf("mismo usuario conserva caja: %+v, %v", r.Cuenta, err)
	}
	e.auditado("mp_token_reemplazado")
	if _, err := e.svc.VerificarMP(e.ctx, c.ID); err != nil || e.mp.ultimoToken != token2 {
		t.Errorf("no quedó el token nuevo: %v", err)
	}

	e.mp.usuario.ID = "200002"
	e.repo.conCobros = true
	antes := e.foto(c.ID)
	if _, err := e.svc.ConectarMP(e.ctx, c.ID, token, pin); !errors.Is(err, dominio.ErrCuentaMPConCobros) {
		t.Errorf("otro usuario con cobros = %v", err)
	}
	if e.foto(c.ID) != antes {
		t.Error("cambió con otro usuario y cobros")
	}
	e.repo.conCobros = false
	r, err = e.svc.ConectarMP(e.ctx, c.ID, token, pin)
	if err != nil || valor(r.Cuenta.MPUserID) != "200002" || r.Cuenta.MPStoreID != nil || r.Cuenta.MPExternalPosID != nil {
		t.Errorf("otro usuario limpia sucursal y caja: %+v, %v", r.Cuenta, err)
	}
}

func TestQuitarMP_RN21_RF46(t *testing.T) {
	e := nuevo(t)
	c := e.conectada("A")
	antes := e.foto(c.ID)
	for _, malo := range []registro.Secreto{"", "0000"} {
		if _, err := e.svc.QuitarMP(e.ctx, c.ID, malo); err == nil || e.foto(c.ID) != antes {
			t.Errorf("quitar sin PIN válido: %v", err)
		}
	}
	q, err := e.svc.QuitarMP(e.ctx, c.ID, pin)
	if err != nil {
		t.Fatal(err)
	}
	if q.ID != c.ID || q.Tipo != dominio.TipoCuentaManual || valor(q.MPUserID) != "100001" || q.MPStoreID != nil || q.MPExternalPosID != nil {
		t.Errorf("cuenta = %+v", q)
	}
	if !strings.Contains(e.foto(c.ID), "|100001|-|-|-|") {
		t.Errorf("fila = %s", e.foto(c.ID))
	}
	e.auditado("mp_quitada")
	if _, err := e.svc.VerificarMP(e.ctx, c.ID); !errors.Is(err, dominio.ErrCuentaSinMP) {
		t.Errorf("verificar quitada = %v", err)
	}
	if _, err := e.svc.QuitarMP(e.ctx, c.ID, pin); !errors.Is(err, dominio.ErrCuentaSinMP) {
		t.Errorf("quitar dos veces = %v", err)
	}
}

func TestBajaConservaToken_RF46(t *testing.T) {
	e := nuevo(t)
	c := e.conectada("A")
	if _, err := e.svc.BajaCuenta(e.ctx, c.ID, pin); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.ReactivarCuenta(e.ctx, c.ID, pin); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.VerificarMP(e.ctx, c.ID); err != nil || e.mp.ultimoToken != token {
		t.Errorf("no conservó el token: %v", err)
	}
}

// RF-77: la edición común (venga como MANUAL o como MP) no toca tipo, mp_* ni token.
func TestEdicionComunConservaMP_RF77(t *testing.T) {
	for _, tipo := range []dominio.TipoCuenta{dominio.TipoCuentaManual, dominio.TipoCuentaMP} {
		t.Run(string(tipo), func(t *testing.T) {
			e := nuevo(t)
			c := e.conectada("A")
			if _, err := e.svc.ElegirCajaMP(e.ctx, c.ID, "S1", "CAJA1", pin); err != nil {
				t.Fatal(err)
			}
			e.mp.err = dominio.ErrMPSinConexion
			llamadas := e.mp.llamadas

			d := datos("A")
			d.Tipo = tipo
			antes := e.foto(c.ID)
			if _, err := e.svc.ModificarCuenta(e.ctx, c.ID, d, ""); err != nil || e.foto(c.ID) != antes {
				t.Errorf("sin cambios no pide PIN ni audita: %v", err)
			}
			d.Nombre = "Otro nombre"
			m, err := e.svc.ModificarCuenta(e.ctx, c.ID, d, pin)
			if err != nil {
				t.Fatal(err)
			}
			if m.Nombre != "Otro nombre" || m.Tipo != dominio.TipoCuentaMP || valor(m.MPUserID) != "100001" ||
				valor(m.MPStoreID) != "S1" || valor(m.MPExternalPosID) != "CAJA1" {
				t.Errorf("cuenta = %+v", m)
			}
			if e.mp.llamadas != llamadas {
				t.Error("la edición común consultó a Mercado Pago")
			}
			e.mp.err = nil
			if _, err := e.svc.VerificarMP(e.ctx, c.ID); err != nil || e.mp.ultimoToken != token {
				t.Errorf("se perdió el token: %v", err)
			}
		})
	}
}

func TestEdicionComunNoFijaMP_RF07(t *testing.T) {
	e := nuevo(t)
	otro := "999"
	conectada := e.conectada("A")
	d := datos("A")
	d.MPUserID = &otro
	if _, err := e.svc.ModificarCuenta(e.ctx, conectada.ID, d, pin); codigo(err) != dominio.CodigoDatosInvalidos {
		t.Errorf("mp_user_id por edición = %v", err)
	}
	manual := e.cuenta("B")
	d = datos("B")
	d.Tipo = dominio.TipoCuentaMP
	if _, err := e.svc.ModificarCuenta(e.ctx, manual.ID, d, pin); codigo(err) != dominio.CodigoDatosInvalidos {
		t.Errorf("tipo MP en cuenta manual = %v", err)
	}
	// Tras quitar, la edición conserva mp_user_id: sostiene el control de RN-16.
	if _, err := e.svc.QuitarMP(e.ctx, conectada.ID, pin); err != nil {
		t.Fatal(err)
	}
	m, err := e.svc.ModificarCuenta(e.ctx, conectada.ID, datos("Renombrada"), pin)
	if err != nil || m.Tipo != dominio.TipoCuentaManual || valor(m.MPUserID) != "100001" {
		t.Errorf("= %+v, %v", m, err)
	}
}

func TestVerificarYListarSinPIN_RF07(t *testing.T) {
	e := nuevo(t)
	c := e.conectada("A")
	antes := e.foto(c.ID)
	if _, err := e.svc.VerificarMP(e.ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	s, err := e.svc.SucursalesMP(e.ctx, c.ID)
	if err != nil || len(s) != 2 {
		t.Errorf("sucursales = %v, %v", s, err)
	}
	cajas, err := e.svc.CajasMP(e.ctx, c.ID)
	if err != nil || slices.ContainsFunc(cajas, func(x dominio.CajaMP) bool { return x.ExternalID == "AJENA" }) || len(cajas) != 2 {
		t.Errorf("cajas = %v, %v; sin las de otro usuario", cajas, err)
	}
	e.mp.err = dominio.ErrMPSinConexion
	if _, err := e.svc.VerificarMP(e.ctx, c.ID); !errors.Is(err, dominio.ErrMPSinConexion) {
		t.Errorf("sin conexión = %v", err)
	}
	if e.foto(c.ID) != antes {
		t.Error("verificar o listar cambió la cuenta")
	}
}

func TestElegirCajaMP_RF07(t *testing.T) {
	casos := []struct {
		nombre, sucursal, caja string
		aviso                  string
		err                    error
	}{
		{"caja pdv", "S1", "CAJA1", "", nil},
		{"modo distinto de pdv avisa", "S2", "CAJA2", servicio.AvisoCajaSinPDV, nil},
		{"solo sucursal avisa sin caja", "S1", "", servicio.AvisoSinCaja, nil},
		{"ninguna", "", "", servicio.AvisoSinCaja, nil},
		{"caja de otra sucursal", "S1", "CAJA2", "", dominio.ErrCajaMPNoValida},
		{"caja de otro usuario", "S1", "AJENA", "", dominio.ErrCajaMPNoValida},
		{"caja inexistente", "S1", "NADA", "", dominio.ErrCajaMPNoValida},
		{"sucursal inexistente", "S9", "", "", dominio.ErrCajaMPNoValida},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevo(t)
			cta := e.conectada("A")
			antes, llamadas := e.foto(cta.ID), e.mp.llamadas
			r, err := e.svc.ElegirCajaMP(e.ctx, cta.ID, c.sucursal, c.caja, pin)
			if !errors.Is(err, c.err) {
				t.Fatalf("error = %v; quiero %v", err, c.err)
			}
			if c.sucursal != "" && (e.mp.llamadas == llamadas || e.mp.ultimoToken != token) {
				t.Error("no reconsultó con el token guardado")
			}
			if c.err != nil {
				if e.foto(cta.ID) != antes {
					t.Error("cambió la cuenta")
				}
				return
			}
			if valor(r.Cuenta.MPStoreID) != c.sucursal || valor(r.Cuenta.MPExternalPosID) != c.caja {
				t.Errorf("cuenta = %+v", r.Cuenta)
			}
			if c.aviso == "" && len(r.Avisos) != 0 || c.aviso != "" && !slices.Contains(r.Avisos, c.aviso) {
				t.Errorf("avisos = %v; quiero %q", r.Avisos, c.aviso)
			}
			if c.sucursal != "" {
				e.auditado("mp_caja_elegida")
			}
		})
	}
}

func TestElegirCajaMP_PINYRevalidacion_RN21(t *testing.T) {
	e := nuevo(t)
	c := e.conectada("A")
	antes := e.foto(c.ID)
	if _, err := e.svc.ElegirCajaMP(e.ctx, c.ID, "S1", "CAJA1", "0000"); codigo(err) != dominio.CodigoPINIncorrecto || e.foto(c.ID) != antes {
		t.Errorf("PIN malo = %v", err)
	}
	e.pin.antes = func() {
		e.sql(`UPDATE cuenta_cobro SET tipo = 'MANUAL', token_cifrado = NULL WHERE id = ?`, c.ID)
	}
	if _, err := e.svc.ElegirCajaMP(e.ctx, c.ID, "S1", "CAJA1", pin); !errors.Is(err, dominio.ErrCuentaSinMP) {
		t.Errorf("quitada en el medio = %v", err)
	}
}

func TestTokenNuncaSale_RNF04(t *testing.T) {
	e := nuevo(t)
	c := e.cuenta("A")
	var salida strings.Builder
	anotar := func(v ...any) { fmt.Fprintf(&salida, "%+v\n", v) }

	for _, falla := range []error{dominio.ErrMPTokenRechazado, dominio.ErrMPSinConexion, nil} {
		e.mp.err = falla
		anotar(e.svc.ConectarMP(e.ctx, c.ID, token, "0000"))
		anotar(e.svc.ConectarMP(e.ctx, c.ID, token, pin))
	}
	anotar(e.svc.VerificarMP(e.ctx, c.ID))
	anotar(e.svc.ElegirCajaMP(e.ctx, c.ID, "S1", "CAJA1", pin))
	anotar(e.svc.ConectarMP(e.ctx, c.ID, token2, pin))
	anotar(e.svc.ConectarMP(e.ctx, e.cuenta("B").ID, token, pin))
	anotar(e.svc.QuitarMP(e.ctx, c.ID, pin))

	filas, err := e.base.Lector().QueryContext(e.ctx, `SELECT detalle_json FROM log_auditoria`)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	for filas.Next() {
		var d string
		if err := filas.Scan(&d); err != nil {
			t.Fatal(err)
		}
		salida.WriteString(d)
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(salida.String()+e.logs.String(), "centinela") {
		t.Error("el token aparece en resultados, errores, logs o auditoría")
	}
}

// RF-07, RF-53, RNF-04, RNF-13 @PC-2: ListarTerminalesMP lee el token fuera de
// transacción, no exige PIN, rechaza cuentas sin MP y nunca expone el token.
func TestListarTerminalesMP_RF07_RF53(t *testing.T) {
	e := nuevo(t)
	manual := e.cuenta("Manual")
	if _, err := e.svc.ListarTerminalesMP(e.ctx, manual.ID); !errors.Is(err, dominio.ErrCuentaSinMP) {
		t.Fatalf("cuenta manual = %v; quiero ErrCuentaSinMP", err)
	}

	c := e.conectada("MP Point")
	var escrituraFueraTx bool
	e.mp.alListarTerminales = func() {
		e.sql(`UPDATE cuenta_cobro SET updated_at = updated_at WHERE id = ?`, c.ID)
		escrituraFueraTx = true
	}
	lista, err := e.svc.ListarTerminalesMP(e.ctx, c.ID)
	if err != nil {
		t.Fatalf("ListarTerminalesMP: %v", err)
	}
	if !escrituraFueraTx {
		t.Error("no ejecutó ListarTerminales")
	}
	if len(lista) != 2 || lista[0].ID != "TERM-1" || lista[0].Modo != "PDV" {
		t.Errorf("terminales = %+v; quiero TERM-1 (PDV) y TERM-2", lista)
	}
	if e.mp.ultimoToken != token {
		t.Errorf("no usó el token guardado")
	}
	if strings.Contains(e.logs.String(), "centinela") {
		t.Error("el token apareció en los logs")
	}
}

// RF-07, RF-53, RN-21 @PC-2: GuardarTerminalMP exige PIN del Dueño, guarda
// terminal_id, audita CONFIGURACION_CAMBIADA y la edición común lo conserva.
func TestGuardarTerminalMP_YConservaEnEdicion_RF07_RN21(t *testing.T) {
	e := nuevo(t)
	c := e.conectada("MP Point")

	// Sin PIN o PIN inválido no cambia terminal_id ni audita.
	for _, malo := range []struct {
		pin    registro.Secreto
		codigo string
	}{
		{"", dominio.CodigoPINRequerido},
		{"0000", dominio.CodigoPINIncorrecto},
	} {
		if _, err := e.svc.GuardarTerminalMP(e.ctx, c.ID, "TERM-1", malo.pin); codigo(err) != malo.codigo {
			t.Fatalf("PIN %q: err = %v; quiero %s", malo.pin, err, malo.codigo)
		}
		got, _, err := e.svc.ObtenerCuenta(e.ctx, nil, c.ID)
		if err != nil || got.TerminalID != nil {
			t.Fatalf("terminal_id cambió tras PIN inválido: %+v, %v", got.TerminalID, err)
		}
	}

	guardada, err := e.svc.GuardarTerminalMP(e.ctx, c.ID, "TERM-1", pin)
	if err != nil {
		t.Fatalf("GuardarTerminalMP: %v", err)
	}
	if valor(guardada.TerminalID) != "TERM-1" {
		t.Fatalf("terminal_id = %q; quiero TERM-1", valor(guardada.TerminalID))
	}
	detalle, autorizada := e.ultimaAuditoria()
	if !autorizada || !strings.Contains(detalle, "TERM-1") {
		t.Errorf("auditoría = %s (autorizada %v); quiero CONFIGURACION_CAMBIADA con PIN y TERM-1", detalle, autorizada)
	}

	// Editar otros datos de la cuenta MP (venga como MANUAL o MP y con TerminalID nil) conserva terminal_id.
	for _, tipo := range []dominio.TipoCuenta{dominio.TipoCuentaManual, dominio.TipoCuentaMP} {
		d := datos("MP Point Editada " + string(tipo))
		d.Tipo = tipo
		d.AdmiteTarjeta = true
		d.TerminalID = nil
		editada, err := e.svc.ModificarCuenta(e.ctx, c.ID, d, pin)
		if err != nil {
			t.Fatalf("ModificarCuenta(%s): %v", tipo, err)
		}
		if valor(editada.TerminalID) != "TERM-1" {
			t.Errorf("ModificarCuenta(%s) borró terminal_id: %q", tipo, valor(editada.TerminalID))
		}
	}

	// Permite limpiar terminal_id con cadena vacía (con PIN).
	limpia, err := e.svc.GuardarTerminalMP(e.ctx, c.ID, "", pin)
	if err != nil {
		t.Fatalf("limpiar terminal_id: %v", err)
	}
	if limpia.TerminalID != nil {
		t.Errorf("esperaba terminal_id nil al limpiar, got %q", *limpia.TerminalID)
	}
}

// H12 (d), RF-07, ADR 0031: al conectar o verificar bien una cuenta se avisa para que el poller
// de caja retome; si falla, no se avisa.
func TestAlReconectarMP_Avisa_H12d(t *testing.T) {
	e := nuevo(t)
	c := e.cuenta("MP Mostrador")
	var avisadas []int64
	e.svc.ConAlReconectarMP(func(id int64) { avisadas = append(avisadas, id) })
	e.mp.err = dominio.ErrMPTokenRechazado
	if _, err := e.svc.ConectarMP(e.ctx, c.ID, token, pin); err == nil {
		t.Fatal("conectó con el token rechazado")
	}
	if len(avisadas) != 0 {
		t.Fatalf("avisó %v con la conexión fallida", avisadas)
	}
	e.mp.err = nil
	if _, err := e.svc.ConectarMP(e.ctx, c.ID, token, pin); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.VerificarMP(e.ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if len(avisadas) != 2 || avisadas[0] != c.ID || avisadas[1] != c.ID {
		t.Fatalf("avisadas = %v; quiero la cuenta %d dos veces", avisadas, c.ID)
	}
}

func (p *pinDoble) DuenoVerificado(context.Context) bool { return false }
