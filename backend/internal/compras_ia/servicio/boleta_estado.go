package servicio

import (
	"context"
	"errors"
	"time"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/reloj"
)

// Estado de las lecturas de boletas (RF-41, T-NUE-36): cuántas van hoy, la última y si esta foto ya se leyó.

// EstadoBoletas es lo que muestra la pantalla antes de leer. Ultima y Previa son nil si no hay.
type EstadoBoletas struct {
	Hoy, Tope int
	Ultima    *LecturaRegistrada
	// Previa es la lectura de esta misma foto que todavía se puede abrir.
	Previa *LecturaRegistrada
}

// EstadoBoletas cuenta las lecturas; sha es el SHA-256 en hexadecimal de la foto elegida ("" = ninguna).
func (s *Servicio) EstadoBoletas(ctx context.Context, sha string) (EstadoBoletas, error) {
	var out EstadoBoletas
	if s.d.Boletas == nil || s.d.Lecturas == nil || s.d.ArchivoBoletas == nil {
		return out, dominio.ErrIADesactivada
	}
	local := s.d.Reloj.Ahora().In(reloj.ZonaAR())
	desde := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, reloj.ZonaAR())
	n, err := s.d.Lecturas.Usadas(ctx, desde.UTC(), desde.AddDate(0, 0, 1).UTC())
	if err != nil {
		return out, err
	}
	out.Hoy, out.Tope = n, s.d.Config.BoletaLecturasPorDia
	ultima, ok, err := s.d.Lecturas.Ultima(ctx)
	if err != nil {
		return out, err
	}
	if ok {
		out.Ultima = &ultima
	}
	if sha == "" {
		return out, nil
	}
	previa, ok, err := s.d.Lecturas.UltimaRevisadaPorSHA(ctx, sha)
	if err != nil || !ok {
		return out, err
	}
	// Solo se ofrece abrirla si todavía se puede: sin compra, sin vencer y con la foto.
	_, err = s.LecturaPendiente(ctx, previa.ID)
	var cargada *ErrBoletaYaCargadaCompra
	switch {
	case err == nil:
		out.Previa = &previa
	case errors.As(err, &cargada), errors.Is(err, dominio.ErrBoletaVencida), errors.Is(err, dominio.ErrBoletaNoExiste):
	default:
		return out, err
	}
	return out, nil
}
