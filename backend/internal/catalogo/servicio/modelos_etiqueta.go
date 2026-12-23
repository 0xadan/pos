package servicio

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/imagen"
	"pos/backend/internal/shared/raster"
)

// Modelos de etiqueta del Dueño (T-PC6-21, RF-15, CP-76; docs/tareas/T-PC6-21/02-plan.md).

const (
	ventanaPrueba      = 10 * time.Second
	minPixelesNegros   = 100
	mensajePruebaCaida = "La impresora no responde. La prueba no se imprimió."
)

// DatosEtiquetaModelo es lo que la pantalla necesita para armar una etiqueta con modelo.
type DatosEtiquetaModelo struct {
	EtiquetaID     int64 // 0 en DatosEtiquetaProducto
	ProductoID     int64
	Pesable        bool
	CodigoBarras   string
	Textos         dominio.TextosEtiqueta
	PrecioCentavos dinero.Centavos
	Version        string
}

// EtiquetaImagen es una etiqueta de la cola con su PNG ya rasterizado por la pantalla.
type EtiquetaImagen struct {
	ID      int64
	Version string
	PNG     []byte
}

// ResultadoPrueba es el resultado de una prueba impresa.
type ResultadoPrueba struct {
	Impresa  bool
	Repetida bool
	Mensaje  string
}

// ValidarModelo revisa un SVG sin guardarlo (D13).
func (s *Servicio) ValidarModelo(svg []byte) (dominio.Analisis, error) {
	return dominio.ValidarSVGModelo(svg)
}

// completarModelo deriva marcas y código de barras del SVG guardado (D13); la clásica informa las suyas.
func completarModelo(m dominio.ModeloEtiqueta) dominio.ModeloEtiqueta {
	if m.Clasica {
		m.Marcas = append([]string(nil), dominio.MarcasClasica...)
		m.TieneCodigoBarras = true
		return m
	}
	if m.SVG != nil {
		if a, err := dominio.ValidarSVGModelo([]byte(*m.SVG)); err == nil {
			m.Marcas, m.TieneCodigoBarras = a.Marcas, a.TieneCodigoBarras
			if m.Fabrica == dominio.FabricaFiambre {
				// Solo para pesables: su {{precio}} es el del kilo.
				m.Marcas = append(m.Marcas, "precio_kilo")
			}
		}
	}
	return m
}

func (s *Servicio) leerModelo(ctx context.Context, q db.Ejecutor, id int64) (dominio.ModeloEtiqueta, error) {
	m, err := s.repo.LeerModeloEtiqueta(ctx, q, id)
	if err != nil {
		return m, err
	}
	return completarModelo(m), nil
}

// SubirModelo valida y guarda un modelo (el SVG re-serializado, A1). Sin PIN ni auditoría (D4).
func (s *Servicio) SubirModelo(ctx context.Context, nombre string, svg []byte) (dominio.ModeloEtiqueta, []string, error) {
	nombre = strings.TrimSpace(nombre)
	if n := utf8.RuneCountInString(nombre); n < 1 || n > dominio.MaxNombreModelo {
		return dominio.ModeloEtiqueta{}, nil, dominio.ErrNombreModelo
	}
	a, err := dominio.ValidarSVGModelo(svg)
	if err != nil {
		return dominio.ModeloEtiqueta{}, nil, err
	}
	var m dominio.ModeloEtiqueta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		activos, err := s.repo.ListarModelosEtiqueta(ctx, tx)
		if err != nil {
			return err
		}
		subidos := 0
		for _, x := range activos {
			if strings.EqualFold(x.Nombre, nombre) {
				return dominio.ErrModeloRepetido(nombre)
			}
			if !x.Clasica && x.Fabrica == "" {
				subidos++
			}
		}
		if subidos >= dominio.MaxModelosActivos {
			return dominio.ErrModelosTope
		}
		id, err := s.repo.InsertarModeloEtiqueta(ctx, tx, nombre, string(a.SVG), a.AltoPx, a.ParaPesables, s.ahora())
		if err != nil {
			return err
		}
		m, err = s.leerModelo(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.ModeloEtiqueta{}, nil, fmt.Errorf("subir modelo de etiqueta: %w", err)
	}
	return m, a.Avisos, nil
}

// ModelosEtiqueta lista los activos, la clásica primero.
func (s *Servicio) ModelosEtiqueta(ctx context.Context) ([]dominio.ModeloEtiqueta, error) {
	ls, err := s.repo.ListarModelosEtiqueta(ctx, s.base.Lector())
	if err != nil {
		return nil, err
	}
	for i := range ls {
		ls[i] = completarModelo(ls[i])
	}
	return ls, nil
}

// ModeloEtiqueta devuelve un modelo con su SVG (nil en la clásica).
func (s *Servicio) ModeloEtiqueta(ctx context.Context, id int64) (dominio.ModeloEtiqueta, error) {
	return s.leerModelo(ctx, s.base.Lector(), id)
}

// ModelosEtiquetaEliminados lista los del sistema que el Dueño eliminó (se pueden volver a poner, ADR 0082).
func (s *Servicio) ModelosEtiquetaEliminados(ctx context.Context) ([]dominio.ModeloEtiqueta, error) {
	ls, err := s.repo.ListarModelosFabricaEliminados(ctx, s.base.Lector())
	for i := range ls {
		ls[i] = completarModelo(ls[i])
	}
	return ls, err
}

// RestaurarModelo vuelve a poner un modelo del sistema eliminado (idempotente); la baja de uno subido es final.
func (s *Servicio) RestaurarModelo(ctx context.Context, id int64) (dominio.ModeloEtiqueta, error) {
	var out dominio.ModeloEtiqueta
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		m, err := s.repo.LeerModeloEtiqueta(ctx, tx, id)
		if err != nil {
			return err
		}
		if !m.Activo {
			if m.Fabrica == "" {
				return dominio.ErrModeloBajaFinal
			}
			if err := s.repo.RestaurarModeloEtiqueta(ctx, tx, m, s.ahora()); err != nil {
				return err
			}
		}
		out, err = s.leerModelo(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.ModeloEtiqueta{}, fmt.Errorf("volver a poner el modelo de etiqueta %d: %w", id, err)
	}
	return out, nil
}

// BajaModelo da de baja un modelo (idempotente). La clásica no se da de baja; si era el
// predeterminado, vuelve a serlo la clásica (D9).
func (s *Servicio) BajaModelo(ctx context.Context, id int64) (dominio.ModeloEtiqueta, error) {
	var out dominio.ModeloEtiqueta
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		m, err := s.repo.LeerModeloEtiqueta(ctx, tx, id)
		if err != nil {
			return err
		}
		if m.Clasica {
			return dominio.ErrModeloClasicoBaja
		}
		if m.Activo {
			ahora := s.ahora()
			if err := s.repo.BajaModeloEtiqueta(ctx, tx, id, ahora); err != nil {
				return err
			}
			if m.Predeterminado {
				if err := s.repo.FijarPredeterminadoModelo(ctx, tx, 1, ahora); err != nil {
					return err
				}
			}
		}
		out, err = s.leerModelo(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.ModeloEtiqueta{}, fmt.Errorf("baja del modelo de etiqueta %d: %w", id, err)
	}
	return out, nil
}

// PredeterminarModelo fija el predeterminado (idempotente).
func (s *Servicio) PredeterminarModelo(ctx context.Context, id int64) (dominio.ModeloEtiqueta, error) {
	var out dominio.ModeloEtiqueta
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		m, err := s.repo.LeerModeloEtiqueta(ctx, tx, id)
		if err != nil {
			return err
		}
		if !m.Activo {
			return dominio.ErrModeloDeBaja
		}
		if !m.Predeterminado {
			if err := s.repo.FijarPredeterminadoModelo(ctx, tx, id, s.ahora()); err != nil {
				return err
			}
		}
		out, err = s.leerModelo(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.ModeloEtiqueta{}, fmt.Errorf("predeterminar el modelo de etiqueta %d: %w", id, err)
	}
	return out, nil
}

// datosModelo arma los datos de una etiqueta o producto; antes es el precio anterior ya decidido.
func (s *Servicio) datosModelo(ctx context.Context, etiquetaID, productoID int64, antes *dinero.Centavos, delHistorial bool) (DatosEtiquetaModelo, error) {
	d, err := s.datosEtiqueta(ctx, productoID)
	if err != nil {
		return DatosEtiquetaModelo{}, err
	}
	if delHistorial {
		if antes, err = s.repo.PrecioAnteriorProducto(ctx, s.base.Lector(), productoID); err != nil {
			return DatosEtiquetaModelo{}, err
		}
	}
	tx := dominio.TextosDeEtiqueta(d, antes)
	tipo := dominio.TipoNormal
	if d.Pesable {
		tipo = dominio.TipoPesable
	}
	return DatosEtiquetaModelo{
		EtiquetaID: etiquetaID, ProductoID: productoID, Pesable: d.Pesable, CodigoBarras: d.CodigoBarras,
		Textos: tx, PrecioCentavos: d.PrecioCentavos, Version: dominio.VersionEtiqueta(productoID, tipo, tx, d.CodigoBarras),
	}, nil
}

func (s *Servicio) datosDeEtiquetaCola(ctx context.Context, et dominio.Etiqueta) (DatosEtiquetaModelo, error) {
	et.SinPrecioAnteriorSiNoCorresponde()
	return s.datosModelo(ctx, et.ID, et.ProductoID, et.PrecioAnteriorCentavos, false)
}

// DatosEtiquetas devuelve los datos de 1 a 20 etiquetas de la cola; saltea las que no están pendientes.
func (s *Servicio) DatosEtiquetas(ctx context.Context, ids []int64) ([]DatosEtiquetaModelo, error) {
	if len(ids) < 1 || len(ids) > 20 {
		return nil, dominio.ErrEtiquetasPedidas
	}
	out := []DatosEtiquetaModelo{}
	for _, id := range ids {
		et, err := s.repo.LeerEtiqueta(ctx, s.base.Lector(), id)
		if errors.Is(err, dominio.ErrNoExiste) || (err == nil && et.Estado != dominio.EtiquetaPendiente) {
			continue
		}
		if err != nil {
			return nil, err
		}
		d, err := s.datosDeEtiquetaCola(ctx, et)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// DatosEtiquetaProducto devuelve los datos de un producto (para la prueba del Dueño).
func (s *Servicio) DatosEtiquetaProducto(ctx context.Context, productoID int64) (DatosEtiquetaModelo, error) {
	return s.datosModelo(ctx, 0, productoID, nil, true)
}

// modeloParaImprimir lee el modelo y exige que sea uno subido y activo.
func (s *Servicio) modeloParaImprimir(ctx context.Context, id int64) (dominio.ModeloEtiqueta, error) {
	m, err := s.repo.LeerModeloEtiqueta(ctx, s.base.Lector(), id)
	if err != nil {
		return m, err
	}
	if m.Clasica {
		return m, dominio.ErrModeloClasico
	}
	if !m.Activo {
		return m, dominio.ErrModeloDeBaja
	}
	return m, nil
}

// decodificarPNG valida el PNG de la pantalla: 576 x alto exacto (0 = cualquiera hasta el tope), ≤ 1 MiB, con negros
// (A2, A5).
func decodificarPNG(ctx context.Context, png []byte, alto int) (*raster.Mapa, error) {
	if len(png) > dominio.MaxBytesPNGEtiqueta {
		return nil, dominio.ErrImagenMuyGrande
	}
	liberar, err := imagen.Adquirir(ctx)
	if err != nil {
		return nil, err
	}
	defer liberar()
	lim := raster.Limites{Ancho: dominio.AnchoEtiquetaPx, AltoMax: dominio.MaxAltoEtiquetaPx, MaxBytes: dominio.MaxBytesPNGEtiqueta}
	if alto > 0 {
		lim.Tamanos = []raster.Tamano{{Ancho: dominio.AnchoEtiquetaPx, Alto: alto}}
	}
	m, err := raster.Decodificar(png, lim)
	switch {
	case errors.Is(err, raster.ErrMuyPesado):
		return nil, dominio.ErrImagenMuyGrande
	case err != nil:
		return nil, dominio.ErrImagenInvalida
	}
	negros := 0
	for _, b := range m.Datos {
		for ; b != 0; b &= b - 1 {
			negros++
		}
	}
	if negros < minPixelesNegros {
		return nil, dominio.ErrImagenInvalida
	}
	return m, nil
}

type etiquetaLista struct {
	et    dominio.Etiqueta
	datos DatosEtiquetaModelo
	img   EtiquetaImagen
	mapa  *raster.Mapa
}

// ImprimirConModelo imprime las etiquetas pedidas con la imagen de la pantalla. Valida todo
// antes de mandar nada; después, bajo el candado de etiquetas, relee que siga PENDIENTE y
// que el precio no haya cambiado justo antes de cada envío. Una falla corta la tanda. A3.
// Una baja concurrente del modelo no frena una tanda ya empezada: el modelo se valida una
// sola vez, al principio, y las etiquetas siguientes se imprimen con él.
func (s *Servicio) ImprimirConModelo(ctx context.Context, modeloID int64, etiquetas []EtiquetaImagen) (ResultadoImpresion, error) {
	if len(etiquetas) < 1 || len(etiquetas) > 20 {
		return ResultadoImpresion{}, dominio.ErrEtiquetasPedidas
	}
	s.muEtiq.Lock()
	defer s.muEtiq.Unlock()

	m, err := s.modeloParaImprimir(ctx, modeloID)
	if err != nil {
		return ResultadoImpresion{}, err
	}
	var lista []etiquetaLista
	for _, e := range etiquetas {
		et, err := s.repo.LeerEtiqueta(ctx, s.base.Lector(), e.ID)
		if errors.Is(err, dominio.ErrNoExiste) || (err == nil && et.Estado != dominio.EtiquetaPendiente) {
			continue
		}
		if err != nil {
			return ResultadoImpresion{}, err
		}
		d, err := s.datosDeEtiquetaCola(ctx, et)
		if err != nil {
			return ResultadoImpresion{}, err
		}
		if err := m.AdmiteTipo(d.Pesable); err != nil {
			return ResultadoImpresion{}, err
		}
		if e.Version != d.Version {
			return ResultadoImpresion{}, dominio.ErrEtiquetaDesactualizada(d.Textos.Nombre)
		}
		mapa, err := decodificarPNG(ctx, e.PNG, *m.AltoPx)
		if err != nil {
			return ResultadoImpresion{}, err
		}
		lista = append(lista, etiquetaLista{et, d, e, mapa})
	}

	res := ResultadoImpresion{Impresas: []int64{}}
	for _, x := range lista {
		et, err := s.repo.LeerEtiqueta(ctx, s.base.Lector(), x.et.ID)
		if err != nil {
			return res, err
		}
		if et.Estado != dominio.EtiquetaPendiente {
			continue
		}
		d, err := s.datosDeEtiquetaCola(ctx, et)
		if err != nil {
			return res, err
		}
		if d.Version != x.img.Version {
			res.FallidaID, res.Mensaje = x.et.ID, dominio.ErrEtiquetaDesactualizada(d.Textos.Nombre).Mensaje
			return res, nil
		}
		if s.impEtiq == nil {
			res.FallidaID, res.Mensaje = x.et.ID, "No hay impresora para etiquetas."
			return res, nil
		}
		if err := s.impEtiq.ImprimirImagen(ctx, x.mapa); err != nil {
			slog.Warn("etiquetas: falló la impresión con modelo", "etiqueta", x.et.ID, "modelo", m.ID, "error", err)
			res.FallidaID = x.et.ID
			res.Mensaje = "No se pudo imprimir la etiqueta de " + d.Textos.Nombre + ". Revisá la impresora y probá de nuevo."
			return res, nil
		}
		var marcada bool
		err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
			ahora := s.ahora()
			var err error
			marcada, err = s.repo.CerrarEtiqueta(ctx, tx, x.et.ID, dominio.EtiquetaImpresa, &ahora, ahora)
			return err
		})
		if err != nil {
			return res, fmt.Errorf("marcar etiqueta %d impresa: %w", x.et.ID, err)
		}
		if marcada {
			res.Impresas = append(res.Impresas, x.et.ID)
		}
	}
	return res, nil
}

// ImprimirPruebaModelo imprime una etiqueta de prueba de un modelo guardado; no toca la cola.
func (s *Servicio) ImprimirPruebaModelo(ctx context.Context, modeloID, productoID int64, version string, png []byte) (ResultadoPrueba, error) {
	m, err := s.modeloParaImprimir(ctx, modeloID)
	if err != nil {
		return ResultadoPrueba{}, err
	}
	return s.imprimirPrueba(ctx, []byte(*m.SVG), m, *m.AltoPx, productoID, version, png)
}

// ImprimirPruebaSVG imprime una prueba con un SVG sin guardar, validado igual que al subir (D13).
func (s *Servicio) ImprimirPruebaSVG(ctx context.Context, svg []byte, productoID int64, version string, png []byte) (ResultadoPrueba, error) {
	a, err := dominio.ValidarSVGModelo(svg)
	if err != nil {
		return ResultadoPrueba{}, err
	}
	return s.imprimirPrueba(ctx, a.SVG, dominio.ModeloEtiqueta{ParaPesables: a.ParaPesables}, a.AltoPx, productoID, version, png)
}

func (s *Servicio) imprimirPrueba(ctx context.Context, svg []byte, m dominio.ModeloEtiqueta, alto int, productoID int64, version string, png []byte) (ResultadoPrueba, error) {
	d, err := s.DatosEtiquetaProducto(ctx, productoID)
	if err != nil {
		return ResultadoPrueba{}, err
	}
	if err := m.AdmiteTipo(d.Pesable); err != nil {
		return ResultadoPrueba{}, err
	}
	if version != d.Version {
		return ResultadoPrueba{}, dominio.ErrEtiquetaDesactualizada(d.Textos.Nombre)
	}
	mapa, err := decodificarPNG(ctx, png, alto)
	if err != nil {
		return ResultadoPrueba{}, err
	}
	h := sha256.New()
	h.Write(bytes.TrimSpace(svg))
	h.Write([]byte("\x1f" + strconv.FormatInt(productoID, 10) + "\x1f" + version))
	return s.imprimirPruebaMapa(ctx, hex.EncodeToString(h.Sum(nil)), mapa, "producto", productoID)
}

// imprimirPruebaMapa imprime una prueba (de etiqueta o de cartel) fuera de la cola, con la ventana de 10 s
// por huella para que un doble clic no imprima dos veces. queID solo va al registro.
func (s *Servicio) imprimirPruebaMapa(ctx context.Context, huella string, mapa *raster.Mapa, que string, queID int64) (ResultadoPrueba, error) {
	s.muEtiq.Lock()
	defer s.muEtiq.Unlock()
	ahora := s.ahora()
	s.muPrueba.Lock()
	if s.pruebas == nil {
		s.pruebas = map[string]time.Time{}
	}
	for k, t := range s.pruebas {
		if ahora.Sub(t) >= ventanaPrueba || ahora.Before(t) {
			delete(s.pruebas, k)
		}
	}
	_, repetida := s.pruebas[huella]
	s.muPrueba.Unlock()
	if repetida {
		return ResultadoPrueba{Impresa: true, Repetida: true}, nil
	}
	if s.impEtiq == nil {
		return ResultadoPrueba{Mensaje: mensajePruebaCaida}, nil
	}
	if err := s.impEtiq.ImprimirImagen(ctx, mapa); err != nil {
		slog.Warn("etiquetas: falló la prueba de un modelo", que, queID, "error", err)
		return ResultadoPrueba{Mensaje: mensajePruebaCaida}, nil
	}
	s.muPrueba.Lock()
	s.pruebas[huella] = ahora
	s.muPrueba.Unlock()
	return ResultadoPrueba{Impresa: true}, nil
}
