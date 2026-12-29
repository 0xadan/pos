// T-AND1-01 tanda 2: restaurar desvincula los celulares; la vuelta automática de una actualización fallida, no
// (RF-74, RN-21, CP-104, plan «Datos»).
//
// Contrato: el detalle de RESTAURAR_BACKUP y VOLVER_ATRAS (modo manual) lleva "celulares_desvinculados": 2.
package main

import (
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

// dosCelulares vincula dos, deja a Ana operando uno y devuelve sus cookies.
func (p pcConCelulares) dosCelulares() []*telefono {
	p.t.Helper()
	ana := p.ana()
	uno, dos := p.telefono(), p.telefono()
	uno.vincular(p.codigo(), "Celu de Ana")
	dos.vincular(p.codigo(), "Del Dueño")
	uno.entrar(ana, "4321")
	return []*telefono{uno, dos}
}

const celularesVivos = `SELECT count(*) FROM dispositivo WHERE tipo = 'PWA'
	AND (activo = 1 OR deleted_at IS NULL OR token_hash IS NOT NULL OR operador_usuario_id IS NOT NULL)`

// revisarDesvinculados arranca tras restaurar y mira celulares, «Caja PC» y la auditoría.
func revisarDesvinculados(t *testing.T, env map[string]string, dir string, tels []*telefono, caja, accion string) {
	t.Helper()
	e := arrancar(t, env)
	defer apagar(t, e)
	for i, tel := range tels {
		s, b := tel.pedir("GET", "/api/celular/sesion", nil)
		quiereError(t, "celular "+itoa(int64(i+1))+" tras restaurar", s, b, http.StatusUnauthorized, "celular_no_vinculado", "")
	}
	if n := consultar(t, dir, "SELECT count(*) FROM dispositivo WHERE tipo = 'PWA'"); n != 2 {
		t.Errorf("filas PWA = %d; quiero las 2, de baja", n)
	}
	if n := consultar(t, dir, celularesVivos); n != 0 {
		t.Errorf("quedaron %d celulares sin dar de baja", n)
	}
	if n := consultar(t, dir, "SELECT count(*) FROM dispositivo WHERE nombre = 'Caja PC' AND activo = 1 AND deleted_at IS NULL AND token_hash = ?", caja); n != 1 {
		t.Error("cambió «Caja PC»")
	}
	var det map[string]any
	d := texto(t, dir, "SELECT coalesce(detalle_json, '{}') FROM log_auditoria WHERE accion = ? ORDER BY id DESC LIMIT 1", accion)
	if err := json.Unmarshal([]byte(d), &det); err != nil || det["celulares_desvinculados"] != float64(2) {
		t.Errorf("detalle de %s = %s; quiero celulares_desvinculados 2", accion, d)
	}
}

func TestRestaurar_PorTerminalDesvincula(t *testing.T) {
	for _, caso := range []struct {
		nombre, accion string
		volverAtras    bool
	}{
		{"restaurar-backup", AccionRestaurarBackup, false},
		{"--volver-atras", AccionVolverAtras, true},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			env, dir := envCelulares(t)
			crearDirBackups(t, dir)
			p := arrancarCelulares(t, env, dir)
			tels := p.dosCelulares()
			caja := texto(t, dir, "SELECT token_hash FROM dispositivo WHERE nombre = 'Caja PC'")
			apagar(t, p.e)
			var out, errOut bufferSeguro
			if err := runCrearBackup(t.Context(), entorno(env),
				nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &out, &errOut); err != nil {
				t.Fatalf("crear-backup: %v", err)
			}
			args := []string{archivosBackup(t, filepath.Join(dir, "backups"))[0]}
			if caso.volverAtras {
				simularMigracionFutura(t, filepath.Join(dir, "pos.db"))
				args = append([]string{"--volver-atras"}, args...)
			}
			if err := runRestaurarBackup(t.Context(), entorno(env),
				nuevoLectorFalso(pinBueno, frasePruebaAct), args, &out, &errOut); err != nil {
				t.Fatalf("restaurar: %v\n%s\n%s", err, out.String(), errOut.String())
			}
			revisarDesvinculados(t, env, dir, tels, caja, caso.accion)
		})
	}
}

func TestRestaurar_DesdeLaPantallaDesvincula(t *testing.T) {
	env, dir := envCelulares(t)
	crearDirBackups(t, dir)
	p := arrancarCelulares(t, env, dir)
	tels := p.dosCelulares()
	caja := texto(t, dir, "SELECT token_hash FROM dispositivo WHERE nombre = 'Caja PC'")
	r := recupera{cajaOperador: p.cajaOperador, e: p.e, env: env}
	r.cargarFrase()
	s, b := r.post("/api/backups", map[string]any{"pin": pinBueno})
	var c struct {
		ID int64 `json:"id"`
	}
	if s != http.StatusAccepted || json.Unmarshal(b, &c) != nil {
		t.Fatalf("copiar = %d %s", s, b)
	}
	s, b = r.preparar(c.ID, pinBueno, fraseCopias)
	var pre struct {
		ID string `json:"restauracion_id"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &pre) != nil {
		t.Fatalf("preparar = %d %s", s, b)
	}
	if s, b := r.confirmar(pre.ID, "recuperar"); s != http.StatusAccepted {
		t.Fatalf("confirmar = %d %s", s, b)
	}
	r.esperarApagado()
	revisarDesvinculados(t, env, dir, tels, caja, AccionRestaurarBackup)
}

// RN-21: si la restauración no se puede auditar, no se instala nada y los celulares siguen vinculados.
func TestRestaurar_SinAuditoriaNoDesvincula(t *testing.T) {
	env, dir := envCelulares(t)
	crearDirBackups(t, dir)
	p := arrancarCelulares(t, env, dir)
	tels := p.dosCelulares()
	apagar(t, p.e)
	base, err := db.AbrirExistenteSinMigrar(t.Context(), filepath.Join(dir, "pos.db"))
	if err != nil {
		t.Fatal(err)
	}
	// El disparador viaja en la copia: la base restaurada tampoco puede auditar.
	_, err = base.Escritor().ExecContext(t.Context(), "CREATE TRIGGER falla_prueba BEFORE INSERT ON log_auditoria "+
		"WHEN NEW.accion = '"+AccionRestaurarBackup+"' BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END")
	if errCierre := base.Cerrar(); err != nil || errCierre != nil {
		t.Fatal(err, errCierre)
	}
	var out, errOut bufferSeguro
	if err := runCrearBackup(t.Context(), entorno(env),
		nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &out, &errOut); err != nil {
		t.Fatalf("crear-backup: %v", err)
	}
	args := []string{archivosBackup(t, filepath.Join(dir, "backups"))[0]}
	if err := runRestaurarBackup(t.Context(), entorno(env),
		nuevoLectorFalso(pinBueno, frasePruebaAct), args, &out, &errOut); err == nil {
		t.Fatal("restauró sin auditar")
	}
	e := arrancar(t, env)
	defer apagar(t, e)
	for _, tel := range tels {
		if s, b := tel.pedir("GET", "/api/celular/sesion", nil); s != http.StatusOK {
			t.Errorf("sesión tras la restauración fallida = %d %s", s, b)
		}
	}
	if n := consultar(t, dir, "SELECT count(*) FROM dispositivo WHERE tipo = 'PWA' AND activo = 1 AND token_hash IS NOT NULL"); n != 2 {
		t.Errorf("celulares vinculados = %d; quiero 2", n)
	}
}

// La vuelta automática de una actualización fallida usa una copia de minutos antes: los celulares siguen.
func TestActualizacionRevertida_ConservaLosCelulares(t *testing.T) {
	env, dir := envCelulares(t)
	crearDirBackups(t, dir)
	p := arrancarCelulares(t, env, dir)
	tels := p.dosCelulares()
	apagar(t, p.e)

	estadoFIFO, ordenFIFO := filepath.Join(dir, "estado.fifo"), filepath.Join(dir, "orden.fifo")
	abrir := func(ruta string) *os.File {
		t.Helper()
		if err := syscall.Mkfifo(ruta, 0o600); err != nil {
			t.Fatal(err)
		}
		f, err := os.OpenFile(ruta, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = f.Close() })
		return f
	}
	fEstado, fOrden := abrir(estadoFIFO), abrir(ordenFIFO)
	var out, errOut bufferSeguro
	fin := make(chan error, 1)
	go func() {
		fin <- runActualizarGuardia(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct),
			[]string{"--estado", estadoFIFO, "--orden", ordenFIFO, "--nueva-version", "2.0.0-rota"}, &out, &errOut)
	}()
	lineas := make(chan string, 8)
	go func() {
		sc := bufio.NewScanner(fEstado)
		for sc.Scan() {
			lineas <- sc.Text()
		}
	}()
	esperar := func() {
		t.Helper()
		select {
		case <-lineas:
		case <-time.After(15 * time.Second):
			t.Fatalf("la guardia no contestó\n%s", errOut.String())
		}
	}
	mandar := func(orden string) {
		t.Helper()
		if _, err := fOrden.WriteString(orden + "\n"); err != nil {
			t.Fatal(err)
		}
	}
	esperar() // AUTORIZADO
	mandar("RESPALDAR")
	esperar() // LISTO
	mandar("REVERTIR")
	esperar() // REVERTIDO
	select {
	case err := <-fin:
		if err != nil {
			t.Fatalf("guardia = %v\n%s", err, errOut.String())
		}
	case <-time.After(15 * time.Second):
		t.Fatal("la guardia no terminó")
	}

	e := arrancar(t, env)
	defer apagar(t, e)
	for _, tel := range tels {
		if s, b := tel.pedir("GET", "/api/celular/sesion", nil); s != http.StatusOK {
			t.Errorf("sesión tras revertir = %d %s", s, b)
		}
	}
	if op := tels[0].operador(); op == nil || op["nombre"] != "Ana" {
		t.Errorf("Ana ya no está en su celular: %v", op)
	}
}
