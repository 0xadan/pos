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
}

// filaEAN es respuesta_json en el formato nuevo.
type filaEAN struct {
	V       int                     `json:"v"`
	Fuentes map[string]respuestaEAN `json:"fuentes"`
}

func (r respuestaEAN) entrada(codigo string) servicio.EntradaCacheEAN {
	e := servicio.EntradaCacheEAN{Encontrado: r.Encontrado == nil || *r.Encontrado}
	if e.Encontrado {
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
			r.Code = f.Codigo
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
