// RNF-04, T-PC1-04 (a), problema P1 del plan: costura del uid del proceso
// para simular un dueño ajeno sin ser root. Solo existe en las pruebas.
package cifrado

import "testing"

// FijarUIDProceso hace que el paquete crea que el proceso corre con uid
// mientras dura la prueba. Las pruebas que la usan no corren en paralelo.
func FijarUIDProceso(t testing.TB, uid int) {
	t.Helper()
	anterior := uidProceso
	uidProceso = func() int { return uid }
	t.Cleanup(func() { uidProceso = anterior })
}
