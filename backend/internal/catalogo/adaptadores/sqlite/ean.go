package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
)

// respuestaEAN es cache_ean.respuesta_json: solo los campos pedidos a la API
// (product_name, product_name_es, brands, quantity) o {"encontrado":false}.
type respuestaEAN struct {
	Encontrado *bool  `json:"encontrado,omitempty"`
	Code       string `json:"code,omitempty"`
	Nombre     string `json:"product_name,omitempty"`
	NombreES   string `json:"product_name_es,omitempty"`
	Marca      string `json:"brands,omitempty"`
	Cantidad   string `json:"quantity,omitempty"`
}

// LeerCacheEAN lee la fila de cache_ean del código; ok=false si no hay.
func (*Repositorio) LeerCacheEAN(ctx context.Context, q db.Ejecutor, codigo string) (servicio.FilaCacheEAN, bool, error) {
	var (
		f          = servicio.FilaCacheEAN{Codigo: codigo}
		raw, fecha string
	)
	err := q.QueryRowContext(ctx, "SELECT fuente, respuesta_json, consultado_en FROM cache_ean WHERE codigo = ?",
		codigo).Scan(&f.Fuente, &raw, &fecha)
	if errors.Is(err, sql.ErrNoRows) {
		return f, false, nil
	}
	if err != nil {
		return f, false, fmt.Errorf("leer cache_ean: %w", err)
	}
	var r respuestaEAN
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return f, false, fmt.Errorf("cache_ean de %s: %w", codigo, err)
	}
	if f.ConsultadoEn, err = db.LeerFecha(fecha); err != nil {
		return f, false, err
	}
	f.Encontrado = r.Encontrado == nil || *r.Encontrado
	f.Resultado.Codigo = codigo
	f.Resultado.Nombre, f.Resultado.NombreES = r.Nombre, r.NombreES
	f.Resultado.Marca, f.Resultado.Cantidad = r.Marca, r.Cantidad
	return f, true, nil
}

// GuardarCacheEAN inserta o refresca la fila del código (upsert).
func (*Repositorio) GuardarCacheEAN(ctx context.Context, q db.Ejecutor, f servicio.FilaCacheEAN) error {
	r := respuestaEAN{Code: f.Codigo, Nombre: f.Resultado.Nombre, NombreES: f.Resultado.NombreES,
		Marca: f.Resultado.Marca, Cantidad: f.Resultado.Cantidad}
	if !f.Encontrado {
		no := false
		r = respuestaEAN{Encontrado: &no}
	}
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, `INSERT INTO cache_ean (codigo, fuente, respuesta_json, consultado_en)
		VALUES (?, ?, ?, ?) ON CONFLICT (codigo) DO UPDATE SET fuente = excluded.fuente,
		respuesta_json = excluded.respuesta_json, consultado_en = excluded.consultado_en`,
		f.Codigo, f.Fuente, string(raw), db.Fecha(f.ConsultadoEn)); err != nil {
		return fmt.Errorf("guardar cache_ean: %w", err)
	}
	return nil
}
