package main

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// RF-74, RNF-12: con el servidor prendido el comando no restaura: la caja seguiría cobrando en la base vieja, ya
// borrada, y esas ventas se perderían al reiniciar. Corta antes de pedir el PIN y nombra el script que lo apaga.
func TestRestaurarBackup_ConElServidorPrendidoNoToca(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)
	sembrarVentaEnN(t, env, dir)
	var out, errOut bufferSeguro
	if err := runCrearBackup(t.Context(), entorno(env),
		nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &out, &errOut); err != nil {
		t.Fatalf("crear-backup: %v", err)
	}
	ruta := archivosBackup(t, dirBackups)[0]

	e := arrancar(t, env)
	envPrendido := maps.Clone(env)
	envPrendido["POS_DIRECCION"] = e.addr
	antes, err := os.Stat(filepath.Join(dir, "pos.db"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		script string
		args   []string
	}{
		{"scripts/restaurar.sh", []string{ruta}},
		{"scripts/volver-atras.sh", []string{"--volver-atras", ruta}},
	} {
		var out, errOut bufferSeguro
		if err := runRestaurarBackup(t.Context(), entorno(envPrendido), nuevoLectorFalso(), c.args, &out, &errOut); err == nil {
			t.Errorf("%v con el servidor prendido: restauró igual\n%s", c.args, out.String())
		}
		if s := errOut.String(); !strings.Contains(s, "Primero apagá el sistema") || !strings.Contains(s, c.script) {
			t.Errorf("%v: aviso = %q; quiero «Primero apagá el sistema» y %s", c.args, s, c.script)
		}
		despues, err := os.Stat(filepath.Join(dir, "pos.db"))
		if err != nil {
			t.Fatal(err)
		}
		if !os.SameFile(antes, despues) {
			t.Fatalf("%v: cambió la base con el servidor prendido", c.args)
		}
	}

	// Apagado, el mismo comando restaura y suelta el puerto.
	apagar(t, e)
	var ok, okErr bufferSeguro
	if err := runRestaurarBackup(t.Context(), entorno(envPrendido), nuevoLectorFalso(pinBueno, frasePruebaAct),
		[]string{ruta}, &ok, &okErr); err != nil {
		t.Fatalf("con el servidor apagado = %v\n%s", err, okErr.String())
	}
	apagar(t, arrancar(t, envPrendido))
}
