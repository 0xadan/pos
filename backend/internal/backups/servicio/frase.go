package servicio

import (
	"context"
	"errors"
	"fmt"
	"time"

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

// entidadFrase es la entidad de auditoria de la frase del Duenio.
const entidadFrase = "backup_frase"

// EstadoFrase es lo que muestra la pantalla: nunca la frase ni su clave.
type EstadoFrase struct {
	Cargada   bool
	CargadaEn *time.Time
}

// EstadoFrase dice si los backups del Cierre Z ya salen sin pedir la frase. Una clave guardada que no se puede
// leer cuenta como no cargada: hay que volver a cargarla.
func (s *Servicio) EstadoFrase(ctx context.Context) (EstadoFrase, error) {
	_, cuando, hay, err := s.d.Frase.Leer(ctx, s.d.Base.Lector())
	if errors.Is(err, dominio.ErrFraseIlegible) {
		s.d.Logger.Warn("backup: la clave guardada no se puede leer; hay que volver a cargar la frase")
		return EstadoFrase{}, nil
	}
	if err != nil || !hay {
		return EstadoFrase{}, err
	}
	return EstadoFrase{Cargada: true, CargadaEn: &cuando}, nil
}

// CargarFrase carga o cambia la frase del Duenio (RNF-04, RN-21). Valida antes de pedir el PIN, que se pide
// siempre (tambien con el Duenio verificado): quien cambie la frase decide quien abre los backups que siguen.
// Los backups ya creados se abren con la frase que tenian.
func (s *Servicio) CargarFrase(ctx context.Context, pin, frase, confirmacion registro.Secreto) error {
	if err := dominio.ValidarFrase(frase, confirmacion); err != nil {
		return err
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return ErrSinDispositivo
	}
	usuario := operador.ID(ctx, s.d.DuenoID)
	a, err := s.d.Autorizador.RequierePIN(ctx, usuarios.Solicitud{
		Accion: auditoria.AccionConfiguracionCambiada, OperadorID: usuario, DispositivoID: disp.ID, PIN: pin, SiemprePIN: true,
	})
	if err != nil {
		return err
	}
	s.muFrase.Lock()
	defer s.muFrase.Unlock()
	return GuardarFrase(ctx, s.d.Base, s.d.Reloj, s.d.Auditoria, s.d.Frase, frase,
		Autoria{UsuarioID: usuario, AutorizadoPor: a.AutorizadoPor, DispositivoID: disp.ID})
}

// Autoria es quien carga la frase y quien lo autorizo con su PIN.
type Autoria struct{ UsuarioID, AutorizadoPor, DispositivoID int64 }

// GuardarFrase deriva la clave (sal nueva) y la guarda con su auditoria en una sola transaccion. La usan la API
// y `pos-server crear-backup`, que ya validaron la frase y el PIN.
func GuardarFrase(ctx context.Context, base *db.Base, r reloj.Reloj, aud *auditoria.Servicio, alm AlmacenFrase, frase registro.Secreto, au Autoria) error {
	cf, err := cifrado.NuevaClaveFrase(frase) // fuera de la transaccion: Argon2id tarda
	if err != nil {
		return err
	}
	return base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		reemplazo, err := alm.Guardar(ctx, tx, r.Ahora(), cf)
		if err != nil {
			return err
		}
		ajuste := "cargada"
		if reemplazo {
			ajuste = "cambiada"
		}
		_, err = aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: au.UsuarioID, AutorizadoPor: &au.AutorizadoPor, DispositivoID: au.DispositivoID,
			Accion: auditoria.AccionConfiguracionCambiada, Entidad: entidadFrase, Detalle: map[string]any{"ajuste": ajuste},
		})
		return err
	})
}

// BackupCierreZ crea y anota el backup de un Z ya confirmado (RN-07). Con la frase cargada usa su clave y no
// hace falta nada mas; si ademas escribieron una frase, se ignora (manda la cargada, que esta confirmada) y
// devuelve fraseIgnorada. No se comparan: el Cajero cierra turnos y no tiene que poder probar frases. Sin frase cargada usa la escrita, sin guardarla; sin ninguna queda SIN_FRASE. El error es
// solo informativo: el Z ya esta cerrado y la fila de backup deja el rastro. No se corta si la pantalla se
// desconecta: el Z ya se confirmo y no hay otro momento para su backup.
func (s *Servicio) BackupCierreZ(ctx context.Context, turnoID int64, frase registro.Secreto) (fraseIgnorada bool, err error) {
	ctx = context.WithoutCancel(ctx)
	s.muFrase.Lock()
	defer s.muFrase.Unlock()
	cf, _, hay, err := s.d.Frase.Leer(ctx, s.d.Base.Lector())
	fraseIgnorada = frase != "" && (hay || errors.Is(err, dominio.ErrFraseIlegible))
	if err == nil && !hay && frase != "" {
		cf, err = cifrado.NuevaClaveFrase(frase)
	}
	var ruta string
	if err == nil && cf != nil {
		ruta, err = s.d.CrearPaquete(ctx, cf, turnoID)
	}
	if err != nil {
		s.d.Logger.Error("backup del Cierre Z fallo", "turno_id", turnoID, "error", err)
	} else if cf != nil {
		s.d.Logger.Info("backup del Cierre Z creado", "turno_id", turnoID)
	}
	if errAnotar := s.RegistrarBackup(ctx, turnoID, ruta, err, err == nil && cf == nil); errAnotar != nil {
		s.d.Logger.Error("backup del Cierre Z: no se pudo anotar", "turno_id", turnoID, "error", errAnotar)
		return fraseIgnorada, errors.Join(err, fmt.Errorf("anotar el backup: %w", errAnotar))
	}
	return fraseIgnorada, err
}
