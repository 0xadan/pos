package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"pos/backend/internal/backups"
	"pos/backend/internal/shared/usuarios"
)

// RF-74, RNF-11 (auditoría 2026-12-25, I35): si no se puede restaurar, la terminal dice qué falló; la frase se puede
// reintentar.
func TestRestaurarBackup_DiceQueFallo(t *testing.T) {
	env, dir, paquete := backupDePrueba(t)
	sano, err := os.ReadFile(paquete)
	if err != nil {
		t.Fatal(err)
	}
	cortado := filepath.Join(dir, "cortado.posbkp")
	if err := os.WriteFile(cortado, sano[:len(sano)/2], 0o600); err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		nombre     string
		ruta       string
		respuestas []string
		quiero     string
		veces      int
		lecturas   int
	}{
		{"PIN malo", paquete, []string{"9999", frasePruebaAct}, "PIN incorrecto.", 1, 1},
		{"frase mala tres veces", paquete, []string{pinBueno, "mala una", "", "mala tres", frasePruebaAct}, "Esa frase no abre la copia.", 3, 4},
		{"archivo cortado", cortado, []string{pinBueno, frasePruebaAct, frasePruebaAct}, "El archivo de la copia está dañado", 1, 2},
		{"cancelado", paquete, []string{pinBueno}, "Se canceló", 1, 2},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			lector := nuevoLectorFalso(c.respuestas...)
			var out, errOut bufferSeguro
			if err := runRestaurarBackup(t.Context(), entorno(env), lector, []string{c.ruta}, &out, &errOut); err == nil {
				t.Fatal("restauró igual")
			}
			if n := strings.Count(errOut.String(), c.quiero); n != c.veces {
				t.Errorf("«%s» salió %d veces; quiero %d\nstderr:\n%s", c.quiero, n, c.veces, errOut.String())
			}
			if n := len(lector.lecturas()); n != c.lecturas {
				t.Errorf("lecturas = %d; quiero %d: %q", n, c.lecturas, lector.lecturas())
			}
			verificarSinSecretosEnSalida(t, "stderr", errOut.String(), frasePruebaAct, "mala una", "mala tres")
		})
	}

	t.Run("la frase bien al segundo intento restaura", func(t *testing.T) {
		var out, errOut bufferSeguro
		if err := runRestaurarBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, "mala una", frasePruebaAct),
			[]string{paquete}, &out, &errOut); err != nil {
			t.Fatalf("restaurar = %v\n%s", err, errOut.String())
		}
	})
}

func TestTextoFallaRestaurar(t *testing.T) {
	for _, c := range []struct {
		err    error
		quiero string
	}{
		{fmt.Errorf("escribir: %w", syscall.ENOSPC), "No hay lugar en el disco"},
		{backups.ErrFormato, "está dañado"},
		{usuarios.ErrPINBloqueado{Hasta: time.Now()}, "Demasiados intentos"},
		{errSinTerminal, "desde una terminal"},
		{io.EOF, "Se canceló"},
		{&errInicio{"Falta la carpeta.", errors.New("detalle interno")}, "Falta la carpeta."},
		{errors.New("detalle interno"), "No se pudo restaurar la copia."},
		{errRestauracionSinConfirmar, ""}, // ya lo dijo al preguntar
	} {
		s := textoFallaRestaurar(c.err)
		if !strings.Contains(s, c.quiero) || (c.quiero == "") != (s == "") || strings.Contains(s, "detalle interno") {
			t.Errorf("%v: %q; quiero «%s»", c.err, s, c.quiero)
		}
	}
}
