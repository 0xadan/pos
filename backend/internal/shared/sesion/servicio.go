package sesion

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
)

// Errores de la sesión.
var (
	// ErrSinSesion: no hay token, o no es el vigente de un dispositivo activo.
	ErrSinSesion = errors.New("sin sesión válida")
	// ErrDispositivoNoDisponible: el dispositivo a emparejar está inactivo o dado de baja.
	ErrDispositivoNoDisponible = errors.New("el dispositivo no está disponible para emparejar")
)

// Valores de la auditoría de emparejar (plan T-PC1-08 a, "Sesión por dispositivo").
const (
	entidadDispositivo    = "dispositivo"
	ajusteEmparejado      = "dispositivo_emparejado"
	operacionEmparejado   = "emparejado"
	operacionReemparejado = "reemparejado"
)

// En PC-1 se empareja siempre «Caja PC» (sembrado en 0001). VISOR y PWA
// suman su tipo en PC-5 y AND-1.
const (
	nombreCajaPC = "Caja PC"
	tipoCaja     = "CAJA"
)

// Usuarios es lo que la sesión necesita del Dueño (lo cumple *usuarios.Servicio).
type Usuarios interface {
	Dueno(ctx context.Context) (usuarios.Usuario, error)
	RequierePIN(ctx context.Context, s usuarios.Solicitud) (usuarios.Autorizacion, error)
	// FijarPINDueno guarda el primer PIN del Dueño (ErrPINYaConfigurado si ya tiene).
	FijarPINDueno(ctx context.Context, pin registro.Secreto, dispositivoID int64, nombre ...string) error
	// IntentosRestantesDueno: cuántos PIN errados faltan para la espera.
	IntentosRestantesDueno(ctx context.Context) (int, error)
	// RecordarVerificacion deja al Dueño verificado en el dispositivo: acaba de poner su PIN.
	RecordarVerificacion(dispositivoID, duenoID int64)
}

// Servicio empareja dispositivos y verifica tokens.
type Servicio struct {
	base  *db.Base
	reloj reloj.Reloj
	usu   Usuarios
	aud   *auditoria.Servicio

	nombreLocal func() string // nil = sin nombre
}

// ConNombreLocal hace que la pantalla sin emparejar muestre el nombre del local.
func (s *Servicio) ConNombreLocal(f func() string) *Servicio {
	s.nombreLocal = f
	return s
}

// NuevoServicio arma el servicio. La auditoría tiene que aceptar
// CONFIGURACION_CAMBIADA y las acciones de usuarios.
func NuevoServicio(b *db.Base, r reloj.Reloj, u Usuarios, a *auditoria.Servicio) *Servicio {
	return &Servicio{base: b, reloj: r, usu: u, aud: a}
}

// Emparejamiento es el resultado de emparejar. El token solo viaja en la cookie.
type Emparejamiento struct {
	Token        registro.Secreto
	Dispositivo  Dispositivo
	Reemparejado bool
}

// detalleEmparejar es el detalle_json de CONFIGURACION_CAMBIADA (nunca el token ni el hash).
type detalleEmparejar struct {
	Ajuste    string `json:"ajuste"`
	Operacion string `json:"operacion"`
}

// Emparejar pide el PIN del Dueño (RequierePIN, antes de la transacción: el
// rechazo queda auditado aparte) y, en una transacción, guarda el hash de un
// token nuevo en «Caja PC» y audita CONFIGURACION_CAMBIADA. Volver a
// emparejar reemplaza el token: el anterior deja de valer.
//
// Errores (errors.Is): usuarios.ErrSinDueno, usuarios.ErrPINSinConfigurar,
// usuarios.ErrFormatoPIN, usuarios.ErrPINIncorrecto, ErrDispositivoNoDisponible.
func (s *Servicio) Emparejar(ctx context.Context, pin registro.Secreto) (Emparejamiento, error) {
	dueno, err := s.usu.Dueno(ctx)
	if err != nil {
		return Emparejamiento{}, err
	}
	disp, err := CajaPC(ctx, s.base.Lector())
	if err != nil {
		return Emparejamiento{}, err
	}
	aut, err := s.usu.RequierePIN(ctx, usuarios.Solicitud{
		Accion:        auditoria.AccionConfiguracionCambiada,
		OperadorID:    dueno.ID,
		DispositivoID: disp.ID,
		PIN:           pin,
		SiemprePIN:    true, // emparejar nunca se exime (supuesto 10)
	})
	if err != nil {
		return Emparejamiento{}, fmt.Errorf("autorizar el emparejamiento: %w", err)
	}

	tok := NuevoToken()
	reemparejado := false
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var previo sql.NullString
		err := tx.QueryRowContext(ctx, `SELECT token_hash FROM dispositivo
			WHERE id = ? AND activo = 1 AND deleted_at IS NULL`, disp.ID).Scan(&previo)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrDispositivoNoDisponible
		}
		if err != nil {
			return fmt.Errorf("leer el dispositivo: %w", err)
		}
		reemparejado = previo.Valid
		ahora := db.Fecha(s.reloj.Ahora())
		if _, err := tx.ExecContext(ctx, "UPDATE usuario SET ultimo_ingreso = ? WHERE id = ?", ahora, dueno.ID); err != nil {
			return fmt.Errorf("anotar el ingreso del Dueño: %w", err)
		}
		r, err := tx.ExecContext(ctx, `UPDATE dispositivo SET token_hash = ?, ultimo_uso = ?, updated_at = ?
			WHERE id = ? AND activo = 1 AND deleted_at IS NULL`, HashToken(tok), ahora, ahora, disp.ID)
		if err != nil {
			return fmt.Errorf("guardar el token del dispositivo: %w", err)
		}
		if n, err := r.RowsAffected(); err != nil {
			return fmt.Errorf("guardar el token del dispositivo: %w", err)
		} else if n != 1 {
			return ErrDispositivoNoDisponible
		}
		op := operacionEmparejado
		if reemparejado {
			op = operacionReemparejado
		}
		usuario, por, entidadID := dueno.ID, aut.AutorizadoPor, disp.ID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     usuario,
			AutorizadoPor: &por,
			DispositivoID: disp.ID,
			Accion:        auditoria.AccionConfiguracionCambiada,
			Entidad:       entidadDispositivo,
			EntidadID:     &entidadID,
			Detalle:       detalleEmparejar{Ajuste: ajusteEmparejado, Operacion: op},
		})
		return err
	})
	if err != nil {
		return Emparejamiento{}, err
	}
	s.usu.RecordarVerificacion(disp.ID, dueno.ID)
	return Emparejamiento{Token: tok, Dispositivo: disp, Reemparejado: reemparejado}, nil
}

// CajaPC devuelve «Caja PC» (tipo CAJA) si está activa y sin baja; si no,
// ErrDispositivoNoDisponible. Es el único criterio para elegirla: lo usan
// Emparejar y los comandos de terminal (dueno-pin, llm-clave).
func CajaPC(ctx context.Context, q db.Ejecutor) (Dispositivo, error) {
	var d Dispositivo
	err := q.QueryRowContext(ctx, `SELECT id, nombre, tipo FROM dispositivo
		WHERE nombre = ? AND tipo = ? AND activo = 1 AND deleted_at IS NULL ORDER BY id LIMIT 1`,
		nombreCajaPC, tipoCaja).Scan(&d.ID, &d.Nombre, &d.Tipo)
	if errors.Is(err, sql.ErrNoRows) {
		return Dispositivo{}, ErrDispositivoNoDisponible
	}
	if err != nil {
		return Dispositivo{}, fmt.Errorf("buscar el dispositivo %s: %w", nombreCajaPC, err)
	}
	return d, nil
}

// Verificar devuelve el dispositivo activo cuyo token vigente es token.
// Lee del pool de lectura y no escribe. ErrSinSesion si no corresponde.
func (s *Servicio) Verificar(ctx context.Context, token registro.Secreto) (Dispositivo, error) {
	if token == "" {
		return Dispositivo{}, ErrSinSesion
	}
	var d Dispositivo
	err := s.base.Lector().QueryRowContext(ctx, `SELECT id, nombre, tipo FROM dispositivo
		WHERE token_hash = ? AND activo = 1 AND deleted_at IS NULL`, HashToken(token)).
		Scan(&d.ID, &d.Nombre, &d.Tipo)
	if errors.Is(err, sql.ErrNoRows) {
		return Dispositivo{}, ErrSinSesion
	}
	if err != nil {
		return Dispositivo{}, fmt.Errorf("verificar la sesión: %w", err)
	}
	return d, nil
}

// MarcarUso anota ultimo_uso del dispositivo (al abrir el WebSocket). No
// audita. Solo toca un dispositivo activo y sin baja: si no hay ninguno,
// ErrSinSesion.
func (s *Servicio) MarcarUso(ctx context.Context, dispositivoID int64) error {
	ahora := db.Fecha(s.reloj.Ahora())
	r, err := s.base.Escritor().ExecContext(ctx,
		"UPDATE dispositivo SET ultimo_uso = ? WHERE id = ? AND activo = 1 AND deleted_at IS NULL",
		ahora, dispositivoID)
	if err != nil {
		return fmt.Errorf("marcar el uso del dispositivo: %w", err)
	}
	n, err := r.RowsAffected()
	if err != nil {
		return fmt.Errorf("marcar el uso del dispositivo: %w", err)
	}
	if n != 1 {
		return ErrSinSesion
	}
	return nil
}

// CrearPINDueno guarda el primer PIN del Dueño, auditado en Caja PC. Si ya hay uno, ErrPINYaConfigurado: se mira antes
// que el formato y se vuelve a mirar dentro de la transacción que lo escribe.
func (s *Servicio) CrearPINDueno(ctx context.Context, pin registro.Secreto, nombre ...string) error {
	d, err := s.usu.Dueno(ctx)
	if err != nil {
		return err
	}
	if d.TienePIN {
		return usuarios.ErrPINYaConfigurado
	}
	disp, err := CajaPC(ctx, s.base.Lector())
	if err != nil {
		return err
	}
	return s.usu.FijarPINDueno(ctx, pin, disp.ID, nombre...)
}

// FaltaPINDueno dice si todavía no se creó el primer PIN.
func (s *Servicio) FaltaPINDueno(ctx context.Context) (bool, error) {
	d, err := s.usu.Dueno(ctx)
	if errors.Is(err, usuarios.ErrSinDueno) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return !d.TienePIN, nil
}
