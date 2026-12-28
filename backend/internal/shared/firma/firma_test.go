package firma_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/shared/firma"
	"pos/backend/internal/shared/registro"
)

const contrasena = registro.Secreto("contraseña de la clave")

// parDePrueba crea una clave, la abre y devuelve el firmante y las claves públicas de su línea.
func parDePrueba(t *testing.T) (firma.Privada, firma.Publicas, []byte) {
	t.Helper()
	archivo, linea, err := firma.NuevaClave(contrasena)
	if err != nil {
		t.Fatal(err)
	}
	priv, err := firma.AbrirClave(archivo, contrasena)
	if err != nil {
		t.Fatal(err)
	}
	pubs, err := firma.LeerPublicas([]byte("# comentario\n\n" + linea + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	return priv, pubs, archivo
}

// RF-74 RNF-04 (ADR 0138): la firma buena pasa; la de otro paquete, la hecha con otra clave y un paquete cambiado
// después de firmar no.
func TestFirmarYVerificar_B021(t *testing.T) {
	priv, pubs, archivo := parDePrueba(t)
	otraPriv, otraPubs, _ := parDePrueba(t)
	paquete := []byte("el paquete de la versión nueva")
	fir, err := firma.Firmar(priv, bytes.NewReader(paquete))
	if err != nil {
		t.Fatal(err)
	}
	if err := firma.Verificar(pubs, bytes.NewReader(paquete), fir); err != nil {
		t.Fatalf("firma buena = %v", err)
	}
	firOtro, _ := firma.Firmar(priv, strings.NewReader("otro paquete"))
	firAjena, _ := firma.Firmar(otraPriv, bytes.NewReader(paquete))
	cambiado := append([]byte(nil), paquete...)
	cambiado[0] ^= 1
	for nombre, c := range map[string]struct{ paquete, firma []byte }{
		"firma de otro paquete":     {paquete, firOtro},
		"firma con otra clave":      {paquete, firAjena},
		"paquete cambiado":          {cambiado, fir},
		"firma vacía":               {paquete, nil},
		"firma que no es una firma": {paquete, []byte("hola")},
		"firma cortada":             {paquete, fir[:20]},
	} {
		if err := firma.Verificar(pubs, bytes.NewReader(c.paquete), c.firma); !errors.Is(err, firma.ErrNoCoincide) {
			t.Errorf("%s = %v; quiero ErrNoCoincide", nombre, err)
		}
	}
	// Con dos líneas (cambio de clave) vale cualquiera de las dos.
	if err := firma.Verificar(append(otraPubs, pubs...), bytes.NewReader(paquete), fir); err != nil {
		t.Errorf("con dos claves instaladas = %v", err)
	}
	if bytes.Contains(archivo, []byte(contrasena)) {
		t.Error("el archivo de la clave lleva la contraseña")
	}
}

// RNF-04 (ADR 0138): la clave privada va cifrada; con otra contraseña o el archivo tocado no abre.
func TestAbrirClave_Rechazos_B021(t *testing.T) {
	_, _, archivo := parDePrueba(t)
	if _, err := firma.AbrirClave(archivo, "otra contraseña"); !errors.Is(err, firma.ErrContrasena) {
		t.Errorf("otra contraseña = %v; quiero ErrContrasena", err)
	}
	if _, err := firma.AbrirClave([]byte("{}"), contrasena); !errors.Is(err, firma.ErrArchivo) {
		t.Errorf("archivo que no es una clave = %v; quiero ErrArchivo", err)
	}
	for _, mal := range []string{"", "# nada\n", "pos-ed25519 cortita\n", "ssh-ed25519 AAAA\n"} {
		if _, err := firma.LeerPublicas([]byte(mal)); !errors.Is(err, firma.ErrArchivo) {
			t.Errorf("LeerPublicas(%q) = %v; quiero ErrArchivo", mal, err)
		}
	}
}
