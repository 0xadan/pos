package servicio

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// Fotos de internet por código de barras (RF-12, RF-56, ADR 0135): las opciones
// de un producto y «Buscar fotos que faltan», que recorre de fondo los
// productos sin foto. Lo encontrado queda en CACHE_EAN; ninguna foto se pone
// sola en un producto: la elige el Dueño.

const (
	// PausaBusquedaFotos es el tiempo entre un producto y el siguiente.
	PausaBusquedaFotos = 3 * time.Second
	// fallasSeguidasFotos corta la búsqueda cuando no contesta nadie.
	fallasSeguidasFotos = 5
	maxFotosEnMemoria   = 40
	// MaxFotosPorRevisar es el tope de productos por pedido de la pantalla de revisión.
	MaxFotosPorRevisar = 60
)

// ProductoSinFoto es un producto activo sin foto con uno de sus códigos.
type ProductoSinFoto struct {
	ProductoID int64
	Nombre     string
	Codigo     string
	Cache      FilaCacheEAN
}

// OpcionFoto es una foto de internet para el código de un producto.
type OpcionFoto struct {
	Codigo string
	dominio.FotoSugeridaEAN
}

// FotoPorRevisar es un producto sin foto con las que se encontraron.
type FotoPorRevisar struct {
	ProductoID int64
	Nombre     string
	Opciones   []OpcionFoto
}

// EstadoBusquedaFotos es el avance de «Buscar fotos que faltan».
type EstadoBusquedaFotos struct {
	Buscando    bool
	Revisados   int
	Total       int
	SinConexion bool // se cortó porque no contestó ninguna fuente
	PorRevisar  int  // productos con foto encontrada
	SinBuscar   int  // productos con código que todavía no se buscaron
}

type busquedaFotos struct {
	mu       sync.Mutex
	estado   EstadoBusquedaFotos
	cancelar context.CancelFunc
	fin      chan struct{}
	cerrada  bool
	pausa    time.Duration
}

// FijarFuentesFoto fija las fuentes que solo se usan para la foto, en orden de
// preferencia (antes que las de la cadena del alta). Se llama al armar.
func (s *Servicio) FijarFuentesFoto(fuentes ...ConsultorEAN) { s.fuentesFoto = fuentes }

// FijarPausaBusquedaFotos cambia la pausa entre productos (pruebas).
func (s *Servicio) FijarPausaBusquedaFotos(d time.Duration) { s.busqFotos.pausa = d }

func (s *Servicio) fuentesFotoActivas() []ConsultorEAN {
	var activas []ConsultorEAN
	for _, f := range s.fuentesFoto {
		if s.fuenteEANPrendida == nil || s.fuenteEANPrendida(f.Fuente()) {
			activas = append(activas, f)
		}
	}
	return activas
}

// fuentesConFoto son todas las prendidas que pueden traer foto, por preferencia.
func (s *Servicio) fuentesConFoto() []ConsultorEAN {
	return append(s.fuentesFotoActivas(), s.fuentesAltaConFoto()...)
}

// fuentesAltaConFoto son las de la cadena del alta que traen foto (Precios Claros no).
func (s *Servicio) fuentesAltaConFoto() []ConsultorEAN {
	var out []ConsultorEAN
	for _, f := range s.fuentesEANActivas() {
		if f.Fuente() != dominio.FuentePreciosClaros {
			out = append(out, f)
		}
	}
	return out
}

// opcionesDeFila son las fotos que ya hay en la caché para el código. Nunca sale a la red.
func (s *Servicio) opcionesDeFila(fila FilaCacheEAN, conDescartadas bool) []OpcionFoto {
	var out []OpcionFoto
	for _, f := range s.fuentesConFoto() {
		e, hay := fila.Entradas[f.Fuente()]
		if !hay || !e.Encontrado || e.Resultado.FotoURL == "" || (e.Descartada && !conDescartadas) {
			continue
		}
		out = append(out, OpcionFoto{Codigo: fila.Codigo, FotoSugeridaEAN: dominio.FotoSugeridaEAN{URL: e.Resultado.FotoURL,
			AtribucionFoto: dominio.AtribucionDeFuenteEAN(f.Fuente(), e.Resultado.FichaURL)}})
	}
	return out
}

func (s *Servicio) entradaVigente(e EntradaCacheEAN) bool {
	return !e.Vieja && (e.Encontrado || s.reloj.Ahora().Sub(e.ConsultadoEn) <= dominio.VencimientoEANNoEncontrado)
}

// guardarEntradasEAN suma lo nuevo a la fila del código sin pisar lo que otra
// consulta haya guardado mientras tanto.
func (s *Servicio) guardarEntradasEAN(ctx context.Context, codigo string, nuevas map[string]EntradaCacheEAN) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		fila, _, err := s.repo.LeerCacheEAN(ctx, tx, codigo)
		if err != nil {
			return err
		}
		if fila.Entradas == nil {
			fila.Entradas = map[string]EntradaCacheEAN{}
		}
		for f, e := range nuevas {
			// Una foto descartada sigue descartada si la fuente vuelve a dar la misma.
			if previa := fila.Entradas[f]; previa.Descartada && previa.Resultado.FotoURL == e.Resultado.FotoURL {
				e.Descartada = true
			}
			fila.Entradas[f] = e
		}
		fila.Codigo, fila.ConsultadoEn = codigo, s.reloj.Ahora()
		return s.repo.GuardarCacheEAN(ctx, tx, fila)
	})
}

// consultarFotos les pregunta a la vez a las fuentes que no tengan una
// respuesta vigente en la caché y guarda lo que contesten. falla dice que
// alguna no contestó; muda, que de las consultadas no contestó ninguna.
func (s *Servicio) consultarFotos(ctx context.Context, fila FilaCacheEAN, fuentes []ConsultorEAN) (falla, muda bool, err error) {
	ctx, cancelar := context.WithTimeout(ctx, dominio.PlazoCadenaEAN)
	defer cancelar()
	var (
		mu     sync.Mutex
		wg     sync.WaitGroup
		nuevas = map[string]EntradaCacheEAN{}
		ahora  = s.reloj.Ahora()
	)
	for _, f := range fuentes {
		if e, hay := fila.Entradas[f.Fuente()]; hay && s.entradaVigente(e) {
			continue
		}
		wg.Go(func() {
			respondio := false
			defer func() {
				if !respondio { // reventó: cuenta como que no contestó
					mu.Lock()
					defer mu.Unlock()
					falla = true
				}
			}()
			defer registro.AtajarPanico(nil, "consulta de una fuente de fotos") // B-056
			res, errFte := f.Consultar(ctx, fila.Codigo)
			respondio = true
			mu.Lock()
			defer mu.Unlock()
			switch {
			case errFte == nil:
				res.Codigo = fila.Codigo
				nuevas[f.Fuente()] = EntradaCacheEAN{Encontrado: true, Resultado: res, ConsultadoEn: ahora}
			case errors.Is(errFte, dominio.ErrEANNoEncontrado):
				nuevas[f.Fuente()] = EntradaCacheEAN{ConsultadoEn: ahora}
			default:
				falla = true
			}
		})
	}
	wg.Wait()
	if len(nuevas) == 0 {
		return falla, falla, nil
	}
	return falla, false, s.guardarEntradasEAN(context.WithoutCancel(ctx), fila.Codigo, nuevas)
}

func (s *Servicio) leerFilaEAN(ctx context.Context, codigo string) (FilaCacheEAN, error) {
	var fila FilaCacheEAN
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		fila, _, err = s.repo.LeerCacheEAN(ctx, q, codigo)
		return err
	})
	fila.Codigo = codigo
	return fila, err
}

// FotosSugeridasProducto busca en todas las fuentes las fotos de un producto
// guardado, cuando el Dueño lo pide. Con varios códigos se queda con el
// primero que tenga alguna (antes el de la unidad).
func (s *Servicio) FotosSugeridasProducto(ctx context.Context, productoID int64) ([]OpcionFoto, error) {
	var codigos []dominio.CodigoBarra
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := s.repo.LeerProducto(ctx, q, productoID); err != nil {
			return err
		}
		var err error
		codigos, err = s.repo.ListarCodigosProducto(ctx, q, productoID)
		return err
	}); err != nil {
		return nil, err
	}
	slices.SortStableFunc(codigos, func(a, b dominio.CodigoBarra) int { return cmp.Compare(a.UnidadesPorPack, b.UnidadesPorPack) })
	fuentes := s.fuentesConFoto()
	sinConexion := false
	for _, c := range codigos {
		if !dominio.EsEANConsultable(c.Codigo) {
			continue
		}
		fila, err := s.leerFilaEAN(ctx, c.Codigo)
		if err != nil {
			return nil, err
		}
		falla, _, err := s.consultarFotos(ctx, fila, fuentes)
		if err != nil {
			return nil, err
		}
		if fila, err = s.leerFilaEAN(ctx, c.Codigo); err != nil {
			return nil, err
		}
		if op := s.opcionesDeFila(fila, true); len(op) > 0 {
			return op, nil
		}
		sinConexion = sinConexion || falla || len(fuentes) == 0
	}
	if sinConexion {
		return nil, ErrFotoSugeridaNoDisponible
	}
	return nil, ErrSinFotoSugerida
}

func (s *Servicio) productosSinFoto(ctx context.Context) ([]ProductoSinFoto, error) {
	var filas []ProductoSinFoto
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		filas, err = s.repo.ListarProductosSinFoto(ctx, q)
		return err
	})
	return slices.DeleteFunc(filas, func(p ProductoSinFoto) bool { return !dominio.EsEANConsultable(p.Codigo) }), err
}

// faltaBuscar dice si a alguna fuente con foto no se le preguntó por el código.
// Con una foto ya encontrada (o descartada) no se busca otra sola.
func (s *Servicio) faltaBuscar(p ProductoSinFoto, fuentes []ConsultorEAN) bool {
	if len(s.opcionesDeFila(p.Cache, true)) > 0 {
		return false
	}
	return slices.ContainsFunc(fuentes, func(f ConsultorEAN) bool {
		e, hay := p.Cache.Entradas[f.Fuente()]
		return !hay || !s.entradaVigente(e)
	})
}

// FotosPorRevisar son los productos sin foto que tienen al menos una
// encontrada y no descartada, del más vendido al menos vendido.
func (s *Servicio) FotosPorRevisar(ctx context.Context, limite int) ([]FotoPorRevisar, error) {
	filas, err := s.productosSinFoto(ctx)
	if err != nil {
		return nil, err
	}
	if limite < 1 || limite > MaxFotosPorRevisar {
		limite = MaxFotosPorRevisar
	}
	out := []FotoPorRevisar{}
	vistos := map[int64]bool{}
	for _, p := range filas {
		if vistos[p.ProductoID] {
			continue
		}
		op := s.opcionesDeFila(p.Cache, false)
		if len(op) == 0 {
			continue
		}
		vistos[p.ProductoID] = true
		if out = append(out, FotoPorRevisar{ProductoID: p.ProductoID, Nombre: p.Nombre, Opciones: op}); len(out) == limite {
			break
		}
	}
	return out, nil
}

// DescartarFotosSugeridas saca de la revisión las fotos encontradas del
// producto. En su ficha se siguen pudiendo elegir.
func (s *Servicio) DescartarFotosSugeridas(ctx context.Context, productoID int64) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.repo.LeerProducto(ctx, tx, productoID); err != nil {
			return err
		}
		codigos, err := s.repo.ListarCodigosProducto(ctx, tx, productoID)
		if err != nil {
			return err
		}
		for _, c := range codigos {
			fila, hay, err := s.repo.LeerCacheEAN(ctx, tx, c.Codigo)
			if err != nil {
				return err
			}
			if !hay {
				continue
			}
			cambio := false
			for f, e := range fila.Entradas {
				if e.Encontrado && e.Resultado.FotoURL != "" && !e.Descartada {
					e.Descartada = true
					fila.Entradas[f], cambio = e, true
				}
			}
			if cambio {
				if err := s.repo.GuardarCacheEAN(ctx, tx, fila); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// EstadoBusquedaFotos devuelve el avance y cuántas hay para revisar.
func (s *Servicio) EstadoBusquedaFotos(ctx context.Context) (EstadoBusquedaFotos, error) {
	filas, err := s.productosSinFoto(ctx)
	if err != nil {
		return EstadoBusquedaFotos{}, err
	}
	s.busqFotos.mu.Lock()
	est := s.busqFotos.estado
	s.busqFotos.mu.Unlock()
	fuentes := s.fuentesConFoto()
	con, sin := map[int64]bool{}, map[int64]bool{}
	for _, p := range filas {
		if len(s.opcionesDeFila(p.Cache, false)) > 0 {
			con[p.ProductoID] = true
		} else if s.faltaBuscar(p, fuentes) {
			sin[p.ProductoID] = true
		}
	}
	est.PorRevisar = len(con)
	for id := range sin {
		if !con[id] {
			est.SinBuscar++
		}
	}
	return est, nil
}

// EmpezarBusquedaFotos arranca la búsqueda de fondo. Si ya está andando, no hace nada.
func (s *Servicio) EmpezarBusquedaFotos(ctx context.Context) error {
	filas, err := s.productosSinFoto(ctx)
	if err != nil {
		return err
	}
	fuentes := s.fuentesConFoto()
	filas = slices.DeleteFunc(filas, func(p ProductoSinFoto) bool { return !s.faltaBuscar(p, fuentes) })
	b := &s.busqFotos
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.estado.Buscando || b.cerrada {
		return nil
	}
	b.estado = EstadoBusquedaFotos{Buscando: len(filas) > 0, Total: len(filas)}
	if len(filas) == 0 {
		return nil
	}
	ctxFondo, cancelar := context.WithCancel(context.WithoutCancel(ctx))
	b.cancelar, b.fin = cancelar, make(chan struct{})
	go s.buscarFotos(ctxFondo, filas, b.fin)
	return nil
}

// DetenerBusquedaFotos frena la búsqueda y espera que termine el producto en curso.
func (s *Servicio) DetenerBusquedaFotos() {
	b := &s.busqFotos
	b.mu.Lock()
	cancelar, fin := b.cancelar, b.fin
	b.mu.Unlock()
	if cancelar == nil {
		return
	}
	cancelar()
	<-fin
}

// CerrarBusquedaFotos la frena y no deja empezar otra (apagado del servidor).
func (s *Servicio) CerrarBusquedaFotos() {
	s.busqFotos.mu.Lock()
	s.busqFotos.cerrada = true
	s.busqFotos.mu.Unlock()
	s.DetenerBusquedaFotos()
}

func (s *Servicio) buscarFotos(ctx context.Context, filas []ProductoSinFoto, fin chan struct{}) {
	b := &s.busqFotos
	sinConexion := false
	defer func() {
		b.mu.Lock()
		b.estado.Buscando, b.estado.SinConexion = false, sinConexion
		b.cancelar()
		b.mu.Unlock()
		close(fin)
	}()
	defer registro.AtajarPanico(nil, "búsqueda de fotos") // B-056: va último para correr primero
	pausa := b.pausa
	if pausa <= 0 {
		pausa = PausaBusquedaFotos
	}
	fallas := 0
	for i, p := range filas {
		if i > 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(pausa):
			}
		}
		contesto, err := s.buscarFotoDe(ctx, p.Codigo)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			slog.Error("fotos de internet: no se pudo guardar lo encontrado", "ean", p.Codigo, "error", err)
			return
		}
		if fallas++; contesto {
			fallas = 0
		}
		b.mu.Lock()
		b.estado.Revisados++
		b.mu.Unlock()
		if fallas >= fallasSeguidasFotos {
			sinConexion = true
			return
		}
	}
}

// buscarFotoDe pregunta primero a las fuentes de foto y, solo si ninguna la
// tiene, a las del alta (que comparten su tope por minuto con la caja).
func (s *Servicio) buscarFotoDe(ctx context.Context, codigo string) (contesto bool, err error) {
	for _, grupo := range [][]ConsultorEAN{s.fuentesFotoActivas(), s.fuentesAltaConFoto()} {
		if len(grupo) == 0 {
			continue
		}
		fila, err := s.leerFilaEAN(ctx, codigo)
		if err != nil {
			return false, err
		}
		if len(s.opcionesDeFila(fila, true)) > 0 {
			return true, nil
		}
		// Con que conteste una, el producto no cuenta como falla.
		_, muda, err := s.consultarFotos(ctx, fila, grupo)
		if err != nil {
			return false, err
		}
		contesto = contesto || !muda
	}
	return contesto, nil
}
