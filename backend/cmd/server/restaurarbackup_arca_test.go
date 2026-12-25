package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// RF-74, RNF-11, RF-09 (auditoría 2026-12-25, I37; ADR 0066): una copia de otro modo de ARCA dejaría el sistema sin
// arrancar. Se avisa antes de instalarla, sin tocar nada y con el comando que cambia el modo.
func TestRestaurarBackup_CopiaDeOtroModoDeARCA(t *testing.T) {
	const comando = "sudo POS_ARCA="
	for _, c := range []struct {
		nombre, copia, pc string
		quiero            []string // vacío = restaura
		sinComando        bool
	}{
		{"copia de producción en PC de prueba", "produccion", "homologacion",
			[]string{"producción", "No se tocó nada", "desde la carpeta del paquete con que instalaste", comando + "produccion scripts/instalar.sh"}, false},
		{"copia de prueba en PC de producción", "homologacion", "produccion", []string{"de prueba", "No se tocó nada"}, true},
		{"copia de una versión anterior en PC de producción", "", "produccion", []string{"de prueba", "No se tocó nada"}, true},
		{"mismo modo", "homologacion", "homologacion", nil, true},
		{"comando a mano, sin el modo del servicio", "produccion", "", nil, true},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			env, dir, viejo := backupDePrueba(t)
			b := abrirBase(t, dir)
			q := `INSERT OR REPLACE INTO entorno_arca (id, entorno, actualizado_en) VALUES (1, '` + c.copia + `', '` + fechaEntorno + `')`
			if c.copia == "" {
				q = `DELETE FROM entorno_arca`
			}
			for _, q := range []string{q, `INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at)
				VALUES ('VentaConfirmada', '{}', 'PENDIENTE', 0, '` + fechaEntorno + `', '` + fechaEntorno + `')`} {
				if _, err := b.Escritor().ExecContext(t.Context(), q); err != nil {
					t.Fatal(err)
				}
			}
			if err := b.Cerrar(); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(viejo); err != nil {
				t.Fatal(err)
			}
			var out, errOut bufferSeguro
			if err := runCrearBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &out, &errOut); err != nil {
				t.Fatalf("crear-backup: %v\n%s", err, errOut.String())
			}
			paquete := archivosBackup(t, filepath.Dir(viejo))[0]
			antes, err := os.Stat(filepath.Join(dir, "pos.db"))
			if err != nil {
				t.Fatal(err)
			}

			getenv := func(k string) string { // sin entorno(): pondría «falso» donde el caso pide vacío
				if k == "POS_ARCA" {
					return c.pc
				}
				return env[k]
			}
			var sal, salErr bufferSeguro
			err = runRestaurarBackup(t.Context(), getenv, nuevoLectorFalso(pinBueno, frasePruebaAct), []string{paquete}, &sal, &salErr)
			despues, errStat := os.Stat(filepath.Join(dir, "pos.db"))
			if errStat != nil {
				t.Fatal(errStat)
			}
			if len(c.quiero) == 0 {
				if err != nil {
					t.Fatalf("restaurar = %v\n%s", err, salErr.String())
				}
				return
			}
			if err == nil {
				t.Errorf("restauró una copia con la que el sistema no arranca:\n%s", sal.String())
			}
			if !os.SameFile(antes, despues) {
				t.Error("cambió la base")
			}
			for _, s := range c.quiero {
				if !strings.Contains(salErr.String(), s) {
					t.Errorf("no dice %q:\n%s", s, salErr.String())
				}
			}
			if c.sinComando && strings.Contains(salErr.String(), comando) {
				t.Errorf("propone sacar de producción la PC:\n%s", salErr.String())
			}
			if quedan, _ := filepath.Glob(filepath.Join(dir, ".restauracion-*")); len(quedan) > 0 {
				t.Errorf("quedó la copia descifrada: %q", quedan)
			}
		})
	}
}
