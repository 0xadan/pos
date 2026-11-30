package cifrado

import (
	"fmt"
	"io/fs"
	"os"
	"syscall"
)

// uidProceso es la costura del uid efectivo del proceso (P1): las pruebas la
// reemplazan para simular un dueño ajeno sin ser root.
var uidProceso = os.Geteuid

// uidDeInfo devuelve el dueño (uid) de un fs.FileInfo de Linux.
func uidDeInfo(info fs.FileInfo) (int, bool) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return int(st.Uid), true
}

// VerificarCarpetaPrivada exige una carpeta (no enlace) del uid del proceso
// sin ninguno de los bits sinBits. Si no existe, el error cumple
// errors.Is(err, fs.ErrNotExist).
func VerificarCarpetaPrivada(ruta string, sinBits fs.FileMode) error {
	info, err := os.Lstat(ruta)
	if err != nil {
		return fmt.Errorf("revisar la carpeta %s: %w", ruta, err)
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return fmt.Errorf("%s es un enlace, no una carpeta", ruta)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s no es una carpeta", ruta)
	}
	if uid, ok := uidDeInfo(info); !ok || uid != uidProceso() {
		return fmt.Errorf("%w: %s es de otro usuario", ErrPermisos, ruta)
	}
	if p := info.Mode().Perm(); p&sinBits != 0 {
		return fmt.Errorf("%w: %s tiene %04o", ErrPermisos, ruta, p)
	}
	return nil
}

// VerificarArchivoPrivado exige un archivo común del uid del proceso, sin bits
// de grupo ni de otros. Mira el archivo ya abierto (fstat), sin carreras.
func VerificarArchivoPrivado(f *os.File) error {
	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("revisar %s: %w", f.Name(), err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s no es un archivo común", f.Name())
	}
	if uid, ok := uidDeInfo(info); !ok || uid != uidProceso() {
		return fmt.Errorf("%w: %s es de otro usuario", ErrPermisos, f.Name())
	}
	if p := info.Mode().Perm(); p&0o077 != 0 {
		return fmt.Errorf("%w: %s tiene %04o", ErrPermisos, f.Name(), p)
	}
	return nil
}
