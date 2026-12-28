package configuracion

// Lo que la guía del primer uso recuerda (T-NUE-67): el resultado de traer StarPOS y los pasos saltados, que
// «Hoy» avisa mientras sigan sin hacer.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/reloj"
)

// PasosPrimerUso son los pasos de la guía, en orden.
var PasosPrimerUso = []string{"local", "cobros", "usuarios", "productos"}

const (
	datoStarPOS  = "starpos"
	datoSaltados = "saltados"
)

// ResultadoStarPOS es lo que dejó la última importación de StarPOS.
type ResultadoStarPOS struct {
	Importados  int `json:"importados"`
	ParaRevisar int `json:"para_revisar"`
}

func guardarDato(ctx context.Context, tx db.Ejecutor, clave string, valor any) error {
	b, err := json.Marshal(valor)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO primer_uso_dato (clave, valor, updated_at) VALUES (?, ?, ?)
		ON CONFLICT (clave) DO UPDATE SET valor = excluded.valor, updated_at = excluded.updated_at`,
		clave, string(b), db.Fecha(reloj.Sistema{}.Ahora())); err != nil {
		return fmt.Errorf("guardar el primer uso: %w", err)
	}
	return nil
}

func (s *Servicio) leerDato(ctx context.Context, clave string, destino any) (bool, error) {
	var v string
	err := s.base.Lector().QueryRowContext(ctx, "SELECT valor FROM primer_uso_dato WHERE clave = ?", clave).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err == nil {
		err = json.Unmarshal([]byte(v), destino)
	}
	if err != nil {
		return false, fmt.Errorf("leer el primer uso: %w", err)
	}
	return true, nil
}

// AnotarStarPOS guarda lo que dejó una importación de StarPOS, en la misma transacción que la importa.
func AnotarStarPOS(ctx context.Context, tx db.Ejecutor, r ResultadoStarPOS) error {
	return guardarDato(ctx, tx, datoStarPOS, r)
}

// StarPOS devuelve la última importación; nil = nunca se trajo.
func (s *Servicio) StarPOS(ctx context.Context) (*ResultadoStarPOS, error) {
	var r ResultadoStarPOS
	ok, err := s.leerDato(ctx, datoStarPOS, &r)
	if err != nil || !ok {
		return nil, err
	}
	return &r, nil
}

// Saltados son los pasos que se dejaron para después (nunca nil).
func (s *Servicio) Saltados(ctx context.Context) ([]string, error) {
	out := []string{}
	_, err := s.leerDato(ctx, datoSaltados, &out)
	return out, err
}

// GuardarSaltados reemplaza la lista de pasos saltados. Un paso desconocido es ErrDatosInvalidos.
func (s *Servicio) GuardarSaltados(ctx context.Context, pasos []string) error {
	orden := []string{}
	for _, p := range PasosPrimerUso {
		if slices.Contains(pasos, p) {
			orden = append(orden, p)
		}
	}
	for _, p := range pasos {
		if !slices.Contains(PasosPrimerUso, p) {
			return fmt.Errorf("%w: paso %q desconocido", ErrDatosInvalidos, p)
		}
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error { return guardarDato(ctx, tx, datoSaltados, orden) })
}

// PasosPendientes son los pasos saltados que siguen sin hacer.
func (s *Servicio) PasosPendientes(ctx context.Context) ([]string, error) {
	saltados, err := s.Saltados(ctx)
	if err != nil || len(saltados) == 0 {
		return nil, err
	}
	var cobros, usuarios, productos bool
	err = s.base.Lector().QueryRowContext(ctx, `SELECT
		EXISTS (SELECT 1 FROM cuenta_cobro WHERE activo = 1),
		EXISTS (SELECT 1 FROM usuario WHERE rol = 'CAJERO' AND activo = 1),
		EXISTS (SELECT 1 FROM producto WHERE activo = 1 AND codigo_generico IS NULL)`).Scan(&cobros, &usuarios, &productos)
	if err != nil {
		return nil, fmt.Errorf("leer los pasos del primer uso: %w", err)
	}
	hecho := map[string]bool{"local": s.hayDatosDelLocal(), "cobros": cobros, "usuarios": usuarios, "productos": productos}
	return slices.DeleteFunc(saltados, func(p string) bool { return hecho[p] }), nil
}
