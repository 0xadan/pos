package sqlite

import "fmt"

// Propósitos (AAD) del cifrado: copiado a otro CUIT o servicio, no se descifra.

// PropositoCert es el AAD del certificado: "fiscal.cert:cuit=<c>".
func PropositoCert(cuit string) string { return fmt.Sprintf("fiscal.cert:cuit=%s", cuit) }

// PropositoClave es el AAD de la clave privada: "fiscal.clave:cuit=<c>".
func PropositoClave(cuit string) string { return fmt.Sprintf("fiscal.clave:cuit=%s", cuit) }

// PropositoTA es el AAD del TA: "fiscal.ta:cuit=<c>:servicio=<s>".
func PropositoTA(cuit, servicio string) string {
	return fmt.Sprintf("fiscal.ta:cuit=%s:servicio=%s", cuit, servicio)
}
