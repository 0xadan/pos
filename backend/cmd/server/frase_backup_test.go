// CP-44 RNF-04 RNF-11 RN-07 RN-21 (T-PC6-14, ADR 0063): con el servidor entero, la frase se carga una vez y el
// Cierre Z hace su backup sin pedirla; sin frase el Z cierra igual y avisa.
package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/backups"
	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/backups/servicio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
)

type backupDelZ struct {
	Estado        string `json:"estado"`
	Texto         string `json:"texto"`
	FraseIgnorada bool   `json:"frase_ignorada"`
}

// cerrarTurno abre y cierra un turno por API y devuelve el backup que informa el Z.
func (p *procesoCaja) cerrarTurno(extra map[string]any) backupDelZ {
	p.t.Helper()
	p.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), http.StatusCreated)
	cuerpo := map[string]any{"contado_efectivo_centavos": 2_000_000, "esperado_visto_centavos": 2_000_000}
	for k, v := range extra {
		cuerpo[k] = v
	}
	var z struct {
		Backup backupDelZ `json:"backup"`
	}
	if err := json.Unmarshal(p.post("/api/caja/turno/cierre-z", cuerpo, http.StatusOK), &z); err != nil {
		p.t.Fatal(err)
	}
	return z.Backup
}

func TestCierreZ_FraseCargadaUnaVez(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)
	p := arrancarCaja(t, env, dir)
	const frase = "CENTINELA ñandú del molino"

	// Sin frase cargada: el Z cierra igual y avisa.
	if b := p.cerrarTurno(nil); b != (backupDelZ{Estado: "SIN_FRASE", Texto: "No se hizo: faltó la contraseña de las copias"}) {
		t.Errorf("Z sin frase: backup = %+v", b)
	}
	if s, b := p.c.pedir("GET", "/api/salud/avisos", nil, nil); s != http.StatusOK || !strings.Contains(string(b), "BACKUP_NO_CREADO") {
		t.Errorf("avisos después del Z sin frase = %d %s; quiero BACKUP_NO_CREADO", s, b)
	}

	// H12 (RNF-04): sin frase cargada, una frase escrita en el Z no se usa: nadie fija la frase por el cierre.
	if b := p.cerrarTurno(map[string]any{"frase_backup": "CENTINELA colada"}); b != (backupDelZ{Estado: "SIN_FRASE", Texto: "No se hizo: faltó la contraseña de las copias"}) {
		t.Errorf("Z con frase escrita y ninguna cargada: backup = %+v; quiero SIN_FRASE", b)
	}
	p.post("/api/backups/frase", map[string]any{"pin": pinBueno, "frase": frase, "confirmacion": "otra"}, http.StatusBadRequest)
	p.post("/api/backups/frase", map[string]any{"pin": pinBueno, "frase": frase, "confirmacion": frase}, http.StatusNoContent)

	if b := p.cerrarTurno(nil); b != (backupDelZ{Estado: "LOCAL", Texto: "Copia local creada"}) {
		t.Errorf("Z con la frase cargada: backup = %+v", b)
	}
	// RF-25: con un backup hecho y sin prueba de restauración en el último mes, salud lo avisa.
	if s, b := p.c.pedir("GET", "/api/salud/avisos", nil, nil); s != http.StatusOK || !strings.Contains(string(b), "RESTAURACION_SIN_PROBAR") {
		t.Errorf("avisos con un backup sin probar = %d %s; quiero RESTAURACION_SIN_PROBAR", s, b)
	}
	// El Dueño la probó en otra PC y lo anota con su PIN: el aviso se apaga (ADR 0085). Con el PIN mal, no.
	// Cargar la frase con el PIN lo dejó verificado (ADR 0133): el PIN malo se prueba después de salir.
	p.post("/api/operador/salir", map[string]any{}, http.StatusOK)
	for _, c := range []struct {
		pin    string
		status int
		avisa  bool
	}{{"0000", http.StatusForbidden, true}, {pinBueno, http.StatusNoContent, false}} {
		p.post("/api/backups/prueba-restauracion", map[string]any{"pin": c.pin}, c.status)
		if _, b := p.c.pedir("GET", "/api/salud/avisos", nil, nil); strings.Contains(string(b), "RESTAURACION_SIN_PROBAR") != c.avisa {
			t.Errorf("avisos tras anotar la prueba con PIN %s = %s; quiero el aviso: %v", c.pin, b, c.avisa)
		}
	}
	// RNF-04: la respuesta no dice si la frase escrita es la cargada (el Cajero también cierra turnos).
	for _, escrita := range []string{"CENTINELA otra", frase} {
		if b := p.cerrarTurno(map[string]any{"frase_backup": escrita}); b != (backupDelZ{Estado: "LOCAL", Texto: "Copia local creada"}) {
			t.Errorf("Z con una frase escrita de más: backup = %+v", b)
		}
	}
	apagar(t, p.e)

	bkps := archivosBackup(t, dirBackups)
	if len(bkps) != 3 {
		t.Fatalf("backups = %v; quiero 3", bkps)
	}
	for _, r := range bkps {
		destino := filepath.Join(t.TempDir(), "nueva")
		if err := backups.Restaurar(t.Context(), r, destino, "CENTINELA otra"); !errors.Is(err, backups.ErrFrase) {
			t.Errorf("con otra frase = %v; quiero ErrFrase", err)
		}
		if err := backups.Restaurar(t.Context(), r, destino, frase); err != nil {
			t.Fatalf("con la frase cargada = %v", err)
		}
		b := abrirBase(t, filepath.Join(destino, "datos"))
		var n int
		if err := b.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM caja_turno WHERE estado = 'CERRADO'").Scan(&n); err != nil || n < 2 {
			t.Errorf("turnos cerrados en la copia = %d (%v); quiero 2 o más", n, err)
		}
	}
	verificarSinSecretosEnSalida(t, "log del servidor", p.e.stderr.String(), "CENTINELA", pinBueno)
	verificarSinSecretosEnAuditoria(t, abrirBase(t, dir), "CENTINELA", pinBueno)
}

// Sección 13, paso 4: el primer crear-backup deja la frase cargada; el segundo no la pide. Ilegible, la pide y la
// reemplaza; si lo que falla es la base, corta sin reemplazar nada.
func TestCrearBackupCLI_DejaLaFraseCargada(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)
	correr := func(pines ...string) (string, string, error) {
		var out, errOut bufferSeguro
		err := runCrearBackup(t.Context(), entorno(env), nuevoLectorFalso(pines...), &out, &errOut)
		verificarSinSecretosEnSalida(t, "salida", out.String()+errOut.String(), frasePruebaAct, "otra frase", pinBueno)
		return out.String(), errOut.String(), err
	}
	abre := func(n int, frase string) {
		t.Helper()
		bk := archivosBackup(t, dirBackups)
		if len(bk) != n {
			t.Fatalf("backups = %d; quiero %d", len(bk), n)
		}
		buenos := 0
		for _, r := range bk {
			if backups.Restaurar(t.Context(), r, filepath.Join(t.TempDir(), "x"), registro.Secreto(frase)) == nil {
				buenos++
			}
		}
		if buenos == 0 {
			t.Errorf("ningún backup abre con %d paquetes", n)
		}
	}
	ejecutar := func(q string) {
		t.Helper()
		b := abrirBase(t, dir)
		if _, err := b.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
		if err := b.Cerrar(); err != nil {
			t.Fatal(err)
		}
	}

	if _, _, err := correr(pinBueno, " con espacio", " con espacio"); !errors.Is(err, dominio.ErrFraseInvalida) {
		t.Errorf("frase inválida = %v; quiero ErrFraseInvalida", err)
	}
	if out, _, err := correr(pinBueno, frasePruebaAct, frasePruebaAct); err != nil || !strings.Contains(out, "Frase cargada") {
		t.Fatalf("primer crear-backup = %v, %q", err, out)
	}
	abre(1, frasePruebaAct)
	if _, _, err := correr(pinBueno); err != nil { // el lector falso falla si le piden más
		t.Fatalf("segundo crear-backup con la frase cargada = %v; no tiene que pedirla", err)
	}
	abre(2, frasePruebaAct)

	ejecutar("UPDATE secreto SET valor_cifrado = 'v1:AAAA' WHERE proposito = '" + cifrado.PropositoClaveFrase + "'")
	if _, errOut, err := correr(pinBueno, "otra frase", "otra frase"); err != nil || !strings.Contains(errOut, "no se puede leer") {
		t.Fatalf("con la clave ilegible = %v, %q", err, errOut)
	}
	abre(3, "otra frase")
	b := abrirBase(t, dir)
	rows, err := b.Lector().QueryContext(t.Context(), "SELECT detalle_json FROM log_auditoria WHERE entidad = 'backup_frase' ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var aud []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			t.Fatal(err)
		}
		aud = append(aud, d)
	}
	if strings.Join(aud, ",") != `{"ajuste":"cargada"},{"ajuste":"cambiada"}` {
		t.Errorf("auditoría de la frase = %v", aud)
	}
	verificarSinSecretosEnAuditoria(t, b, frasePruebaAct, "otra frase", pinBueno)
}

// Una falla al leer la base no es una clave ilegible: crear-backup corta y no pide ni reemplaza la frase.
func TestClaveFraseParaBackup_FallaDeLaBase(t *testing.T) {
	_, dir := envMigrada(t)
	b := abrirBase(t, dir)
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}
	lector := nuevoLectorFalso("otra frase", "otra frase")
	var out, errOut bufferSeguro
	cf, err := claveFraseParaBackup(t.Context(), &arranque{base: b, clave: cifrado.ClaveAleatoria()}, lector, servicio.Autoria{UsuarioID: 1, AutorizadoPor: 1, DispositivoID: 1}, &out, &errOut)
	if err == nil || cf != nil || errors.Is(err, dominio.ErrFraseIlegible) {
		t.Errorf("con la base cerrada = %v; quiero el error de la base", err)
	}
	if n := len(lector.lecturas()); n != 0 {
		t.Errorf("pidió la frase %d veces; quiero 0", n)
	}
}

// RNF-11: restaurar avisa que rige la frase de la época del backup, solo si la base la trae cargada.
func TestRestaurarBackup_AvisaQueFraseRige(t *testing.T) {
	for _, cargada := range []bool{true, false} {
		env, dir := envMigrada(t)
		fijarPINPrevio(t, env)
		dirBackups := crearDirBackups(t, dir)
		var out, errOut bufferSeguro
		if err := runCrearBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &out, &errOut); err != nil {
			t.Fatal(err)
		}
		ruta := archivosBackup(t, dirBackups)[0]
		if !cargada { // un backup sin frase cargada, como los de antes de T-PC6-14
			b := abrirBase(t, dir)
			if _, err := b.Escritor().ExecContext(t.Context(), "DELETE FROM secreto WHERE proposito = ?", cifrado.PropositoClaveFrase); err != nil {
				t.Fatal(err)
			}
			clave, err := cifrado.CargarClave(filepath.Join(dir, "secretos"))
			if err != nil {
				t.Fatal(err)
			}
			if ruta, err = backups.Crear(t.Context(), backups.Config{DirDatos: dir, DirConfig: env["POS_DIR_CONFIG"],
				DirSecretos: filepath.Join(dir, "secretos"), DirBackups: dirBackups}, clave, registro.Secreto(frasePruebaAct), 0); err != nil {
				t.Fatal(err)
			}
			if err := b.Cerrar(); err != nil {
				t.Fatal(err)
			}
		}
		var salida bufferSeguro
		if err := runRestaurarBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct), []string{ruta}, &salida, &errOut); err != nil {
			t.Fatalf("restaurar = %v\n%s", err, errOut.String())
		}
		if got := strings.Contains(salida.String(), txtFraseRestaurada); got != cargada {
			t.Errorf("cargada = %v: aviso = %v\n%s", cargada, got, salida.String())
		}
	}
}
