package sesion

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
)

// Acciones de auditoría de los celulares (RN-21).
const (
	AccionDispositivoVinculado = "DISPOSITIVO_VINCULADO"
	AccionDispositivoRevocado  = "DISPOSITIVO_REVOCADO"
)

// Acciones devuelve el catálogo de este paquete para auditoria.NuevoServicio.
func Acciones() []string { return []string{AccionDispositivoVinculado, AccionDispositivoRevocado} }

// MaxNombreCelular es el largo máximo del nombre de un celular, en letras.
const MaxNombreCelular = 40

// Errores de los celulares.
var (
	ErrNombreInvalido  = errors.New("nombre de celular inválido")
	ErrNombreRepetido  = errors.New("ya hay un dispositivo con ese nombre")
	ErrCelularNoExiste = errors.New("ese celular no está en la lista")
)

// Olvidador borra la verificación del Dueño de un dispositivo (lo cumple *usuarios.Servicio).
type Olvidador interface {
	OlvidarVerificacion(dispositivoID int64)
}

// Vinculacion es el resultado de vincular. El token solo viaja en la cookie.
type Vinculacion struct {
	Token       registro.Secreto
	Dispositivo Dispositivo
}

// Celular es un renglón de la lista de dispositivos vinculados.
type Celular struct {
	ID          int64
	Nombre      string
	VinculadoEn time.Time
	UltimoUso   *time.Time
}

// Celulares vincula, lista y da de baja los celulares.
type Celulares struct {
	base    *db.Base
	reloj   reloj.Reloj
	codigos *Codigos
	aud     *auditoria.Servicio
	desc    Desconectador
	olv     Olvidador
}

// NuevoCelulares arma el servicio. La auditoría tiene que aceptar Acciones().
func NuevoCelulares(b *db.Base, r reloj.Reloj, c *Codigos, a *auditoria.Servicio, d Desconectador, o Olvidador) *Celulares {
	return &Celulares{base: b, reloj: r, codigos: c, aud: a, desc: d, olv: o}
}

// detalleCelular es el detalle_json de las dos acciones (nunca el código ni el token).
type detalleCelular struct {
	Nombre string `json:"nombre"`
}

// Vincular gasta el código y da de alta el celular, auditado a nombre del Dueño, que es quien pidió el código con su
// PIN. El código se mira antes que el nombre (para no revelar qué nombres existen) y se gasta solo si el alta se guardó.
func (s *Celulares) Vincular(ctx context.Context, codigo registro.Secreto, nombre string) (Vinculacion, error) {
	var v Vinculacion
	err := s.codigos.Usar(codigo, func() error {
		nombre = strings.TrimSpace(nombre)
		if nombre == "" || utf8.RuneCountInString(nombre) > MaxNombreCelular || strings.ContainsFunc(nombre, unicode.IsControl) {
			return ErrNombreInvalido
		}
		tok := NuevoToken()
		return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
			if err := nombreLibre(ctx, tx, nombre); err != nil {
				return err
			}
			var dueno int64
			if err := tx.QueryRowContext(ctx,
				"SELECT id FROM usuario WHERE rol = 'DUENO' AND deleted_at IS NULL ORDER BY id LIMIT 1").Scan(&dueno); err != nil {
				return fmt.Errorf("buscar el Dueño: %w", err)
			}
			ahora := db.Fecha(s.reloj.Ahora())
			r, err := tx.ExecContext(ctx, `INSERT INTO dispositivo (nombre, tipo, token_hash, activo, created_at, updated_at)
				VALUES (?, ?, ?, 1, ?, ?)`, nombre, TipoPWA, HashToken(tok), ahora, ahora)
			if err != nil {
				return fmt.Errorf("guardar el celular: %w", err)
			}
			id, err := r.LastInsertId()
			if err != nil {
				return fmt.Errorf("guardar el celular: %w", err)
			}
			if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
				UsuarioID: dueno, AutorizadoPor: &dueno, DispositivoID: id,
				Accion: AccionDispositivoVinculado, Entidad: entidadDispositivo, EntidadID: &id,
				Detalle: detalleCelular{Nombre: nombre},
			}); err != nil {
				return err
			}
			v = Vinculacion{Token: tok, Dispositivo: Dispositivo{ID: id, Nombre: nombre, Tipo: TipoPWA}}
			return nil
		})
	})
	if err != nil {
		return Vinculacion{}, err
	}
	return v, nil
}

// nombreLibre compara sin distinguir mayúsculas contra los dispositivos activos (SQLite no lo hace con acentos) y
// contra «Caja PC».
func nombreLibre(ctx context.Context, q db.Ejecutor, nombre string) error {
	if strings.EqualFold(nombre, nombreCajaPC) {
		return ErrNombreRepetido
	}
	rows, err := q.QueryContext(ctx, "SELECT nombre FROM dispositivo WHERE activo = 1 AND deleted_at IS NULL")
	if err != nil {
		return fmt.Errorf("leer los nombres: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var otro string
		if err := rows.Scan(&otro); err != nil {
			return fmt.Errorf("leer los nombres: %w", err)
		}
		if strings.EqualFold(otro, nombre) {
			return ErrNombreRepetido
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("leer los nombres: %w", err)
	}
	return nil
}

// Listar devuelve los celulares vinculados.
func (s *Celulares) Listar(ctx context.Context) ([]Celular, error) {
	rows, err := s.base.Lector().QueryContext(ctx, `SELECT id, nombre, created_at, ultimo_uso FROM dispositivo
		WHERE tipo = ? AND activo = 1 AND deleted_at IS NULL ORDER BY id`, TipoPWA)
	if err != nil {
		return nil, fmt.Errorf("listar los celulares: %w", err)
	}
	defer rows.Close()
	var cs []Celular
	for rows.Next() {
		var c Celular
		var creado string
		var uso sql.NullString
		if err := rows.Scan(&c.ID, &c.Nombre, &creado, &uso); err != nil {
			return nil, fmt.Errorf("leer un celular: %w", err)
		}
		if c.VinculadoEn, err = db.LeerFecha(creado); err != nil {
			return nil, fmt.Errorf("leer un celular: %w", err)
		}
		if uso.Valid {
			t, err := db.LeerFecha(uso.String)
			if err != nil {
				return nil, fmt.Errorf("leer un celular: %w", err)
			}
			c.UltimoUso = &t
		}
		cs = append(cs, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listar los celulares: %w", err)
	}
	return cs, nil
}

// CajaVinculadaEn es desde cuándo está «Caja PC» (la lista la muestra primera); nil si no hay.
func (s *Celulares) CajaVinculadaEn(ctx context.Context) (*time.Time, error) {
	var creada string
	err := s.base.Lector().QueryRowContext(ctx, `SELECT created_at FROM dispositivo
		WHERE nombre = ? AND tipo = ? AND activo = 1 AND deleted_at IS NULL ORDER BY id LIMIT 1`,
		nombreCajaPC, tipoCaja).Scan(&creada)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leer la caja: %w", err)
	}
	t, err := db.LeerFecha(creada)
	if err != nil {
		return nil, fmt.Errorf("leer la caja: %w", err)
	}
	return &t, nil
}

// darDeBaja es la baja de un celular: sin token ni operador. La fila queda para la auditoría.
const darDeBaja = `UPDATE dispositivo SET activo = 0, deleted_at = ?, updated_at = ?, token_hash = NULL,
	operador_usuario_id = NULL WHERE tipo = 'PWA' AND activo = 1 AND deleted_at IS NULL`

// Baja da de baja un celular (el PIN ya se pidió: aut), corta sus WebSocket y olvida su verificación. «Caja PC», uno ya
// dado de baja o uno que no existe dan ErrCelularNoExiste.
func (s *Celulares) Baja(ctx context.Context, id int64, aut usuarios.Autorizacion, operadorID, dispositivoID int64) error {
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var nombre string
		err := tx.QueryRowContext(ctx, `SELECT nombre FROM dispositivo
			WHERE id = ? AND tipo = ? AND activo = 1 AND deleted_at IS NULL`, id, TipoPWA).Scan(&nombre)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrCelularNoExiste
		}
		if err != nil {
			return fmt.Errorf("buscar el celular: %w", err)
		}
		ahora := db.Fecha(s.reloj.Ahora())
		if _, err := tx.ExecContext(ctx, darDeBaja+" AND id = ?", ahora, ahora, id); err != nil {
			return fmt.Errorf("dar de baja el celular: %w", err)
		}
		por := aut.AutorizadoPor
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: operadorID, AutorizadoPor: &por, DispositivoID: dispositivoID,
			Accion: AccionDispositivoRevocado, Entidad: entidadDispositivo, EntidadID: &id,
			Detalle: detalleCelular{Nombre: nombre},
		})
		return err
	})
	if err != nil {
		return err
	}
	s.olv.OlvidarVerificacion(id)
	s.desc.CerrarDispositivo(id)
	return nil
}

// DesvincularCelulares da de baja todos los celulares activos y dice cuántos eran (al restaurar una copia).
func DesvincularCelulares(ctx context.Context, q db.Ejecutor, ahora time.Time) (int, error) {
	f := db.Fecha(ahora)
	r, err := q.ExecContext(ctx, darDeBaja, f, f)
	if err != nil {
		return 0, fmt.Errorf("desvincular los celulares: %w", err)
	}
	n, err := r.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("desvincular los celulares: %w", err)
	}
	return int(n), nil
}

// NombreDeCelular dice si el dispositivo es un celular, aunque esté dado de baja, y cómo se llama. Es para los módulos
// que guardan un dispositivo_id.
func NombreDeCelular(ctx context.Context, q db.Ejecutor, id int64) (string, bool, error) {
	var nombre string
	err := q.QueryRowContext(ctx, "SELECT nombre FROM dispositivo WHERE id = ? AND tipo = ?", id, TipoPWA).Scan(&nombre)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("leer el dispositivo %d: %w", id, err)
	}
	return nombre, true, nil
}
