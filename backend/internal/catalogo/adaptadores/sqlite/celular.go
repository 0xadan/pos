package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// LeerSolicitudCelular busca un pedido de precio o alta hecho desde un celular por su clave (T-AND1-02).
func (*Repositorio) LeerSolicitudCelular(ctx context.Context, q db.Ejecutor, clave string) (servicio.SolicitudCelular, bool, error) {
	var (
		s               servicio.SolicitudCelular
		antes, etiqueta sql.NullInt64
		precio          int64
		creada          string
	)
	err := q.QueryRowContext(ctx, `SELECT clave_solicitud, tipo, producto_id, huella, precio_antes_centavos,
		precio_centavos, etiqueta_id, usuario_id, dispositivo_id, created_at
		FROM solicitud_celular WHERE clave_solicitud = ?`, clave).Scan(&s.Clave, &s.Tipo, &s.ProductoID, &s.Huella,
		&antes, &precio, &etiqueta, &s.UsuarioID, &s.DispositivoID, &creada)
	if errors.Is(err, sql.ErrNoRows) {
		return s, false, nil
	}
	if err != nil {
		return s, false, fmt.Errorf("leer la solicitud del celular: %w", err)
	}
	s.PrecioCentavos = dinero.Centavos(precio)
	if antes.Valid {
		v := dinero.Centavos(antes.Int64)
		s.PrecioAntesCentavos = &v
	}
	if etiqueta.Valid {
		s.EtiquetaID = &etiqueta.Int64
	}
	if s.CreatedAt, err = db.LeerFecha(creada); err != nil {
		return s, false, err
	}
	return s, true, nil
}

// InsertarSolicitudCelular guarda la clave con lo que se aplicó.
func (*Repositorio) InsertarSolicitudCelular(ctx context.Context, q db.Ejecutor, s servicio.SolicitudCelular) error {
	var antes, etiqueta any
	if s.PrecioAntesCentavos != nil {
		antes = int64(*s.PrecioAntesCentavos)
	}
	if s.EtiquetaID != nil {
		etiqueta = *s.EtiquetaID
	}
	if _, err := q.ExecContext(ctx, `INSERT INTO solicitud_celular (clave_solicitud, tipo, producto_id, huella,
		precio_antes_centavos, precio_centavos, etiqueta_id, usuario_id, dispositivo_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, s.Clave, s.Tipo, s.ProductoID, s.Huella, antes,
		int64(s.PrecioCentavos), etiqueta, s.UsuarioID, s.DispositivoID, db.Fecha(s.CreatedAt)); err != nil {
		return fmt.Errorf("guardar la solicitud del celular: %w", err)
	}
	return nil
}
