package diagnostico

import (
	"context"
	"time"
)

// Esqueleto (tanda A): las funciones devuelven Resultado vacío hasta implementarlas.

func ChequearImpresora(sis Sistema, impresora string) Resultado { return Resultado{} }
func ChequearReglaUdev(sis Sistema) Resultado                   { return Resultado{} }
func ChequearGrupos(sis Sistema, usuario string, u Unidad) Resultado {
	return Resultado{}
}
func ChequearCUPS(ctx context.Context, sis Sistema) Resultado { return Resultado{} }
func ChequearPermisos(sis Sistema, r Rutas, usuario string) Resultado {
	return Resultado{}
}
func ChequearReloj(ctx context.Context, sis Sistema) Resultado { return Resultado{} }
func ChequearEspacio(sis Sistema, datos string) Resultado      { return Resultado{} }
func ChequearEscritura(sis Sistema, datos string) Resultado    { return Resultado{} }
func ChequearRAM(sis Sistema, u Unidad, m Medicion, errCarga error) Resultado {
	return Resultado{}
}
func ChequearBusqueda(m Medicion, errCarga error) Resultado { return Resultado{} }
func ChequearUltimoBackup(sis Sistema, dir string, ahora time.Time) Resultado {
	return Resultado{}
}
func ChequearUPS(ctx context.Context, sis Sistema) Resultado { return Resultado{} }
func ChequearModoARCA(u Unidad, getenv func(string) string) Resultado {
	return Resultado{}
}

// ParsearUnidad lee la salida de `systemctl show pos.service -p LoadState -p User
// -p SupplementaryGroups -p Environment -p MainPID`.
func ParsearUnidad(salida string) Unidad { return Unidad{} }
