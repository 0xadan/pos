package servicio

import (
	"context"
	"errors"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
)

// Códigos de barras (RF-34): varios por producto NORMAL, con pack y precio
// de pack opcional. Un código nunca se repite (es la clave), tampoco con uno
// de un producto dado de baja. Quitar es DELETE real (ADR 0007). Cada
// cambio del precio de pack (alta con precio, cambio de precio o de unidades
// de un pack con precio, quita, movida) deja
// PRECIO_PACK_CAMBIADO en la misma transacción, sin HISTORIAL_PRECIO (RN-21,
// resolución 11, decisiones del Dueño en la parte b).

// detallePack es el detalle_json de PRECIO_PACK_CAMBIADO.
// Las unidades van en null cuando el producto no tenía o no se queda con el
// código (alta, quitar y cada lado de una movida).
type detallePack struct {
	Codigo           string           `json:"codigo"`
	Anterior         *dinero.Centavos `json:"valor_anterior_centavos"`
	Nuevo            *dinero.Centavos `json:"valor_nuevo_centavos"`
	UnidadesAnterior *int64           `json:"unidades_anterior"`
	UnidadesNueva    *int64           `json:"unidades_nueva"`
}

// cambioPack es una auditoría de pack por escribir: el producto al que se
// le cambió el precio de pack.
type cambioPack struct {
	productoID                      int64
	anterior, nuevo                 *dinero.Centavos
	unidadesAnterior, unidadesNueva *int64
}

// destinoDeCodigo exige que el producto que recibe un código exista, esté
// activo y sea NORMAL (criterio 13). Si no existe, noExiste es el error.
func (s *Servicio) destinoDeCodigo(ctx context.Context, tx db.Ejecutor, id int64, noExiste error) error {
	p, err := s.repo.LeerProducto(ctx, tx, id)
	if errors.Is(err, dominio.ErrNoExiste) {
		return noExiste
	}
	if err != nil {
		return err
	}
	if !p.Activo {
		return dominio.ErrProductoDeBaja
	}
	if p.Tipo != dominio.TipoNormal {
		return dominio.DatosInvalidos("Solo los productos normales llevan códigos de barras.")
	}
	return nil
}

// auditarPack resuelve el actor (sin PIN del Dueño, falta_dueno) y escribe
// una PRECIO_PACK_CAMBIADO por cambio, en orden. Sin cambios no hace nada.
// El precio de un pack lo cambia solo el Dueño, como cualquier precio: con
// un Cajero devuelve ErrPackSoloDueno y la transacción no guarda nada.
func (s *Servicio) auditarPack(ctx context.Context, tx db.Ejecutor, codigo string, cambios []cambioPack) error {
	if len(cambios) == 0 {
		return nil
	}
	if op, ok := operador.De(ctx); ok && op.Rol != operador.RolDueno {
		return dominio.ErrPackSoloDueno
	}
	quien, err := s.actor(ctx, tx)
	if err != nil {
		return err
	}
	for _, c := range cambios {
		pid := c.productoID
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     quien.UsuarioID,
			DispositivoID: quien.DispositivoID,
			Accion:        AccionPrecioPackCambiado,
			Entidad:       entidadProducto,
			EntidadID:     &pid,
			Detalle:       detallePack{codigo, c.anterior, c.nuevo, c.unidadesAnterior, c.unidadesNueva},
		}); err != nil {
			return err
		}
	}
	return nil
}

// AgregarCodigo agrega un código de barras a un producto NORMAL activo. Con
// precio de pack, se audita.
func (s *Servicio) AgregarCodigo(ctx context.Context, productoID int64, codigo string, d dominio.DatosCodigoBarra) (dominio.CodigoBarra, error) {
	if err := dominio.ValidarCodigoBarra(codigo); err != nil {
		return dominio.CodigoBarra{}, err
	}
	if err := dominio.ValidarPack(d); err != nil {
		return dominio.CodigoBarra{}, err
	}
	var c dominio.CodigoBarra
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := s.destinoDeCodigo(ctx, tx, productoID, dominio.ErrNoExiste); err != nil {
			return err
		}
		if _, err := s.repo.LeerCodigo(ctx, tx, codigo); err == nil {
			return dominio.ErrCodigoBarraRepetido
		} else if !errors.Is(err, dominio.ErrNoExiste) {
			return err
		}
		var cambios []cambioPack
		if d.PrecioPackCentavos != nil {
			cambios = append(cambios, cambioPack{productoID, nil, d.PrecioPackCentavos, nil, &d.UnidadesPorPack})
		}
		ahora := s.ahora()
		if err := s.repo.InsertarCodigo(ctx, tx, dominio.CodigoBarra{
			Codigo: codigo, ProductoID: productoID, DatosCodigoBarra: d, CreatedAt: ahora, UpdatedAt: ahora,
		}); err != nil {
			return err
		}
		if err := s.auditarPack(ctx, tx, codigo, cambios); err != nil {
			return err
		}
		var err error
		c, err = s.repo.LeerCodigo(ctx, tx, codigo)
		return err
	})
	if err != nil {
		return dominio.CodigoBarra{}, fmt.Errorf("agregar código %s al producto %d: %w", codigo, productoID, err)
	}
	return c, nil
}

// ModificarCodigo cambia el pack de un código y, si productoID es otro, lo
// mueve (criterio 12). El destino nuevo tiene que existir, estar activo y
// ser NORMAL; desde un producto dado de baja se puede mover, y cambiarle el
// pack sin moverlo también. Mover un código con precio de pack deja dos
// auditorías: origen (precio → null) y destino (null → precio).
func (s *Servicio) ModificarCodigo(ctx context.Context, codigo string, productoID int64, d dominio.DatosCodigoBarra) (dominio.CodigoBarra, error) {
	if err := dominio.ValidarCodigoBarra(codigo); err != nil {
		return dominio.CodigoBarra{}, err
	}
	if err := dominio.ValidarPack(d); err != nil {
		return dominio.CodigoBarra{}, err
	}
	if productoID <= 0 {
		return dominio.CodigoBarra{}, dominio.DatosInvalidos("Ese producto no existe.")
	}
	var c dominio.CodigoBarra
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		actual, err := s.repo.LeerCodigo(ctx, tx, codigo)
		if err != nil {
			return err
		}
		var cambios []cambioPack
		if productoID != actual.ProductoID {
			if err := s.destinoDeCodigo(ctx, tx, productoID, dominio.DatosInvalidos("Ese producto no existe.")); err != nil {
				return err
			}
			if actual.PrecioPackCentavos != nil {
				cambios = append(cambios, cambioPack{actual.ProductoID, actual.PrecioPackCentavos, nil, &actual.UnidadesPorPack, nil})
			}
			if d.PrecioPackCentavos != nil {
				cambios = append(cambios, cambioPack{productoID, nil, d.PrecioPackCentavos, nil, &d.UnidadesPorPack})
			}
		} else if !dominio.MismoPrecioPack(actual.PrecioPackCentavos, d.PrecioPackCentavos) ||
			(d.PrecioPackCentavos != nil && actual.UnidadesPorPack != d.UnidadesPorPack) {
			// Con precio, cambiar las unidades cambia lo que sale cada una.
			cambios = append(cambios, cambioPack{productoID, actual.PrecioPackCentavos, d.PrecioPackCentavos,
				&actual.UnidadesPorPack, &d.UnidadesPorPack})
		} else if actual.UnidadesPorPack == d.UnidadesPorPack {
			c = actual // nada cambió: no se escribe
			return nil
		}
		nuevo := actual
		nuevo.ProductoID = productoID
		nuevo.DatosCodigoBarra = d
		nuevo.UpdatedAt = s.ahora()
		if err := s.repo.ActualizarCodigo(ctx, tx, nuevo); err != nil {
			return err
		}
		if productoID != actual.ProductoID {
			if err := s.repo.MarcarCambioProducto(ctx, tx, actual.ProductoID, nuevo.UpdatedAt); err != nil {
				return err
			}
		}
		if err := s.auditarPack(ctx, tx, codigo, cambios); err != nil {
			return err
		}
		c, err = s.repo.LeerCodigo(ctx, tx, codigo)
		return err
	})
	if err != nil {
		return dominio.CodigoBarra{}, fmt.Errorf("modificar código %s: %w", codigo, err)
	}
	return c, nil
}

// QuitarCodigo borra un código (DELETE real, ADR 0007), también de un
// producto dado de baja. Si tenía precio de pack, se audita (precio → null).
func (s *Servicio) QuitarCodigo(ctx context.Context, codigo string) error {
	if dominio.ValidarCodigoBarra(codigo) != nil {
		return dominio.ErrNoExiste // un código mal formado no puede estar cargado
	}
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		actual, err := s.repo.LeerCodigo(ctx, tx, codigo)
		if err != nil {
			return err
		}
		var cambios []cambioPack
		if actual.PrecioPackCentavos != nil {
			cambios = append(cambios, cambioPack{actual.ProductoID, actual.PrecioPackCentavos, nil, &actual.UnidadesPorPack, nil})
		}
		if err := s.repo.BorrarCodigo(ctx, tx, codigo); err != nil {
			return err
		}
		if err := s.repo.MarcarCambioProducto(ctx, tx, actual.ProductoID, s.ahora()); err != nil {
			return err
		}
		return s.auditarPack(ctx, tx, codigo, cambios)
	})
	if err != nil {
		return fmt.Errorf("quitar código %s: %w", codigo, err)
	}
	return nil
}
