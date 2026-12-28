package sqlite

import (
	"context"
	"fmt"
	"time"

	"pos/backend/internal/shared/db"
)

// Lo usado en el día de cada función con IA (T-NUE-13): las mismas tablas y ventanas que cuentan para el tope.

func contarEntre(ctx context.Context, base *db.Base, consulta string, desde, hasta time.Time) (int, error) {
	var n int
	if err := base.Lector().QueryRowContext(ctx, consulta, db.Fecha(desde), db.Fecha(hasta)).Scan(&n); err != nil {
		return 0, fmt.Errorf("contar lo usado en el día: %w", err)
	}
	return n, nil
}

// Usadas cuenta las lecturas de boletas de [desde, hasta).
func (l *Lecturas) Usadas(ctx context.Context, desde, hasta time.Time) (int, error) {
	return contarEntre(ctx, l.base, "SELECT count(*) FROM lectura_boleta WHERE fecha_hora >= ? AND fecha_hora < ?", desde, hasta)
}

// Usadas cuenta las lecturas de listas de [desde, hasta).
func (l *LecturasLista) Usadas(ctx context.Context, desde, hasta time.Time) (int, error) {
	return contarEntre(ctx, l.base, "SELECT count(*) FROM lectura_lista WHERE fecha_hora >= ? AND fecha_hora < ?", desde, hasta)
}

// Usados cuenta los «Quitar fondo» de [desde, hasta).
func (r *UsosFondo) Usados(ctx context.Context, desde, hasta time.Time) (int, error) {
	return contarEntre(ctx, r.base, "SELECT count(*) FROM foto_quitar_fondo_uso WHERE created_at >= ? AND created_at < ?", desde, hasta)
}
