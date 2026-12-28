package servicio

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// ConfigBusqueda es features.json → busqueda (RF-87).
type ConfigBusqueda struct {
	Tolerante       bool // errores de tipeo y sinónimos; apagado vuelve a RF-01
	DiasMasVendidos int  // ventana del orden por más vendidos
}

// ConfigBusquedaPorDefecto es la de config/features.json.
func ConfigBusquedaPorDefecto() ConfigBusqueda {
	return ConfigBusqueda{Tolerante: true, DiasMasVendidos: 30}
}

// FijarBusqueda fija la configuración de la búsqueda por nombre. Se llama al
// armar, antes de atender pedidos.
func (s *Servicio) FijarBusqueda(c ConfigBusqueda) {
	s.busq = c.completa()
}

// ConBusquedaVigente hace que la configuración se lea en cada búsqueda (propuesta 0149).
func (s *Servicio) ConBusquedaVigente(f func() ConfigBusqueda) { s.busqVigente = f }

func (c ConfigBusqueda) completa() ConfigBusqueda {
	if c.DiasMasVendidos < 1 {
		c.DiasMasVendidos = ConfigBusquedaPorDefecto().DiasMasVendidos
	}
	return c
}

func (s *Servicio) busqueda() ConfigBusqueda {
	if s.busqVigente != nil {
		return s.busqVigente().completa()
	}
	return s.busq
}

// VencimientoMasVendidos es cuánto vale lo calculado de «más vendidos» aunque no cambie el turno (RF-87, H18 de PC-5).
const VencimientoMasVendidos = time.Hour

// cacheVendidos son los tickets por producto: se recalculan al cambiar el turno o pasada una hora.
type cacheVendidos struct {
	mu        sync.Mutex
	turno     int64
	dias      int // ventana con la que se calculó
	datos     map[int64]int
	calculado time.Time
}

// masVendidos devuelve los tickets distintos por producto de los últimos
// dias_mas_vendidos días. Se recalcula cuando cambia el turno o pasa
// VencimientoMasVendidos; sin turno (consultor) se usa lo calculado si está vigente.
// Lo normal es que ya lo haya calculado PrecalentarBusqueda al abrir el turno o al
// arrancar (I1 de PC-6); si no llegó, se calcula acá.
func (s *Servicio) masVendidos(ctx context.Context, q db.Ejecutor, turno int64) (map[int64]int, error) {
	c := &s.vend
	ahora := s.ahora()
	c.mu.Lock()
	if c.datos != nil && c.dias == s.busqueda().DiasMasVendidos && (turno == 0 || turno == c.turno) && ahora.Sub(c.calculado) < VencimientoMasVendidos {
		d := c.datos
		c.mu.Unlock()
		return d, nil
	}
	c.mu.Unlock()
	return s.calcularVendidos(ctx, q, turno, ahora)
}

// calcularVendidos corre la consulta y la guarda en la caché. La consulta corre sin
// el candado: dos pedidos a la vez pueden calcular los dos; se guarda el más nuevo.
func (s *Servicio) calcularVendidos(ctx context.Context, q db.Ejecutor, turno int64, ahora time.Time) (map[int64]int, error) {
	c := &s.vend
	dias := s.busqueda().DiasMasVendidos
	desde := ahora.AddDate(0, 0, -dias)
	d, err := s.repo.MasVendidos(ctx, q, desde)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	// Un cálculo más viejo (de antes, o de un turno anterior) no pisa a uno más
	// nuevo que terminó primero (revisión F4 de T-PC6-13).
	if !c.calculado.After(ahora) && (turno == 0 || turno >= c.turno) {
		c.datos, c.calculado, c.dias = d, ahora, dias
		if turno != 0 {
			c.turno = turno
		}
	}
	c.mu.Unlock()
	return d, nil
}

// textoPrecalentado es el texto de la búsqueda de descarte de PrecalentarBusqueda.
const textoPrecalentado = "precalentar"

// PrecalentarBusqueda calcula «más vendidos» del turno (0 = sin turno abierto) fuera
// de un pedido de búsqueda y corre una búsqueda de descarte que deja leídos los
// sinónimos y los productos vendibles (RF-87 «recalculado al abrir la caja», RNF-01;
// I1 de RENDIMIENTO-PC-6). Se llama al arrancar y al abrir el turno, con plazo; si
// falla o no llega, la búsqueda calcula como siempre.
func (s *Servicio) PrecalentarBusqueda(ctx context.Context, turno int64) error {
	if _, err := s.calcularVendidos(ctx, s.base.Lector(), turno, s.ahora()); err != nil {
		return fmt.Errorf("precalentar más vendidos: %w", err)
	}
	if _, err := s.BuscarProductos(ctx, nil, FiltroBusqueda{Tipo: dominio.BusquedaNombre, Texto: textoPrecalentado, TurnoID: turno}); err != nil {
		return fmt.Errorf("precalentar búsqueda: %w", err)
	}
	return nil
}

// Sinonimos lista los sinónimos (RF-87); con soloActivos, sin los apagados.
func (s *Servicio) Sinonimos(ctx context.Context, soloActivos bool) ([]dominio.Sinonimo, error) {
	return s.repo.ListarSinonimos(ctx, s.base.Lector(), soloActivos)
}

// CrearSinonimo carga un sinónimo activo. Una CATEGORIA exige una categoría
// activa. Rige desde la próxima búsqueda.
func (s *Servicio) CrearSinonimo(ctx context.Context, d dominio.DatosSinonimo) (dominio.Sinonimo, error) {
	d, err := d.Validar()
	if err != nil {
		return dominio.Sinonimo{}, err
	}
	var x dominio.Sinonimo
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if d.Tipo == dominio.SinonimoCategoria {
			c, err := s.repo.LeerCategoria(ctx, tx, d.CategoriaID)
			if errors.Is(err, dominio.ErrNoExiste) {
				return dominio.ErrCategoriaNoExiste
			}
			if err != nil {
				return err
			}
			if !c.Activo {
				return dominio.ErrCategoriaDeBaja
			}
		}
		id, err := s.repo.InsertarSinonimo(ctx, tx, d, s.ahora())
		if err != nil {
			return err
		}
		x, err = s.repo.LeerSinonimo(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.Sinonimo{}, fmt.Errorf("crear sinónimo: %w", err)
	}
	return x, nil
}

// FijarSinonimoActivo prende o apaga un sinónimo; apagado deja de aplicarse en
// la próxima búsqueda (CP-65).
func (s *Servicio) FijarSinonimoActivo(ctx context.Context, id int64, activo bool) (dominio.Sinonimo, error) {
	var x dominio.Sinonimo
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.repo.LeerSinonimo(ctx, tx, id); err != nil {
			return err
		}
		if err := s.repo.FijarActivoSinonimo(ctx, tx, id, activo, s.ahora().Truncate(time.Millisecond)); err != nil {
			return err
		}
		var err error
		x, err = s.repo.LeerSinonimo(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.Sinonimo{}, fmt.Errorf("sinónimo %d: %w", id, err)
	}
	return x, nil
}

// QuitarSinonimo saca un sinónimo de la lista (baja lógica); deja de aplicarse
// en la próxima búsqueda (RF-87, T-NUE-30).
func (s *Servicio) QuitarSinonimo(ctx context.Context, id int64) error {
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.repo.LeerSinonimo(ctx, tx, id); err != nil {
			return err
		}
		return s.repo.QuitarSinonimo(ctx, tx, id, s.ahora().Truncate(time.Millisecond))
	})
	if err != nil {
		return fmt.Errorf("quitar sinónimo %d: %w", id, err)
	}
	return nil
}
