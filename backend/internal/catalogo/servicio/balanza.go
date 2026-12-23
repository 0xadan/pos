package servicio

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sync"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/reloj"
)

// EventoPLUBalanzaExportacionPedida es el evento que pide regenerar el archivo
// de PLU (10.4). Va sin datos: el archivo se deriva del catálogo al procesarlo.
const EventoPLUBalanzaExportacionPedida = "PLUBalanzaExportacionPedida"

// DestinoPLU es el puerto del archivo de PLU: escribe de forma atómica y
// devuelve si el contenido cambió.
type DestinoPLU interface {
	Escribir(ctx context.Context, ruta string, contenido []byte) (cambiado bool, err error)
	// Leer devuelve el archivo que está hoy en ruta y cuándo cambió; fs.ErrNotExist si no hay.
	Leer(ctx context.Context, ruta string) (contenido []byte, modificado time.Time, err error)
}

// PublicadorPLU es lo que el catálogo necesita del outbox.
type PublicadorPLU interface {
	PublicarSiNoHayPendiente(ctx context.Context, tx db.Ejecutor, tipo string, payload any) (int64, bool, error)
	Despertar()
}

// ResultadoExportacion es lo que devuelve ExportarPLU.
type ResultadoExportacion struct {
	Archivo   string `json:"archivo"`
	Cantidad  int    `json:"cantidad"`
	SinPrecio int    `json:"sin_precio"`
	Formato   string `json:"formato"`
	Cambiado  bool   `json:"cambiado"`
}

// estadoBalanza es la exportación de PLU del servicio (nil destino = apagada).
type estadoBalanza struct {
	mu      sync.RWMutex
	destino DestinoPLU
	pub     PublicadorPLU
	cfg     dominio.ConfigBalanza
	// muExport serializa las exportaciones: una a la vez.
	muExport sync.Mutex
}

// FijarBalanza conecta la exportación de PLU. p nil = los cambios no publican
// eventos. Se puede llamar en caliente (cambio de ruta).
func (s *Servicio) FijarBalanza(d DestinoPLU, p PublicadorPLU, cfg dominio.ConfigBalanza) {
	s.balanza.mu.Lock()
	s.balanza.destino, s.balanza.pub, s.balanza.cfg = d, p, cfg
	s.balanza.mu.Unlock()
}

func (s *Servicio) publicadorPLU() PublicadorPLU {
	s.balanza.mu.RLock()
	defer s.balanza.mu.RUnlock()
	if s.balanza.destino == nil {
		return nil
	}
	return s.balanza.pub
}

// ExportarPLU escribe el archivo con los pesables activos con PLU y precio por
// kilo. Idempotente: sin cambios no reescribe.
func (s *Servicio) ExportarPLU(ctx context.Context) (ResultadoExportacion, error) {
	s.balanza.mu.RLock()
	destino, cfg := s.balanza.destino, s.balanza.cfg
	s.balanza.mu.RUnlock()
	if destino == nil || cfg.ArchivoPLU == "" {
		return ResultadoExportacion{}, fmt.Errorf("exportar PLU: la balanza no está configurada: %w", dominio.ErrExportacionPLUFallida)
	}
	s.balanza.muExport.Lock()
	defer s.balanza.muExport.Unlock()

	prods, err := s.Productos(ctx, FiltroProductos{Tipo: dominio.TipoPesable})
	if err != nil {
		return ResultadoExportacion{}, err
	}
	filas := make([]dominio.FilaPLU, 0, len(prods))
	r := ResultadoExportacion{Archivo: cfg.ArchivoPLU, Formato: string(cfg.FormatoPLU)}
	for _, p := range prods {
		f := dominio.FilaPLU{PLU: p.PLU, Nombre: p.Nombre, Tipo: p.Tipo, Activo: p.Activo}
		if p.PrecioKgCentavos != nil {
			f.PrecioKgCentavos = *p.PrecioKgCentavos
		}
		switch {
		case f.Exportable():
			r.Cantidad++
		case f.SinPrecio():
			r.SinPrecio++
		}
		filas = append(filas, f)
	}
	cambiado, err := destino.Escribir(ctx, cfg.ArchivoPLU, dominio.ArchivoPLU(filas, cfg.FormatoPLU))
	if err != nil {
		return ResultadoExportacion{}, fmt.Errorf("exportar PLU a %s: %v: %w", cfg.ArchivoPLU, err, dominio.ErrExportacionPLUFallida)
	}
	r.Cambiado = cambiado
	return r, nil
}

// EstadoPLU es la lista que hay hoy en el archivo de la balanza.
type EstadoPLU struct {
	Archivo     string     `json:"archivo"`
	Actualizada *time.Time `json:"actualizada"` // hora argentina; nil = no hay lista
	Productos   int        `json:"productos"`
	Formato     string     `json:"formato"`
	// Del catálogo de hoy (T-NUE-30): pesables activos, cuántos tienen código de balanza y cuáles de esos no
	// tienen precio y por eso no se exportan.
	Pesables           int           `json:"pesables"`
	ConPLU             int           `json:"con_plu"`
	SinPrecio          int           `json:"sin_precio"`
	ProductosSinPrecio []ProductoPLU `json:"productos_sin_precio"`
}

// ProductoPLU es un pesable de la lista «Ver los sin precio».
type ProductoPLU struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
	PLU    int64  `json:"plu"`
}

// EstadoPLU mira el archivo realmente exportado (no el catálogo). Como la exportación no reescribe lo que no cambió,
// "actualizada" es la última vez que cambió la lista.
func (s *Servicio) EstadoPLU(ctx context.Context) (EstadoPLU, error) {
	s.balanza.mu.RLock()
	destino, cfg := s.balanza.destino, s.balanza.cfg
	s.balanza.mu.RUnlock()
	if destino == nil || cfg.ArchivoPLU == "" {
		return EstadoPLU{}, fmt.Errorf("estado PLU: la balanza no está configurada: %w", dominio.ErrExportacionPLUFallida)
	}
	r := EstadoPLU{Archivo: filepath.Base(cfg.ArchivoPLU), Formato: string(cfg.FormatoPLU), ProductosSinPrecio: []ProductoPLU{}}
	prods, err := s.Productos(ctx, FiltroProductos{Tipo: dominio.TipoPesable})
	if err != nil {
		return EstadoPLU{}, err
	}
	for _, p := range prods {
		if !p.Activo {
			continue
		}
		r.Pesables++
		if p.PLU == nil {
			continue
		}
		r.ConPLU++
		f := dominio.FilaPLU{PLU: p.PLU, Tipo: p.Tipo, Activo: true}
		if p.PrecioKgCentavos != nil {
			f.PrecioKgCentavos = *p.PrecioKgCentavos
		}
		if f.SinPrecio() {
			r.SinPrecio++
			r.ProductosSinPrecio = append(r.ProductosSinPrecio, ProductoPLU{p.ID, p.Nombre, *p.PLU})
		}
	}
	contenido, modificado, err := destino.Leer(ctx, cfg.ArchivoPLU)
	if errors.Is(err, fs.ErrNotExist) {
		return r, nil
	}
	if err != nil {
		return EstadoPLU{}, fmt.Errorf("estado PLU de %s: %v: %w", cfg.ArchivoPLU, err, dominio.ErrLecturaPLUFallida)
	}
	if n, ok := dominio.ProductosEnArchivoPLU(contenido); ok {
		en := modificado.In(reloj.ZonaAR()).Truncate(time.Second)
		r.Actualizada, r.Productos = &en, n
	}
	return r, nil
}

type manejadorPLU struct{ s *Servicio }

func (m manejadorPLU) Manejar(ctx context.Context, _ outbox.Evento) (outbox.Resultado, error) {
	_, err := m.s.ExportarPLU(ctx)
	return outbox.Resultado{}, err
}

// PoliticaPLU: la exportación escribe en una carpeta que puede ser de red y
// estar caída horas; sin tope de intentos (como la emisión fiscal), con el
// retardo creciente del outbox. 10.4, ADR 0025 (revisión I3).
var PoliticaPLU = outbox.Politica{MaxIntentos: outbox.SinTope}

// PedirExportacionPLU publica (agrupada) una exportación y despierta al
// worker: al arrancar con la balanza conectada y al cambiar la ruta en
// caliente (10.4, revisión I2). Sin balanza conectada no hace nada.
func (s *Servicio) PedirExportacionPLU(ctx context.Context) error {
	if s.publicadorPLU() == nil {
		return nil
	}
	if err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error { return s.publicarPLU(ctx, tx) }); err != nil {
		return fmt.Errorf("pedir exportación de PLU: %w", err)
	}
	s.despertarPLU()
	return nil
}

// ManejadorPLU es el manejador del evento: ExportarPLU, idempotente.
func (s *Servicio) ManejadorPLU() outbox.Manejador { return manejadorPLU{s} }

// publicarPLU pide una exportación (agrupada) en la transacción del cambio.
func (s *Servicio) publicarPLU(ctx context.Context, tx db.Ejecutor) error {
	pub := s.publicadorPLU()
	if pub == nil {
		return nil
	}
	_, _, err := pub.PublicarSiNoHayPendiente(ctx, tx, EventoPLUBalanzaExportacionPedida, struct{}{})
	return err
}

// despertarPLU avisa al worker después del commit.
func (s *Servicio) despertarPLU() {
	if pub := s.publicadorPLU(); pub != nil {
		pub.Despertar()
	}
}

// cambiaPLU dice si pasar de antes a despues cambia algo del archivo de PLU
// (tipo, PLU, nombre, precio por kilo o estado de un pesable).
func cambiaPLU(antes, despues dominio.Producto) bool {
	if antes.Tipo != dominio.TipoPesable && despues.Tipo != dominio.TipoPesable {
		return false
	}
	return antes.Tipo != despues.Tipo || antes.Activo != despues.Activo || antes.Nombre != despues.Nombre ||
		!mismoEntero(antes.PLU, despues.PLU) ||
		(antes.PrecioKgCentavos == nil) != (despues.PrecioKgCentavos == nil) ||
		(antes.PrecioKgCentavos != nil && *antes.PrecioKgCentavos != *despues.PrecioKgCentavos)
}

func mismoEntero(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
