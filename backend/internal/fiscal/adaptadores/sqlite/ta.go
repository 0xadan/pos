package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
)

// taJSON es el formato del TA cifrado. Tipo propio: registro.Secreto lo
// enmascararía al serializar.
type taJSON struct {
	Entorno  string    `json:"entorno"`
	Huella   string    `json:"huella"`
	Token    string    `json:"token"`
	Sign     string    `json:"sign"`
	Generado time.Time `json:"generado"`
	Vence    time.Time `json:"vence"`
}

// LeerTA devuelve el TA guardado del CUIT. Solo existe para wsfe.
func (r *Repositorio) LeerTA(ctx context.Context, q db.Ejecutor, cuit, servicio string) (dominio.TAGuardado, bool, error) {
	if servicio != ServicioTA {
		return dominio.TAGuardado{}, false, nil
	}
	var cifrado sql.NullString
	err := q.QueryRowContext(ctx, `SELECT ta_cifrado FROM cuit_monotributo WHERE cuit = ?`, cuit).Scan(&cifrado)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !cifrado.Valid) {
		return dominio.TAGuardado{}, false, nil
	}
	if err != nil {
		return dominio.TAGuardado{}, false, fmt.Errorf("fiscal: leer TA: %w", err)
	}
	plano, err := r.cif.Descifrar(cifrado.String, PropositoTA(cuit, servicio))
	if err != nil {
		return dominio.TAGuardado{}, false, fmt.Errorf("fiscal: descifrar TA: %w", err)
	}
	var j taJSON
	if err := json.Unmarshal(plano, &j); err != nil {
		return dominio.TAGuardado{}, false, fmt.Errorf("fiscal: TA guardado ilegible")
	}
	return dominio.TAGuardado{Entorno: j.Entorno, Huella: j.Huella, Token: j.Token, Sign: j.Sign,
		Generado: j.Generado, Vence: j.Vence}, true, nil
}

// GuardarTA cifra y guarda el TA (reemplaza el anterior).
func (r *Repositorio) GuardarTA(ctx context.Context, tx db.Ejecutor, cuit, servicio string, ta dominio.TAGuardado, ahora time.Time) error {
	if servicio != ServicioTA {
		return fmt.Errorf("fiscal: no se guarda el TA del servicio %q", servicio)
	}
	plano, err := json.Marshal(taJSON{Entorno: ta.Entorno, Huella: ta.Huella, Token: ta.Token, Sign: ta.Sign,
		Generado: ta.Generado.UTC(), Vence: ta.Vence.UTC()})
	if err != nil {
		return fmt.Errorf("fiscal: armar TA: %w", err)
	}
	c, err := r.cif.Cifrar(plano, PropositoTA(cuit, servicio))
	if err != nil {
		return fmt.Errorf("fiscal: cifrar TA: %w", err)
	}
	res, err := tx.ExecContext(ctx, `UPDATE cuit_monotributo SET ta_cifrado = ?, updated_at = ? WHERE cuit = ?`, c, db.Fecha(ahora), cuit)
	if err != nil {
		return fmt.Errorf("fiscal: guardar TA: %w", err)
	}
	return exigirUnaFila(res)
}
