// RN-21 (cambio de configuración: PIN del Dueño y LOG_AUDITORIA) y RNF-04
// (la clave cifrada, nunca en la auditoría): carga, reemplazo y borrado de
// la clave del LLM y estado (plan T-PC1-07, "Reglas de diseño": validar →
// RequierePIN → transacción con almacén + auditoría; borrar sin clave: OK sin
// auditoría). SQLite en t.TempDir(), reloj falso, autorizador falso y
// almacén real. T-PC1-07 (a).
package servicio_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/compras_ia/adaptadores/falso"
	"pos/backend/internal/compras_ia/adaptadores/sqlite"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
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
	centinela = registro.Secreto("CLAVE-CENTINELA-T07")
	otraClave = registro.Secreto("OTRA-CLAVE-CENTINELA")
	pinBueno  = registro.Secreto("7391")
	pinMalo   = registro.Secreto("0000")
	proposito = "llm.clave_api"
)

var inicio = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

// cajaPC es «Caja PC» (0001_inicial.sql: la primera fila de dispositivo).
var cajaPC = sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}

// conCaja es el contexto de un pedido con sesión de «Caja PC». Desde
// T-PC1-08 (a) el dispositivo sale del contexto (no hay Deps.DispositivoID).
func conCaja(t *testing.T) context.Context {
	return sesion.ConDispositivo(t.Context(), cajaPC)
}

// autorizadorFalso simula usuarios.RequierePIN: PIN correcto → Dueño;
// otro → ErrPINIncorrecto; con err fijo, devuelve ese error.
type autorizadorFalso struct {
	mu          sync.Mutex
	dueno       int64
	err         error
	solicitudes []usuarios.Solicitud
}

func (a *autorizadorFalso) RequierePIN(_ context.Context, s usuarios.Solicitud) (usuarios.Autorizacion, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.solicitudes = append(a.solicitudes, s)
	if a.err != nil {
		return usuarios.Autorizacion{}, a.err
	}
	if s.PIN != pinBueno {
		return usuarios.Autorizacion{}, usuarios.ErrPINIncorrecto
	}
	return usuarios.Autorizacion{AutorizadoPor: a.dueno}, nil
}

func (a *autorizadorFalso) pedidos() []usuarios.Solicitud {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]usuarios.Solicitud(nil), a.solicitudes...)
}

type entorno struct {
	t        *testing.T
	base     *db.Base
	reloj    *reloj.Falso
	cifrador *cifrado.Cifrador
	aut      *autorizadorFalso
	llm      *falso.LLM
	log      *bytes.Buffer
	svc      *servicio.Servicio
	dueno    int64
	caja     int64
}

func nuevoEntorno(t *testing.T) *entorno {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(inicio)
	aud := auditoria.NuevoServicio(r, b, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...)
	u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var caja int64
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
		t.Fatal(err)
	}
	if caja != cajaPC.ID {
		t.Fatalf("«Caja PC» tiene id %d; conCaja supone %d", caja, cajaPC.ID)
	}
	c, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	e := &entorno{t: t, base: b, reloj: r, cifrador: c, aut: &autorizadorFalso{dueno: u.ID},
		llm: falso.Nuevo(), log: &bytes.Buffer{}, dueno: u.ID, caja: caja}
	e.svc = servicio.Nuevo(servicio.Deps{
		Base:         b,
		Reloj:        r,
		Auditoria:    aud,
		Almacen:      sqlite.NuevoAlmacenClave(c),
		LLM:          e.llm,
		Autorizador:  e.aut,
		Config:       servicio.ConfigPorDefecto(),
		IAHabilitada: true,
		DuenoID:      u.ID,
		Logger:       slog.New(slog.NewTextHandler(e.log, &slog.HandlerOptions{Level: slog.LevelDebug})),
	})
	return e
}

// claveGuardada descifra la fila de secreto (ok = false si no hay).
func (e *entorno) claveGuardada() (string, bool) {
	e.t.Helper()
	var v string
	err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT valor_cifrado FROM secreto WHERE proposito = ?", proposito).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false
	}
	if err != nil {
		e.t.Fatal(err)
	}
	plano, err := e.cifrador.Descifrar(v, proposito)
	if err != nil {
		e.t.Fatalf("Descifrar la clave guardada: %v", err)
	}
	return string(plano), true
}

type filaAudit struct {
	usuario, dispositivo int64
	autorizado           sql.NullInt64
	detalle              string
}

// auditorias devuelve las filas CONFIGURACION_CAMBIADA en orden.
func (e *entorno) auditorias() []filaAudit {
	e.t.Helper()
	rows, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT usuario_id, dispositivo_id, autorizado_por, detalle_json
		FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA' ORDER BY id`)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var fs []filaAudit
	for rows.Next() {
		var f filaAudit
		if err := rows.Scan(&f.usuario, &f.dispositivo, &f.autorizado, &f.detalle); err != nil {
			e.t.Fatal(err)
		}
		fs = append(fs, f)
	}
	return fs
}

// todaLaAuditoria concatena todo log_auditoria (para buscar la clave).
func (e *entorno) todaLaAuditoria() string {
	e.t.Helper()
	var s sql.NullString
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT group_concat(accion || entidad || detalle_json, '|') FROM log_auditoria").Scan(&s); err != nil {
		e.t.Fatal(err)
	}
	return s.String
}

// revisarAudit exige una fila del Dueño en «Caja PC», autorizada por el
// Dueño, con el detalle exacto del plan.
func (e *entorno) revisarAudit(f filaAudit, operacion, origen string) {
	e.t.Helper()
	if f.usuario != e.dueno || f.dispositivo != e.caja || !f.autorizado.Valid || f.autorizado.Int64 != e.dueno {
		e.t.Errorf("auditoría usuario=%d dispositivo=%d autorizado_por=%v; quiero el Dueño %d en «Caja PC» %d autorizado por el Dueño",
			f.usuario, f.dispositivo, f.autorizado, e.dueno, e.caja)
	}
	var d map[string]any
	if err := json.Unmarshal([]byte(f.detalle), &d); err != nil {
		e.t.Fatalf("detalle_json = %q: %v", f.detalle, err)
	}
	quiero := map[string]any{"ajuste": "ia_clave", "operacion": operacion, "origen": origen}
	if !reflect.DeepEqual(d, quiero) {
		e.t.Errorf("detalle_json = %s; quiero %v", f.detalle, quiero)
	}
}

func (e *entorno) sinFuga() {
	e.t.Helper()
	for _, c := range []registro.Secreto{centinela, otraClave} {
		if strings.Contains(e.todaLaAuditoria(), string(c)) {
			e.t.Error("la clave aparece en log_auditoria")
		}
		if strings.Contains(e.log.String(), string(c)) {
			e.t.Error("la clave aparece en el registro (slog)")
		}
	}
}

// RN-21 RNF-04: cargar pide el PIN para CONFIGURACION_CAMBIADA y audita
// "cargada"; volver a cargar audita "reemplazada". La clave queda cifrada.
func TestGuardarClave_PINYAuditoria(t *testing.T) {
	e := nuevoEntorno(t)
	if err := e.svc.GuardarClave(conCaja(t), pinBueno, centinela, servicio.OrigenAPI); err != nil {
		t.Fatalf("GuardarClave = %v", err)
	}
	ps := e.aut.pedidos()
	if len(ps) != 1 {
		t.Fatalf("RequierePIN se llamó %d veces; quiero 1", len(ps))
	}
	if ps[0].Accion != auditoria.AccionConfiguracionCambiada || ps[0].PIN != pinBueno ||
		ps[0].OperadorID != e.dueno || ps[0].DispositivoID != e.caja {
		t.Errorf("solicitud de PIN = %+v; quiero CONFIGURACION_CAMBIADA del Dueño en «Caja PC» con el PIN", ps[0])
	}
	if got, ok := e.claveGuardada(); !ok || got != string(centinela) {
		t.Fatalf("clave guardada = %v; quiero la cargada", ok)
	}
	fs := e.auditorias()
	if len(fs) != 1 {
		t.Fatalf("filas CONFIGURACION_CAMBIADA = %d; quiero 1", len(fs))
	}
	e.revisarAudit(fs[0], "cargada", "api")

	e.reloj.Avanzar(time.Hour)
	if err := e.svc.GuardarClave(conCaja(t), pinBueno, otraClave, servicio.OrigenTerminal); err != nil {
		t.Fatalf("GuardarClave (reemplazo) = %v", err)
	}
	if got, _ := e.claveGuardada(); got != string(otraClave) {
		t.Error("no quedó la clave nueva")
	}
	fs = e.auditorias()
	if len(fs) != 2 {
		t.Fatalf("filas CONFIGURACION_CAMBIADA = %d; quiero 2", len(fs))
	}
	e.revisarAudit(fs[1], "reemplazada", "terminal")
	if len(e.llm.Llamadas()) != 0 {
		t.Error("cargar la clave llamó al LLM (RNF-06: solo a pedido)")
	}
	e.sinFuga()
}

// RN-21: PIN incorrecto (o con formato inválido) → no guarda ni audita la
// configuración.
func TestGuardarClave_PINIncorrecto_NoGuarda(t *testing.T) {
	for _, c := range []struct {
		nombre string
		err    error
	}{
		{"incorrecto", usuarios.ErrPINIncorrecto},
		{"formato", usuarios.ErrFormatoPIN},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			e.aut.err = c.err
			err := e.svc.GuardarClave(conCaja(t), pinMalo, centinela, servicio.OrigenAPI)
			if !errors.Is(err, c.err) {
				t.Fatalf("GuardarClave = %v; quiero %v", err, c.err)
			}
			if _, ok := e.claveGuardada(); ok {
				t.Error("guardó la clave con el PIN rechazado")
			}
			if n := len(e.auditorias()); n != 0 {
				t.Errorf("hay %d filas CONFIGURACION_CAMBIADA; quiero 0", n)
			}
			if strings.Contains(err.Error(), string(centinela)) {
				t.Error("el error lleva la clave")
			}
			e.sinFuga()
		})
	}

	t.Run("reemplazo con PIN incorrecto conserva la anterior", func(t *testing.T) {
		e := nuevoEntorno(t)
		if err := e.svc.GuardarClave(conCaja(t), pinBueno, centinela, servicio.OrigenAPI); err != nil {
			t.Fatal(err)
		}
		if err := e.svc.GuardarClave(conCaja(t), pinMalo, otraClave, servicio.OrigenAPI); !errors.Is(err, usuarios.ErrPINIncorrecto) {
			t.Fatalf("GuardarClave = %v; quiero ErrPINIncorrecto", err)
		}
		if got, _ := e.claveGuardada(); got != string(centinela) {
			t.Error("cambió la clave con un PIN incorrecto")
		}
		if n := len(e.auditorias()); n != 1 {
			t.Errorf("filas CONFIGURACION_CAMBIADA = %d; quiero 1", n)
		}
	})
}

// RN-21: sin Dueño (o sin PIN configurado) no se guarda nada.
func TestGuardarClave_SinDueno(t *testing.T) {
	for _, c := range []error{usuarios.ErrSinDueno, usuarios.ErrPINSinConfigurar} {
		t.Run(c.Error(), func(t *testing.T) {
			e := nuevoEntorno(t)
			e.aut.err = c
			if err := e.svc.GuardarClave(conCaja(t), pinBueno, centinela, servicio.OrigenAPI); !errors.Is(err, c) {
				t.Fatalf("GuardarClave = %v; quiero %v", err, c)
			}
			if _, ok := e.claveGuardada(); ok {
				t.Error("guardó la clave sin Dueño")
			}
			if n := len(e.auditorias()); n != 0 {
				t.Errorf("hay %d filas CONFIGURACION_CAMBIADA; quiero 0", n)
			}
		})
	}
}

// RNF-04: una clave inválida se rechaza antes de pedir el PIN (no cuenta
// como PIN rechazado) y el error no la repite.
func TestGuardarClave_Invalida_NoPidePIN(t *testing.T) {
	for _, mala := range []registro.Secreto{"", centinela + " ", "CLAVE\tCENTINELA", registro.Secreto(strings.Repeat("k", 257))} {
		e := nuevoEntorno(t)
		err := e.svc.GuardarClave(conCaja(t), pinBueno, mala, servicio.OrigenAPI)
		if !errors.Is(err, dominio.ErrClaveInvalida) {
			t.Errorf("GuardarClave(inválida) = %v; quiero ErrClaveInvalida", err)
		}
		if n := len(e.aut.pedidos()); n != 0 {
			t.Errorf("pidió el PIN %d veces con una clave inválida", n)
		}
		if _, ok := e.claveGuardada(); ok {
			t.Error("guardó una clave inválida")
		}
		if err != nil && strings.Contains(err.Error(), "CENTINELA") {
			t.Errorf("el error lleva la clave: %q", err)
		}
		e.sinFuga()
	}
}

// RN-21, decisión 15: borrar con clave pide PIN y audita "borrada"; sin
// clave termina bien y no audita; con PIN incorrecto no borra.
func TestBorrarClave(t *testing.T) {
	t.Run("con clave", func(t *testing.T) {
		e := nuevoEntorno(t)
		if err := e.svc.GuardarClave(conCaja(t), pinBueno, centinela, servicio.OrigenAPI); err != nil {
			t.Fatal(err)
		}
		if err := e.svc.BorrarClave(conCaja(t), pinMalo, servicio.OrigenAPI); !errors.Is(err, usuarios.ErrPINIncorrecto) {
			t.Fatalf("BorrarClave con PIN incorrecto = %v; quiero ErrPINIncorrecto", err)
		}
		if _, ok := e.claveGuardada(); !ok {
			t.Fatal("borró la clave con un PIN incorrecto")
		}
		if err := e.svc.BorrarClave(conCaja(t), pinBueno, servicio.OrigenTerminal); err != nil {
			t.Fatalf("BorrarClave = %v", err)
		}
		if _, ok := e.claveGuardada(); ok {
			t.Error("la clave sigue guardada")
		}
		ps := e.aut.pedidos()
		if len(ps) == 0 || ps[len(ps)-1].Accion != auditoria.AccionConfiguracionCambiada {
			t.Errorf("solicitudes de PIN = %+v; quiero CONFIGURACION_CAMBIADA", ps)
		}
		fs := e.auditorias()
		if len(fs) != 2 {
			t.Fatalf("filas CONFIGURACION_CAMBIADA = %d; quiero 2 (cargada y borrada)", len(fs))
		}
		e.revisarAudit(fs[1], "borrada", "terminal")
		e.sinFuga()
	})

	t.Run("sin clave", func(t *testing.T) {
		e := nuevoEntorno(t)
		if err := e.svc.BorrarClave(conCaja(t), pinBueno, servicio.OrigenAPI); err != nil {
			t.Fatalf("BorrarClave sin clave = %v; quiero nil", err)
		}
		if n := len(e.auditorias()); n != 0 {
			t.Errorf("filas CONFIGURACION_CAMBIADA = %d; quiero 0", n)
		}
	})
}

// RNF-04: el estado dice si la clave está configurada, falta o está dañada
// (nunca la muestra), con el flag y la configuración.
func TestEstado(t *testing.T) {
	e := nuevoEntorno(t)
	ver := func(quiero string) {
		t.Helper()
		est, err := e.svc.Estado(conCaja(t))
		if err != nil {
			t.Fatalf("Estado = %v", err)
		}
		if est.Clave != quiero || !est.Habilitada || est.Modelo != "gemini-3.5-flash-lite" || est.Lote != 50 {
			t.Errorf("Estado = %+v; quiero clave %q, habilitada, modelo y lote por defecto", est, quiero)
		}
	}
	ver("falta")
	if err := e.svc.GuardarClave(conCaja(t), pinBueno, centinela, servicio.OrigenAPI); err != nil {
		t.Fatal(err)
	}
	ver("configurada")

	// Dañada: la fila está cifrada con otro propósito.
	v, err := e.cifrador.Cifrar([]byte(centinela), "otro.proposito")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE secreto SET valor_cifrado = ? WHERE proposito = ?", v, proposito); err != nil {
		t.Fatal(err)
	}
	ver("danada")

	if err := e.svc.BorrarClave(conCaja(t), pinBueno, servicio.OrigenAPI); err != nil {
		t.Fatalf("BorrarClave con la clave dañada = %v", err)
	}
	ver("falta")
	e.sinFuga()

	t.Run("flag apagado", func(t *testing.T) {
		b := nuevoEntorno(t)
		svc := servicio.Nuevo(servicio.Deps{
			Base: b.base, Reloj: b.reloj, Auditoria: auditoria.NuevoServicio(b.reloj, b.base, auditoria.AccionConfiguracionCambiada),
			Almacen: sqlite.NuevoAlmacenClave(b.cifrador), LLM: b.llm, Autorizador: b.aut,
			Config: servicio.ConfigPorDefecto(), IAHabilitada: false, DuenoID: b.dueno,
			Logger: slog.New(slog.NewTextHandler(b.log, nil)),
		})
		est, err := svc.Estado(conCaja(t))
		if err != nil || est.Habilitada {
			t.Errorf("Estado con el flag apagado = %+v, %v; quiero habilitada = false", est, err)
		}
	})
}
