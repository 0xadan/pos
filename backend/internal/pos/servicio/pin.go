package servicio

import (
	"context"
	"strings"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
)

// autorizarDueno pide el PIN del Dueño para una acción de RN-21. Con el Dueño
// verificado en el dispositivo no hace falta escribirlo; si no, un PIN vacío
// devuelve faltante (el aviso propio de cada acción).
func (s *Servicio) autorizarDueno(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto, faltante error) (int64, error) {
	if strings.TrimSpace(string(pin)) == "" && !(s.pin != nil && s.pin.DuenoVerificado(ctx)) {
		return 0, faltante
	}
	if s.pin == nil {
		return 0, dominio.ErrFaltaDueno
	}
	return s.pin.VerificarDueno(ctx, accion, operadorID, dispositivoID, pin)
}

// esCajero dice si quien opera el pedido es un Cajero.
func esCajero(ctx context.Context) bool {
	op, ok := operador.De(ctx)
	return ok && op.Rol == operador.RolCajero
}

// PermisoCajero es una acción de RN-21 que un cajero puede tener habilitada sin el PIN del Dueño.
type PermisoCajero string

const (
	PermisoDescuentos   PermisoCajero = "descuentos"
	PermisoAbrirCajon   PermisoCajero = "abrir_cajon"
	PermisoDevoluciones PermisoCajero = "devoluciones"
)

// permisosCajero es la parte del puerto del PIN que sabe de permisos por cajero; sin ella nadie tiene ninguno.
type permisosCajero interface {
	CajeroPuede(ctx context.Context, q db.Ejecutor, p PermisoCajero) (bool, error)
}

// autorizacionRN21 es cómo quedó autorizada una acción: con el PIN del Dueño (dueno) o por el permiso del cajero.
type autorizacionRN21 struct {
	dueno      *int64 // autorizado_por; nil si fue por permiso
	porPermiso bool
}

// cajeroPuede dice si quien opera tiene el permiso; q nil = lector.
func (s *Servicio) cajeroPuede(ctx context.Context, q db.Ejecutor, p PermisoCajero) (bool, error) {
	v, ok := s.pin.(permisosCajero)
	if !ok {
		return false, nil
	}
	return v.CajeroPuede(ctx, q, p)
}

// autorizarConPermiso es autorizarDueno para las acciones que un cajero puede tener habilitadas. Solo vale sin PIN
// escrito: un PIN se verifica siempre, como cualquier otro.
func (s *Servicio) autorizarConPermiso(ctx context.Context, permiso PermisoCajero, accion string, operadorID, dispositivoID int64,
	pin registro.Secreto, faltante error) (autorizacionRN21, error) {
	if strings.TrimSpace(string(pin)) == "" {
		puede, err := s.cajeroPuede(ctx, nil, permiso)
		if err != nil || puede {
			return autorizacionRN21{porPermiso: puede}, err
		}
	}
	id, err := s.autorizarDueno(ctx, accion, operadorID, dispositivoID, pin, faltante)
	if err != nil {
		return autorizacionRN21{}, err
	}
	return autorizacionRN21{dueno: &id}, nil
}

// revalidarPermiso vuelve a mirar el permiso dentro de la transacción de la acción: sacarlo rige al instante.
func (s *Servicio) revalidarPermiso(ctx context.Context, tx db.Ejecutor, a autorizacionRN21, p PermisoCajero, faltante error) error {
	if !a.porPermiso {
		return nil
	}
	puede, err := s.cajeroPuede(ctx, tx, p)
	if err == nil && !puede {
		return faltante
	}
	return err
}
