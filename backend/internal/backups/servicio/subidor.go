package servicio

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"

	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
)

// NombreCarpeta es la carpeta de Drive donde se suben los backups.
const NombreCarpeta = "POS Backups"

// LimiteSubiendo es la edad desde la que una fila SUBIENDO se da por huerfana
// (el cierre fallo): el subidor la vuelve a PENDIENTE y la retoma. Una subida
// en vuelo tiene s.pasada tomado, asi que ninguna fila SUBIENDO que se vea al
// empezar una pasada esta en curso.
const LimiteSubiendo = 10 * time.Minute

// falloLocal es un problema del archivo local: va a ERROR sin llamar a Drive.
type falloLocal struct{ codigo string }

func (f falloLocal) Error() string { return "backup local: " + f.codigo }

// errInterno es una falla de la base: la subida se suelta sin gastar intentos.
type errInterno struct{ err error }

func (e errInterno) Error() string { return e.err.Error() }
func (e errInterno) Unwrap() error { return e.err }

// ProcesarSiguiente sube UN backup pendiente vencido (el mas nuevo primero) y
// devuelve true si proceso alguno (aunque haya fallado y quede para despues).
// Con Drive en REAUTORIZAR o DESCONECTADA no hace nada. Una subida a la vez.
func (s *Servicio) ProcesarSiguiente(ctx context.Context) (bool, error) {
	s.pasada.Lock()
	defer s.pasada.Unlock()

	con, err := s.d.Repo.Conexion(ctx, s.d.Base.Lector())
	if err != nil {
		return false, err
	}
	if con.Estado != ConexionConectada {
		return false, nil
	}
	// Con la pasada tomada, una fila SUBIENDO vieja es de un cierre que fallo.
	err = s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ahora := s.d.Reloj.Ahora()
		n, err := s.d.Repo.RecuperarSubiendoViejas(ctx, tx, ahora.Add(-LimiteSubiendo), ahora)
		if n > 0 {
			s.d.Logger.Warn("drive: subidas colgadas vueltas a pendiente", "cantidad", n)
		}
		return err
	})
	if err != nil {
		return false, err
	}
	id, hay, err := s.d.Repo.SiguienteVencida(ctx, s.d.Base.Lector(), s.d.Reloj.Ahora())
	if err != nil || !hay {
		return false, err
	}
	var iniciada bool
	err = s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		iniciada, err = s.d.Repo.IniciarIntento(ctx, tx, id, s.d.Reloj.Ahora())
		return err
	})
	if err != nil || !iniciada {
		return false, err
	}
	return true, s.resolver(ctx, id, s.subir(ctx, id))
}

// subir lleva un backup a Drive. nil = quedo SUBIDO en Drive y confirmado
// (la fila la cierra resolver).
func (s *Servicio) subir(ctx context.Context, id int64) error {
	b, err := s.d.Repo.ObtenerBackup(ctx, s.d.Base.Lector(), id)
	if err != nil {
		return errInterno{err}
	}
	if b.Subida == nil {
		return errInterno{fmt.Errorf("backup %d sin fila de subida", id)}
	}
	ruta := filepath.Join(s.d.DirBackups, b.Archivo)
	if err := verificarLocal(ruta, b); err != nil {
		return err
	}
	carpeta, err := s.asegurarCarpeta(ctx)
	if err != nil {
		return err
	}
	fid := b.Subida.DriveFileID
	if fid == "" {
		if fid, err = s.d.Archivos.GenerarID(ctx); err != nil {
			return err
		}
		// El ID se guarda antes de subir: un reintento nunca pide otro.
		err = s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
			return s.d.Repo.GuardarDriveFileID(ctx, tx, id, fid, s.d.Reloj.Ahora())
		})
		if err != nil {
			return errInterno{err}
		}
		b.Subida.DriveFileID = fid
	}
	return s.subirArchivo(ctx, b, ruta, fid, carpeta)
}

// verificarLocal comprueba que el paquete siga siendo el que se registro.
func verificarLocal(ruta string, b dominio.Backup) error {
	info, err := os.Stat(ruta)
	if err != nil {
		return falloLocal{"archivo_faltante"}
	}
	if info.Size() != b.TamanoBytes {
		return falloLocal{"archivo_alterado"}
	}
	tam, sha, err := huella(ruta)
	if err != nil {
		return falloLocal{"archivo_faltante"}
	}
	if tam != b.TamanoBytes || sha != b.SHA256 {
		return falloLocal{"archivo_alterado"}
	}
	return nil
}

// asegurarCarpeta devuelve la carpeta «POS Backups»: su ID se guarda antes de
// crearla; un 409 es que ya existe. Con s.pasada tomado.
func (s *Servicio) asegurarCarpeta(ctx context.Context) (string, error) {
	con, err := s.d.Repo.Conexion(ctx, s.d.Base.Lector())
	if err != nil {
		return "", errInterno{err}
	}
	id := con.CarpetaID
	if id != "" && s.carpetaOK == id {
		return id, nil
	}
	if id == "" {
		nuevo, err := s.d.Archivos.GenerarID(ctx)
		if err != nil {
			return "", err
		}
		err = s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
			var err error
			id, err = s.d.Repo.GuardarCarpeta(ctx, tx, nuevo, s.d.Reloj.Ahora())
			return err
		})
		if err != nil {
			return "", errInterno{err}
		}
	}
	if err := s.d.Archivos.CrearCarpeta(ctx, id, NombreCarpeta); err != nil && !errors.Is(err, dominio.ErrYaExiste) {
		return "", err
	}
	s.carpetaOK = id
	return id, nil
}

// subirArchivo hace la subida resumable (trozos de 8 MiB) y confirma el
// resultado contra Drive por tamano y sha256. Una sesion perdida (404) o una
// carpeta borrada se recomienzan una vez en la misma pasada.
func (s *Servicio) subirArchivo(ctx context.Context, b dominio.Backup, ruta, fid, carpeta string) error {
	f, err := os.Open(ruta)
	if err != nil {
		return falloLocal{"archivo_faltante"}
	}
	defer f.Close()
	nombre := dominio.NombreRemoto(b.TurnoID, b.CreadoEn)
	if b.SinTurno() {
		nombre = dominio.NombreRemotoManual(b.ID, b.CreadoEn)
	}
	meta := dominio.MetaSubida{
		ID: fid, Nombre: nombre, CarpetaID: carpeta, Total: b.TamanoBytes,
		AppProperties: map[string]string{"turno": fmt.Sprint(b.TurnoID), "sha256": b.SHA256},
	}
	for intento := 0; intento < 2; intento++ {
		ses, hay := s.sesiones[b.ID]
		var recibido int64
		if hay {
			p, err := s.d.Archivos.ConsultarSubida(ctx, ses, b.TamanoBytes)
			switch {
			case errors.Is(err, dominio.ErrNoExiste):
				delete(s.sesiones, b.ID)
				hay = false
			case err != nil:
				return err
			case p.Archivo != nil:
				delete(s.sesiones, b.ID)
				return s.confirmar(ctx, b, *p.Archivo)
			default:
				recibido = p.Recibido
			}
		}
		if !hay {
			var err error
			ses, err = s.d.Archivos.IniciarSubida(ctx, meta)
			switch {
			case errors.Is(err, dominio.ErrYaExiste): // la subida anterior si termino
				return s.confirmar(ctx, b, dominio.ArchivoDrive{})
			case errors.Is(err, dominio.ErrNoExiste): // la carpeta ya no esta: se crea otra
				if err := s.carpetaNueva(ctx); err != nil {
					return err
				}
				if meta.CarpetaID, err = s.asegurarCarpeta(ctx); err != nil {
					return err
				}
				continue
			case err != nil:
				return err
			}
			s.sesiones[b.ID] = ses
		}
		a, err := s.enviar(ctx, f, ses, recibido, b.TamanoBytes, b.ID)
		if errors.Is(err, dominio.ErrNoExiste) { // la sesion se perdio: se recomienza
			delete(s.sesiones, b.ID)
			continue
		}
		if err != nil {
			return err
		}
		delete(s.sesiones, b.ID)
		return s.confirmar(ctx, b, *a)
	}
	return dominio.ErrRechazado
}

func (s *Servicio) carpetaNueva(ctx context.Context) error {
	err := s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		return s.d.Repo.LimpiarCarpeta(ctx, tx, s.d.Reloj.Ahora())
	})
	s.carpetaOK = ""
	if err != nil {
		return errInterno{err}
	}
	return nil
}

// enviar sube el archivo desde `desde` en trozos de dominio.TamanoTrozo.
func (s *Servicio) enviar(ctx context.Context, f *os.File, ses string, desde, total, backupID int64) (*dominio.ArchivoDrive, error) {
	defer s.avance.Delete(backupID)
	for desde < total {
		s.avance.Store(backupID, int(desde*10000/total))
		n := min(int64(dominio.TamanoTrozo), total-desde)
		buf := make([]byte, n)
		if _, err := f.ReadAt(buf, desde); err != nil && !errors.Is(err, io.EOF) {
			return nil, falloLocal{"archivo_alterado"}
		}
		p, err := s.d.Archivos.SubirTrozo(ctx, ses, desde, buf, total)
		if err != nil {
			return nil, err
		}
		if p.Archivo != nil {
			return p.Archivo, nil
		}
		if p.Recibido <= desde {
			return nil, dominio.ErrRechazado
		}
		desde = p.Recibido
	}
	return nil, dominio.ErrRechazado
}

// confirmar compara lo que Drive tiene con el backup local (tamano y sha256).
// Si el archivo que llega no trae el tamaño o el sha256 de Drive, los pide con files.get
// (RF-25, H12a de PC-4). El sha256 de appProperties lo puso este mismo POS: no verifica nada, así que
// si Drive no devuelve sha256Checksum el backup no se da por verificado (rechazado).
func (s *Servicio) confirmar(ctx context.Context, b dominio.Backup, a dominio.ArchivoDrive) error {
	if a.ID == "" || a.Tamano == 0 || a.SHA256 == "" {
		var err error
		if a, err = s.d.Archivos.Obtener(ctx, b.Subida.DriveFileID); err != nil {
			return err
		}
	}
	if a.SHA256 == "" || a.Tamano != b.TamanoBytes || a.SHA256 != b.SHA256 {
		return dominio.ErrRechazado
	}
	return nil
}

// resolver cierra el intento segun lo que paso.
func (s *Servicio) resolver(ctx context.Context, id int64, err error) error {
	ctx = context.WithoutCancel(ctx)
	ahora := s.d.Reloj.Ahora()
	var (
		loc falloLocal
		in  errInterno
		lim dominio.ErrLimite
	)
	// Si la base falla al cerrar se prueba una vez mas; si sigue fallando, la fila
	// queda SUBIENDO y el barrido de ProcesarSiguiente la retoma.
	cerrar := func(f func(tx db.Ejecutor) error) error {
		if err := s.d.Base.EnTransaccion(ctx, f); err == nil {
			return nil
		}
		return s.d.Base.EnTransaccion(ctx, f)
	}
	switch {
	case err == nil:
		s.d.Logger.Info("drive: backup subido", "backup", id)
		// Si MarcarSubido da ErrSubidaCambio (la fila ya no estaba SUBIENDO), el
		// error sube a vaciar y se loguea; el barrido de la pasada la retoma.
		return cerrar(func(tx db.Ejecutor) error {
			if err := s.d.Repo.MarcarSubido(ctx, tx, id, ahora); err != nil || s.d.DispositivoID == 0 {
				return err
			}
			_, err := s.d.Auditoria.Registrar(ctx, tx, auditoria.Entrada{
				UsuarioID: s.d.DuenoID, DispositivoID: s.d.DispositivoID,
				Accion: AccionBackupSubido, Entidad: "backup", EntidadID: &id,
				Detalle: map[string]any{"destino": "drive"},
			})
			return err
		})
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		// Antes que errInterno: una base cancelada por el apagado no es una falla.
		return cerrar(func(tx db.Ejecutor) error { return s.d.Repo.SoltarSinGastar(ctx, tx, id, ahora) })
	case errors.As(err, &in):
		s.d.Logger.Error("drive: falla local al subir", "backup", id)
		if cerr := cerrar(func(tx db.Ejecutor) error { return s.d.Repo.SoltarSinGastar(ctx, tx, id, ahora) }); cerr != nil {
			return errors.Join(in.err, cerr)
		}
		return in.err
	case errors.As(err, &loc):
		s.d.Logger.Warn("drive: backup local no usable", "backup", id, "motivo", loc.codigo)
		return cerrar(func(tx db.Ejecutor) error { return s.d.Repo.MarcarError(ctx, tx, id, loc.codigo, ahora) })
	}

	r := dominio.Clasificar(err)
	switch r.Accion {
	case dominio.AccionReintentarMasTarde:
		var n int
		var retry time.Duration
		if errors.As(err, &lim) {
			retry = lim.RetryAfter
		}
		return cerrar(func(tx db.Ejecutor) error {
			sub, err := s.d.Repo.ObtenerSubida(ctx, tx, id)
			if err != nil {
				return err
			}
			n = sub.Intentos + 1
			espera := dominio.EsperaSubida(n, retry, float64(s.azarPermil())/1000) // guardarrailes:permitir fracción de azar del backoff, no es un importe
			s.d.Logger.Warn("drive: subida postergada", "backup", id, "motivo", r.Codigo, "intento", n, "espera_s", int(espera.Seconds()))
			return s.d.Repo.ProgramarReintento(ctx, tx, id, ahora.Add(espera), r.Codigo, ahora)
		})
	case dominio.AccionReautorizar, dominio.AccionRefrescarToken:
		// El token ya no sirve: se detiene el subidor sin gastar intentos.
		s.d.Logger.Warn("drive: hay que volver a conectar", "backup", id)
		s.invalidarToken()
		return cerrar(func(tx db.Ejecutor) error {
			if err := s.d.Repo.FijarReautorizar(ctx, tx, ahora); err != nil {
				return err
			}
			return s.d.Repo.SoltarSinGastar(ctx, tx, id, ahora)
		})
	default:
		codigo := r.Codigo
		if codigo == "" {
			codigo = "rechazado"
		}
		s.d.Logger.Warn("drive: subida con error", "backup", id, "motivo", codigo)
		return cerrar(func(tx db.Ejecutor) error { return s.d.Repo.MarcarError(ctx, tx, id, codigo, ahora) })
	}
}

func (s *Servicio) azarPermil() int {
	if s.d.AzarPermil != nil {
		return min(max(s.d.AzarPermil(), 0), 1000)
	}
	return rand.IntN(1001)
}

// RecuperarSubiendo pasa SUBIENDO a PENDIENTE, vencida ya (al arrancar: el
// proceso murio con una subida en vuelo; la sesion nueva usa el mismo ID).
func (s *Servicio) RecuperarSubiendo(ctx context.Context) error {
	return s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		return s.d.Repo.RecuperarSubiendo(ctx, tx, s.d.Reloj.Ahora())
	})
}

// Correr es el worker propio: procesa la cola cada tick o al Despertar, hasta
// que ctx se cancela.
func (s *Servicio) Correr(ctx context.Context, tick time.Duration) {
	t := time.NewTicker(tick)
	defer t.Stop()
	for {
		s.vaciar(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-s.despertar:
		}
	}
}

// vaciar procesa lo vencido, de a una subida, hasta que no quede nada.
func (s *Servicio) vaciar(ctx context.Context) {
	for ctx.Err() == nil {
		hizo, err := s.ProcesarSiguiente(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return // apagado: la subida cortada vuelve a PENDIENTE al arrancar (RecuperarSubiendo)
			}
			s.d.Logger.Error("drive: el subidor fallo", "motivo", motivo(err))
			return
		}
		if !hizo {
			return
		}
	}
}

// Despertar adelanta el proximo ciclo del worker.
func (s *Servicio) Despertar() {
	select {
	case s.despertar <- struct{}{}:
	default:
	}
}
