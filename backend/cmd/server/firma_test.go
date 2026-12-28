package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/shared/firma"
)

const contrasenaFirma = "contraseña de firma 1"

// RF-74 RNF-04 (ADR 0138): firma-clave nueva, firmar-paquete y verificar-paquete, de punta a punta.
func TestSubcomandosDeFirma_B021(t *testing.T) {
	dir := t.TempDir()
	clave := filepath.Join(dir, "claves", "firma.clave")
	paquete := filepath.Join(dir, "pos-1.0.0.tar.gz")
	if err := os.WriteFile(paquete, []byte("paquete"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bufferSeguro
	sin := entorno(map[string]string{"HOME": dir})

	// Contraseña corta o distinta la segunda vez: no se crea nada.
	for _, par := range [][2]string{{"corta", "corta"}, {contrasenaFirma, contrasenaFirma + "x"}} {
		if err := runFirmaClave(t.Context(), sin, nuevoLectorFalso(par[0], par[1]), []string{"nueva", "--salida", clave}, &out, &errOut); err == nil {
			t.Fatalf("firma-clave nueva con %q = nil; quiero error", par)
		}
	}
	if _, err := os.Stat(clave); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("quedó una clave: %v", err)
	}

	if err := runFirmaClave(t.Context(), sin, nuevoLectorFalso(contrasenaFirma, contrasenaFirma), []string{"nueva", "--salida", clave}, &out, &errOut); err != nil {
		t.Fatalf("firma-clave nueva = %v\n%s", err, errOut.String())
	}
	if i, err := os.Stat(clave); err != nil || i.Mode().Perm() != 0o600 {
		t.Fatalf("clave privada: %v %v; quiero 0600", i, err)
	}
	publica := clave + ".pub"
	linea, err := os.ReadFile(publica)
	if err != nil || !strings.HasPrefix(string(linea), "pos-ed25519 ") || !strings.Contains(out.String(), strings.TrimSpace(string(linea))) {
		t.Fatalf("clave pública = %q (%v); salida %q", linea, err, out.String())
	}
	// Nunca pisa una clave que ya está.
	antes, _ := os.ReadFile(clave)
	if err := runFirmaClave(t.Context(), sin, nuevoLectorFalso(contrasenaFirma, contrasenaFirma), []string{"nueva", "--salida", clave}, &out, &errOut); err == nil {
		t.Fatal("pisó una clave existente")
	}
	if despues, _ := os.ReadFile(clave); string(despues) != string(antes) {
		t.Fatal("cambió la clave existente")
	}

	firmar := []string{"--clave", clave, paquete}
	if err := runFirmarPaquete(t.Context(), sin, nuevoLectorFalso("contraseña equivocada"), firmar, &out, &errOut); !errors.Is(err, firma.ErrContrasena) {
		t.Fatalf("contraseña equivocada = %v; quiero ErrContrasena", err)
	}
	if _, err := os.Stat(paquete + ".firma"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("quedó una firma sin la contraseña")
	}
	if err := runFirmarPaquete(t.Context(), sin, nuevoLectorFalso(contrasenaFirma), firmar, &out, &errOut); err != nil {
		t.Fatalf("firmar-paquete = %v\n%s", err, errOut.String())
	}

	verificar := []string{"--publica", publica, paquete, paquete + ".firma"}
	if err := runVerificarPaquete(verificar, &out, &errOut); err != nil {
		t.Fatalf("verificar-paquete = %v\n%s", err, errOut.String())
	}
	if err := os.WriteFile(paquete, []byte("paquete cambiado"), 0o600); err != nil {
		t.Fatal(err)
	}
	errOut = bufferSeguro{}
	if err := runVerificarPaquete(verificar, &out, &errOut); !errors.Is(err, firma.ErrNoCoincide) {
		t.Fatalf("paquete cambiado = %v; quiero ErrNoCoincide", err)
	}
	if !strings.Contains(errOut.String(), "La firma no corresponde a este paquete") {
		t.Errorf("stderr = %q", errOut.String())
	}
	verificarSinSecretosEnSalida(t, "stdout", out.String(), contrasenaFirma)
	verificarSinSecretosEnSalida(t, "stderr", errOut.String(), contrasenaFirma)
}

// ADR 0138: la clave privada no se crea dentro del repositorio.
func TestFirmaClaveNueva_NoEnElRepositorio_B021(t *testing.T) {
	repo := t.TempDir()
	for _, d := range []string{".git", "backend", "claves"} {
		if err := os.Mkdir(filepath.Join(repo, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, "backend", "go.mod"), []byte("module pos/backend\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	clave := filepath.Join(repo, "claves", "firma.clave")
	var out, errOut bufferSeguro
	lector := nuevoLectorFalso(contrasenaFirma, contrasenaFirma)
	if err := runFirmaClave(t.Context(), entorno(nil), lector, []string{"nueva", "--salida", clave}, &out, &errOut); err == nil {
		t.Fatal("creó la clave dentro del repositorio")
	}
	if len(lector.lecturas()) != 0 {
		t.Error("pidió la contraseña antes de rechazar el lugar")
	}
}
