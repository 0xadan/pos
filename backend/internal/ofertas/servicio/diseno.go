package servicio

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
)

// maxDisenos es el tope de diseños activos.
const maxDisenos = 30

// Diseno es un diseño guardado de la pieza de WhatsApp. Plantilla, colores y formato los interpreta la pantalla.
type Diseno struct {
	ID          int64
	Nombre      string
	Plantilla   string
	Colores     string
	Formato     string
	Texto       string
	ProductoIDs []int64
	CreatedAt   time.Time
}

// RepositorioDisenos guarda los diseños (migración 0069).
type RepositorioDisenos interface {
	ListarDisenos(ctx context.Context, q db.Ejecutor) ([]Diseno, error)
	NombreDisenoUsado(ctx context.Context, q db.Ejecutor, clave string) (bool, error)
	InsertarDiseno(ctx context.Context, q db.Ejecutor, d Diseno, clave string, ahora time.Time) (int64, error)
	// BajaDiseno desactiva el diseño (repetir no cambia nada); false si no existe.
	BajaDiseno(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) (bool, error)
}

// ConDisenos cablea los diseños guardados.
func (s *Servicio) ConDisenos(repo RepositorioDisenos) *Servicio {
	s.disenos = repo
	return s
}

// Disenos lista los diseños activos por nombre.
func (s *Servicio) Disenos(ctx context.Context) ([]Diseno, error) {
	return s.disenos.ListarDisenos(ctx, s.base.Lector())
}

// largoValido controla el largo en letras y que no haya caracteres de control (salvo el salto de línea).
func largoValido(t string, min, max int) bool {
	n := utf8.RuneCountInString(t)
	return n >= min && n <= max && utf8.ValidString(t) &&
		strings.IndexFunc(t, func(r rune) bool { return unicode.IsControl(r) && r != '\n' }) < 0
}

// CrearDiseno guarda un diseño con un nombre que no use otro activo.
func (s *Servicio) CrearDiseno(ctx context.Context, d Diseno) (Diseno, error) {
	d.Nombre, d.Plantilla = strings.TrimSpace(d.Nombre), strings.TrimSpace(d.Plantilla)
	switch {
	case !largoValido(d.Nombre, 1, 40):
		return Diseno{}, dominio.DatosInvalidos("Poné un nombre de hasta 40 letras.")
	case !largoValido(d.Plantilla, 1, 40):
		return Diseno{}, dominio.DatosInvalidos("Falta la plantilla del diseño.")
	case !largoValido(d.Colores, 0, 60), !largoValido(d.Formato, 0, 20):
		return Diseno{}, dominio.DatosInvalidos("Los colores o el formato no son válidos.")
	case !largoValido(d.Texto, 0, 1000):
		return Diseno{}, dominio.DatosInvalidos("El texto puede tener hasta 1000 letras.")
	}
	if _, err := s.FotosExtra(ctx, d.ProductoIDs); err != nil {
		return Diseno{}, err
	}
	if d.ProductoIDs == nil {
		d.ProductoIDs = []int64{}
	}
	d.CreatedAt = s.ahora()
	clave := strings.ToLower(d.Nombre)
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		activos, err := s.disenos.ListarDisenos(ctx, tx)
		if err != nil {
			return err
		}
		if len(activos) >= maxDisenos {
			return dominio.NuevoError(dominio.CodigoDisenosLlenos, fmt.Sprintf("Ya hay %d diseños guardados. Borrá uno para guardar otro.", maxDisenos))
		}
		usado, err := s.disenos.NombreDisenoUsado(ctx, tx, clave)
		if err != nil {
			return err
		}
		if usado {
			return dominio.NuevoError(dominio.CodigoNombreRepetido, "Ya hay un diseño con ese nombre. Elegí otro.")
		}
		d.ID, err = s.disenos.InsertarDiseno(ctx, tx, d, clave, d.CreatedAt)
		return err
	})
	if err != nil {
		return Diseno{}, err
	}
	return d, nil
}

// BajaDiseno saca un diseño de la lista.
func (s *Servicio) BajaDiseno(ctx context.Context, id int64) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ok, err := s.disenos.BajaDiseno(ctx, tx, id, s.ahora())
		if err == nil && !ok {
			return dominio.NuevoError(dominio.CodigoNoExiste, "Ese diseño no existe.")
		}
		return err
	})
}
