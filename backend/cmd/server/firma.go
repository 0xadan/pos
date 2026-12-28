package main

// Subcomandos de la firma de las actualizaciones (ADR 0138, RF-74). No abren la base ni leen la configuración del
// local: firma-clave y firmar-paquete corren en la PC donde se arman los paquetes; verificar-paquete, en la del local,
// con el programa ya instalado.

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"

	"pos/backend/internal/shared/firma"
	"pos/backend/internal/shared/registro"
)

const (
	subcomandoFirmaClave       = "firma-clave"
	subcomandoFirmarPaquete    = "firmar-paquete"
	subcomandoVerificarPaquete = "verificar-paquete"

	// rutaPublicaInstalada es la clave pública de la PC del local (la pone instalar.sh; root, 0644).
	rutaPublicaInstalada = "/etc/pos/firma-actualizaciones.pub"

	minContrasenaFirma = 8

	txtUsoFirmaClave       = "Uso: pos-server firma-clave nueva [--salida <archivo>]"
	txtUsoFirmarPaquete    = "Uso: pos-server firmar-paquete [--clave <archivo>] <paquete.tar.gz>"
	txtUsoVerificarPaquete = "Uso: pos-server verificar-paquete [--publica <archivo>] <paquete.tar.gz> <paquete.tar.gz.firma>"
)

// rutaClavePorDefecto es donde queda la clave privada: en la carpeta del usuario, fuera del repositorio.
func rutaClavePorDefecto(getenv func(string) string) string {
	return filepath.Join(getenv("HOME"), ".config", "pos", "firma-actualizaciones.clave")
}

// flagsDeFirma lee la única bandera de un subcomando de firma y exige la cantidad de argumentos.
func flagsDeFirma(nombre, bandera, porDefecto, uso string, args []string, posicionales int, stderr io.Writer) (string, []string, error) {
	fs := flag.NewFlagSet(nombre, flag.ContinueOnError)
	fs.SetOutput(stderr)
	valor := fs.String(bandera, porDefecto, "")
	if err := fs.Parse(args); err != nil {
		return "", nil, err
	}
	if fs.NArg() != posicionales || *valor == "" {
		fmt.Fprintln(stderr, uso)
		return "", nil, errArgumentos
	}
	return *valor, fs.Args(), nil
}

// dentroDelRepositorio dice si la ruta cae en una copia del código del POS.
func dentroDelRepositorio(ruta string) bool {
	abs, err := filepath.Abs(ruta)
	if err != nil {
		return false
	}
	for dir := filepath.Dir(abs); ; dir = filepath.Dir(dir) {
		_, errGit := os.Stat(filepath.Join(dir, ".git"))
		_, errMod := os.Stat(filepath.Join(dir, "backend", "go.mod"))
		if errGit == nil && errMod == nil {
			return true
		}
		if dir == filepath.Dir(dir) {
			return false
		}
	}
}

// pedirContrasena lee la contraseña de la clave de firma sin eco.
func pedirContrasena(ctx context.Context, lector LectorPIN, mensaje string, stderr io.Writer) (registro.Secreto, error) {
	c, err := lector.LeerPIN(ctx, mensaje)
	if errors.Is(err, errSinTerminal) {
		fmt.Fprintln(stderr, "La contraseña de la clave de firma se escribe en una terminal.")
	}
	return c, err
}

func runFirmaClave(ctx context.Context, getenv func(string) string, lector LectorPIN, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] != "nueva" {
		fmt.Fprintln(stderr, txtUsoFirmaClave)
		return errArgumentos
	}
	salida, _, err := flagsDeFirma(subcomandoFirmaClave, "salida", rutaClavePorDefecto(getenv), txtUsoFirmaClave, args[1:], 0, stderr)
	if err != nil {
		return err
	}
	if dentroDelRepositorio(salida) {
		fmt.Fprintln(stderr, "La clave de firma no puede quedar dentro del repositorio. Elegí otra carpeta.")
		return errors.New("la clave de firma quedaría dentro del repositorio")
	}
	for _, r := range []string{salida, salida + ".pub"} {
		if _, err := os.Lstat(r); !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(stderr, "Ya hay un archivo en %s. No se pisa: movelo o elegí otro con --salida.\n", r)
			return errors.New("ya hay una clave de firma")
		}
	}
	c1, err := pedirContrasena(ctx, lector, "Contraseña nueva para la clave de firma (no se muestra):", stderr)
	if err != nil {
		return err
	}
	if utf8.RuneCountInString(string(c1)) < minContrasenaFirma {
		fmt.Fprintf(stderr, "La contraseña tiene que tener al menos %d caracteres.\n", minContrasenaFirma)
		return errors.New("contraseña de firma corta")
	}
	c2, err := pedirContrasena(ctx, lector, "Repetí la contraseña:", stderr)
	if err != nil {
		return err
	}
	if c1 != c2 {
		fmt.Fprintln(stderr, "Las dos contraseñas no coinciden.")
		return errors.New("las contraseñas de firma no coinciden")
	}
	archivo, linea, err := firma.NuevaClave(c1)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(salida), 0o700); err != nil {
		return err
	}
	if err := crearArchivo(salida, archivo, 0o600); err != nil {
		return err
	}
	if err := crearArchivo(salida+".pub", []byte(linea+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Clave de firma creada en %s\n", salida)
	fmt.Fprintf(stdout, "Clave pública (%s.pub):\n%s\n", salida, linea)
	fmt.Fprintln(stdout, "Guardá una copia de la clave y su contraseña fuera de esta PC. Si se pierden, hay que crear otra y cambiarla a mano en la PC del local.")
	return nil
}

// crearArchivo escribe un archivo nuevo: si ya existe, falla.
func crearArchivo(ruta string, contenido []byte, modo os.FileMode) error {
	f, err := os.OpenFile(ruta, os.O_WRONLY|os.O_CREATE|os.O_EXCL, modo)
	if err != nil {
		return err
	}
	_, errEscribir := f.Write(contenido)
	if err := errors.Join(errEscribir, f.Sync(), f.Close()); err != nil {
		_ = os.Remove(ruta)
		return err
	}
	return nil
}

func runFirmarPaquete(ctx context.Context, getenv func(string) string, lector LectorPIN, args []string, stdout, stderr io.Writer) error {
	clave, resto, err := flagsDeFirma(subcomandoFirmarPaquete, "clave", rutaClavePorDefecto(getenv), txtUsoFirmarPaquete, args, 1, stderr)
	if err != nil {
		return err
	}
	archivo, err := os.ReadFile(clave)
	if err != nil {
		fmt.Fprintf(stderr, "No se pudo leer la clave de firma en %s.\n", clave)
		return err
	}
	paquete, err := os.Open(resto[0])
	if err != nil {
		fmt.Fprintf(stderr, "No se pudo leer el paquete %s.\n", resto[0])
		return err
	}
	defer paquete.Close()
	contrasena, err := pedirContrasena(ctx, lector, "Contraseña de la clave de firma:", stderr)
	if err != nil {
		return err
	}
	priv, err := firma.AbrirClave(archivo, contrasena)
	if err != nil {
		if errors.Is(err, firma.ErrContrasena) {
			fmt.Fprintln(stderr, "Esa contraseña no abre la clave de firma.")
		} else {
			fmt.Fprintln(stderr, "No se pudo abrir la clave de firma:", err)
		}
		return err
	}
	defer clear(priv)
	contenido, err := firma.Firmar(priv, paquete)
	if err != nil {
		return err
	}
	destino := resto[0] + ".firma"
	if err := os.WriteFile(destino, contenido, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Paquete firmado: %s\n", destino)
	return nil
}

func runVerificarPaquete(args []string, stdout, stderr io.Writer) error {
	publica, resto, err := flagsDeFirma(subcomandoVerificarPaquete, "publica", rutaPublicaInstalada, txtUsoVerificarPaquete, args, 2, stderr)
	if err != nil {
		return err
	}
	contenido, err := os.ReadFile(publica)
	var pubs firma.Publicas
	if err == nil {
		pubs, err = firma.LeerPublicas(contenido)
	}
	if err != nil {
		fmt.Fprintf(stderr, "No se pudo leer la clave pública en %s.\n", publica)
		return err
	}
	fir, err := os.ReadFile(resto[1])
	if err != nil {
		fmt.Fprintf(stderr, "Falta la firma del paquete (%s).\n", resto[1])
		return err
	}
	paquete, err := os.Open(resto[0])
	if err != nil {
		fmt.Fprintf(stderr, "No se pudo leer el paquete %s.\n", resto[0])
		return err
	}
	defer paquete.Close()
	if err := firma.Verificar(pubs, paquete, fir); err != nil {
		if errors.Is(err, firma.ErrNoCoincide) {
			fmt.Fprintln(stderr, "La firma no corresponde a este paquete: no lo armaste vos o se cambió después de firmarlo.")
		}
		return err
	}
	fmt.Fprintln(stdout, "La firma del paquete es correcta.")
	return nil
}
