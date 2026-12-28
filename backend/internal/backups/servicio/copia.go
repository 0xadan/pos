package servicio

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

// AccionBackupCreado es la acción de auditoría de una copia pedida a mano (la misma de `pos-server crear-backup`).
const AccionBackupCreado = "BACKUP_CREADO"

// AccionBackupSubido es una copia que llegó a Drive (T-NUE-91). La hace el sistema: en la consulta sale «Sistema».
const AccionBackupSubido = auditoria.AccionBackupSubido

var (
	ErrFaltaFrase   = errors.New("backups: falta cargar la frase de las copias")
	ErrCopiaEnCurso = errors.New("backups: ya se está haciendo una copia")
	ErrCopiaFallida = errors.New("backups: no se pudo hacer la copia")
)

// CopiarAhora arma una copia en el momento con la frase cargada, la anota y, si Drive está conectado, la deja en la
// misma cola que las del Cierre Z (RF-25, RN-07). No toca el turno. Pide el PIN del Dueño y se audita (RN-21).
// Devuelve el id y si quedó para subir. Si falla no queda anotada: quien la pidió ya lo ve.
func (s *Servicio) CopiarAhora(ctx context.Context, pin registro.Secreto) (int64, bool, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return 0, false, ErrSinDispositivo
	}
	usuario := operador.ID(ctx, s.d.DuenoID)
	aut, err := s.d.Autorizador.RequierePIN(ctx, usuarios.Solicitud{
		Accion: AccionBackupCreado, OperadorID: usuario, DispositivoID: disp.ID, PIN: pin,
	})
	if err != nil {
		return 0, false, err
	}
	if !s.copiando.CompareAndSwap(false, true) {
		return 0, false, ErrCopiaEnCurso
	}
	defer s.copiando.Store(false)

	// Si la pantalla se desconecta, la copia igual se termina y se anota.
	ctx = context.WithoutCancel(ctx)
	s.muFrase.Lock() // la frase no cambia entre cifrar y anotar
	defer s.muFrase.Unlock()
	cf, _, hay, err := s.d.Frase.Leer(ctx, s.d.Base.Lector())
	if errors.Is(err, dominio.ErrFraseIlegible) || (err == nil && !hay) {
		return 0, false, ErrFaltaFrase
	}
	if err != nil {
		return 0, false, err
	}
	return s.copiar(ctx, cf, usuario, aut.AutorizadoPor, disp.ID)
}

func (s *Servicio) copiar(ctx context.Context, cf *cifrado.ClaveFrase, usuario, autorizadoPor, dispositivoID int64) (id int64, sube bool, err error) {
	ruta, err := s.d.CrearPaquete(ctx, cf, 0)
	if err != nil {
		return 0, false, fmt.Errorf("%w: %w", ErrCopiaFallida, err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(ruta) // sin anotar no se la puede elegir ni subir
		}
	}()
	tam, sha, err := huella(ruta)
	if err != nil {
		return 0, false, fmt.Errorf("%w: %w", ErrCopiaFallida, err)
	}
	b := dominio.Backup{Origen: dominio.OrigenManual, Estado: BackupCreado, Archivo: filepath.Base(ruta), TamanoBytes: tam, SHA256: sha}
	err = s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ahora := s.d.Reloj.Ahora()
		var err error
		if id, err = s.d.Repo.InsertarBackup(ctx, tx, b, ahora); err != nil {
			return err
		}
		c, err := s.d.Repo.Conexion(ctx, tx)
		if err != nil {
			return err
		}
		if c.Estado != ConexionDesconectada {
			sube = true
			if err := s.d.Repo.EncolarSubida(ctx, tx, id, ahora); err != nil {
				return err
			}
		}
		_, err = s.d.Auditoria.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: usuario, AutorizadoPor: &autorizadoPor, DispositivoID: dispositivoID,
			Accion: AccionBackupCreado, Entidad: "backup", EntidadID: &id,
			Detalle: map[string]any{"origen": "pantalla", "archivo": b.Archivo},
		})
		return err
	})
	if err != nil {
		return 0, false, fmt.Errorf("%w: anotar: %w", ErrCopiaFallida, err)
	}
	if sube {
		s.Despertar()
	}
	s.recortarCopias(ctx)
	return id, sube, nil
}

// Anotador deja registrada una copia hecha fuera del servidor (la de antes de actualizar).
type Anotador struct {
	Base      *db.Base
	Repo      Repositorio
	Reloj     reloj.Reloj
	Auditoria *auditoria.Servicio
}

// AnotarActualizacion anota la copia previa a una actualización (RF-74): queda en la lista de copias y, con Drive
// conectado, en la cola de subida, que la toma el servidor cuando vuelve a arrancar.
func (a Anotador) AnotarActualizacion(ctx context.Context, ruta string, autoria Autoria) error {
	tam, sha, err := huella(ruta)
	if err != nil {
		return err
	}
	b := dominio.Backup{Origen: dominio.OrigenActualizacion, Estado: BackupCreado, Archivo: filepath.Base(ruta), TamanoBytes: tam, SHA256: sha}
	return a.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ahora := a.Reloj.Ahora()
		id, err := a.Repo.InsertarBackup(ctx, tx, b, ahora)
		if err != nil {
			return err
		}
		c, err := a.Repo.Conexion(ctx, tx)
		if err != nil {
			return err
		}
		if c.Estado != ConexionDesconectada {
			if err := a.Repo.EncolarSubida(ctx, tx, id, ahora); err != nil {
				return err
			}
		}
		_, err = a.Auditoria.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: autoria.UsuarioID, AutorizadoPor: &autoria.AutorizadoPor, DispositivoID: autoria.DispositivoID,
			Accion: AccionBackupCreado, Entidad: "backup", EntidadID: &id,
			Detalle: map[string]any{"origen": "actualizacion", "archivo": b.Archivo},
		})
		return err
	})
}

var (
	ErrCopiaInexistente = errors.New("backups: no hay una copia con ese número en la carpeta")
	ErrCopiaAlterada    = errors.New("backups: el archivo de la copia cambió o está dañado")
)

// CopiaLocal devuelve una copia anotada y la ruta de su archivo en la carpeta de backups, verificado contra el tamaño y
// el sha256 anotados. La ruta sale de la carpeta configurada y el nombre guardado: nunca de quien la pide.
func (s *Servicio) CopiaLocal(ctx context.Context, id int64) (dominio.Backup, string, error) {
	b, err := s.d.Repo.ObtenerBackup(ctx, s.d.Base.Lector(), id)
	if errors.Is(err, dominio.ErrBackupNoExiste) || (err == nil && (b.Estado != BackupCreado || b.Archivo == "")) {
		return dominio.Backup{}, "", ErrCopiaInexistente
	}
	if err != nil {
		return dominio.Backup{}, "", err
	}
	ruta := filepath.Join(s.d.DirBackups, filepath.Base(b.Archivo))
	tam, sha, err := huella(ruta)
	if errors.Is(err, os.ErrNotExist) {
		return dominio.Backup{}, "", ErrCopiaInexistente
	}
	if err != nil {
		return dominio.Backup{}, "", err
	}
	if tam != b.TamanoBytes || sha != b.SHA256 {
		return dominio.Backup{}, "", ErrCopiaAlterada
	}
	return b, ruta, nil
}
