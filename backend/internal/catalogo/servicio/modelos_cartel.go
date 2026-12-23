package servicio

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"unicode/utf8"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// Modelos de cartel de oferta del Dueño para la Epson 80 mm (T-DIS-14, RF-16, propuesta 0060, ADR 0078).
// Igual que los de etiqueta (ADR 0077): el mismo validador con las marcas del cartel, el SVG que se guarda
// es el re-serializado, baja lógica y final, hasta 20 activos. Sin PIN ni auditoría, como los carteles
// (ADR 0068); las rutas son solo del Dueño (shared/permisos). Imprimir un cartel con modelo va por la cola
// de carteles del módulo ofertas, que pregunta por el modelo con ModeloCartelParaImprimir.

// ValidarModeloCartel revisa un SVG de cartel sin guardarlo.
func (s *Servicio) ValidarModeloCartel(svg []byte) (dominio.Analisis, error) {
	return dominio.ValidarSVGCartel(svg)
}

// completarModeloCartel deriva las marcas y el código de barras del SVG guardado.
func completarModeloCartel(m dominio.ModeloCartel) dominio.ModeloCartel {
	if a, err := dominio.ValidarSVGCartel([]byte(m.SVG)); err == nil {
		m.Marcas, m.TieneCodigoBarras = a.Marcas, a.TieneCodigoBarras
	}
	return m
}

// SubirModeloCartel valida y guarda un modelo (el SVG re-serializado).
func (s *Servicio) SubirModeloCartel(ctx context.Context, nombre string, svg []byte) (dominio.ModeloCartel, []string, error) {
	nombre = strings.TrimSpace(nombre)
	if n := utf8.RuneCountInString(nombre); n < 1 || n > dominio.MaxNombreModelo {
		return dominio.ModeloCartel{}, nil, dominio.ErrNombreModelo
	}
	a, err := dominio.ValidarSVGCartel(svg)
	if err != nil {
		return dominio.ModeloCartel{}, nil, err
	}
	var m dominio.ModeloCartel
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		activos, err := s.repo.ListarModelosCartel(ctx, tx)
		if err != nil {
			return err
		}
		for _, x := range activos {
			if strings.EqualFold(x.Nombre, nombre) {
				return dominio.ErrModeloRepetido(nombre)
			}
		}
		if len(activos) >= dominio.MaxModelosActivos {
			return dominio.ErrModelosCartelTope
		}
		id, err := s.repo.InsertarModeloCartel(ctx, tx, nombre, string(a.SVG), a.AltoPx, s.ahora())
		if err != nil {
			return err
		}
		m, err = s.repo.LeerModeloCartel(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.ModeloCartel{}, nil, fmt.Errorf("subir modelo de cartel: %w", err)
	}
	return completarModeloCartel(m), a.Avisos, nil
}

// ModelosCartel lista los activos por orden de alta.
func (s *Servicio) ModelosCartel(ctx context.Context) ([]dominio.ModeloCartel, error) {
	ls, err := s.repo.ListarModelosCartel(ctx, s.base.Lector())
	if err != nil {
		return nil, err
	}
	for i := range ls {
		ls[i] = completarModeloCartel(ls[i])
	}
	return ls, nil
}

// ModeloCartel devuelve un modelo con su SVG (también uno dado de baja).
func (s *Servicio) ModeloCartel(ctx context.Context, id int64) (dominio.ModeloCartel, error) {
	m, err := s.repo.LeerModeloCartel(ctx, s.base.Lector(), id)
	if err != nil {
		return m, err
	}
	return completarModeloCartel(m), nil
}

// BajaModeloCartel da de baja un modelo (idempotente; la baja es final).
func (s *Servicio) BajaModeloCartel(ctx context.Context, id int64) (dominio.ModeloCartel, error) {
	var out dominio.ModeloCartel
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		m, err := s.repo.LeerModeloCartel(ctx, tx, id)
		if err != nil {
			return err
		}
		if m.Activo {
			if err := s.repo.BajaModeloCartel(ctx, tx, id, s.ahora()); err != nil {
				return err
			}
		}
		out, err = s.repo.LeerModeloCartel(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.ModeloCartel{}, fmt.Errorf("baja del modelo de cartel %d: %w", id, err)
	}
	return completarModeloCartel(out), nil
}

// ModeloCartelParaImprimir exige un modelo activo y devuelve su alto (la imagen tiene que medir 576 × alto).
func (s *Servicio) ModeloCartelParaImprimir(ctx context.Context, id int64) (int, error) {
	m, err := s.repo.LeerModeloCartel(ctx, s.base.Lector(), id)
	if err != nil {
		return 0, err
	}
	if !m.Activo {
		return 0, dominio.ErrModeloDeBaja
	}
	return m.AltoPx, nil
}

// ImprimirPruebaCartel imprime un cartel de prueba de un modelo guardado; no pasa por la cola.
func (s *Servicio) ImprimirPruebaCartel(ctx context.Context, modeloID int64, png []byte) (ResultadoPrueba, error) {
	alto, err := s.ModeloCartelParaImprimir(ctx, modeloID)
	if err != nil {
		return ResultadoPrueba{}, err
	}
	m, err := s.repo.LeerModeloCartel(ctx, s.base.Lector(), modeloID)
	if err != nil {
		return ResultadoPrueba{}, err
	}
	return s.imprimirPruebaCartel(ctx, []byte(m.SVG), alto, modeloID, png)
}

// ImprimirPruebaCartelSVG imprime una prueba con un SVG sin guardar, validado igual que al subir.
func (s *Servicio) ImprimirPruebaCartelSVG(ctx context.Context, svg []byte, png []byte) (ResultadoPrueba, error) {
	a, err := dominio.ValidarSVGCartel(svg)
	if err != nil {
		return ResultadoPrueba{}, err
	}
	return s.imprimirPruebaCartel(ctx, a.SVG, a.AltoPx, 0, png)
}

// ImprimirPruebaCartelFijo imprime una prueba de un modelo del sistema, que la pantalla ya dibujó (ADR 0082).
func (s *Servicio) ImprimirPruebaCartelFijo(ctx context.Context, png []byte) (ResultadoPrueba, error) {
	return s.imprimirPruebaCartel(ctx, nil, 0, 0, png)
}

func (s *Servicio) imprimirPruebaCartel(ctx context.Context, svg []byte, alto int, modeloID int64, png []byte) (ResultadoPrueba, error) {
	mapa, err := decodificarPNG(ctx, png, alto)
	if err != nil {
		return ResultadoPrueba{}, err
	}
	h := sha256.New()
	h.Write([]byte("cartel\x1f"))
	h.Write(bytes.TrimSpace(svg))
	h.Write([]byte{0x1f})
	h.Write(png)
	return s.imprimirPruebaMapa(ctx, hex.EncodeToString(h.Sum(nil)), mapa, "modelo_cartel", modeloID)
}
