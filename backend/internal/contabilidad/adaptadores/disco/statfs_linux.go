// Package disco mide el espacio de la partición donde vive la base (RF-75).
package disco

import (
	"fmt"
	"syscall"
)

// Statfs es el adaptador real del puerto Disco (statfs de Linux). Es local: no sale a la red.
type Statfs struct{}

// Espacio devuelve el espacio libre para un usuario común (Bavail) y el total de la partición de ruta.
func (Statfs) Espacio(ruta string) (libre, total uint64, err error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(ruta, &st); err != nil {
		return 0, 0, fmt.Errorf("medir el disco: %w", err)
	}
	bs := uint64(st.Bsize)
	return uint64(st.Bavail) * bs, uint64(st.Blocks) * bs, nil
}
