package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Ventas hechas sin sistema (0138, RN-28).

// VentasSinSistemaPrevias devuelve, por clave, las que ya se pasaron.
func (*Repositorio) VentasSinSistemaPrevias(ctx context.Context, q db.Ejecutor, claves []string) (map[string]servicio.VentaSinSistemaPrevia, error) {
	lista, err := json.Marshal(claves)
	if err != nil {
		return nil, err
	}
	filas, err := q.QueryContext(ctx, `SELECT v.clave_contingencia, v.id, v.numero_ticket, c.huella FROM venta v
		JOIN venta_contingencia c ON c.venta_id = v.id
		WHERE v.clave_contingencia IN (SELECT value FROM json_each(?))`, string(lista))
	if err != nil {
		return nil, fmt.Errorf("buscar ventas sin sistema ya pasadas: %w", err)
	}
	defer filas.Close()
	out := map[string]servicio.VentaSinSistemaPrevia{}
	for filas.Next() {
		var (
			clave string
			p     servicio.VentaSinSistemaPrevia
		)
		if err := filas.Scan(&clave, &p.VentaID, &p.NumeroTicket, &p.Huella); err != nil {
			return nil, fmt.Errorf("leer venta sin sistema: %w", err)
		}
		out[clave] = p
	}
	return out, filas.Err()
}

// ProductoVendido lee el producto aunque esté dado de baja.
func (*Repositorio) ProductoVendido(ctx context.Context, q db.Ejecutor, id int64) (servicio.ProductoVendido, bool, error) {
	var (
		p         servicio.ProductoVendido
		costo     int64
		venta, kg sql.NullInt64
	)
	err := q.QueryRowContext(ctx, `SELECT c.rubro_id, p.costo_centavos, p.costo_real, p.precio_venta_centavos, p.precio_kg_centavos
		FROM producto p JOIN categoria c ON c.id = p.categoria_id WHERE p.id = ?`, id).Scan(&p.RubroID, &costo, &p.CostoReal, &venta, &kg)
	if errors.Is(err, sql.ErrNoRows) {
		return p, false, nil
	}
	if err != nil {
		return p, false, fmt.Errorf("leer el producto vendido %d: %w", id, err)
	}
	p.Costo = dinero.Centavos(costo)
	p.PrecioVenta, p.PrecioKg = (*dinero.Centavos)(enteroNulo(venta)), (*dinero.Centavos)(enteroNulo(kg))
	return p, true, nil
}

// OfertaExiste dice si la oferta está en la base, vigente o no.
func (*Repositorio) OfertaExiste(ctx context.Context, q db.Ejecutor, id int64) (bool, error) {
	var hay bool
	err := q.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM oferta WHERE id = ?)", id).Scan(&hay)
	return hay, err
}

// PuedeHaberVendido: Dueño o Cajero, aunque esté dado de baja.
func (*Repositorio) PuedeHaberVendido(ctx context.Context, q db.Ejecutor, usuarioID int64) (bool, error) {
	var hay bool
	err := q.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM usuario WHERE id = ? AND rol IN ('DUENO', 'CAJERO'))", usuarioID).Scan(&hay)
	return hay, err
}

// InsertarVentaSinSistema guarda la venta ya Confirmada: ocurrió antes y no pasa por EnCurso.
func (*Repositorio) InsertarVentaSinSistema(ctx context.Context, tx db.Ejecutor, v dominio.Venta, clave string, tope int64, r *servicio.ReceptorPedido) (int64, error) {
	var tipo, nro, cond any
	if r != nil {
		tipo, nro, cond = r.DocTipo, r.DocNro, r.CondicionIVA
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO venta
		(numero_ticket, turno_id, usuario_id, dispositivo_id, cliente_id, fecha_hora, total_bruto_centavos, ajustes_centavos,
		 total_final_centavos, estado, created_at, receptor_tope_centavos,
		 receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva, origen, clave_contingencia)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'CONTINGENCIA', ?)`,
		v.NumeroTicket, v.TurnoID, v.UsuarioID, v.DispositivoID, entero(v.ClienteID), db.Fecha(v.FechaHora),
		int64(v.TotalBrutoCentavos), int64(v.AjustesCentavos), int64(v.TotalFinalCentavos), string(v.Estado), db.Fecha(v.CreatedAt), tope,
		tipo, nro, cond, clave)
	if err != nil {
		return 0, fmt.Errorf("guardar venta sin sistema: %w", err)
	}
	return res.LastInsertId()
}

// InsertarPaseContingencia guarda quién la pasó y la huella.
func (*Repositorio) InsertarPaseContingencia(ctx context.Context, tx db.Ejecutor, p servicio.PaseContingencia) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO venta_contingencia (venta_id, huella, sin_comprobar, pasada_por, autorizado_por, pasada_en)
		VALUES (?, ?, ?, ?, ?, ?)`, p.VentaID, p.Huella, bit(p.SinComprobar), p.PasadaPor, entero(p.AutorizadoPor), db.Fecha(p.PasadaEn)); err != nil {
		return fmt.Errorf("guardar el pase de la venta %d: %w", p.VentaID, err)
	}
	return nil
}

// InsertarAnuladaContingencia anota una venta marcada por error; false si ya estaba.
func (*Repositorio) InsertarAnuladaContingencia(ctx context.Context, tx db.Ejecutor, a dominio.AnuladaContingencia, dispositivoID, usuarioID int64, ahora time.Time) (bool, error) {
	res, err := tx.ExecContext(ctx, `INSERT INTO venta_contingencia_anulada (clave, hora, total_centavos, dispositivo_id, pasada_por, registrada_en)
		SELECT ?1, ?2, ?3, ?4, ?5, ?6 WHERE NOT EXISTS (SELECT 1 FROM venta_contingencia_anulada WHERE clave = ?1)`,
		a.Clave, db.Fecha(a.Hora), int64(a.Total), dispositivoID, usuarioID, db.Fecha(ahora))
	if err != nil {
		return false, fmt.Errorf("anotar una venta marcada por error: %w", err)
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

type pendienteJSON struct {
	Clave         string `json:"clave"`
	Hora          string `json:"hora"`
	TotalCentavos int64  `json:"total_centavos"`
	CuentaCobroID *int64 `json:"cuenta_cobro_id"`
}

// GuardarVentasEnCelular pisa lo que ese celular había avisado. Saca las instalaciones viejas del mismo dispositivo que ya no
// tienen nada por pasar; false si igual quedan demasiadas.
func (*Repositorio) GuardarVentasEnCelular(ctx context.Context, tx db.Ejecutor, celular string, dispositivoID int64, ventas []servicio.VentaPendiente, ahora time.Time) (bool, error) {
	lista := make([]pendienteJSON, 0, len(ventas))
	for _, v := range ventas {
		lista = append(lista, pendienteJSON{Clave: v.Clave, Hora: db.Fecha(v.Hora), TotalCentavos: int64(v.Total), CuentaCobroID: v.CuentaCobroID})
	}
	b, err := json.Marshal(lista)
	if err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM ventas_en_celular WHERE dispositivo_id = ? AND celular <> ?
			AND NOT EXISTS (SELECT 1 FROM json_each(ventas_json) j
				WHERE NOT EXISTS (SELECT 1 FROM venta v WHERE v.clave_contingencia = json_extract(j.value, '$.clave')))`, dispositivoID, celular); err != nil {
		return false, fmt.Errorf("sacar avisos viejos de un celular: %w", err)
	}
	var otros int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM ventas_en_celular WHERE dispositivo_id = ? AND celular <> ?", dispositivoID, celular).Scan(&otros); err != nil {
		return false, fmt.Errorf("contar los avisos de un celular: %w", err)
	}
	if otros >= servicio.MaxCelularesPorDispositivo {
		return false, nil
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO ventas_en_celular (celular, dispositivo_id, ventas_json, avisado_en) VALUES (?, ?, ?, ?)
		ON CONFLICT (celular) DO UPDATE SET dispositivo_id = excluded.dispositivo_id, ventas_json = excluded.ventas_json,
			avisado_en = excluded.avisado_en`, celular, dispositivoID, string(b), db.Fecha(ahora)); err != nil {
		return false, fmt.Errorf("guardar las ventas que tiene un celular: %w", err)
	}
	return true, nil
}

// AvisoCelulares junta lo que falta pasar (sin contar lo ya pasado) y los celulares que no se conectaron desde arranque, si el
// sistema se prendió con el turno ya abierto.
func (*Repositorio) AvisoCelulares(ctx context.Context, q db.Ejecutor, arranque time.Time) (servicio.AvisoCelulares, error) {
	var out servicio.AvisoCelulares
	filas, err := q.QueryContext(ctx, `SELECT d.nombre, e.avisado_en, count(*), SUM(json_extract(j.value, '$.total_centavos')), MIN(json_extract(j.value, '$.hora')),
			d.activo = 0 OR d.token_hash IS NULL
		FROM ventas_en_celular e JOIN dispositivo d ON d.id = e.dispositivo_id, json_each(e.ventas_json) j
		WHERE NOT EXISTS (SELECT 1 FROM venta v WHERE v.clave_contingencia = json_extract(j.value, '$.clave'))
		GROUP BY e.celular ORDER BY d.nombre, e.celular`)
	if err != nil {
		return out, fmt.Errorf("leer las ventas que faltan pasar: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var (
			c                servicio.CelularConVentas
			total            int64
			avisado, primera string
		)
		if err := filas.Scan(&c.Nombre, &avisado, &c.Cantidad, &total, &primera, &c.DadoBaja); err != nil {
			return out, fmt.Errorf("leer las ventas de un celular: %w", err)
		}
		c.Total = dinero.Centavos(total)
		if c.AvisadoEn, err = db.LeerFecha(avisado); err != nil {
			return out, err
		}
		if c.Desde, err = db.LeerFecha(primera); err != nil {
			return out, err
		}
		out.ConVentas = append(out.ConVentas, c)
	}
	if err := filas.Err(); err != nil || arranque.IsZero() {
		return out, err
	}
	sin, err := q.QueryContext(ctx, `SELECT d.nombre FROM dispositivo d
		WHERE d.tipo = 'PWA' AND d.activo = 1 AND d.token_hash IS NOT NULL AND COALESCE(d.ultimo_uso, d.created_at) < ?1
			AND EXISTS (SELECT 1 FROM caja_turno t WHERE t.estado = 'ABIERTO' AND t.apertura < ?1)
		ORDER BY d.nombre, d.id`, db.Fecha(arranque))
	if err != nil {
		return out, fmt.Errorf("leer los celulares sin conectar: %w", err)
	}
	defer sin.Close()
	for sin.Next() {
		var n string
		if err := sin.Scan(&n); err != nil {
			return out, err
		}
		out.SinConectar = append(out.SinConectar, n)
	}
	return out, sin.Err()
}
