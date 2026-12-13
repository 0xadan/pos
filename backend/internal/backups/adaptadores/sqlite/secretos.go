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
	"pos/backend/internal/shared/registro"
)

// Propósitos (AAD) de los tres secretos de Drive: copiados a otra fila no se descifran (RNF-04).
const (
	PropositoClientID     = "drive.client_id"
	PropositoClientSecret = "drive.client_secret"
	PropositoRefreshToken = "drive.refresh_token"
)

// Secretos guarda client_id, client_secret y refresh_token en la tabla secreto
// (AES-256-GCM con la clave de datos; AAD = propósito).
type Secretos struct{ cifrador *cifrado.Cifrador }

func NuevoSecretos(c *cifrado.Cifrador) *Secretos { return &Secretos{cifrador: c} }

// Guardar escribe los tres juntos (o ninguno: usar la transacción de quien llama).
func (s *Secretos) Guardar(ctx context.Context, q db.Ejecutor, ahora time.Time, cli dominio.ClienteOAuth, refresh registro.Secreto) error {
	for _, p := range []struct{ proposito, valor string }{
		{PropositoClientID, cli.ClientID}, {PropositoClientSecret, string(cli.ClientSecret)}, {PropositoRefreshToken, string(refresh)},
	} {
		c, err := s.cifrador.Cifrar([]byte(p.valor), p.proposito)
		if err != nil {
			return fmt.Errorf("cifrar %s: %w", p.proposito, err)
		}
		f := db.Fecha(ahora)
		if _, err := q.ExecContext(ctx, `INSERT INTO secreto (proposito, valor_cifrado, created_at, updated_at) VALUES (?, ?, ?, ?)
			ON CONFLICT (proposito) DO UPDATE SET valor_cifrado = excluded.valor_cifrado, updated_at = excluded.updated_at`,
			p.proposito, c, f, f); err != nil {
			return fmt.Errorf("guardar %s: %w", p.proposito, err)
		}
	}
	return nil
}

// Cliente devuelve client_id y client_secret guardados; ok=false si falta alguno.
func (s *Secretos) Cliente(ctx context.Context, q db.Ejecutor) (cli dominio.ClienteOAuth, ok bool, err error) {
	id, okID, err := s.leer(ctx, q, PropositoClientID)
	if err != nil || !okID {
		return dominio.ClienteOAuth{}, false, err
	}
	sec, okSec, err := s.leer(ctx, q, PropositoClientSecret)
	if err != nil || !okSec {
		return dominio.ClienteOAuth{}, false, err
	}
	return dominio.ClienteOAuth{ClientID: id, ClientSecret: registro.Secreto(sec)}, true, nil
}

// RefreshToken devuelve el refresh token guardado; ok=false si no hay.
func (s *Secretos) RefreshToken(ctx context.Context, q db.Ejecutor) (registro.Secreto, bool, error) {
	v, ok, err := s.leer(ctx, q, PropositoRefreshToken)
	return registro.Secreto(v), ok, err
}

// Borrar elimina los tres secretos.
func (s *Secretos) Borrar(ctx context.Context, q db.Ejecutor) error {
	_, err := q.ExecContext(ctx, "DELETE FROM secreto WHERE proposito IN (?, ?, ?)", PropositoClientID, PropositoClientSecret, PropositoRefreshToken)
	return err
}

func (s *Secretos) leer(ctx context.Context, q db.Ejecutor, proposito string) (string, bool, error) {
	var c string
	err := q.QueryRowContext(ctx, "SELECT valor_cifrado FROM secreto WHERE proposito = ?", proposito).Scan(&c)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	plano, err := s.cifrador.Descifrar(c, proposito)
	if err != nil {
		return "", false, fmt.Errorf("descifrar %s: %w", proposito, err)
	}
	return string(plano), true, nil
}
