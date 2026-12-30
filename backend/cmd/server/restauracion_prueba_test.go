package main

import (
	"testing"
	"time"

	"pos/backend/internal/backups"
)

// RF-25: una restauración que termina bien queda registrada y apaga el aviso mensual; una que falla, no.
func TestRestaurarBackup_RegistraLaPruebaMensual(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)
	var out, errOut bufferSeguro
	if err := runCrearBackup(t.Context(), entorno(env),
		nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &out, &errOut); err != nil {
		t.Fatalf("crear-backup: %v", err)
	}
	ruta := archivosBackup(t, dirBackups)[0]
	pendiente := func() bool {
		t.Helper()
		p, err := backups.AvisoRestauracionPrueba(dir, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		return p
	}

	if err := runRestaurarBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, "otra frase"),
		[]string{ruta}, &out, &errOut); err == nil {
		t.Fatal("restauró con otra frase")
	}
	if !pendiente() {
		t.Error("una restauración fallida apagó el aviso")
	}
	if err := runRestaurarBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct),
		[]string{ruta}, &out, &errOut); err != nil {
		t.Fatalf("restaurar: %v\n%s", err, errOut.String())
	}
	if pendiente() {
		t.Error("después de restaurar bien, la prueba mensual sigue pendiente")
	}
}
