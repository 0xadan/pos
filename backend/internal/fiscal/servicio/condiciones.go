package servicio

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

// Caché persistida de condiciones IVA del receptor (T-PC3-05, RN-11, dec. 8, ADR 0038). Abrir el cobro nunca consulta a
// ARCA: lee la tabla arca_condicion_iva o, si está vacía, el respaldo. El refresco corre en su propia gorutina, fuera de
// la cola por CUIT + punto de venta, a lo sumo una vez por día y con timeout de 10 s.

const (
	plazoRefrescoCondiciones = 10 * time.Second
	vigenciaCondiciones      = 24 * time.Hour
)

// condicionesRespaldo: RI, Exento, Consumidor Final y Monotributo (caché vacía).
var condicionesRespaldo = []dominio.CondicionIVA{
	{ID: 1, Desc: "IVA Responsable Inscripto", Clase: "C"},
	{ID: 4, Desc: "IVA Sujeto Exento", Clase: "C"},
	{ID: 5, Desc: "Consumidor Final", Clase: "C"},
	{ID: 6, Desc: "Responsable Monotributo", Clase: "C"},
}

// FuenteCondiciones es lo que usa el refresco (lo cumple *ClienteWSFE).
type FuenteCondiciones interface {
	CondicionesIVAReceptor(ctx context.Context, cuit, clase string) ([]dominio.CondicionIVA, error)
}

// Condiciones es la caché persistida de condiciones IVA del receptor.
type Condiciones struct {
	base   *db.Base
	fuente FuenteCondiciones
	reloj  reloj.Reloj

	mu      sync.Mutex
	enVuelo bool
	wg      sync.WaitGroup
}

// NuevasCondiciones arma la caché.
func NuevasCondiciones(b *db.Base, fuente FuenteCondiciones, r reloj.Reloj) *Condiciones {
	return &Condiciones{base: b, fuente: fuente, reloj: r}
}

// Listar devuelve las condiciones persistidas o, si no hay, el respaldo. Nunca consulta a ARCA.
func (c *Condiciones) Listar(ctx context.Context, q db.Ejecutor) ([]dominio.CondicionIVA, error) {
	filas, err := q.QueryContext(ctx, `SELECT id, descripcion FROM arca_condicion_iva ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("fiscal: leer condiciones IVA: %w", err)
	}
	defer filas.Close()
	var out []dominio.CondicionIVA
	for filas.Next() {
		x := dominio.CondicionIVA{Clase: "C"}
		if err := filas.Scan(&x.ID, &x.Desc); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	if err := filas.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return append([]dominio.CondicionIVA(nil), condicionesRespaldo...), nil
	}
	return out, nil
}

// Disparar pide un refresco sin bloquear (a lo sumo uno por día). Es seguro con el receptor nil.
func (c *Condiciones) Disparar(cuit string) {
	if c == nil || c.fuente == nil {
		return
	}
	c.mu.Lock()
	if c.enVuelo {
		c.mu.Unlock()
		return
	}
	c.enVuelo = true
	c.wg.Add(1)
	c.mu.Unlock()
	go func() {
		defer c.wg.Done()
		defer func() { c.mu.Lock(); c.enVuelo = false; c.mu.Unlock() }()
		defer registro.AtajarPanico(nil, "condiciones IVA") // B-056
		c.refrescar(cuit)
	}()
}

// Esperar bloquea hasta que terminan los refrescos en vuelo (para las pruebas).
func (c *Condiciones) Esperar() {
	if c != nil {
		c.wg.Wait()
	}
}

func (c *Condiciones) refrescar(cuit string) {
	ctx, cancelar := context.WithTimeout(context.Background(), plazoRefrescoCondiciones)
	defer cancelar()
	ahora := c.reloj.Ahora()
	var ultima string
	err := c.base.EnLectura(ctx, func(q db.Ejecutor) error {
		return q.QueryRowContext(ctx, `SELECT COALESCE(MAX(actualizado_at), '') FROM arca_condicion_iva`).Scan(&ultima)
	})
	if err != nil {
		slog.Warn("fiscal: no se pudo leer la caché de condiciones IVA", atributosError(cuit, err)...)
		return
	}
	if ultima != "" {
		if t, e := time.Parse(time.RFC3339Nano, ultima); e == nil && ahora.Sub(t) < vigenciaCondiciones {
			return
		}
	}
	lista, err := c.fuente.CondicionesIVAReceptor(ctx, cuit, "C")
	if err != nil || len(lista) == 0 {
		slog.Warn("fiscal: no se pudieron actualizar las condiciones IVA; queda la caché", atributosError(cuit, err)...)
		return
	}
	f := db.Fecha(ahora)
	err = c.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, e := tx.ExecContext(ctx, `DELETE FROM arca_condicion_iva`); e != nil {
			return e
		}
		for _, x := range lista {
			if _, e := tx.ExecContext(ctx, `INSERT INTO arca_condicion_iva (id, descripcion, actualizado_at) VALUES (?, ?, ?)`,
				x.ID, x.Desc, f); e != nil {
				return e
			}
		}
		return nil
	})
	if err != nil {
		slog.Warn("fiscal: no se pudieron guardar las condiciones IVA", atributosError(cuit, err)...)
	}
}

// ConCondiciones conecta la caché al servicio fiscal.
func (s *Servicio) ConCondiciones(c *Condiciones) *Servicio {
	s.cond = c
	return s
}

// CondicionesIVA lista las condiciones (caché o respaldo), sin llamar a ARCA.
func (s *Servicio) CondicionesIVA(ctx context.Context, q db.Ejecutor) ([]dominio.CondicionIVA, error) {
	c := s.cond
	if c == nil {
		c = &Condiciones{} // Listar solo lee la tabla
	}
	return c.Listar(ctx, q)
}

// RubrosHabilitados lee cuit_rubro (sin los rubros dados de baja); sin filas, vacío = el CUIT factura todo (RF-54, dec. 2).
func (s *Servicio) RubrosHabilitados(ctx context.Context, q db.Ejecutor, cuit string) ([]int64, error) {
	filas, err := q.QueryContext(ctx, `SELECT cr.rubro_id FROM cuit_rubro cr JOIN rubro r ON r.id = cr.rubro_id
		WHERE cr.cuit = ? AND r.deleted_at IS NULL ORDER BY cr.rubro_id`, cuit)
	if err != nil {
		return nil, fmt.Errorf("fiscal: leer rubros del CUIT: %w", err)
	}
	defer filas.Close()
	var out []int64
	for filas.Next() {
		var id int64
		if err := filas.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, filas.Err()
}

// LeerBase corre fn en una lectura de la base del servicio.
func (s *Servicio) LeerBase(ctx context.Context, fn func(q db.Ejecutor) error) error {
	return s.base.EnLectura(ctx, fn)
}

// atributosError arma los atributos del log sin el error crudo del WSFE (puede traer URL o texto de transporte):
// solo el código de *dominio.Error o, si no, el tipo.
func atributosError(cuit string, err error) []any {
	a := []any{"cuit", cuit}
	var de *dominio.Error
	switch {
	case err == nil:
	case errors.As(err, &de):
		a = append(a, "codigo", de.Codigo)
	default:
		a = append(a, "tipo", fmt.Sprintf("%T", err))
	}
	return a
}
