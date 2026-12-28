package configuracion

// Primer uso (ADR 0087): si ya se terminó la guía de la primera vez. Se guarda en la base, no en la pantalla.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
)

const clavePrimerUso = "primer_uso_terminado"

// PrimerUsoTerminado dice si no hay que mostrar la guía: porque se terminó o porque el local ya está en uso (hay una
// venta). Cuando lo deduce, lo guarda. Los datos del local no cuentan: el instalador ya los deja cargados.
func (s *Servicio) PrimerUsoTerminado(ctx context.Context) (bool, error) {
	var marcado, hayVentas bool
	err := s.base.Lector().QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM ajuste_sistema WHERE clave = ?),
		EXISTS (SELECT 1 FROM venta)`, clavePrimerUso).Scan(&marcado, &hayVentas)
	if err != nil {
		return false, fmt.Errorf("leer el primer uso: %w", err)
	}
	if marcado {
		return true, nil
	}
	if !hayVentas {
		return false, nil
	}
	return true, s.TerminarPrimerUso(ctx)
}

// hayDatosDelLocal mira si comercio.json tiene algo cargado; sin archivo o ilegible, no.
func (s *Servicio) hayDatosDelLocal() bool {
	datos, err := os.ReadFile(filepath.Join(s.dir, "comercio.json"))
	if errors.Is(err, fs.ErrNotExist) || err != nil {
		return false
	}
	var campos map[string]any
	if json.Unmarshal(datos, &campos) != nil {
		return false
	}
	for _, v := range campos {
		if texto, ok := v.(string); ok && texto != "" {
			return true
		}
	}
	return false
}

// TerminarPrimerUso anota que la guía no va más. Repetirlo no cambia nada.
func (s *Servicio) TerminarPrimerUso(ctx context.Context) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO ajuste_sistema (clave, valor, updated_at) VALUES (?, 1, ?)
			ON CONFLICT (clave) DO NOTHING`, clavePrimerUso, db.Fecha(reloj.Sistema{}.Ahora())); err != nil {
			return fmt.Errorf("guardar el primer uso: %w", err)
		}
		return nil
	})
}

func (m *manejador) verPrimerUso(w http.ResponseWriter, r *http.Request) {
	terminado, err := m.svc.PrimerUsoTerminado(r.Context())
	if err != nil {
		m.fallo(w, r, "primer uso", err)
		return
	}
	starpos, err := m.svc.StarPOS(r.Context())
	if err != nil {
		m.fallo(w, r, "primer uso", err)
		return
	}
	saltados, err := m.svc.Saltados(r.Context())
	if err != nil {
		m.fallo(w, r, "primer uso", err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, struct {
		Terminado bool              `json:"terminado"`
		StarPOS   *ResultadoStarPOS `json:"starpos"`
		Saltados  []string          `json:"saltados"`
	}{terminado, starpos, saltados})
}

// terminarPrimerUso acepta sin cuerpo (no toca lo saltado) o {"saltados":[…]}.
func (m *manejador) terminarPrimerUso(w http.ResponseWriter, r *http.Request) {
	var c struct {
		Saltados []string `json:"saltados"`
	}
	if r.ContentLength != 0 {
		if err := servidor.LeerJSON(w, r, &c); err != nil {
			datosInvalidos(w)
			return
		}
	}
	if c.Saltados != nil {
		if err := m.svc.GuardarSaltados(r.Context(), c.Saltados); err != nil {
			m.fallo(w, r, "primer uso", err)
			return
		}
	}
	if err := m.svc.TerminarPrimerUso(r.Context()); err != nil {
		m.fallo(w, r, "primer uso", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
