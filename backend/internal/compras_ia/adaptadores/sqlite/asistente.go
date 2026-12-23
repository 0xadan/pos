package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/db"
)

// RepoAsistente guarda y lee el registro del asistente (RF-82, RN-24): tres
// tablas de solo agregado. Las escrituras van en la transacción de quien llama;
// las lecturas, por el pool de lectura.
type RepoAsistente struct{}

// NuevoRepoAsistente arma el repositorio.
func NuevoRepoAsistente() *RepoAsistente { return &RepoAsistente{} }

// NuevaConversacion abre una conversación del Dueño en un dispositivo.
func (RepoAsistente) NuevaConversacion(ctx context.Context, tx db.Ejecutor, usuarioID, dispositivoID int64, ahora time.Time) (int64, error) {
	r, err := tx.ExecContext(ctx,
		"INSERT INTO asistente_conversacion (usuario_id, dispositivo_id, created_at) VALUES (?, ?, ?)",
		usuarioID, dispositivoID, db.Fecha(ahora))
	if err != nil {
		return 0, fmt.Errorf("guardar la conversación del asistente: %w", err)
	}
	return r.LastInsertId()
}

// ConversacionExiste dice si hay una conversación con ese id.
func (RepoAsistente) ConversacionExiste(ctx context.Context, q db.Ejecutor, id int64) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, "SELECT 1 FROM asistente_conversacion WHERE id = ?", id).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("buscar la conversación del asistente: %w", err)
	}
	return true, nil
}

// InsertarMensaje guarda un pedido (sin estado) o una respuesta (con estado).
func (RepoAsistente) InsertarMensaje(ctx context.Context, tx db.Ejecutor, m dominio.MensajeAsistente) (int64, error) {
	var estado, modelo any
	if m.Estado != "" {
		estado = string(m.Estado)
	}
	if m.Modelo != "" {
		modelo = m.Modelo
	}
	r, err := tx.ExecContext(ctx,
		`INSERT INTO asistente_mensaje (conversacion_id, rol, texto, estado, modelo, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		m.ConversacionID, string(m.Rol), m.Texto, estado, modelo, db.Fecha(m.CreadoEn))
	if err != nil {
		return 0, fmt.Errorf("guardar el mensaje del asistente: %w", err)
	}
	return r.LastInsertId()
}

// InsertarPaso guarda una función pedida por el modelo.
func (RepoAsistente) InsertarPaso(ctx context.Context, tx db.Ejecutor, p dominio.PasoAsistente) (int64, error) {
	rec := 0
	if p.Recortado {
		rec = 1
	}
	r, err := tx.ExecContext(ctx,
		`INSERT INTO asistente_paso (conversacion_id, mensaje_id, numero, herramienta, argumentos_json,
			estado, resultado_json, filas, recortado, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ConversacionID, p.MensajeID, p.Numero, p.Herramienta, p.ArgumentosJSON,
		string(p.Estado), p.ResultadoJSON, p.Filas, rec, db.Fecha(p.CreadoEn))
	if err != nil {
		return 0, fmt.Errorf("guardar el paso del asistente: %w", err)
	}
	return r.LastInsertId()
}

// PasoExiste dice si hay un paso con ese id.
func (RepoAsistente) PasoExiste(ctx context.Context, q db.Ejecutor, id int64) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, "SELECT 1 FROM asistente_paso WHERE id = ?", id).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("buscar el paso del asistente: %w", err)
	}
	return true, nil
}

// ContarPedidos cuenta los pedidos del Dueño en [desde, hasta) (el cupo diario).
func (RepoAsistente) ContarPedidos(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) (int, error) {
	var n int
	err := q.QueryRowContext(ctx,
		`SELECT (SELECT COUNT(*) FROM asistente_mensaje WHERE rol = 'DUENO' AND created_at >= ?1 AND created_at < ?2)
			+ (SELECT COUNT(*) FROM asistente_texto_pedido WHERE created_at >= ?1 AND created_at < ?2)`,
		db.Fecha(desde), db.Fecha(hasta)).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("contar los pedidos del asistente: %w", err)
	}
	return n, nil
}

const colsMensaje = "id, conversacion_id, rol, texto, COALESCE(estado, ''), COALESCE(modelo, ''), created_at"

type escaneable interface{ Scan(...any) error }

func leerMensaje(s escaneable) (dominio.MensajeAsistente, error) {
	var m dominio.MensajeAsistente
	var rol, estado, creado string
	if err := s.Scan(&m.ID, &m.ConversacionID, &rol, &m.Texto, &estado, &m.Modelo, &creado); err != nil {
		return m, err
	}
	m.Rol, m.Estado = dominio.RolMensaje(rol), dominio.EstadoMensaje(estado)
	t, err := db.LeerFecha(creado)
	if err != nil {
		return m, err
	}
	m.CreadoEn = t
	return m, nil
}

// UltimosMensajes devuelve hasta limite mensajes de la conversación, los más
// nuevos, en orden cronológico.
func (RepoAsistente) UltimosMensajes(ctx context.Context, q db.Ejecutor, conversacionID int64, limite int) ([]dominio.MensajeAsistente, error) {
	filas, err := q.QueryContext(ctx,
		"SELECT "+colsMensaje+" FROM asistente_mensaje WHERE conversacion_id = ? ORDER BY id DESC LIMIT ?",
		conversacionID, limite)
	if err != nil {
		return nil, fmt.Errorf("leer el historial del asistente: %w", err)
	}
	defer filas.Close()
	var out []dominio.MensajeAsistente
	for filas.Next() {
		m, err := leerMensaje(filas)
		if err != nil {
			return nil, fmt.Errorf("leer el historial del asistente: %w", err)
		}
		out = append([]dominio.MensajeAsistente{m}, out...)
	}
	return out, filas.Err()
}

// Conversaciones lista de la más nueva a la más vieja, con id < antesDeID (0 = desde la última).
func (RepoAsistente) Conversaciones(ctx context.Context, q db.Ejecutor, antesDeID int64, limite int) ([]dominio.ResumenConversacion, error) {
	const consulta = `
SELECT c.id, c.created_at,
	COALESCE((SELECT substr(texto, 1, 120) FROM asistente_mensaje m WHERE m.conversacion_id = c.id AND m.rol = 'DUENO' ORDER BY m.id LIMIT 1), ''),
	(SELECT COUNT(*) FROM asistente_mensaje m WHERE m.conversacion_id = c.id),
	COALESCE((SELECT estado FROM asistente_mensaje m WHERE m.conversacion_id = c.id AND m.rol = 'ASISTENTE' ORDER BY m.id DESC LIMIT 1), '')
FROM asistente_conversacion c
WHERE (? = 0 OR c.id < ?)
ORDER BY c.id DESC LIMIT ?`
	filas, err := q.QueryContext(ctx, consulta, antesDeID, antesDeID, limite)
	if err != nil {
		return nil, fmt.Errorf("listar las conversaciones del asistente: %w", err)
	}
	defer filas.Close()
	var out []dominio.ResumenConversacion
	for filas.Next() {
		var r dominio.ResumenConversacion
		var creado, estado string
		if err := filas.Scan(&r.ID, &creado, &r.PrimeraPregunta, &r.Mensajes, &estado); err != nil {
			return nil, fmt.Errorf("listar las conversaciones del asistente: %w", err)
		}
		t, err := db.LeerFecha(creado)
		if err != nil {
			return nil, err
		}
		r.CreadoEn, r.UltimoEstado = t, dominio.EstadoMensaje(estado)
		out = append(out, r)
	}
	return out, filas.Err()
}

// Conversacion lee una conversación con sus mensajes y los pasos de cada pedido.
// dominio.ErrConversacionNoExiste si no está.
func (RepoAsistente) Conversacion(ctx context.Context, q db.Ejecutor, id int64) (dominio.ConversacionCompleta, error) {
	var c dominio.ConversacionCompleta
	var creado string
	err := q.QueryRowContext(ctx, "SELECT id, created_at FROM asistente_conversacion WHERE id = ?", id).Scan(&c.ID, &creado)
	if errors.Is(err, sql.ErrNoRows) {
		return c, dominio.ErrConversacionNoExiste
	}
	if err != nil {
		return c, fmt.Errorf("leer la conversación del asistente: %w", err)
	}
	if c.CreadoEn, err = db.LeerFecha(creado); err != nil {
		return c, err
	}
	filas, err := q.QueryContext(ctx, "SELECT "+colsMensaje+" FROM asistente_mensaje WHERE conversacion_id = ? ORDER BY id", id)
	if err != nil {
		return c, fmt.Errorf("leer los mensajes del asistente: %w", err)
	}
	for filas.Next() {
		m, err := leerMensaje(filas)
		if err != nil {
			_ = filas.Close()
			return c, fmt.Errorf("leer los mensajes del asistente: %w", err)
		}
		c.Mensajes = append(c.Mensajes, dominio.MensajeConPasos{MensajeAsistente: m})
	}
	if err := filas.Err(); err != nil {
		_ = filas.Close()
		return c, err
	}
	_ = filas.Close()

	pasos, err := q.QueryContext(ctx,
		`SELECT id, conversacion_id, mensaje_id, numero, herramienta, argumentos_json, estado, resultado_json,
			filas, recortado, created_at FROM asistente_paso WHERE conversacion_id = ? ORDER BY mensaje_id, numero`, id)
	if err != nil {
		return c, fmt.Errorf("leer los pasos del asistente: %w", err)
	}
	defer pasos.Close()
	for pasos.Next() {
		var p dominio.PasoAsistente
		var estado, creado string
		var rec int
		if err := pasos.Scan(&p.ID, &p.ConversacionID, &p.MensajeID, &p.Numero, &p.Herramienta, &p.ArgumentosJSON,
			&estado, &p.ResultadoJSON, &p.Filas, &rec, &creado); err != nil {
			return c, fmt.Errorf("leer los pasos del asistente: %w", err)
		}
		p.Estado, p.Recortado = dominio.EstadoPaso(estado), rec == 1
		if p.CreadoEn, err = db.LeerFecha(creado); err != nil {
			return c, err
		}
		for i := range c.Mensajes {
			if c.Mensajes[i].ID == p.MensajeID {
				c.Mensajes[i].Pasos = append(c.Mensajes[i].Pasos, p)
			}
		}
	}
	if err := pasos.Err(); err != nil {
		return c, err
	}
	adj, err := q.QueryContext(ctx,
		`SELECT id, conversacion_id, mensaje_id, proveedor_id, mime, bytes, sha256, COALESCE(nombre, '') FROM asistente_adjunto
		 WHERE conversacion_id = ? ORDER BY id`, id)
	if err != nil {
		return c, fmt.Errorf("leer los adjuntos del asistente: %w", err)
	}
	defer adj.Close()
	for adj.Next() {
		var a dominio.AdjuntoAsistente
		if err := adj.Scan(&a.ID, &a.ConversacionID, &a.MensajeID, &a.ProveedorID, &a.Mime, &a.Bytes, &a.SHA256, &a.Nombre); err != nil {
			return c, fmt.Errorf("leer los adjuntos del asistente: %w", err)
		}
		for i := range c.Mensajes {
			if c.Mensajes[i].ID == a.MensajeID && c.Mensajes[i].Adjunto == nil {
				c.Mensajes[i].Adjunto = &a
			}
		}
	}
	return c, adj.Err()
}

// InsertarAdjunto guarda la foto adjunta de un pedido (asistente_adjunto, solo agregado). Los bytes no
// se guardan acá: viven como foto pendiente de la lectura.
func (RepoAsistente) InsertarAdjunto(ctx context.Context, tx db.Ejecutor, a dominio.AdjuntoAsistente) (int64, error) {
	r, err := tx.ExecContext(ctx,
		`INSERT INTO asistente_adjunto (conversacion_id, mensaje_id, tipo, proveedor_id, mime, bytes, sha256, nombre, created_at)
		 VALUES (?, ?, 'BOLETA', ?, ?, ?, ?, NULLIF(?, ''), ?)`,
		a.ConversacionID, a.MensajeID, a.ProveedorID, a.Mime, a.Bytes, a.SHA256, a.Nombre, db.Fecha(a.CreadoEn))
	if err != nil {
		return 0, fmt.Errorf("guardar el adjunto del asistente: %w", err)
	}
	return r.LastInsertId()
}

// ContarBorradoresDia cuenta lo que dejó el asistente con esa función en [desde, hasta), solo pasos OK:
// en encolar_etiquetas, las etiquetas encoladas; en las demás, un paso es un borrador. Se lee fuera de la
// transacción del borrador: es inocuo porque el asistente atiende un pedido a la vez.
func (RepoAsistente) ContarBorradoresDia(ctx context.Context, q db.Ejecutor, herramienta string, desde, hasta time.Time) (int, error) {
	consulta := `SELECT COUNT(*) FROM asistente_paso WHERE herramienta = ? AND estado = 'OK' AND created_at >= ? AND created_at < ?`
	if herramienta == dominio.FuncEncolarEtiquetas {
		consulta = `SELECT COALESCE(SUM(CASE WHEN json_valid(resultado_json)
			THEN COALESCE(json_array_length(resultado_json, '$.encoladas'), 0) ELSE 0 END), 0)
			FROM asistente_paso WHERE herramienta = ? AND estado = 'OK' AND created_at >= ? AND created_at < ?`
	}
	var n int
	if err := q.QueryRowContext(ctx, consulta, herramienta, db.Fecha(desde), db.Fecha(hasta)).Scan(&n); err != nil {
		return 0, fmt.Errorf("contar los borradores del asistente: %w", err)
	}
	return n, nil
}

// InsertarPedidoTexto registra un pedido de «Proponer con IA» antes de llamar al proveedor.
func (RepoAsistente) InsertarPedidoTexto(ctx context.Context, tx db.Ejecutor, usuarioID, dispositivoID int64, datosJSON string, ahora time.Time) (int64, error) {
	r, err := tx.ExecContext(ctx, `INSERT INTO asistente_texto_pedido (usuario_id, dispositivo_id, datos_json, estado, created_at)
		VALUES (?, ?, ?, 'PEDIDO', ?)`, usuarioID, dispositivoID, datosJSON, db.Fecha(ahora))
	if err != nil {
		return 0, fmt.Errorf("guardar el pedido de texto: %w", err)
	}
	return r.LastInsertId()
}

// CerrarPedidoTexto anota el resultado (una sola vez); texto vacío = sin texto.
func (RepoAsistente) CerrarPedidoTexto(ctx context.Context, tx db.Ejecutor, id int64, estado, texto string) error {
	var t any
	if texto != "" {
		t = texto
	}
	if _, err := tx.ExecContext(ctx, "UPDATE asistente_texto_pedido SET estado = ?, texto = ? WHERE id = ?", estado, t, id); err != nil {
		return fmt.Errorf("cerrar el pedido de texto: %w", err)
	}
	return nil
}
