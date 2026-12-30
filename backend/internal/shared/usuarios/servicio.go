package usuarios

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

// Acciones de auditoría de este paquete (RN-21, RF-46).
const (
	AccionPINRechazado        = "PIN_RECHAZADO"
	AccionPINDuenoConfigurado = "PIN_DUENO_CONFIGURADO"
	AccionPINDuenoCambiado    = "PIN_DUENO_CAMBIADO"
	// AccionPINDuenoRestablecido: PIN nuevo con la frase de las copias, sin el PIN actual (ADR 0121).
	AccionPINDuenoRestablecido = "PIN_DUENO_RESTABLECIDO"
	AccionUsuarioCreado        = "USUARIO_CREADO"
	AccionUsuarioDesactivado   = "USUARIO_DESACTIVADO"
	AccionUsuarioPINCambiado   = "USUARIO_PIN_CAMBIADO"
	AccionUsuarioBloqueado     = "USUARIO_BLOQUEADO"
)

// Acciones devuelve el catálogo de este paquete para auditoria.NuevoServicio.
func Acciones() []string {
	return []string{AccionPINRechazado, AccionPINDuenoConfigurado, AccionPINDuenoCambiado, AccionPINDuenoRestablecido,
		AccionUsuarioCreado, AccionUsuarioDesactivado, AccionUsuarioPINCambiado, AccionUsuarioBloqueado,
		AccionUsuarioPermisosCambiados, AccionUsuarioDesbloqueado, AccionUsuarioReactivado,
		AccionUsuarioVistaSimple}
}

// Valores de la tabla usuario.
const (
	rolDueno      = operador.RolDueno
	rolCajero     = operador.RolCajero
	rolEncargado  = operador.RolEncargado
	nombreDueno   = "Dueño"
	entidadAudito = "usuario"
)

// Motivos del rechazo en detalle_json.
const (
	motivoIncorrecto = "incorrecto"
	motivoFormato    = "formato"
)

// errAccionVacia: RequierePIN sin acción es un error de programación.
var errAccionVacia = errors.New("solicitud de PIN sin acción")

// errVariosDuenos: no debería pasar (AsegurarDueno crea uno solo).
var errVariosDuenos = errors.New("hay más de un usuario Dueño sin baja")

// Usuario es un usuario sin el hash del PIN.
type Usuario struct {
	ID       int64
	Nombre   string
	Rol      string
	TienePIN bool
	Activo   bool
	// BloqueadoHasta y UltimoIngreso solo vienen en los listados. BloqueadoHasta es nil si no hay bloqueo vigente
	// y UltimoIngreso, si no se sabe.
	BloqueadoHasta *time.Time
	UltimoIngreso  *time.Time
	// VistaSimple cambia solo cómo se ve el celular, nunca los permisos (RF-99). Solo viene en los listados y en el alta.
	VistaSimple bool
}

// Servicio maneja al Dueño y su PIN.
type Servicio struct {
	base  *db.Base
	reloj reloj.Reloj
	hash  *Hasheador
	aud   *auditoria.Servicio

	mu          sync.RWMutex           // verificados y la escritura de dispositivo.operador_usuario_id
	verificados map[int64]verificacion // dispositivo -> Dueño verificado

	cortarCelular func(dispositivoID int64) // nil = nadie (ver AlCambiarCelular)

	// mcel ordena las escrituras de operador de los celulares, aparte de mu: esperar la conexión de escritura con mu
	// tomado frenaría a la caja.
	mcel sync.Mutex

	turnoCelular chan struct{} // un solo PIN de celular a la vez
	mc           sync.Mutex
	cuentas      map[claveCuenta]cuentaCelular // fallos desde celulares (ver pin_celular.go)

	mm     sync.Mutex
	marcas map[marcaBloqueo]time.Time // rechazos «bloqueado» ya auditados
	// repetidos son las veces de la última hora que un PIN nuevo ya era de otro (también bajo mm).
	repetidos []time.Time
}

// NuevoServicio arma el servicio. La auditoría tiene que aceptar Acciones().
func NuevoServicio(b *db.Base, r reloj.Reloj, h *Hasheador, a *auditoria.Servicio) *Servicio {
	return &Servicio{base: b, reloj: r, hash: h, aud: a,
		turnoCelular: make(chan struct{}, 1), cuentas: map[claveCuenta]cuentaCelular{},
		verificados: map[int64]verificacion{}, marcas: map[marcaBloqueo]time.Time{}}
}

// consultaDueno trae los Dueños sin baja lógica (pueden tener activo = 0).
const consultaDueno = `SELECT id, nombre, rol, pin_hash, activo FROM usuario
	WHERE rol = 'DUENO' AND deleted_at IS NULL ORDER BY id LIMIT 2`

// filaDueno es el Dueño con su hash (solo dentro del paquete).
type filaDueno struct {
	Usuario
	pinHash sql.NullString
}

// leerDueno devuelve el único Dueño sin baja lógica (puede tener activo = 0); ErrSinDueno si no hay.
func leerDueno(ctx context.Context, q db.Ejecutor) (filaDueno, error) {
	rows, err := q.QueryContext(ctx, consultaDueno)
	if err != nil {
		return filaDueno{}, fmt.Errorf("buscar el Dueño: %w", err)
	}
	defer rows.Close()
	var fs []filaDueno
	for rows.Next() {
		var f filaDueno
		var activo int64
		if err := rows.Scan(&f.ID, &f.Nombre, &f.Rol, &f.pinHash, &activo); err != nil {
			return filaDueno{}, fmt.Errorf("leer el Dueño: %w", err)
		}
		f.Activo = activo == 1
		f.TienePIN = f.pinHash.Valid
		fs = append(fs, f)
	}
	if err := rows.Err(); err != nil {
		return filaDueno{}, fmt.Errorf("leer el Dueño: %w", err)
	}
	switch len(fs) {
	case 0:
		return filaDueno{}, ErrSinDueno
	case 1:
		return fs[0], nil
	default:
		return filaDueno{}, errVariosDuenos
	}
}

// HayDueno dice si hay un Dueño sin baja lógica (puede tener activo = 0).
func (s *Servicio) HayDueno(ctx context.Context) (bool, error) {
	var hay bool
	if err := s.base.Lector().QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM usuario WHERE rol = 'DUENO' AND deleted_at IS NULL)").Scan(&hay); err != nil {
		return false, fmt.Errorf("buscar el Dueño: %w", err)
	}
	return hay, nil
}

// Dueno devuelve el Dueño sin baja lógica (puede tener activo = 0); ErrSinDueno si no hay.
func (s *Servicio) Dueno(ctx context.Context) (Usuario, error) {
	f, err := leerDueno(ctx, s.base.Lector())
	if err != nil {
		return Usuario{}, err
	}
	return f.Usuario, nil
}

// AsegurarDueno crea el Dueño sin PIN si no hay uno sin baja lógica (hueco 4). Corre
// en una transacción IMMEDIATE sobre la única conexión de escritura, así dos
// llamadas simultáneas (aun de dos procesos) dejan un solo Dueño. creado dice
// si lo creó esta llamada.
func (s *Servicio) AsegurarDueno(ctx context.Context) (Usuario, bool, error) {
	var u Usuario
	creado := false
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		f, err := leerDueno(ctx, tx)
		if err == nil {
			u = f.Usuario
			return nil
		}
		if !errors.Is(err, ErrSinDueno) {
			return err
		}
		ahora := db.Fecha(s.reloj.Ahora())
		r, err := tx.ExecContext(ctx, `INSERT INTO usuario (nombre, rol, pin_hash, activo, created_at, updated_at)
			VALUES (?, ?, NULL, 1, ?, ?)`, nombreDueno, rolDueno, ahora, ahora)
		if err != nil {
			return fmt.Errorf("crear el Dueño: %w", err)
		}
		id, err := r.LastInsertId()
		if err != nil {
			return fmt.Errorf("crear el Dueño: %w", err)
		}
		u = Usuario{ID: id, Nombre: nombreDueno, Rol: rolDueno, TienePIN: false, Activo: true}
		creado = true
		return nil
	})
	if err != nil {
		return Usuario{}, false, err
	}
	return u, creado, nil
}

// MaxNombreDueno es el largo del nombre que se puede poner al crear el primer PIN.
const MaxNombreDueno = 60

// FijarPINDueno guarda el primer PIN del Dueño y audita
// PIN_DUENO_CONFIGURADO en la misma transacción. Si ya hay PIN, da
// ErrPINYaConfigurado sin tocar nada (para cambiarlo, CambiarPINDueno). Un Dueño
// inactivo (activo = 0) cuenta como que no hay Dueño: ErrSinDueno.
func (s *Servicio) FijarPINDueno(ctx context.Context, pin registro.Secreto, dispositivoID int64, nombre ...string) error {
	if err := ValidarFormatoPIN(pin); err != nil {
		return err
	}
	nuevo := "" // "" = queda el nombre que tiene
	if len(nombre) > 0 {
		nuevo = strings.TrimSpace(nombre[0])
		if utf8.RuneCountInString(nuevo) > MaxNombreDueno || strings.ContainsFunc(nuevo, unicode.IsControl) {
			return ErrNombreInvalido
		}
	}
	d, err := s.Dueno(ctx)
	if err != nil {
		return err
	}
	if !d.Activo {
		return ErrSinDueno
	}
	if d.TienePIN {
		return ErrPINYaConfigurado
	}
	// Argon2 fuera de la transacción: no retiene la conexión de escritura.
	phc, err := s.hash.Hashear(pin)
	if err != nil {
		return err
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		f, err := leerDueno(ctx, tx)
		if err != nil {
			return err
		}
		if !f.Activo {
			return ErrSinDueno
		}
		if f.TienePIN {
			return ErrPINYaConfigurado
		}
		ahora := db.Fecha(s.reloj.Ahora())
		r, err := tx.ExecContext(ctx, `UPDATE usuario SET pin_hash = ?, updated_at = ?, intentos_fallidos = 0, bloqueado_hasta = NULL,
			nombre = COALESCE(NULLIF(?, ''), nombre), ultimo_ingreso = ? WHERE id = ? AND pin_hash IS NULL`, phc, ahora, nuevo, ahora, f.ID)
		if err != nil {
			return fmt.Errorf("guardar el PIN del Dueño: %w", err)
		}
		n, err := r.RowsAffected()
		if err != nil {
			return fmt.Errorf("guardar el PIN del Dueño: %w", err)
		}
		if n != 1 {
			return ErrPINYaConfigurado
		}
		id := f.ID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     id,
			DispositivoID: dispositivoID,
			Accion:        AccionPINDuenoConfigurado,
			Entidad:       entidadAudito,
			EntidadID:     &id,
		})
		return err
	})
}

// CambiarPINDueno reemplaza el PIN del Dueño y audita PIN_DUENO_CAMBIADO en
// la misma transacción (RF-26, RN-21). El PIN actual se verifica con
// RequierePIN (un rechazo queda auditado).
func (s *Servicio) CambiarPINDueno(ctx context.Context, actual, nuevo registro.Secreto, dispositivoID int64) error {
	if err := ValidarFormatoPIN(nuevo); err != nil {
		return err
	}
	previo, err := leerDueno(ctx, s.base.Lector())
	if err != nil {
		return err
	}
	if _, err := s.RequierePIN(ctx, Solicitud{
		Accion: AccionPINDuenoCambiado, OperadorID: previo.ID, DispositivoID: dispositivoID, PIN: actual,
		SiemprePIN: true, // el Dueño verificado también lo escribe (RN-21, supuesto 10)
	}); err != nil {
		return err
	}
	if err := s.exigirPINLibre(ctx, nuevo, previo.ID, AccionPINDuenoCambiado, previo.ID, dispositivoID); err != nil {
		return err
	}
	// Argon2 fuera de la transacción: no retiene la conexión de escritura.
	phc, err := s.hash.Hashear(nuevo)
	if err != nil {
		return err
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		// La condición sobre el hash anterior evita pisar un cambio simultáneo.
		r, err := tx.ExecContext(ctx, `UPDATE usuario SET pin_hash = ?, updated_at = ?
			WHERE id = ? AND pin_hash = ? AND activo = 1`, phc, db.Fecha(s.reloj.Ahora()), previo.ID, previo.pinHash)
		if err != nil {
			return fmt.Errorf("cambiar el PIN del Dueño: %w", err)
		}
		n, err := r.RowsAffected()
		if err != nil {
			return fmt.Errorf("cambiar el PIN del Dueño: %w", err)
		}
		if n != 1 {
			return ErrPINIncorrecto
		}
		id := previo.ID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     id,
			AutorizadoPor: &id,
			DispositivoID: dispositivoID,
			Accion:        AccionPINDuenoCambiado,
			Entidad:       entidadAudito,
			EntidadID:     &id,
		})
		return err
	})
}

// Solicitud pide autorizar una acción de RN-21 con el PIN del Dueño.
type Solicitud struct {
	Accion        string // acción de RN-21 que se quiere autorizar (no vacía)
	OperadorID    int64  // en PC-1 = Dueño
	DispositivoID int64
	PIN           registro.Secreto
	// SiemprePIN ignora la exención del Dueño verificado (emparejar, cambiar su PIN).
	SiemprePIN bool
	// SoloEstaAccion: el PIN autoriza y no deja al Dueño verificado. Administrar celulares no cambia la caja
	// (T-AND1-01, «vincular sin desconectar la caja»).
	SoloEstaAccion bool
}

// Autorizacion es el resultado de un PIN correcto: la acción la guarda en su
// fila de auditoría como autorizado_por.
type Autorizacion struct{ AutorizadoPor int64 }

// detalleRechazo es el detalle_json de PIN_RECHAZADO (nunca el PIN ni el hash).
type detalleRechazo struct {
	AccionSolicitada string `json:"accion_solicitada"`
	Motivo           string `json:"motivo"`
	SujetoID         int64  `json:"sujeto_id,omitempty"` // el Cajero que probó el PIN del Dueño
}

// RequierePIN verifica el PIN del Dueño para una acción sensible.
//
// Se llama ANTES de abrir la transacción de la acción (la verificación usa la
// única conexión de escritura).
//
//   - Dueño verificado en este dispositivo y sin SiemprePIN: autoriza sin PIN (Exento).
//   - Sin Dueño, o Dueño inactivo: ErrSinDueno. Dueño sin PIN: ErrPINSinConfigurar.
//   - Bloqueado: ErrPINBloqueado. Con un Cajero o un Encargado operando, los intentos y el bloqueo
//     cuentan contra quien opera (supuesto 11), no contra el Dueño.
//   - PIN vacío (sin SiemprePIN): ErrPINRequerido, sin auditoría.
//   - Formato inválido: ErrFormatoPIN, auditado, sin intento. Incorrecto: ErrPINIncorrecto,
//     auditado, suma un intento; el 5.º bloquea 5 minutos.
//   - pin_hash guardado dañado: ErrHashInvalido, sin auditoría.
//   - PIN correcto: Autorizacion del Dueño, y el contador del sujeto vuelve a 0.
func (s *Servicio) RequierePIN(ctx context.Context, sol Solicitud) (Autorizacion, error) {
	if strings.TrimSpace(sol.Accion) == "" {
		return Autorizacion{}, errAccionVacia
	}
	d, err := leerDueno(ctx, s.base.Lector())
	if err != nil {
		return Autorizacion{}, err
	}
	if !d.Activo {
		return Autorizacion{}, ErrSinDueno
	}
	if !d.pinHash.Valid {
		return Autorizacion{}, ErrPINSinConfigurar
	}
	if !sol.SiemprePIN && s.Exento(ctx) {
		return Autorizacion{AutorizadoPor: d.ID}, nil
	}
	// No escribir nada no es un intento: se pide el PIN, sin auditar un rechazo. Emparejar y cambiarlo (SiemprePIN)
	// responden como siempre.
	if !sol.SiemprePIN && strings.TrimSpace(string(sol.PIN)) == "" {
		return Autorizacion{}, ErrPINRequerido
	}
	sujeto := d.ID
	if op, ok := operador.De(ctx); ok && op.Rol != rolDueno && op.UsuarioID != 0 {
		sujeto = op.UsuarioID
	}
	p := pedido{
		accion: sol.Accion, actorID: sol.OperadorID, dispositivo: sol.DispositivoID, pin: sol.PIN,
		duenoID: d.ID, phc: d.pinHash.String, sujetoID: sujeto,
	}
	celular, err := s.esCelular(ctx, sol.DispositivoID)
	if err != nil {
		return Autorizacion{}, err
	}
	verificar := s.verificarPIN
	if celular {
		verificar = s.autorizarCelular
	}
	if err := verificar(ctx, p); err != nil {
		return Autorizacion{}, err
	}
	// Operando el Dueño, su PIN se pide una sola vez (propuesta 0142). El de un Cajero autoriza solo esa acción.
	// Uno ya verificado (siempre, en un celular) no se vuelve a anotar: allí no se quita el vencimiento.
	if op, ok := operador.De(ctx); ok && !sol.SoloEstaAccion && op.Rol == rolDueno && op.UsuarioID == d.ID &&
		op.DispositivoID != 0 && !op.DuenoVerificado {
		s.RecordarVerificacion(op.DispositivoID, d.ID)
	}
	return Autorizacion{AutorizadoPor: d.ID}, nil
}
