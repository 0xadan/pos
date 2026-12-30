// Package operador lleva en el contexto quién opera la caja en un pedido
// (RF-32, RN-21). No depende de ningún otro paquete del proyecto, así lo
// pueden usar usuarios, permisos y los módulos sin ciclos.
package operador

import (
	"context"
	"errors"
)

// ErrSinOperador: en un celular no hay nadie elegido (o el Dueño venció). En la caja no se usa: ahí, sin Cajero, opera
// el Dueño.
var ErrSinOperador = errors.New("sin operador")

// Roles de un operador (usuario.rol). El Encargado opera solo desde un celular (RF-99).
const (
	RolDueno     = "DUENO"
	RolCajero    = "CAJERO"
	RolEncargado = "ENCARGADO"
)

// Operador es quien está operando un dispositivo.
type Operador struct {
	UsuarioID       int64
	Rol             string // "DUENO", "CAJERO" o "ENCARGADO"
	DispositivoID   int64
	DuenoVerificado bool // el Dueño entró con su PIN en este dispositivo
}

type claveCtx struct{}

// Con devuelve un contexto con el operador (pisa al anterior).
func Con(ctx context.Context, op Operador) context.Context {
	return context.WithValue(ctx, claveCtx{}, op)
}

// De devuelve el operador del contexto; ok es false si no hay.
func De(ctx context.Context) (Operador, bool) {
	op, ok := ctx.Value(claveCtx{}).(Operador)
	return op, ok
}

// ID devuelve el usuario operador del momento o defecto si no hay operador
// (workers, subcomandos, pruebas viejas).
func ID(ctx context.Context, defecto int64) int64 {
	if op, ok := De(ctx); ok && op.UsuarioID != 0 {
		return op.UsuarioID
	}
	return defecto
}
