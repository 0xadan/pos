package servicio

import (
	"context"
	"errors"
	"fmt"
	"pos/backend/internal/shared/dinero"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// ABM de proveedores (RF-66, criterio 19): nombre único entre activos sin
// distinguir mayúsculas (resolución 9), CUIT opcional sin guiones
// (resolución 6) que puede repetirse, sin auditoría. Se pueden dar de baja
// aunque tengan productos.

// Proveedor devuelve un proveedor (también de baja).
func (s *Servicio) Proveedor(ctx context.Context, id int64) (dominio.Proveedor, error) {
	return s.repo.LeerProveedor(ctx, s.base.Lector(), id)
}

// Proveedores lista los proveedores en orden de id; con incluirBajas,
// también los de baja.
func (s *Servicio) Proveedores(ctx context.Context, incluirBajas bool) ([]dominio.Proveedor, error) {
	return s.repo.ListarProveedores(ctx, s.base.Lector(), incluirBajas)
}

// sinProveedorRepetido revisa que ningún otro proveedor activo (distinto de
// excepto) tenga el nombre.
func (s *Servicio) sinProveedorRepetido(ctx context.Context, tx db.Ejecutor, nombre string, excepto int64) error {
	ps, err := s.repo.ListarProveedores(ctx, tx, false)
	if err != nil {
		return err
	}
	for _, p := range ps {
		if p.ID != excepto && dominio.MismoNombre(p.Nombre, nombre) {
			return dominio.ErrNombreRepetido
		}
	}
	return nil
}

// CrearProveedor da de alta un proveedor.
func (s *Servicio) CrearProveedor(ctx context.Context, d dominio.DatosProveedor) (dominio.Proveedor, error) {
	d, err := dominio.ValidarProveedor(d)
	if err != nil {
		return dominio.Proveedor{}, err
	}
	var p dominio.Proveedor
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := s.sinProveedorRepetido(ctx, tx, d.Nombre, 0); err != nil {
			return err
		}
		id, err := s.repo.InsertarProveedor(ctx, tx, d, s.ahora())
		if err != nil {
			return err
		}
		p, err = s.repo.LeerProveedor(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.Proveedor{}, fmt.Errorf("crear proveedor: %w", err)
	}
	return p, nil
}

// ModificarProveedor reemplaza los datos del proveedor (PUT completo).
func (s *Servicio) ModificarProveedor(ctx context.Context, id int64, d dominio.DatosProveedor) (dominio.Proveedor, error) {
	d, err := dominio.ValidarProveedor(d)
	if err != nil {
		return dominio.Proveedor{}, err
	}
	var p dominio.Proveedor
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		actual, err := s.repo.LeerProveedor(ctx, tx, id)
		if err != nil {
			return err
		}
		if actual.Activo {
			if err := s.sinProveedorRepetido(ctx, tx, d.Nombre, id); err != nil {
				return err
			}
		}
		if err := s.repo.ActualizarProveedor(ctx, tx, id, d, s.ahora()); err != nil {
			return err
		}
		p, err = s.repo.LeerProveedor(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.Proveedor{}, fmt.Errorf("modificar proveedor %d: %w", id, err)
	}
	return p, nil
}

// GuardarImpuestosProveedor recuerda la preferencia de impuestos del proveedor
// (RF-92). Mismo control de existencia que ModificarProveedor; sin auditoría.
func (s *Servicio) GuardarImpuestosProveedor(ctx context.Context, id int64, pref dominio.PreferenciaImpuestos) (dominio.Proveedor, error) {
	if err := dominio.ValidarPreferenciaImpuestos(pref); err != nil {
		return dominio.Proveedor{}, err
	}
	var p dominio.Proveedor
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.repo.LeerProveedor(ctx, tx, id); err != nil {
			return err
		}
		if err := s.repo.ActualizarImpuestosProveedor(ctx, tx, id, pref, s.ahora()); err != nil {
			return err
		}
		var err error
		p, err = s.repo.LeerProveedor(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.Proveedor{}, fmt.Errorf("guardar impuestos del proveedor %d: %w", id, err)
	}
	return p, nil
}

// GuardarPedidoMinimoProveedor guarda el pedido mínimo del proveedor, o lo borra con nil (RF-66).
// Mismo control de existencia que ModificarProveedor; sin auditoría.
func (s *Servicio) GuardarPedidoMinimoProveedor(ctx context.Context, id int64, minimo *dinero.Centavos) (dominio.Proveedor, error) {
	if minimo != nil {
		if err := dominio.ValidarPedidoMinimo(*minimo); err != nil {
			return dominio.Proveedor{}, err
		}
	}
	var p dominio.Proveedor
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.repo.LeerProveedor(ctx, tx, id); err != nil {
			return err
		}
		if err := s.repo.ActualizarPedidoMinimoProveedor(ctx, tx, id, minimo, s.ahora()); err != nil {
			return err
		}
		var err error
		p, err = s.repo.LeerProveedor(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.Proveedor{}, fmt.Errorf("guardar pedido mínimo del proveedor %d: %w", id, err)
	}
	return p, nil
}

// BajaProveedor da de baja un proveedor, aunque tenga productos (sus
// productos lo conservan). Dar de baja uno ya dado de baja no hace nada.
func (s *Servicio) BajaProveedor(ctx context.Context, id int64) error {
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		p, err := s.repo.LeerProveedor(ctx, tx, id)
		if err != nil || !p.Activo {
			return err
		}
		ahora := s.ahora()
		return s.repo.FijarBajaProveedor(ctx, tx, id, &ahora, ahora)
	})
	if err != nil {
		return fmt.Errorf("baja de proveedor %d: %w", id, err)
	}
	return nil
}

// ReactivarProveedor reactiva un proveedor si su nombre no choca con otro activo.
func (s *Servicio) ReactivarProveedor(ctx context.Context, id int64) error {
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		p, err := s.repo.LeerProveedor(ctx, tx, id)
		if err != nil || p.Activo {
			return err
		}
		if err := s.sinProveedorRepetido(ctx, tx, p.Nombre, id); err != nil {
			return err
		}
		return s.repo.FijarBajaProveedor(ctx, tx, id, nil, s.ahora())
	})
	if err != nil {
		return fmt.Errorf("reactivar proveedor %d: %w", id, err)
	}
	return nil
}

// proveedorActivo exige que el proveedor exista y esté activo (resolución 2:
// solo cuando proveedor_id cambia).
func (s *Servicio) proveedorActivo(ctx context.Context, tx db.Ejecutor, id int64) error {
	p, err := s.repo.LeerProveedor(ctx, tx, id)
	if errors.Is(err, dominio.ErrNoExiste) {
		return dominio.DatosInvalidos("Ese proveedor no existe.")
	}
	if err != nil {
		return err
	}
	if !p.Activo {
		return dominio.ErrProveedorDeBaja
	}
	return nil
}
