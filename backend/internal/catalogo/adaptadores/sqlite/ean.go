package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
)

// versionCacheEAN es la versión del formato de cache_ean.respuesta_json con
// una entrada por fuente (ADR 0080). Las filas sin "v" son del formato
// anterior: una sola fuente (la de la columna fuente) con los campos pedidos
// a la API o {"encontrado":false}.
const versionCacheEAN = 2

// maxFuenteCacheEAN es el tope de la columna cache_ean.fuente (0010).
const maxFuenteCacheEAN = 40

// respuestaEAN es lo que contestó una fuente: los campos de texto, la foto y
// la ficha, o {"encontrado":false}. consultado_en solo va en el formato nuevo.
type respuestaEAN struct {
	Encontrado   *bool  `json:"encontrado,omitempty"`
	ConsultadoEn string `json:"consultado_en,omitempty"`
	Code         string `json:"code,omitempty"`
	Nombre       string `json:"product_name,omitempty"`
	NombreES     string `json:"product_name_es,omitempty"`
	Marca        string `json:"brands,omitempty"`
	Cantidad     string `json:"quantity,omitempty"`
	FotoURL      string `json:"foto_url,omitempty"`
	FichaURL     string `json:"ficha_url,omitempty"`
	Descartada   bool   `json:"descartada,omitempty"`
}

// filaEAN es respuesta_json en el formato nuevo.
type filaEAN struct {
	V       int                     `json:"v"`
	Fuentes map[string]respuestaEAN `json:"fuentes"`
}

func (r respuestaEAN) entrada(codigo string) servicio.EntradaCacheEAN {
	e := servicio.EntradaCacheEAN{Encontrado: r.Encontrado == nil || *r.Encontrado}
	if e.Encontrado {
		e.Descartada = r.Descartada
		e.Resultado.Codigo = codigo
		e.Resultado.Nombre, e.Resultado.NombreES = r.Nombre, r.NombreES
		e.Resultado.Marca, e.Resultado.Cantidad = r.Marca, r.Cantidad
		e.Resultado.FotoURL, e.Resultado.FichaURL = r.FotoURL, r.FichaURL
	}
	return e
}

// LeerCacheEAN lee la fila de cache_ean del código; ok=false si no hay. Una
// fila del formato anterior se lee como una entrada de su fuente: si encontró
// queda marcada Vieja (se reconsulta y, si no se puede, sigue sirviendo).
func (*Repositorio) LeerCacheEAN(ctx context.Context, q db.Ejecutor, codigo string) (servicio.FilaCacheEAN, bool, error) {
	var (
		f                  = servicio.FilaCacheEAN{Codigo: codigo}
		fuente, raw, fecha string
	)
	err := q.QueryRowContext(ctx, "SELECT fuente, respuesta_json, consultado_en FROM cache_ean WHERE codigo = ?",
		codigo).Scan(&fuente, &raw, &fecha)
	if errors.Is(err, sql.ErrNoRows) {
		return f, false, nil
	}
	if err != nil {
		return f, false, fmt.Errorf("leer cache_ean: %w", err)
	}
	return filaCacheEAN(codigo, fuente, raw, fecha)
}

// filaCacheEAN interpreta una fila de cache_ean ya leída.
func filaCacheEAN(codigo, fuente, raw, fecha string) (servicio.FilaCacheEAN, bool, error) {
	f := servicio.FilaCacheEAN{Codigo: codigo}
	var err error
	if f.ConsultadoEn, err = db.LeerFecha(fecha); err != nil {
		return f, false, err
	}
	var sobre struct {
		V *int `json:"v"`
	}
	if err := json.Unmarshal([]byte(raw), &sobre); err != nil {
		return f, false, fmt.Errorf("cache_ean de %s: %w", codigo, err)
	}
	if sobre.V == nil {
		var r respuestaEAN
		if err := json.Unmarshal([]byte(raw), &r); err != nil {
			return f, false, fmt.Errorf("cache_ean de %s: %w", codigo, err)
		}
		e := r.entrada(codigo)
		e.ConsultadoEn, e.Vieja = f.ConsultadoEn, e.Encontrado
		f.Entradas = map[string]servicio.EntradaCacheEAN{fuente: e}
		return f, true, nil
	}
	var fila filaEAN
	if err := json.Unmarshal([]byte(raw), &fila); err != nil {
		return f, false, fmt.Errorf("cache_ean de %s: %w", codigo, err)
	}
	f.Entradas = make(map[string]servicio.EntradaCacheEAN, len(fila.Fuentes))
	for nombre, r := range fila.Fuentes {
		e := r.entrada(codigo)
		if e.ConsultadoEn, err = db.LeerFecha(r.ConsultadoEn); err != nil {
			e.ConsultadoEn = f.ConsultadoEn
		}
		f.Entradas[nombre] = e
	}
	return f, true, nil
}

// GuardarCacheEAN inserta o refresca la fila del código (upsert) en el formato
// nuevo. La columna fuente lleva las fuentes de la fila unidas con "+".
func (*Repositorio) GuardarCacheEAN(ctx context.Context, q db.Ejecutor, f servicio.FilaCacheEAN) error {
	fila := filaEAN{V: versionCacheEAN, Fuentes: make(map[string]respuestaEAN, len(f.Entradas))}
	nombres := make([]string, 0, len(f.Entradas))
	for nombre, e := range f.Entradas {
		nombres = append(nombres, nombre)
		r := respuestaEAN{ConsultadoEn: db.Fecha(e.ConsultadoEn)}
		if e.Encontrado {
			r.Code, r.Descartada = f.Codigo, e.Descartada
			r.Nombre, r.NombreES = e.Resultado.Nombre, e.Resultado.NombreES
			r.Marca, r.Cantidad = e.Resultado.Marca, e.Resultado.Cantidad
			r.FotoURL, r.FichaURL = e.Resultado.FotoURL, e.Resultado.FichaURL
		} else {
			no := false
			r.Encontrado = &no
		}
		fila.Fuentes[nombre] = r
	}
	sort.Strings(nombres)
	fuente := strings.Join(nombres, "+")
	if fuente == "" || len(fuente) > maxFuenteCacheEAN {
		fuente = "varias"
	}
	raw, err := json.Marshal(fila)
	if err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, `INSERT INTO cache_ean (codigo, fuente, respuesta_json, consultado_en)
		VALUES (?, ?, ?, ?) ON CONFLICT (codigo) DO UPDATE SET fuente = excluded.fuente,
		respuesta_json = excluded.respuesta_json, consultado_en = excluded.consultado_en`,
		f.Codigo, fuente, string(raw), db.Fecha(f.ConsultadoEn)); err != nil {
		return fmt.Errorf("guardar cache_ean: %w", err)
	}
	return nil
}

// ListarProductosSinFoto devuelve los productos activos sin foto (sin los de
// precio libre) con cada código y lo que hay en la caché, del más vendido al
// menos vendido en los últimos 90 días (ADR 0135).
func (*Repositorio) ListarProductosSinFoto(ctx context.Context, q db.Ejecutor) ([]servicio.ProductoSinFoto, error) {
	filas, err := q.QueryContext(ctx, `WITH vendidos AS (
			SELECT producto_id, COUNT(*) AS n FROM item_venta
			WHERE producto_id IS NOT NULL AND created_at >= strftime('%Y-%m-%dT%H:%M:%fZ', 'now', '-90 days')
			GROUP BY producto_id)
		SELECT p.id, p.nombre, cb.codigo, COALESCE(c.fuente, ''), COALESCE(c.respuesta_json, ''), COALESCE(c.consultado_en, '')
		FROM producto p JOIN codigo_barra cb ON cb.producto_id = p.id
		LEFT JOIN cache_ean c ON c.codigo = cb.codigo
		LEFT JOIN vendidos v ON v.producto_id = p.id
		WHERE p.activo = 1 AND p.foto_path IS NULL AND p.tipo <> 'PRECIO_LIBRE'
		ORDER BY COALESCE(v.n, 0) DESC, p.id, cb.unidades_por_pack, cb.codigo`)
	if err != nil {
		return nil, fmt.Errorf("listar productos sin foto: %w", err)
	}
	defer filas.Close()
	var out []servicio.ProductoSinFoto
	for filas.Next() {
		var (
			p                  servicio.ProductoSinFoto
			fuente, raw, fecha string
		)
		if err := filas.Scan(&p.ProductoID, &p.Nombre, &p.Codigo, &fuente, &raw, &fecha); err != nil {
			return nil, err
		}
		p.Cache.Codigo = p.Codigo
		if raw != "" {
			if p.Cache, _, err = filaCacheEAN(p.Codigo, fuente, raw, fecha); err != nil {
				return nil, err
			}
		}
		out = append(out, p)
	}
	return out, filas.Err()
}
