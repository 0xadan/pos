package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/db"
)

// Lecturas guarda los pedidos de lectura de boletas y su resultado en lectura_boleta y
// lectura_boleta_resultado, de solo agregado (RN-24, T-PC5-09).
type Lecturas struct{ base *db.Base }

var _ servicio.RegistroLecturas = (*Lecturas)(nil)

// NuevoLecturas arma el registro sobre la base.
func NuevoLecturas(base *db.Base) *Lecturas { return &Lecturas{base: base} }

// RegistrarPedido cuenta y guarda en la misma transacción: el tope no se pasa con pedidos a la vez.
func (l *Lecturas) RegistrarPedido(ctx context.Context, p servicio.PedidoLectura, desde, hasta time.Time, tope int) (int64, int, error) {
	var id int64
	var usadas int
	err := l.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := tx.QueryRowContext(ctx,
			"SELECT count(*) FROM lectura_boleta WHERE fecha_hora >= ? AND fecha_hora < ?",
			db.Fecha(desde), db.Fecha(hasta)).Scan(&usadas); err != nil {
			return fmt.Errorf("contar las lecturas del día: %w", err)
		}
		if usadas >= tope {
			return dominio.ErrTopeLecturas
		}
		ahora := db.Fecha(p.FechaHora)
		var adjunto any // las lecturas manuales no tienen adjunto del asistente
		if p.AdjuntoID > 0 {
			adjunto = p.AdjuntoID
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO lectura_boleta
			(boleta_token, proveedor_id, usuario_id, dispositivo_id, sha256_imagen, funcion, modelo, fecha_hora, created_at,
			 asistente_adjunto_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.Token, p.ProveedorID, p.UsuarioID, p.DispositivoID, p.SHA256, p.Funcion, p.Modelo, ahora, ahora, adjunto)
		if err != nil {
			return fmt.Errorf("registrar la lectura de la boleta: %w", err)
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		usadas++
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	return id, usadas, nil
}

// RegistrarResultado guarda el resultado de un pedido.
func (l *Lecturas) RegistrarResultado(ctx context.Context, lecturaID int64, codigo string, lineas, descartadas int, ahora time.Time) error {
	return l.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO lectura_boleta_resultado (lectura_id, codigo, lineas, descartadas, created_at)
			VALUES (?, ?, ?, ?, ?)`, lecturaID, codigo, lineas, descartadas, db.Fecha(ahora))
		if err != nil {
			return fmt.Errorf("registrar el resultado de la lectura: %w", err)
		}
		return nil
	})
}

// PorToken busca el pedido de un token.
func (l *Lecturas) PorToken(ctx context.Context, token string) (servicio.LecturaRegistrada, bool, error) {
	var r servicio.LecturaRegistrada
	var fecha string
	err := l.base.Lector().QueryRowContext(ctx,
		"SELECT id, proveedor_id, sha256_imagen, fecha_hora FROM lectura_boleta WHERE boleta_token = ?", token).
		Scan(&r.ID, &r.ProveedorID, &r.SHA256, &fecha)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.LecturaRegistrada{}, false, nil
	}
	if err != nil {
		return servicio.LecturaRegistrada{}, false, fmt.Errorf("leer la lectura de la boleta: %w", err)
	}
	if r.FechaHora, err = time.Parse("2006-01-02T15:04:05.000Z", fecha); err != nil {
		return servicio.LecturaRegistrada{}, false, fmt.Errorf("fecha de la lectura: %w", err)
	}
	return r, true, nil
}

// Ultima devuelve el último pedido de lectura.
func (l *Lecturas) Ultima(ctx context.Context) (servicio.LecturaRegistrada, bool, error) {
	return l.una(ctx, "SELECT id, proveedor_id, sha256_imagen, fecha_hora FROM lectura_boleta ORDER BY id DESC LIMIT 1")
}

// UltimaRevisadaPorSHA devuelve el último pedido de esa imagen que dejó revisión.
func (l *Lecturas) UltimaRevisadaPorSHA(ctx context.Context, sha string) (servicio.LecturaRegistrada, bool, error) {
	return l.una(ctx, `SELECT b.id, b.proveedor_id, b.sha256_imagen, b.fecha_hora FROM lectura_boleta b
		JOIN lectura_boleta_revision r ON r.lectura_id = b.id WHERE b.sha256_imagen = ? ORDER BY b.id DESC LIMIT 1`, sha)
}

func (l *Lecturas) una(ctx context.Context, consulta string, args ...any) (servicio.LecturaRegistrada, bool, error) {
	var r servicio.LecturaRegistrada
	var fecha string
	err := l.base.Lector().QueryRowContext(ctx, consulta, args...).Scan(&r.ID, &r.ProveedorID, &r.SHA256, &fecha)
	if errors.Is(err, sql.ErrNoRows) {
		return r, false, nil
	}
	if err != nil {
		return r, false, fmt.Errorf("leer las lecturas de boletas: %w", err)
	}
	r.FechaHora, err = db.LeerFecha(fecha)
	return r, err == nil, err
}

// GuardarRevision guarda las líneas leídas de una lectura del asistente (solo agregado) para abrirlas después.
func (l *Lecturas) GuardarRevision(ctx context.Context, lecturaID int64, lineasJSON string, ahora time.Time) error {
	return l.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO lectura_boleta_revision (lectura_id, lineas_json, created_at) VALUES (?, ?, ?)`,
			lecturaID, lineasJSON, db.Fecha(ahora)); err != nil {
			return fmt.Errorf("guardar la revisión de la boleta: %w", err)
		}
		return nil
	})
}

// LeerRevision devuelve la revisión guardada de una lectura; ok es false si no hay (o no es del asistente).
func (l *Lecturas) LeerRevision(ctx context.Context, lecturaID int64) (servicio.RevisionLectura, bool, error) {
	var r servicio.RevisionLectura
	var fecha string
	err := l.base.Lector().QueryRowContext(ctx, `SELECT l.id, l.boleta_token, l.proveedor_id, l.sha256_imagen, l.fecha_hora, v.lineas_json
		FROM lectura_boleta l JOIN lectura_boleta_revision v ON v.lectura_id = l.id WHERE l.id = ?`, lecturaID).
		Scan(&r.LecturaID, &r.Token, &r.ProveedorID, &r.SHA256, &fecha, &r.LineasJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.RevisionLectura{}, false, nil
	}
	if err != nil {
		return servicio.RevisionLectura{}, false, fmt.Errorf("leer la revisión de la boleta: %w", err)
	}
	if r.FechaHora, err = db.LeerFecha(fecha); err != nil {
		return servicio.RevisionLectura{}, false, fmt.Errorf("fecha de la lectura: %w", err)
	}
	return r, true, nil
}

// AdjuntoDeMensaje devuelve el adjunto del pedido (mensaje) del Dueño, si lo hay.
func (l *Lecturas) AdjuntoDeMensaje(ctx context.Context, mensajeID int64) (servicio.AdjuntoLectura, bool, error) {
	var a servicio.AdjuntoLectura
	err := l.base.Lector().QueryRowContext(ctx,
		"SELECT id, proveedor_id FROM asistente_adjunto WHERE mensaje_id = ?", mensajeID).Scan(&a.ID, &a.ProveedorID)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.AdjuntoLectura{}, false, nil
	}
	if err != nil {
		return servicio.AdjuntoLectura{}, false, fmt.Errorf("leer el adjunto del pedido: %w", err)
	}
	return a, true, nil
}

// TokensPorSHA devuelve los tokens de las lecturas de esa imagen, de la más vieja a la más nueva.
func (l *Lecturas) TokensPorSHA(ctx context.Context, sha string) ([]string, error) {
	filas, err := l.base.Lector().QueryContext(ctx,
		"SELECT boleta_token FROM lectura_boleta WHERE sha256_imagen = ? ORDER BY id", sha)
	if err != nil {
		return nil, fmt.Errorf("buscar lecturas de la imagen: %w", err)
	}
	defer filas.Close()
	var out []string
	for filas.Next() {
		var t string
		if err := filas.Scan(&t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, filas.Err()
}

// LecturasLista guarda los pedidos de lectura de listas de corredores y su resultado en lectura_lista
// y lectura_lista_resultado, de solo agregado (RN-24, T-PC6-01).
type LecturasLista struct{ base *db.Base }

var _ servicio.RegistroLecturasLista = (*LecturasLista)(nil)

// NuevoLecturasLista arma el registro sobre la base.
func NuevoLecturasLista(base *db.Base) *LecturasLista { return &LecturasLista{base: base} }

// RegistrarPedido cuenta y guarda en la misma transacción: el tope no se pasa con pedidos a la vez.
func (l *LecturasLista) RegistrarPedido(ctx context.Context, p servicio.PedidoLecturaLista, desde, hasta time.Time, tope int) (int64, int, error) {
	var id int64
	var usadas int
	err := l.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := tx.QueryRowContext(ctx,
			"SELECT count(*) FROM lectura_lista WHERE fecha_hora >= ? AND fecha_hora < ?",
			db.Fecha(desde), db.Fecha(hasta)).Scan(&usadas); err != nil {
			return fmt.Errorf("contar las lecturas de listas del día: %w", err)
		}
		if usadas >= tope {
			return dominio.ErrTopeLecturasLista
		}
		ahora := db.Fecha(p.FechaHora)
		res, err := tx.ExecContext(ctx, `INSERT INTO lectura_lista
			(lista_token, proveedor_id, usuario_id, dispositivo_id, sha256_archivo, mime_type, modelo, fecha_hora, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.Token, p.ProveedorID, p.UsuarioID, p.DispositivoID, p.SHA256, p.MimeType, p.Modelo, ahora, ahora)
		if err != nil {
			return fmt.Errorf("registrar la lectura de la lista: %w", err)
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		usadas++
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	return id, usadas, nil
}

// RegistrarResultado guarda el resultado de un pedido.
func (l *LecturasLista) RegistrarResultado(ctx context.Context, lecturaID int64, codigo string, lineas, descartadas int, ahora time.Time) error {
	return l.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO lectura_lista_resultado (lectura_id, codigo, lineas, descartadas, created_at)
			VALUES (?, ?, ?, ?, ?)`, lecturaID, codigo, lineas, descartadas, db.Fecha(ahora))
		if err != nil {
			return fmt.Errorf("registrar el resultado de la lectura de lista: %w", err)
		}
		return nil
	})
}

// PorToken busca el pedido de un token.
func (l *LecturasLista) PorToken(ctx context.Context, token string) (servicio.LecturaListaRegistrada, bool, error) {
	var r servicio.LecturaListaRegistrada
	var fecha string
	err := l.base.Lector().QueryRowContext(ctx,
		"SELECT id, proveedor_id, sha256_archivo, fecha_hora FROM lectura_lista WHERE lista_token = ?", token).
		Scan(&r.ID, &r.ProveedorID, &r.SHA256, &fecha)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.LecturaListaRegistrada{}, false, nil
	}
	if err != nil {
		return servicio.LecturaListaRegistrada{}, false, fmt.Errorf("leer la lectura de la lista: %w", err)
	}
	if r.FechaHora, err = time.Parse("2006-01-02T15:04:05.000Z", fecha); err != nil {
		return servicio.LecturaListaRegistrada{}, false, fmt.Errorf("fecha de la lectura de la lista: %w", err)
	}
	return r, true, nil
}

// TokensPorSHA devuelve los tokens de las lecturas de ese archivo, de la más vieja a la más nueva.
func (l *LecturasLista) TokensPorSHA(ctx context.Context, sha string) ([]string, error) {
	filas, err := l.base.Lector().QueryContext(ctx,
		"SELECT lista_token FROM lectura_lista WHERE sha256_archivo = ? ORDER BY id", sha)
	if err != nil {
		return nil, fmt.Errorf("buscar lecturas del archivo: %w", err)
	}
	defer filas.Close()
	var out []string
	for filas.Next() {
		var t string
		if err := filas.Scan(&t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, filas.Err()
}
