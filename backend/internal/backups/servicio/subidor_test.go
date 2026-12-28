// RF-25 RN-07 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (T-PC4-03 a, tanda C).
// Cola de subida: offline, vuelta de internet, idempotencia (ID guardado antes de
// subir, 409 + files.get), reinicio, backoff, invalid_grant, Drive lleno, archivo
// faltante o alterado, una subida a la vez. Drive falso y reloj falso: sin Sleep.
// Azar del jitter fijo (500 permil = sin jitter): la espera es exactamente 30 s × 2^(n−1).
package servicio_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/backups/adaptadores/falso"
	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/backups/servicio"
	"pos/backend/internal/shared/auditoria"
)

// RF-25 RN-07 CP-19 "Z sin internet": el cierre no espera a la subida; el backup
// local existe y queda anotado; la subida queda PENDIENTE con proximo_intento.
func TestZ_SinInternet_Offline_CP19(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	e.drv.SinRed(true)

	id, contenido := e.registrar(7)
	if n := e.drv.Llamadas(falso.OpTodas); n != 0 {
		t.Fatalf("el registro del backup llamó %d veces a Drive; el Z no espera a la subida", n)
	}
	ruta := filepath.Join(e.dirBackups, e.backup(7).archivo)
	if b, err := os.ReadFile(ruta); err != nil || len(b) != len(contenido) {
		t.Fatalf("el backup local no existe o cambió: %v", err)
	}

	if !e.procesar() {
		t.Fatal("ProcesarSiguiente = false; quiero true (intentó subir y no pudo)")
	}
	s := e.subida(id)
	if s.estado != "PENDIENTE" || s.intentos != 1 || s.ultimoError != "sin_red" {
		t.Fatalf("subida = %+v; quiero PENDIENTE, 1 intento, sin_red", s)
	}
	if quiero := e.ahora().Add(30 * time.Second); !s.proximo.Equal(quiero) {
		t.Errorf("proximo_intento = %v; quiero %v (30 s)", s.proximo, quiero)
	}
	llamadas := e.drv.Llamadas(falso.OpTodas)
	if e.procesar() {
		t.Error("ProcesarSiguiente antes de proximo_intento = true; quiero false")
	}
	if e.drv.Llamadas(falso.OpTodas) != llamadas {
		t.Error("llamó a Drive antes de proximo_intento")
	}
}

// RF-25 CP-19 "vuelve internet": la subida se completa, en la carpeta «POS Backups»,
// con appProperties{turno, sha256} y el nombre remoto de la fecha local.
func TestSubidor_VuelveInternet_Sube_CP19(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	e.drv.SinRed(true)
	id, contenido := e.registrar(7)
	e.procesar()

	e.drv.SinRed(false)
	var estadoEnVuelo string
	e.drv.GanchoSubirTrozo(func() { estadoEnVuelo = e.subida(id).estado })
	e.reloj.Avanzar(30 * time.Second)
	if !e.procesar() {
		t.Fatal("ProcesarSiguiente = false; quiero true")
	}
	if estadoEnVuelo != "SUBIENDO" {
		t.Errorf("estado durante la subida = %q; quiero SUBIENDO", estadoEnVuelo)
	}
	s := e.subida(id)
	if s.estado != "SUBIDO" || s.driveFileID == "" || !s.subidoEn.Valid || s.intentos != 2 {
		t.Fatalf("subida = %+v; quiero SUBIDO con id, subido_en y 2 intentos", s)
	}
	if fechaDe(t, s.subidoEn.String) != e.ahora() {
		t.Errorf("subido_en = %s; quiero ahora %v", s.subidoEn.String, e.ahora())
	}
	a, bytes, ok := e.drv.Archivo(s.driveFileID)
	if !ok {
		t.Fatalf("Drive no tiene el archivo %q", s.driveFileID)
	}
	if string(bytes) != string(contenido) {
		t.Error("el archivo subido no es el backup local")
	}
	if a.Nombre != dominio.NombreRemoto(7, e.reloj.Ahora()) || a.Nombre != "pos-backup-20261212-turno7.posbkp" {
		t.Errorf("nombre remoto = %q; quiero pos-backup-20261212-turno7.posbkp", a.Nombre)
	}
	if a.AppProperties["turno"] != "7" || a.AppProperties["sha256"] != sha256Hex(contenido) {
		t.Errorf("appProperties = %v; quiero turno=7 y el sha256", a.AppProperties)
	}
	_, carpeta := e.conexion()
	if carpeta == "" || e.drv.Carpetas()[carpeta] != falso.NombreCarpeta {
		t.Errorf("carpeta_id = %q (%v); quiero la carpeta %q", carpeta, e.drv.Carpetas(), falso.NombreCarpeta)
	}
	if len(a.Padres) != 1 || a.Padres[0] != carpeta {
		t.Errorf("padres = %v; quiero [%s]", a.Padres, carpeta)
	}
}

// RF-25 idempotencia: el ID del archivo queda en la base antes de subir; un reintento
// no pide otro.
func TestSubidor_IDGuardadoAntesDeSubir(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	id, _ := e.registrar(7)

	e.drv.FallarProxima(falso.OpIniciarSubida, dominio.ErrSinRed)
	e.procesar()
	s := e.subida(id)
	if s.estado != "PENDIENTE" || s.driveFileID == "" {
		t.Fatalf("subida = %+v; quiero PENDIENTE con el drive_file_id ya guardado", s)
	}
	guardado := s.driveFileID
	if n := e.drv.Llamadas(falso.OpGenerarID); n != 1 {
		t.Fatalf("GenerarID = %d veces; quiero 1", n)
	}

	e.reloj.Avanzar(time.Minute)
	e.procesar()
	if n := e.drv.Llamadas(falso.OpGenerarID); n != 1 {
		t.Errorf("GenerarID = %d veces tras el reintento; quiero 1 (no pide otro ID)", n)
	}
	s = e.subida(id)
	if s.estado != "SUBIDO" || s.driveFileID != guardado {
		t.Errorf("subida = %+v; quiero SUBIDO con el mismo id %q", s, guardado)
	}
	if _, _, ok := e.drv.Archivo(guardado); !ok || e.drv.CantidadArchivos() != 1 {
		t.Errorf("Drive tiene %d archivos; quiero 1 con el id guardado", e.drv.CantidadArchivos())
	}
}

// RF-25 idempotencia: un 409 al crear (la subida anterior sí terminó) se confirma con
// files.get: coincide tamaño y sha256 → SUBIDO; si no coincide → ERROR rechazado.
func TestSubidor_409_ConfirmaConFilesGet(t *testing.T) {
	casos := []struct {
		nombre   string
		coincide bool
		estado   string
		error    string
	}{
		{"coincide: SUBIDO sin duplicar", true, "SUBIDO", ""},
		{"no coincide: ERROR rechazado", false, "ERROR", "rechazado"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			e.conectar()
			id, contenido := e.registrar(7)
			e.drv.FallarProxima(falso.OpIniciarSubida, dominio.ErrSinRed)
			e.procesar() // deja el ID guardado
			fid := e.subida(id).driveFileID

			previo := append([]byte(nil), contenido...)
			meta := dominio.ArchivoDrive{ID: fid, Nombre: dominio.NombreRemoto(7, e.reloj.Ahora()),
				AppProperties: map[string]string{"turno": "7", "sha256": sha256Hex(contenido)}}
			if !c.coincide {
				previo[0] ^= 0xFF
				meta.AppProperties["sha256"] = sha256Hex(previo)
			}
			e.drv.PrecargarArchivo(meta, previo) // la subida anterior sí terminó

			e.reloj.Avanzar(time.Minute)
			e.procesar()
			s := e.subida(id)
			if s.estado != c.estado || s.ultimoError != c.error {
				t.Fatalf("subida = %+v; quiero %s / %q", s, c.estado, c.error)
			}
			if n := e.drv.CantidadArchivos(); n != 1 {
				t.Errorf("Drive tiene %d archivos; quiero 1 (sin duplicados)", n)
			}
			if n := e.drv.Llamadas(falso.OpObtener); n < 1 {
				t.Error("no confirmó con files.get tras el 409")
			}
			if !c.coincide {
				if e.procesar() {
					t.Error("un ERROR rechazado se reintentó solo")
				}
			}
		})
	}
}

// RF-25 proceso: un reinicio a mitad de subida deja SUBIENDO; RecuperarSubiendo lo
// vuelve PENDIENTE, y la nueva sesión usa el mismo ID. Un 404 de sesión recomienza.
func TestSubidor_ReinicioANivelSubida(t *testing.T) {
	t.Run("reinicio: SUBIENDO → PENDIENTE y misma ID", func(t *testing.T) {
		e := nuevoEntorno(t)
		e.conectar()
		id, contenido := e.registrar(7)
		e.drv.FallarProxima(falso.OpIniciarSubida, dominio.ErrSinRed)
		e.procesar()
		fid := e.subida(id).driveFileID
		// El proceso murió con la subida en vuelo.
		e.exec("UPDATE backup_subida SET estado = 'SUBIENDO' WHERE backup_id = ?", id)

		nuevo := e.nuevoServicio(nil) // arranque nuevo del servidor
		if err := nuevo.RecuperarSubiendo(conCaja(t)); err != nil {
			t.Fatalf("RecuperarSubiendo = %v", err)
		}
		if s := e.subida(id); s.estado != "PENDIENTE" || s.driveFileID != fid {
			t.Fatalf("subida = %+v; quiero PENDIENTE con el id %q", s, fid)
		}
		e.drv.ReiniciarLlamadas()
		if ok, err := nuevo.ProcesarSiguiente(conCaja(t)); err != nil || !ok {
			t.Fatalf("ProcesarSiguiente = %v, %v", ok, err)
		}
		if n := e.drv.Llamadas(falso.OpIniciarSubida); n != 1 {
			t.Errorf("IniciarSubida = %d veces; quiero 1 (sesión nueva)", n)
		}
		if n := e.drv.Llamadas(falso.OpGenerarID); n != 0 {
			t.Errorf("GenerarID = %d veces; quiero 0 (ya había ID)", n)
		}
		if _, b, ok := e.drv.Archivo(fid); !ok || string(b) != string(contenido) {
			t.Error("Drive no tiene el backup completo con el id guardado")
		}
		if s := e.subida(id); s.estado != "SUBIDO" {
			t.Errorf("subida = %+v; quiero SUBIDO", s)
		}
	})

	t.Run("404 de sesión: recomienza con otra sesión y el mismo ID", func(t *testing.T) {
		e := nuevoEntorno(t)
		e.conectar()
		id, contenido := e.registrar(7)
		e.drv.PerderSesion()
		e.procesar()
		if n := e.drv.Llamadas(falso.OpIniciarSubida); n != 2 {
			t.Errorf("IniciarSubida = %d veces; quiero 2 (recomienza)", n)
		}
		s := e.subida(id)
		if s.estado != "SUBIDO" {
			t.Fatalf("subida = %+v; quiero SUBIDO", s)
		}
		if _, b, ok := e.drv.Archivo(s.driveFileID); !ok || string(b) != string(contenido) {
			t.Error("Drive no tiene el backup completo")
		}
		if e.drv.CantidadArchivos() != 1 {
			t.Errorf("Drive tiene %d archivos; quiero 1", e.drv.CantidadArchivos())
		}
	})
}

// RF-25 backoff: 429 con Retry-After: 120 espera al menos 120 s; 5xx duplica 30 s,
// 60 s, 120 s…; los intentos crecen sin tope y la cola nunca pasa a ERROR por red.
func TestSubidor_Backoff_RetryAfter(t *testing.T) {
	t.Run("429 con Retry-After 120 s", func(t *testing.T) {
		e := nuevoEntorno(t)
		e.conectar()
		id, _ := e.registrar(7)
		e.drv.FallarSiempre(falso.OpGenerarID, dominio.ErrLimite{RetryAfter: 120 * time.Second})
		e.procesar()
		s := e.subida(id)
		if s.estado != "PENDIENTE" || s.intentos != 1 || s.ultimoError != "limite" {
			t.Fatalf("subida = %+v; quiero PENDIENTE, 1 intento, limite", s)
		}
		if min := e.ahora().Add(120 * time.Second); s.proximo.Before(min) {
			t.Errorf("proximo_intento = %v; quiero ≥ %v (Retry-After)", s.proximo, min)
		}
		e.reloj.Avanzar(119 * time.Second)
		if e.procesar() {
			t.Error("reintentó antes del Retry-After")
		}
		e.reloj.Avanzar(2 * time.Second)
		e.procesar()
		if s := e.subida(id); s.intentos != 2 {
			t.Errorf("intentos = %d; quiero 2", s.intentos)
		}
	})

	t.Run("5xx: 30 s, 60 s, 120 s y sin tope de intentos", func(t *testing.T) {
		e := nuevoEntorno(t)
		e.conectar()
		id, _ := e.registrar(7)
		e.drv.FallarSiempre(falso.OpGenerarID, dominio.ErrServidor)
		for i, quiero := range []time.Duration{30 * time.Second, 60 * time.Second, 120 * time.Second} {
			e.procesar()
			s := e.subida(id)
			if s.intentos != i+1 || s.ultimoError != "servidor" || s.estado != "PENDIENTE" {
				t.Fatalf("intento %d: subida = %+v", i+1, s)
			}
			if got := s.proximo.Sub(e.ahora()); got != quiero {
				t.Errorf("intento %d: espera = %v; quiero %v", i+1, got, quiero)
			}
			e.reloj.Avanzar(quiero)
		}
		for i := 0; i < 15; i++ {
			e.procesar()
			e.reloj.Avanzar(time.Hour)
		}
		s := e.subida(id)
		if s.intentos != 18 || s.estado != "PENDIENTE" {
			t.Errorf("tras 18 intentos: %+v; quiero PENDIENTE (sin tope de intentos)", s)
		}
		if got := s.proximo.Sub(fechaDe(t, e.texto("SELECT ultimo_intento_en FROM backup_subida WHERE backup_id = ?", id))); got != 30*time.Minute {
			t.Errorf("espera tope = %v; quiero 30 min", got)
		}
	})
}

// RF-25 invalid_grant: drive_conexion = REAUTORIZAR; el subidor se detiene sin gastar
// intentos y los backups quedan PENDIENTE.
func TestSubidor_InvalidGrant_Reautorizar(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	id1, _ := e.registrar(7)
	e.reloj.Avanzar(time.Minute)
	id2, _ := e.registrar(8)

	e.drv.FallarSiempre(falso.OpGenerarID, dominio.ErrReautorizar)
	e.procesar()
	if estado, _ := e.conexion(); estado != servicio.ConexionReautorizar {
		t.Fatalf("drive_conexion = %s; quiero REAUTORIZAR", estado)
	}
	for _, id := range []int64{id1, id2} {
		if s := e.subida(id); s.estado != "PENDIENTE" || s.intentos != 0 {
			t.Errorf("subida %d = %+v; quiero PENDIENTE sin gastar intentos", id, s)
		}
	}
	est, err := e.svc.Estado(conCaja(t))
	if err != nil || est.Estado != servicio.ConexionReautorizar {
		t.Errorf("Estado = %+v, %v; quiero REAUTORIZAR", est, err)
	}
	e.drv.ReiniciarLlamadas()
	e.reloj.Avanzar(24 * time.Hour)
	if e.procesar() || e.drv.Llamadas(falso.OpTodas) != 0 {
		t.Error("el subidor siguió llamando a Drive con la conexión en REAUTORIZAR")
	}
}

// RF-25 cuota: Drive lleno → ERROR drive_lleno, no reintenta solo; «Reintentar» lo
// vuelve PENDIENTE; fuera de ERROR, Reintentar falla.
func TestSubidor_DriveLleno_ErrorHastaReintentar(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	id, _ := e.registrar(7)

	if err := e.svc.Reintentar(conCaja(t), id); !errors.Is(err, servicio.ErrNoReintentable) {
		t.Errorf("Reintentar de una subida PENDIENTE = %v; quiero ErrNoReintentable", err)
	}
	e.drv.FallarProxima(falso.OpIniciarSubida, dominio.ErrDriveLleno)
	e.procesar()
	s := e.subida(id)
	if s.estado != "ERROR" || s.ultimoError != "drive_lleno" {
		t.Fatalf("subida = %+v; quiero ERROR drive_lleno", s)
	}
	e.reloj.Avanzar(48 * time.Hour)
	if e.procesar() {
		t.Error("una subida en ERROR se reintentó sola")
	}
	if err := e.svc.Reintentar(conCaja(t), id); err != nil {
		t.Fatalf("Reintentar = %v", err)
	}
	if s := e.subida(id); s.estado != "PENDIENTE" {
		t.Fatalf("subida tras Reintentar = %+v; quiero PENDIENTE", s)
	}
	e.procesar()
	if s := e.subida(id); s.estado != "SUBIDO" {
		t.Errorf("subida = %+v; quiero SUBIDO", s)
	}
	if err := e.svc.Reintentar(conCaja(t), id); !errors.Is(err, servicio.ErrNoReintentable) {
		t.Errorf("Reintentar de un SUBIDO = %v; quiero ErrNoReintentable", err)
	}
	if err := e.svc.Reintentar(conCaja(t), 999); !errors.Is(err, servicio.ErrNoExiste) {
		t.Errorf("Reintentar de un backup inexistente = %v; quiero ErrNoExiste", err)
	}
}

// RF-25 (H12a de PC-4): si Drive no devuelve sha256Checksum no se da por verificado, aunque appProperties
// traiga el sha256 que puso el mismo POS; con el sha256 de Drive, la subida queda SUBIDO.
func TestSubidor_SinSHA256DeDrive_NoSeVerifica(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	id, _ := e.registrar(7)
	e.drv.SinSHA256(true)
	e.procesar()
	s := e.subida(id)
	if s.estado == "SUBIDO" {
		t.Fatalf("subida = %+v; sin sha256Checksum de Drive no puede quedar SUBIDO", s)
	}
	if s.estado != "ERROR" || s.ultimoError == "" {
		t.Errorf("subida = %+v; quiero ERROR con motivo", s)
	}
	if n := e.drv.Llamadas(falso.OpObtener); n < 1 {
		t.Errorf("Obtener = %d; quiero que pida sha256Checksum con files.get", n)
	}

	e2 := nuevoEntorno(t)
	e2.conectar()
	id2, _ := e2.registrar(7)
	e2.procesar()
	if s := e2.subida(id2); s.estado != "SUBIDO" {
		t.Errorf("con sha256 de Drive: subida = %+v; quiero SUBIDO", s)
	}
}

// RF-25 integridad: antes de subir se verifica el archivo local (tamaño y sha256).
func TestSubidor_ArchivoFaltanteOAlterado(t *testing.T) {
	casos := []struct {
		nombre  string
		estrago func(ruta string, contenido []byte) error
		quiero  string
	}{
		{"faltante", func(ruta string, _ []byte) error { return os.Remove(ruta) }, "archivo_faltante"},
		{"mismo tamaño, otro contenido", func(ruta string, c []byte) error {
			o := append([]byte(nil), c...)
			o[len(o)/2] ^= 0xFF
			return os.WriteFile(ruta, o, 0o600)
		}, "archivo_alterado"},
		{"otro tamaño", func(ruta string, c []byte) error { return os.WriteFile(ruta, c[:len(c)-1], 0o600) }, "archivo_alterado"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			e.conectar()
			id, contenido := e.registrar(7)
			if err := c.estrago(filepath.Join(e.dirBackups, e.backup(7).archivo), contenido); err != nil {
				t.Fatal(err)
			}
			e.procesar()
			s := e.subida(id)
			if s.estado != "ERROR" || s.ultimoError != c.quiero {
				t.Fatalf("subida = %+v; quiero ERROR %s", s, c.quiero)
			}
			if e.drv.CantidadArchivos() != 0 {
				t.Error("subió un archivo alterado o faltante")
			}
			if e.procesar() {
				t.Error("reintentó solo")
			}
		})
	}
}

// RF-25 cola: una subida a la vez, la más nueva primero.
func TestSubidor_UnaSubidaALaVez_MasNuevaPrimero(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	ids := map[int64]int64{}
	for _, turno := range []int64{5, 6, 7} {
		ids[turno], _ = e.registrar(turno)
		e.reloj.Avanzar(time.Minute)
	}
	estados := func() [3]string {
		return [3]string{e.subida(ids[5]).estado, e.subida(ids[6]).estado, e.subida(ids[7]).estado}
	}
	for i, quiero := range [][3]string{
		{"PENDIENTE", "PENDIENTE", "SUBIDO"},
		{"PENDIENTE", "SUBIDO", "SUBIDO"},
		{"SUBIDO", "SUBIDO", "SUBIDO"},
	} {
		if !e.procesar() {
			t.Fatalf("pasada %d: ProcesarSiguiente = false", i+1)
		}
		if got := estados(); got != quiero {
			t.Fatalf("pasada %d: estados (turnos 5,6,7) = %v; quiero %v", i+1, got, quiero)
		}
	}
	if e.procesar() {
		t.Error("ProcesarSiguiente con la cola vacía = true")
	}
}

// RN-21 (T-NUE-91): la copia que llega a Drive queda en el registro, hecha por «Sistema».
func TestSubidor_AuditaCopiaSubida_RN21(t *testing.T) {
	e := nuevoEntorno(t)
	e.conectar()
	e.registrar(7)
	aud := auditoria.NuevoServicio(e.reloj, e.base, auditoria.AccionBackupSubido)
	d := e.deps(aud)
	d.DispositivoID = 1
	if _, err := servicio.Nuevo(d).ProcesarSiguiente(conCaja(t)); err != nil {
		t.Fatal(err)
	}
	f := auditoria.FiltroConsulta{Desde: e.reloj.Ahora().Add(-time.Hour), Hasta: e.reloj.Ahora().Add(time.Hour), Accion: auditoria.AccionBackupSubido, Limite: 10}
	p, err := aud.Consultar(t.Context(), f)
	if err != nil || len(p.Entradas) != 1 || p.Entradas[0].Accion != "BACKUP_SUBIDO" || p.Entradas[0].Usuario.Nombre != "Sistema" {
		t.Fatalf("registro = %+v, %v", p.Entradas, err)
	}
}
