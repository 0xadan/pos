// Usuario Dueño, PIN y verificación "requiere PIN" (RF-26 parte PC-1, RN-21
// mecanismo, RF-46, RNF-04, HU-03 mecanismo). Criterio Acepta 2 de T-PC1-04:
// un PIN incorrecto se rechaza y queda auditado. Contrato de RequierePIN del
// plan (1 a 7) y criterio de P3/P4 (ESTADO.md). T-PC1-04 (b), pruebas b10 a b27.
package usuarios_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

var inicio = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

type entorno struct {
	t         *testing.T
	ruta      string
	base      *db.Base
	reloj     *reloj.Falso
	clave     *cifrado.ClaveDatos
	hash      *usuarios.Hasheador
	aud       *auditoria.Servicio
	svc       *usuarios.Servicio
	caja      int64 // dispositivo «Caja PC» (sembrado por 0001_inicial.sql)
	pinPropio int
}

// nuevoEntorno abre una base temporal migrada y arma el servicio con
// Argon2id liviano, el catálogo de este paquete y el reloj falso.
func nuevoEntorno(t *testing.T) *entorno {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	e := &entorno{t: t, ruta: ruta, base: b, reloj: reloj.NuevoFalso(inicio), clave: cifrado.ClaveAleatoria()}
	e.hash = usuarios.NuevoHasheador(e.clave, liviano)
	e.aud = auditoria.NuevoServicio(e.reloj, b, usuarios.Acciones()...)
	e.svc = usuarios.NuevoServicio(b, e.reloj, e.hash, e.aud)
	if err := b.Lector().QueryRowContext(t.Context(),
		"SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&e.caja); err != nil {
		t.Fatal(err)
	}
	return e
}

// dueno crea el Dueño (AsegurarDueno) y devuelve su id.
func (e *entorno) dueno() int64 {
	e.t.Helper()
	u, _, err := e.svc.AsegurarDueno(e.t.Context())
	if err != nil {
		e.t.Fatalf("AsegurarDueno: %v", err)
	}
	return u.ID
}

// duenoConPIN crea el Dueño y le fija el PIN centinela.
func (e *entorno) duenoConPIN() int64 {
	e.t.Helper()
	id := e.dueno()
	if err := e.svc.FijarPINDueno(e.t.Context(), registro.Secreto(pinCentinela), e.caja); err != nil {
		e.t.Fatalf("FijarPINDueno: %v", err)
	}
	return id
}

// otroDispositivo agrega un dispositivo, para ver que la auditoría usa el de la solicitud.
func (e *entorno) otroDispositivo() int64 {
	e.t.Helper()
	f := db.Fecha(inicio)
	r, err := e.base.Escritor().ExecContext(e.t.Context(),
		`INSERT INTO dispositivo (nombre, tipo, created_at, updated_at) VALUES ('Visor de prueba', 'VISOR', ?, ?)`, f, f)
	if err != nil {
		e.t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	return id
}

// filaUsuario es una fila completa de usuario.
type filaUsuario struct {
	id                  int64
	nombre, rol         string
	pinHash             sql.NullString
	intentos            int64
	bloqueado           sql.NullString
	activo              int64
	creado, actualizado string
	borrado             sql.NullString
}

func (e *entorno) usuarios() []filaUsuario {
	e.t.Helper()
	rows, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT id, nombre, rol, pin_hash,
		intentos_fallidos, bloqueado_hasta, activo, created_at, updated_at, deleted_at
		FROM usuario ORDER BY id`)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var fs []filaUsuario
	for rows.Next() {
		var f filaUsuario
		if err := rows.Scan(&f.id, &f.nombre, &f.rol, &f.pinHash, &f.intentos, &f.bloqueado,
			&f.activo, &f.creado, &f.actualizado, &f.borrado); err != nil {
			e.t.Fatal(err)
		}
		fs = append(fs, f)
	}
	if err := rows.Err(); err != nil {
		e.t.Fatal(err)
	}
	return fs
}

func (e *entorno) pinHash(id int64) sql.NullString {
	e.t.Helper()
	var h sql.NullString
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT pin_hash FROM usuario WHERE id = ?", id).Scan(&h); err != nil {
		e.t.Fatal(err)
	}
	return h
}

// filaAuditoria es una fila de log_auditoria.
type filaAuditoria struct {
	id, usuario, dispositivo int64
	autorizadoPor, entidadID sql.NullInt64
	accion, entidad, detalle string
	fecha                    string
}

func (e *entorno) auditoria() []filaAuditoria {
	e.t.Helper()
	rows, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT id, usuario_id, autorizado_por,
		dispositivo_id, accion, entidad, entidad_id, detalle_json, fecha_hora FROM log_auditoria ORDER BY id`)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var fs []filaAuditoria
	for rows.Next() {
		var f filaAuditoria
		if err := rows.Scan(&f.id, &f.usuario, &f.autorizadoPor, &f.dispositivo, &f.accion,
			&f.entidad, &f.entidadID, &f.detalle, &f.fecha); err != nil {
			e.t.Fatal(err)
		}
		fs = append(fs, f)
	}
	if err := rows.Err(); err != nil {
		e.t.Fatal(err)
	}
	return fs
}

// solicitud arma una Solicitud de la acción de prueba hecha por el Dueño.
func solicitud(dueno, dispositivo int64, pin string) usuarios.Solicitud {
	return usuarios.Solicitud{Accion: accionDePrueba, OperadorID: dueno, DispositivoID: dispositivo, PIN: registro.Secreto(pin)}
}

// detalleComoMapa interpreta detalle_json.
func detalleComoMapa(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("detalle_json %q: %v", s, err)
	}
	return m
}

// partesPHC devuelve la sal y el hash (en base64) de un PHC.
func partesPHC(t *testing.T, phc string) (sal, hash string) {
	t.Helper()
	p := strings.Split(phc, "$")
	if len(p) != 6 {
		t.Fatalf("PHC con %d partes: %q", len(p), phc)
	}
	return p[4], p[5]
}

// sinSecretos exige que s no contenga el PIN, el pin_hash ni sus partes.
func sinSecretos(t *testing.T, donde, s, phc string, pines ...string) {
	t.Helper()
	sal, hash := partesPHC(t, phc)
	for _, aguja := range append([]string{phc, sal, hash, "$argon2id"}, pines...) {
		if aguja != "" && strings.Contains(s, aguja) {
			t.Errorf("%s contiene un secreto (%q):\n%s", donde, aguja, s)
		}
	}
}

// b10 — RF-26, hueco 4: el primer arranque crea el Dueño "Dueño", sin PIN,
// activo, con las fechas del reloj falso en UTC.
func TestAsegurarDueno_PrimerArranque(t *testing.T) {
	e := nuevoEntorno(t)
	ctx := t.Context()

	hay, err := e.svc.HayDueno(ctx)
	if err != nil || hay {
		t.Fatalf("HayDueno en una base nueva = %v, %v; quiero false, nil", hay, err)
	}

	u, creado, err := e.svc.AsegurarDueno(ctx)
	if err != nil {
		t.Fatalf("AsegurarDueno: %v", err)
	}
	if !creado {
		t.Error("creado = false en una base sin Dueño")
	}
	quiero := usuarios.Usuario{ID: u.ID, Nombre: "Dueño", Rol: "DUENO", TienePIN: false, Activo: true}
	if u != quiero || u.ID <= 0 {
		t.Errorf("Usuario = %+v; quiero %+v con ID > 0", u, quiero)
	}

	fs := e.usuarios()
	if len(fs) != 1 {
		t.Fatalf("hay %d usuarios; quiero 1", len(fs))
	}
	f := fs[0]
	fecha := db.Fecha(inicio)
	if f.id != u.ID || f.nombre != "Dueño" || f.rol != "DUENO" || f.pinHash.Valid || f.intentos != 0 ||
		f.bloqueado.Valid || f.activo != 1 || f.creado != fecha || f.actualizado != fecha || f.borrado.Valid {
		t.Errorf("fila = %+v; quiero Dueño/DUENO, pin_hash NULL, 0 intentos, activo, fechas %s, sin baja", f, fecha)
	}

	hay, err = e.svc.HayDueno(ctx)
	if err != nil || !hay {
		t.Errorf("HayDueno después de crearlo = %v, %v; quiero true, nil", hay, err)
	}
	d, err := e.svc.Dueno(ctx)
	if err != nil || d != u {
		t.Errorf("Dueno() = %+v, %v; quiero %+v", d, err, u)
	}
}

// b11 — RF-26: AsegurarDueno es idempotente.
func TestAsegurarDueno_Idempotente(t *testing.T) {
	e := nuevoEntorno(t)
	primero, _, err := e.svc.AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Hour)
	segundo, creado, err := e.svc.AsegurarDueno(t.Context())
	if err != nil {
		t.Fatalf("segunda llamada: %v", err)
	}
	if creado {
		t.Error("la segunda llamada dice creado = true")
	}
	if segundo != primero {
		t.Errorf("segunda llamada = %+v; quiero %+v", segundo, primero)
	}
	fs := e.usuarios()
	if len(fs) != 1 {
		t.Fatalf("hay %d usuarios; quiero 1", len(fs))
	}
	if fs[0].actualizado != db.Fecha(inicio) {
		t.Errorf("la segunda llamada tocó updated_at: %s", fs[0].actualizado)
	}
}

// b12 — RF-26 (sin índice único, Parada 1 punto 8): N llamadas simultáneas,
// desde dos instancias de la base sobre el mismo archivo, dejan un solo Dueño.
func TestAsegurarDueno_Concurrente(t *testing.T) {
	e := nuevoEntorno(t)
	otra, err := db.Abrir(t.Context(), e.ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = otra.Cerrar() })
	svcOtra := usuarios.NuevoServicio(otra, e.reloj, e.hash, auditoria.NuevoServicio(e.reloj, otra, usuarios.Acciones()...))

	const n = 8
	var wg sync.WaitGroup
	var mu sync.Mutex
	var errs []error
	ids := map[int64]bool{}
	creados := 0
	for i := range n {
		svc := e.svc
		if i%2 == 1 {
			svc = svcOtra
		}
		wg.Go(func() {
			u, c, err := svc.AsegurarDueno(t.Context())
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, err)
				return
			}
			ids[u.ID] = true
			if c {
				creados++
			}
		})
	}
	wg.Wait()
	for _, err := range errs {
		t.Errorf("AsegurarDueno concurrente: %v", err)
	}
	if len(ids) != 1 || creados != 1 {
		t.Errorf("ids devueltos %v y %d creados; quiero un solo id y un solo creado", ids, creados)
	}
	if fs := e.usuarios(); len(fs) != 1 {
		t.Errorf("hay %d usuarios; quiero 1", len(fs))
	}
}

// b13 — Diseño paso 4: con dos Dueños activos (no debería pasar) da error;
// un Dueño dado de baja no cuenta.
func TestAsegurarDueno_DosDuenos(t *testing.T) {
	insertar := func(e *entorno, deBaja bool) {
		f := db.Fecha(inicio)
		var baja any
		if deBaja {
			baja = f
		}
		if _, err := e.base.Escritor().ExecContext(e.t.Context(),
			`INSERT INTO usuario (nombre, rol, created_at, updated_at, deleted_at) VALUES ('Dueño', 'DUENO', ?, ?, ?)`,
			f, f, baja); err != nil {
			e.t.Fatal(err)
		}
	}

	t.Run("dos activos", func(t *testing.T) {
		e := nuevoEntorno(t)
		insertar(e, false)
		insertar(e, false)
		if _, _, err := e.svc.AsegurarDueno(t.Context()); err == nil {
			t.Error("AsegurarDueno con dos Dueños activos = nil; quiero error")
		}
		if n := len(e.usuarios()); n != 2 {
			t.Errorf("hay %d usuarios; quiero los 2 de antes", n)
		}
	})

	t.Run("uno de baja y ninguno activo", func(t *testing.T) {
		e := nuevoEntorno(t)
		insertar(e, true)
		u, creado, err := e.svc.AsegurarDueno(t.Context())
		if err != nil || !creado {
			t.Fatalf("AsegurarDueno = %+v, %v, %v; quiero un Dueño nuevo", u, creado, err)
		}
		fs := e.usuarios()
		if len(fs) != 2 || fs[1].id != u.ID || fs[1].borrado.Valid {
			t.Errorf("filas = %+v; quiero la de baja y una activa nueva con id %d", fs, u.ID)
		}
	})

	t.Run("uno de baja y uno activo", func(t *testing.T) {
		e := nuevoEntorno(t)
		insertar(e, true)
		insertar(e, false)
		u, creado, err := e.svc.AsegurarDueno(t.Context())
		if err != nil || creado {
			t.Fatalf("AsegurarDueno = %+v, %v, %v; quiero el activo, sin crear", u, creado, err)
		}
		fs := e.usuarios()
		if len(fs) != 2 || u.ID != fs[1].id {
			t.Errorf("devolvió id %d; quiero el activo (%d) y ninguna fila nueva: %+v", u.ID, fs[1].id, fs)
		}
	})
}

// b14 — RNF-04: Usuario no lleva el hash; TienePIN dice si hay PIN.
func TestUsuario_NoExponeElHash(t *testing.T) {
	e := nuevoEntorno(t)
	e.dueno()
	u, err := e.svc.Dueno(t.Context())
	if err != nil || u.TienePIN {
		t.Fatalf("Dueno() sin PIN = %+v, %v; quiero TienePIN false", u, err)
	}

	if err := e.svc.FijarPINDueno(t.Context(), registro.Secreto(pinCentinela), e.caja); err != nil {
		t.Fatal(err)
	}
	u, err = e.svc.Dueno(t.Context())
	if err != nil || !u.TienePIN {
		t.Fatalf("Dueno() con PIN = %+v, %v; quiero TienePIN true", u, err)
	}
	phc := e.pinHash(u.ID).String

	js, err := json.Marshal(u)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{fmt.Sprintf("%v", u), fmt.Sprintf("%+v", u), fmt.Sprintf("%#v", u), string(js)} {
		sinSecretos(t, "el Usuario formateado", s, phc, pinCentinela)
	}
	// Usuario tiene exactamente los campos del plan (ninguno con el hash).
	var campos []string
	tipo := reflect.TypeFor[usuarios.Usuario]()
	for i := range tipo.NumField() {
		campos = append(campos, tipo.Field(i).Name)
	}
	if want := []string{"ID", "Nombre", "Rol", "TienePIN", "Activo", "BloqueadoHasta", "UltimoIngreso"}; !slices.Equal(campos, want) {
		t.Errorf("campos de Usuario = %v; quiero %v", campos, want)
	}
}

// b15 — RF-26, RN-21, Parada 1 punto 6: FijarPINDueno guarda el PHC, toca
// updated_at con el reloj y audita PIN_DUENO_CONFIGURADO en la misma
// transacción, con el dispositivo «Caja PC» y sin el PIN ni el hash.
func TestFijarPINDueno_GuardaHashYAudita(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.dueno()
	e.reloj.Avanzar(90 * time.Minute)
	ahora := db.Fecha(e.reloj.Ahora())

	if err := e.svc.FijarPINDueno(t.Context(), registro.Secreto(pinCentinela), e.caja); err != nil {
		t.Fatalf("FijarPINDueno: %v", err)
	}
	fs := e.usuarios()
	if len(fs) != 1 {
		t.Fatalf("hay %d usuarios; quiero 1", len(fs))
	}
	f := fs[0]
	if !f.pinHash.Valid || !strings.HasPrefix(f.pinHash.String, "$argon2id$v=19$m=64,t=1,p=1$") {
		t.Errorf("pin_hash = %v; quiero un PHC de Argon2id con los parámetros del hasheador", f.pinHash)
	}
	if f.actualizado != ahora || f.creado != db.Fecha(inicio) {
		t.Errorf("created_at %s, updated_at %s; quiero %s y %s", f.creado, f.actualizado, db.Fecha(inicio), ahora)
	}
	if ok, err := e.hash.Verificar(registro.Secreto(pinCentinela), f.pinHash.String); err != nil || !ok {
		t.Errorf("el hash guardado no verifica con el PIN: %v, %v", ok, err)
	}

	a := e.auditoria()
	if len(a) != 1 {
		t.Fatalf("hay %d filas de auditoría; quiero 1", len(a))
	}
	r := a[0]
	// entidad/entidad_id: precisión de las pruebas (el plan lo fija solo para
	// PIN_RECHAZADO); se usa el mismo criterio: la entidad es el Dueño.
	if r.accion != usuarios.AccionPINDuenoConfigurado || r.usuario != id || r.dispositivo != e.caja ||
		r.entidad != "usuario" || !r.entidadID.Valid || r.entidadID.Int64 != id || r.fecha != ahora {
		t.Errorf("auditoría = %+v; quiero %s del Dueño %d en «Caja PC» (%d), entidad usuario %d, fecha %s",
			r, usuarios.AccionPINDuenoConfigurado, id, e.caja, id, ahora)
	}
	sinSecretos(t, "detalle_json", r.detalle, f.pinHash.String, pinCentinela)

	t.Run("misma transacción", func(t *testing.T) {
		// Si la auditoría falla (acción fuera del catálogo), el PIN no queda.
		e := nuevoEntorno(t)
		id := e.dueno()
		sinCatalogo := usuarios.NuevoServicio(e.base, e.reloj, e.hash, auditoria.NuevoServicio(e.reloj, e.base))
		if err := sinCatalogo.FijarPINDueno(t.Context(), registro.Secreto(pinCentinela), e.caja); err == nil {
			t.Fatal("FijarPINDueno con la auditoría fallando = nil; quiero error")
		}
		if h := e.pinHash(id); h.Valid {
			t.Error("quedó el pin_hash aunque la auditoría falló: no es la misma transacción")
		}
		if n := len(e.auditoria()); n != 0 {
			t.Errorf("hay %d filas de auditoría; quiero 0", n)
		}
	})
}

// b16 — Parada 1 punto 6: si ya hay PIN, FijarPINDueno no lo pisa ni audita.
func TestFijarPINDueno_YaConfigurado(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	antes := e.pinHash(id)
	filas := len(e.auditoria())

	err := e.svc.FijarPINDueno(t.Context(), registro.Secreto(pinOtro), e.caja)
	if !errors.Is(err, usuarios.ErrPINYaConfigurado) {
		t.Errorf("FijarPINDueno con PIN ya configurado = %v; quiero ErrPINYaConfigurado", err)
	}
	if despues := e.pinHash(id); despues != antes {
		t.Error("cambió el pin_hash")
	}
	if n := len(e.auditoria()); n != filas {
		t.Errorf("hay %d filas de auditoría; quiero %d (sin nuevas)", n, filas)
	}
}

// b17 — Decisión del Dueño (4 a 8 números): con formato inválido no escribe nada.
func TestFijarPINDueno_FormatoInvalido(t *testing.T) {
	for _, pin := range []string{pinFormatoMalo, "123", "123456789", ""} {
		t.Run(fmt.Sprintf("%q", pin), func(t *testing.T) {
			e := nuevoEntorno(t)
			id := e.dueno()
			err := e.svc.FijarPINDueno(t.Context(), registro.Secreto(pin), e.caja)
			if !errors.Is(err, usuarios.ErrFormatoPIN) {
				t.Errorf("FijarPINDueno = %v; quiero ErrFormatoPIN", err)
			}
			if h := e.pinHash(id); h.Valid {
				t.Error("quedó un pin_hash con un PIN de formato inválido")
			}
			if n := len(e.auditoria()); n != 0 {
				t.Errorf("hay %d filas de auditoría; quiero 0", n)
			}
			if fs := e.usuarios(); fs[0].actualizado != db.Fecha(inicio) {
				t.Errorf("cambió updated_at: %s", fs[0].actualizado)
			}
		})
	}
}

// b18 — Acepta 2, RF-26, RN-21, HU-03 (mecanismo), contrato 5: con el PIN
// correcto, el autorizante es el Dueño y RequierePIN no escribe auditoría
// (la escribe la acción que lo pidió, con autorizado_por).
func TestRequierePIN_Correcto_Acepta2(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	filas := len(e.auditoria())

	aut, err := e.svc.RequierePIN(t.Context(), solicitud(id, e.caja, pinCentinela))
	if err != nil {
		t.Fatalf("RequierePIN con el PIN correcto: %v", err)
	}
	if aut != (usuarios.Autorizacion{AutorizadoPor: id}) {
		t.Errorf("Autorizacion = %+v; quiero AutorizadoPor %d (el Dueño)", aut, id)
	}
	if n := len(e.auditoria()); n != filas {
		t.Errorf("hay %d filas de auditoría; quiero %d (ninguna nueva)", n, filas)
	}
}

// b19 — Acepta 2, RN-21, RF-46, contrato 4: con el PIN incorrecto,
// ErrPINIncorrecto y una fila PIN_RECHAZADO exacta, sin PIN, hash ni sal.
func TestRequierePIN_Incorrecto_Acepta2(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	visor := e.otroDispositivo()
	filas := len(e.auditoria())
	e.reloj.Avanzar(25 * time.Minute)
	ahora := db.Fecha(e.reloj.Ahora())

	aut, err := e.svc.RequierePIN(t.Context(), solicitud(id, visor, pinOtro))
	if !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Fatalf("RequierePIN con PIN incorrecto = %v; quiero ErrPINIncorrecto", err)
	}
	if aut != (usuarios.Autorizacion{}) {
		t.Errorf("Autorizacion = %+v; quiero vacía", aut)
	}
	if strings.Contains(err.Error(), pinOtro) {
		t.Error("el error contiene el PIN")
	}

	a := e.auditoria()
	if len(a) != filas+1 {
		t.Fatalf("hay %d filas de auditoría; quiero %d (una nueva)", len(a), filas+1)
	}
	r := a[len(a)-1]
	if r.usuario != id || r.autorizadoPor.Valid || r.dispositivo != visor || r.accion != usuarios.AccionPINRechazado ||
		r.entidad != "usuario" || !r.entidadID.Valid || r.entidadID.Int64 != id || r.fecha != ahora {
		t.Errorf("fila = %+v; quiero usuario %d, autorizado_por NULL, dispositivo %d, PIN_RECHAZADO, usuario %d, fecha %s",
			r, id, visor, id, ahora)
	}
	quiero := map[string]any{"accion_solicitada": accionDePrueba, "motivo": "incorrecto"}
	if got := detalleComoMapa(t, r.detalle); !reflect.DeepEqual(got, quiero) {
		t.Errorf("detalle_json = %s; quiero %v", r.detalle, quiero)
	}
	sinSecretos(t, "detalle_json", r.detalle, e.pinHash(id).String, pinOtro, pinCentinela)
}

// b20 — Acepta 2, contrato 3: con formato inválido, ErrFormatoPIN, una fila
// con motivo "formato" y sin calcular Argon2.
func TestRequierePIN_FormatoInvalido(t *testing.T) {
	e := nuevoEntorno(t)
	// El servicio usa este mismo hasheador: el contador ve sus cálculos.
	llamadas, _ := contarCalculos(e.hash)
	id := e.duenoConPIN()
	filas := len(e.auditoria())
	antes := llamadas.Load()

	_, err := e.svc.RequierePIN(t.Context(), solicitud(id, e.caja, pinFormatoMalo))
	if !errors.Is(err, usuarios.ErrFormatoPIN) {
		t.Fatalf("RequierePIN = %v; quiero ErrFormatoPIN", err)
	}
	if n := llamadas.Load() - antes; n != 0 {
		t.Errorf("se calculó Argon2 %d veces con un PIN de formato inválido; quiero 0", n)
	}
	a := e.auditoria()
	if len(a) != filas+1 {
		t.Fatalf("hay %d filas de auditoría; quiero %d", len(a), filas+1)
	}
	r := a[len(a)-1]
	if r.accion != usuarios.AccionPINRechazado || r.usuario != id || r.dispositivo != e.caja || r.autorizadoPor.Valid {
		t.Errorf("fila = %+v; quiero PIN_RECHAZADO del Dueño %d en %d sin autorizante", r, id, e.caja)
	}
	quiero := map[string]any{"accion_solicitada": accionDePrueba, "motivo": "formato"}
	if got := detalleComoMapa(t, r.detalle); !reflect.DeepEqual(got, quiero) {
		t.Errorf("detalle_json = %s; quiero %v", r.detalle, quiero)
	}
	sinSecretos(t, "detalle_json", r.detalle, e.pinHash(id).String, pinFormatoMalo)
}

// b21 — Decisión del Dueño (sin PIN, las acciones sensibles se rechazan),
// contrato 2: Dueño sin PIN → ErrPINSinConfigurar, sin auditoría.
func TestRequierePIN_SinPINConfigurado(t *testing.T) {
	for _, pin := range []string{pinCentinela, pinFormatoMalo, ""} {
		t.Run(fmt.Sprintf("%q", pin), func(t *testing.T) {
			e := nuevoEntorno(t)
			id := e.dueno()
			aut, err := e.svc.RequierePIN(t.Context(), solicitud(id, e.caja, pin))
			if !errors.Is(err, usuarios.ErrPINSinConfigurar) {
				t.Errorf("RequierePIN = %v; quiero ErrPINSinConfigurar", err)
			}
			if aut != (usuarios.Autorizacion{}) {
				t.Errorf("Autorizacion = %+v; quiero vacía", aut)
			}
			if n := len(e.auditoria()); n != 0 {
				t.Errorf("hay %d filas de auditoría; quiero 0 (no hubo intento)", n)
			}
		})
	}
}

// b21 — Contrato 2: sin Dueño → ErrSinDueno, sin auditoría.
func TestRequierePIN_SinDueno(t *testing.T) {
	e := nuevoEntorno(t)
	aut, err := e.svc.RequierePIN(t.Context(), solicitud(1, e.caja, pinCentinela))
	if !errors.Is(err, usuarios.ErrSinDueno) {
		t.Errorf("RequierePIN = %v; quiero ErrSinDueno", err)
	}
	if aut != (usuarios.Autorizacion{}) {
		t.Errorf("Autorizacion = %+v; quiero vacía", aut)
	}
	if n := len(e.auditoria()); n != 0 {
		t.Errorf("hay %d filas de auditoría; quiero 0", n)
	}
	if _, err := e.svc.Dueno(t.Context()); !errors.Is(err, usuarios.ErrSinDueno) {
		t.Errorf("Dueno() sin Dueño = %v; quiero ErrSinDueno", err)
	}
}

// b22 — T-PC4-02 reemplaza el hueco 7 de PC-1: un PIN incorrecto suma un intento
// (2 de 3 rechazos: el de formato no suma) y no llega al bloqueo; cada rechazo deja su fila.
func TestRequierePIN_NoTocaIntentosFallidos(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	antes := e.usuarios()[0]
	filas := len(e.auditoria())

	for _, pin := range []string{pinOtro, "0000", pinFormatoMalo} {
		e.reloj.Avanzar(time.Minute)
		if _, err := e.svc.RequierePIN(t.Context(), solicitud(id, e.caja, pin)); err == nil {
			t.Fatalf("RequierePIN(%q) = nil; quiero rechazo", pin)
		}
	}
	despues := e.usuarios()[0]
	antes.intentos = 2 // lo único que cambia
	if despues != antes {
		t.Errorf("la fila del Dueño cambió:\nantes   %+v\ndespués %+v", antes, despues)
	}
	if despues.intentos != 2 || despues.bloqueado.Valid {
		t.Errorf("intentos_fallidos %d, bloqueado_hasta %v; quiero 2 y NULL", despues.intentos, despues.bloqueado)
	}
	if n := len(e.auditoria()) - filas; n != 3 {
		t.Errorf("hay %d filas nuevas de auditoría; quiero 3", n)
	}
	// Y después de los rechazos el PIN correcto sigue autorizando (no hay bloqueo).
	if _, err := e.svc.RequierePIN(t.Context(), solicitud(id, e.caja, pinCentinela)); err != nil {
		t.Errorf("RequierePIN con el correcto después de 3 rechazos = %v; quiero nil", err)
	}
}

// b23 — RN-21, contrato 4: la fila del rechazo queda aunque la acción que
// pidió el PIN no siga (su transacción hace rollback).
func TestRequierePIN_RechazoQuedaAunqueLaAccionNoSiga(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	filas := len(e.auditoria())
	ctx := t.Context()

	errAccion := errors.New("la acción no sigue")
	err := func() error {
		if _, err := e.svc.RequierePIN(ctx, solicitud(id, e.caja, pinOtro)); err != nil {
			// La acción de prueba escribe algo y vuelve atrás.
			return e.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
				f := db.Fecha(e.reloj.Ahora())
				if _, err := tx.ExecContext(ctx, `INSERT INTO dispositivo (nombre, tipo, created_at, updated_at)
					VALUES ('acción de prueba', 'PWA', ?, ?)`, f, f); err != nil {
					return err
				}
				return errAccion
			})
		}
		return nil
	}()
	if !errors.Is(err, errAccion) {
		t.Fatalf("la acción de prueba devolvió %v; quiero %v", err, errAccion)
	}

	var n int
	if err := e.base.Lector().QueryRowContext(ctx,
		"SELECT count(*) FROM dispositivo WHERE nombre = 'acción de prueba'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Error("la acción de prueba no volvió atrás")
	}
	a := e.auditoria()
	if len(a) != filas+1 || a[len(a)-1].accion != usuarios.AccionPINRechazado {
		t.Errorf("auditoría = %+v; quiero la fila PIN_RECHAZADO aunque la acción hizo rollback", a)
	}
}

// b24 — Contrato 1 y P3: RequierePIN se llama antes de abrir la transacción.
// Si se llama adentro, no se cuelga: con el PIN incorrecto espera la única
// conexión de escritura y falla al vencer el plazo del ctx; con el correcto
// solo lee y responde.
func TestRequierePIN_DentroDeTransaccionNoCuelga(t *testing.T) {
	const plazo = 500 * time.Millisecond
	const margen = 5 * time.Second

	t.Run("PIN incorrecto", func(t *testing.T) {
		e := nuevoEntorno(t)
		id := e.duenoConPIN()
		var errPIN error
		var tardo time.Duration
		err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
			ctx, cancelar := context.WithTimeout(t.Context(), plazo)
			defer cancelar()
			desde := time.Now()
			_, errPIN = e.svc.RequierePIN(ctx, solicitud(id, e.caja, pinOtro))
			tardo = time.Since(desde)
			return nil
		})
		if err != nil {
			t.Fatalf("la transacción de afuera: %v", err)
		}
		if errPIN == nil {
			t.Fatal("RequierePIN dentro de una transacción = nil; quiero error")
		}
		if !errors.Is(errPIN, context.DeadlineExceeded) {
			t.Errorf("RequierePIN = %v; quiero que falle por el plazo del ctx", errPIN)
		}
		if tardo > plazo+margen {
			t.Errorf("RequierePIN tardó %v; quiero que vuelva al vencer el plazo (%v + margen)", tardo, plazo)
		}
	})

	t.Run("PIN correcto", func(t *testing.T) {
		e := nuevoEntorno(t)
		id := e.duenoConPIN()
		var aut usuarios.Autorizacion
		var errPIN error
		err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
			ctx, cancelar := context.WithTimeout(t.Context(), plazo+margen)
			defer cancelar()
			aut, errPIN = e.svc.RequierePIN(ctx, solicitud(id, e.caja, pinCentinela))
			return nil
		})
		if err != nil {
			t.Fatalf("la transacción de afuera: %v", err)
		}
		if errPIN != nil || aut.AutorizadoPor != id {
			t.Errorf("RequierePIN con el correcto dentro de una transacción = %+v, %v; quiero el Dueño", aut, errPIN)
		}
	})
}

// RN-21 (revisión F4, seguridad): un Dueño desactivado (activo = 0, sin
// baja lógica) no autoriza: RequierePIN da ErrSinDueno sin auditoría y sin
// calcular Argon2; FijarPINDueno no le fija PIN; AsegurarDueno no crea otro.
func TestDuenoInactivo_NoAutoriza(t *testing.T) {
	desactivar := func(e *entorno, id int64) {
		e.t.Helper()
		if _, err := e.base.Escritor().ExecContext(e.t.Context(),
			"UPDATE usuario SET activo = 0 WHERE id = ?", id); err != nil {
			e.t.Fatal(err)
		}
	}

	t.Run("RequierePIN", func(t *testing.T) {
		e := nuevoEntorno(t)
		llamadas, _ := contarCalculos(e.hash)
		id := e.duenoConPIN()
		desactivar(e, id)
		filas := len(e.auditoria())
		antes := llamadas.Load()
		for _, pin := range []string{pinCentinela, pinOtro, pinFormatoMalo} {
			aut, err := e.svc.RequierePIN(t.Context(), solicitud(id, e.caja, pin))
			if !errors.Is(err, usuarios.ErrSinDueno) {
				t.Errorf("RequierePIN(%q) con el Dueño inactivo = %v; quiero ErrSinDueno", pin, err)
			}
			if aut != (usuarios.Autorizacion{}) {
				t.Errorf("RequierePIN(%q) con el Dueño inactivo autorizó: %+v", pin, aut)
			}
		}
		if n := llamadas.Load() - antes; n != 0 {
			t.Errorf("se calculó Argon2 %d veces con el Dueño inactivo; quiero 0", n)
		}
		if n := len(e.auditoria()); n != filas {
			t.Errorf("hay %d filas de auditoría; quiero %d (sin nuevas)", n, filas)
		}
	})

	t.Run("FijarPINDueno", func(t *testing.T) {
		e := nuevoEntorno(t)
		id := e.dueno()
		desactivar(e, id)
		err := e.svc.FijarPINDueno(t.Context(), registro.Secreto(pinCentinela), e.caja)
		if !errors.Is(err, usuarios.ErrSinDueno) {
			t.Errorf("FijarPINDueno con el Dueño inactivo = %v; quiero ErrSinDueno", err)
		}
		if h := e.pinHash(id); h.Valid {
			t.Error("le fijó PIN a un Dueño inactivo")
		}
		if n := len(e.auditoria()); n != 0 {
			t.Errorf("hay %d filas de auditoría; quiero 0", n)
		}
	})

	t.Run("AsegurarDueno", func(t *testing.T) {
		e := nuevoEntorno(t)
		id := e.dueno()
		desactivar(e, id)
		u, creado, err := e.svc.AsegurarDueno(t.Context())
		if err != nil || creado || u.ID != id || u.Activo {
			t.Errorf("AsegurarDueno = %+v, %v, %v; quiero el mismo Dueño inactivo, sin crear", u, creado, err)
		}
		if n := len(e.usuarios()); n != 1 {
			t.Errorf("hay %d usuarios; quiero 1", n)
		}
	})
}

// b25 — Contrato (Solicitud) y P4: acción vacía es un error de programación:
// no autoriza ni audita, con el PIN correcto o con el incorrecto.
func TestRequierePIN_AccionInvalida(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	filas := len(e.auditoria())
	for _, pin := range []string{pinCentinela, pinOtro, pinFormatoMalo} {
		sol := solicitud(id, e.caja, pin)
		sol.Accion = ""
		aut, err := e.svc.RequierePIN(t.Context(), sol)
		if err == nil || errors.Is(err, usuarios.ErrPINIncorrecto) || errors.Is(err, usuarios.ErrFormatoPIN) {
			t.Errorf("RequierePIN sin acción (PIN %q) = %v; quiero un error que no sea de PIN", pin, err)
		}
		if aut != (usuarios.Autorizacion{}) {
			t.Errorf("RequierePIN sin acción autorizó: %+v", aut)
		}
	}
	if n := len(e.auditoria()); n != filas {
		t.Errorf("hay %d filas de auditoría; quiero %d (sin nuevas)", n, filas)
	}
}

// b26 — Formatos y P4: un pin_hash guardado dañado da ErrHashInvalido (no
// ErrPINIncorrecto), sin autorizar y sin auditoría.
func TestRequierePIN_HashGuardadoDanado(t *testing.T) {
	danados := []string{
		"no-es-un-hash",
		"$argon2id$v=19$m=999999,t=2,p=1$c2FsLXBpbi0xNi1ieXRlcw$QC70zkmHd7jLZuCgLLtu4SydQ0KN4uTb5tO449Th8FE",
		"$argon2i$v=19$m=64,t=1,p=1$c2FsLXBpbi0xNi1ieXRlcw$QC70zkmHd7jLZuCgLLtu4SydQ0KN4uTb5tO449Th8FE",
	}
	for _, d := range danados {
		t.Run(fmt.Sprintf("%q", d), func(t *testing.T) {
			e := nuevoEntorno(t)
			id := e.duenoConPIN()
			if _, err := e.base.Escritor().ExecContext(t.Context(),
				"UPDATE usuario SET pin_hash = ? WHERE id = ?", d, id); err != nil {
				t.Fatal(err)
			}
			filas := len(e.auditoria())
			for _, pin := range []string{pinCentinela, pinOtro} {
				aut, err := e.svc.RequierePIN(t.Context(), solicitud(id, e.caja, pin))
				if !errors.Is(err, usuarios.ErrHashInvalido) || errors.Is(err, usuarios.ErrPINIncorrecto) {
					t.Errorf("RequierePIN(%q) con hash dañado = %v; quiero ErrHashInvalido", pin, err)
				}
				if aut != (usuarios.Autorizacion{}) {
					t.Errorf("autorizó con un hash dañado: %+v", aut)
				}
			}
			if n := len(e.auditoria()); n != filas {
				t.Errorf("hay %d filas de auditoría; quiero %d (sin nuevas)", n, filas)
			}
		})
	}
}

// b27 — RF-46: el catálogo del paquete trae PIN_RECHAZADO y
// PIN_DUENO_CONFIGURADO, y la auditoría las acepta.
func TestAcciones_Catalogo(t *testing.T) {
	if usuarios.AccionPINRechazado != "PIN_RECHAZADO" || usuarios.AccionPINDuenoConfigurado != "PIN_DUENO_CONFIGURADO" {
		t.Errorf("acciones = %q, %q; quiero PIN_RECHAZADO y PIN_DUENO_CONFIGURADO",
			usuarios.AccionPINRechazado, usuarios.AccionPINDuenoConfigurado)
	}
	acc := usuarios.Acciones()
	for _, a := range []string{"PIN_RECHAZADO", "PIN_DUENO_CONFIGURADO"} {
		if !slices.Contains(acc, a) {
			t.Errorf("Acciones() = %v; falta %s", acc, a)
		}
	}
	vistos := map[string]bool{}
	for _, a := range acc {
		if strings.TrimSpace(a) == "" || vistos[a] {
			t.Errorf("Acciones() = %v: vacía o repetida %q", acc, a)
		}
		vistos[a] = true
	}

	e := nuevoEntorno(t)
	id := e.dueno()
	for _, a := range acc {
		if _, err := e.aud.RegistrarSolo(t.Context(), auditoria.Entrada{
			UsuarioID: id, DispositivoID: e.caja, Accion: a, Entidad: "usuario", EntidadID: &id,
		}); err != nil {
			t.Errorf("auditoria con Acciones() rechaza %s: %v", a, err)
		}
	}
}
