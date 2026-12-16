package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
)

// Frase guarda en la tabla secreto la clave derivada de la frase del Dueño (nunca la frase), con AES-256-GCM y
// la clave de datos (AAD cifrado.PropositoClaveFrase, ADR 0063).
type Frase struct{ cifrador *cifrado.Cifrador }

func NuevoFrase(c *cifrado.Cifrador) *Frase { return &Frase{cifrador: c} }

// Guardar escribe o reemplaza la clave; true si ya había una fila, aunque fuera ilegible.
func (f *Frase) Guardar(ctx context.Context, q db.Ejecutor, ahora time.Time, cf *cifrado.ClaveFrase) (bool, error) {
	texto, err := f.cifrador.CifrarClaveFrase(cf)
	if err != nil {
		return false, fmt.Errorf("cifrar la clave de la frase: %w", err)
	}
	var habia bool
	if err := q.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM secreto WHERE proposito = ?)", cifrado.PropositoClaveFrase).Scan(&habia); err != nil {
		return false, fmt.Errorf("buscar la clave de la frase: %w", err)
	}
	fecha := db.Fecha(ahora)
	if _, err := q.ExecContext(ctx, `INSERT INTO secreto (proposito, valor_cifrado, created_at, updated_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (proposito) DO UPDATE SET valor_cifrado = excluded.valor_cifrado, updated_at = excluded.updated_at`,
		cifrado.PropositoClaveFrase, texto, fecha, fecha); err != nil {
		return false, fmt.Errorf("guardar la clave de la frase: %w", err)
	}
	return habia, nil
}

// Leer devuelve la clave y cuándo se cargó; false si no hay. Solo una fila que no se descifra o con contenido
// inválido da dominio.ErrFraseIlegible: una falla de la base sale como está.
func (f *Frase) Leer(ctx context.Context, q db.Ejecutor) (*cifrado.ClaveFrase, time.Time, bool, error) {
	var texto, fecha string
	err := q.QueryRowContext(ctx, "SELECT valor_cifrado, updated_at FROM secreto WHERE proposito = ?", cifrado.PropositoClaveFrase).Scan(&texto, &fecha)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, time.Time{}, false, nil
	}
	if err != nil {
		return nil, time.Time{}, false, fmt.Errorf("leer la clave de la frase: %w", err)
	}
	cf, err := f.cifrador.DescifrarClaveFrase(texto)
	if err != nil {
		return nil, time.Time{}, false, fmt.Errorf("%w: %w", dominio.ErrFraseIlegible, err)
	}
	cuando, err := time.Parse(time.RFC3339, fecha)
	if err != nil {
		return nil, time.Time{}, false, fmt.Errorf("fecha de la clave de la frase: %w", err)
	}
	return cf, cuando, true, nil
}
