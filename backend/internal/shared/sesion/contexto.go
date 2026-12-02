package sesion

import "context"

// Dispositivo es la pantalla emparejada (tabla dispositivo).
type Dispositivo struct {
	ID     int64
	Nombre string
	Tipo   string
}

// claveDispositivo es la clave de contexto propia del paquete: nadie de
// afuera puede inyectar un dispositivo con otra clave.
type claveDispositivo struct{}

// ConDispositivo devuelve un contexto hijo con el dispositivo de la sesión.
func ConDispositivo(ctx context.Context, d Dispositivo) context.Context {
	return context.WithValue(ctx, claveDispositivo{}, d)
}

// DispositivoDe devuelve el dispositivo de la sesión, si el pedido pasó por Exigir.
func DispositivoDe(ctx context.Context) (Dispositivo, bool) {
	d, ok := ctx.Value(claveDispositivo{}).(Dispositivo)
	return d, ok
}
