package servicio

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// GuardarFotoCelular deja la foto rápida que mandó el celular (RF-56, RN-29). Registra su clave en la misma transacción:
// la misma foto mandada de nuevo no pisa una que se haya puesto después (nueva = false).
func (s *Servicio) GuardarFotoCelular(ctx context.Context, a dominio.Anotacion, datos []byte) (nueva bool, err error) {
	a.Tipo = dominio.AnotacionFoto
	if err := anotacionValida(ctx, a); err != nil {
		return false, err
	}
	v, err := dominio.ValidarFoto(datos)
	if err != nil {
		return false, err
	}
	h := sha256.Sum256(fmt.Appendf(nil, "foto-v1|%d|%x", a.ProductoID, sha256.Sum256(datos)))
	_, err = s.fijarFoto(ctx, a.ProductoID, v, nil, nil, func(tx db.Ejecutor, p dominio.Producto, fijar func() error) error {
		var err error
		nueva, err = s.conClaveTx(ctx, tx, a, hex.EncodeToString(h[:]), func(int64, time.Time) error {
			if !p.Activo {
				return dominio.ErrProductoDeBaja
			}
			return fijar()
		})
		return err
	})
	return nueva && err == nil, err
}
