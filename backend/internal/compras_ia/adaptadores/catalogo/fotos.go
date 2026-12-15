package catalogo

import (
	"context"
	"errors"

	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
)

// Fotos implementa servicio.FotosCatalogo sobre el servicio del catálogo
// (RF-56) y traduce sus errores a los de compras_ia.
type Fotos struct{ svc *catservicio.Servicio }

var _ servicio.FotosCatalogo = (*Fotos)(nil)

// NuevoFotos arma el puente de fotos.
func NuevoFotos(svc *catservicio.Servicio) *Fotos { return &Fotos{svc: svc} }

// FotoActual devuelve la foto vigente del producto.
func (f *Fotos) FotoActual(ctx context.Context, productoID int64) (servicio.FotoActual, error) {
	l, err := f.svc.LeerFoto(ctx, productoID)
	if err != nil {
		return servicio.FotoActual{}, traducirFoto(err)
	}
	return servicio.FotoActual{Nombre: l.Nombre, Formato: l.Formato, Bytes: l.Bytes}, nil
}

// ReemplazarFotoSi guarda png como foto vigente si la actual sigue siendo anterior.
func (f *Fotos) ReemplazarFotoSi(ctx context.Context, productoID int64, anterior string, png []byte) (servicio.FotoGuardada, error) {
	g, err := f.svc.ReemplazarFotoSi(ctx, productoID, anterior, png)
	if err != nil {
		return servicio.FotoGuardada{}, traducirFoto(err)
	}
	return servicio.FotoGuardada{Nombre: g.Nombre, Formato: g.Formato, Ancho: g.Ancho, Alto: g.Alto}, nil
}

func traducirFoto(err error) error {
	switch {
	case errors.Is(err, catservicio.ErrSinFoto):
		return dominio.ErrSinFoto
	case errors.Is(err, catservicio.ErrFotoCambio):
		return dominio.ErrFotoCambio
	case errors.Is(err, catdominio.ErrNoExiste):
		return dominio.ErrProductoNoExiste
	}
	return err
}
