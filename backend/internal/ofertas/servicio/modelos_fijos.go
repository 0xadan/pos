package servicio

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
)

// prefijoSubido marca, en la clave del predeterminado, un modelo subido por el Dueño ("subido:12").
const prefijoSubido = "subido:"

// ModeloFijo es un modelo de cartel del sistema en la pantalla «Modelos».
type ModeloFijo struct {
	Clave           string
	Activo          bool
	SePuedeEliminar bool
}

// EstadoModelosFijos son los modelos del sistema y el que se usa siempre ("" = el último usado).
type EstadoModelosFijos struct {
	Modelos        []ModeloFijo
	Predeterminado string
}

// RepositorioModelosFijos guarda los cambios del Dueño sobre los modelos del sistema (migración 0066).
type RepositorioModelosFijos interface {
	LeerAjusteModelos(ctx context.Context, q db.Ejecutor) (dominio.AjusteModelos, error)
	FijarModeloFijoActivo(ctx context.Context, q db.Ejecutor, clave string, activo bool, ahora time.Time) error
	// FijarPredeterminadoCartel guarda una clave fija, un modelo subido o ninguno (las dos vacías).
	FijarPredeterminadoCartel(ctx context.Context, q db.Ejecutor, clave string, modeloID int64, ahora time.Time) error
}

// ajusteModelos lee los cambios del Dueño; sin la cola cableada no hay ninguno. Un predeterminado subido que ya
// se eliminó no cuenta.
func (s *Servicio) ajusteModelos(ctx context.Context, q db.Ejecutor) (dominio.AjusteModelos, error) {
	if s.cola.repo == nil {
		return dominio.AjusteModelos{}, nil
	}
	return s.cola.repo.LeerAjusteModelos(ctx, q)
}

func estadoModelos(a dominio.AjusteModelos) EstadoModelosFijos {
	e := EstadoModelosFijos{Predeterminado: a.Predeterminado}
	for _, c := range dominio.ModelosFijos {
		e.Modelos = append(e.Modelos, ModeloFijo{Clave: c, Activo: !a.Eliminados[c], SePuedeEliminar: a.SePuedeEliminar(c)})
	}
	return e
}

// ModelosFijos lista los modelos del sistema, también los eliminados.
func (s *Servicio) ModelosFijos(ctx context.Context) (EstadoModelosFijos, error) {
	a, err := s.ajusteModelos(ctx, s.base.Lector())
	return estadoModelos(a), err
}

// cambiarModelos corre un cambio en una transacción y devuelve cómo quedó todo.
func (s *Servicio) cambiarModelos(ctx context.Context, fn func(tx db.Ejecutor, a dominio.AjusteModelos, ahora time.Time) error) (EstadoModelosFijos, error) {
	if s.cola.repo == nil {
		return EstadoModelosFijos{}, errSinCola
	}
	var out EstadoModelosFijos
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		a, err := s.cola.repo.LeerAjusteModelos(ctx, tx)
		if err != nil {
			return err
		}
		if err := fn(tx, a, s.ahora()); err != nil {
			return err
		}
		if a, err = s.cola.repo.LeerAjusteModelos(ctx, tx); err != nil {
			return err
		}
		out = estadoModelos(a)
		return nil
	})
	if err != nil {
		return EstadoModelosFijos{}, fmt.Errorf("modelos de cartel del sistema: %w", err)
	}
	return out, nil
}

func errModeloCartelNoExiste() error {
	return dominio.NuevoError(dominio.CodigoNoExiste, "Ese modelo de cartel no existe.")
}

// EliminarModeloFijo saca un modelo del sistema (idempotente). Si era el de siempre, vuelve a usarse el último usado.
func (s *Servicio) EliminarModeloFijo(ctx context.Context, clave string) (EstadoModelosFijos, error) {
	if !dominio.EsModeloFijo(clave) {
		return EstadoModelosFijos{}, errModeloCartelNoExiste()
	}
	return s.cambiarModelos(ctx, func(tx db.Ejecutor, a dominio.AjusteModelos, ahora time.Time) error {
		if a.Eliminados[clave] {
			return nil
		}
		if !a.SePuedeEliminar(clave) {
			return dominio.NuevoError(dominio.CodigoModeloNecesario, "Ese modelo no se puede eliminar: hay ofertas que se quedarían sin cartel.")
		}
		if a.Predeterminado == clave {
			if err := s.cola.repo.FijarPredeterminadoCartel(ctx, tx, "", 0, ahora); err != nil {
				return err
			}
		}
		return s.cola.repo.FijarModeloFijoActivo(ctx, tx, clave, false, ahora)
	})
}

// RestaurarModeloFijo vuelve a poner un modelo del sistema (idempotente).
func (s *Servicio) RestaurarModeloFijo(ctx context.Context, clave string) (EstadoModelosFijos, error) {
	if !dominio.EsModeloFijo(clave) {
		return EstadoModelosFijos{}, errModeloCartelNoExiste()
	}
	return s.cambiarModelos(ctx, func(tx db.Ejecutor, _ dominio.AjusteModelos, ahora time.Time) error {
		return s.cola.repo.FijarModeloFijoActivo(ctx, tx, clave, true, ahora)
	})
}

// PredeterminarModeloCartel fija el modelo que se usa siempre: un fijo, "subido:<id>" o "" (el último usado).
func (s *Servicio) PredeterminarModeloCartel(ctx context.Context, clave string) (EstadoModelosFijos, error) {
	var modeloID int64
	if n, subido := strings.CutPrefix(clave, prefijoSubido); subido {
		id, err := strconv.ParseInt(n, 10, 64)
		if err != nil || id <= 0 {
			return EstadoModelosFijos{}, errModeloCartelNoExiste()
		}
		if _, err := s.altoModelo(ctx, id); err != nil {
			return EstadoModelosFijos{}, err
		}
		clave, modeloID = "", id
	} else if clave != "" && !dominio.EsModeloFijo(clave) {
		return EstadoModelosFijos{}, errModeloCartelNoExiste()
	}
	return s.cambiarModelos(ctx, func(tx db.Ejecutor, a dominio.AjusteModelos, ahora time.Time) error {
		if a.Eliminados[clave] {
			return dominio.NuevoError(dominio.CodigoModeloDeBaja, "Ese modelo está eliminado. Volvé a ponerlo primero.")
		}
		return s.cola.repo.FijarPredeterminadoCartel(ctx, tx, clave, modeloID, ahora)
	})
}
