package servicio

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"pos/backend/internal/shared/operador"
	"strings"
	"time"

	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

// entidadConexion es la entidad de auditoria de la conexion con Drive.
const entidadConexion = "drive_conexion"

// enCurso es la conexion en marcha: vive solo en memoria (el device_code, la
// credencial del dispositivo, nunca se guarda en la base ni sale en un log).
type enCurso struct {
	ConexionEnCurso
	deviceCode registro.Secreto
	cliente    dominio.ClienteOAuth
	intervalo  time.Duration
	disp       sesion.Dispositivo
	autorizo   int64
	cancelar   context.CancelFunc
}

// pedirPIN valida el PIN del Duenio para cambiar la configuracion de Drive (RN-21).
func (s *Servicio) pedirPIN(ctx context.Context, pin registro.Secreto) (sesion.Dispositivo, int64, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return sesion.Dispositivo{}, 0, ErrSinDispositivo
	}
	a, err := s.d.Autorizador.RequierePIN(ctx, usuarios.Solicitud{
		Accion: auditoria.AccionConfiguracionCambiada, OperadorID: operador.ID(ctx, s.d.DuenoID), DispositivoID: disp.ID, PIN: pin,
	})
	if err != nil {
		return sesion.Dispositivo{}, 0, err
	}
	return disp, a.AutorizadoPor, nil
}

func (s *Servicio) auditar(ctx context.Context, tx db.Ejecutor, disp sesion.Dispositivo, autorizo int64, ajuste string) error {
	uno := int64(1)
	_, err := s.d.Auditoria.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID: operador.ID(ctx, s.d.DuenoID), AutorizadoPor: &autorizo, DispositivoID: disp.ID,
		Accion: auditoria.AccionConfiguracionCambiada, Entidad: entidadConexion, EntidadID: &uno,
		Detalle: map[string]any{"ajuste": ajuste},
	})
	return err
}

// Conectar (PIN del Duenio) pide el codigo de dispositivo y deja una conexion
// en curso en memoria (una sola: la nueva cancela la anterior). cli nil usa el
// cliente guardado; sin guardado: ErrSinCliente (sin pedir el PIN ni llamar a Google).
func (s *Servicio) Conectar(ctx context.Context, pin registro.Secreto, cli *dominio.ClienteOAuth) (ConexionEnCurso, error) {
	var cliente dominio.ClienteOAuth
	if cli != nil {
		cliente = dominio.ClienteOAuth{ClientID: strings.TrimSpace(cli.ClientID), ClientSecret: registro.Secreto(strings.TrimSpace(string(cli.ClientSecret)))}
	} else {
		guardado, ok, err := s.d.Secretos.Cliente(ctx, s.d.Base.Lector())
		if err != nil {
			return ConexionEnCurso{}, err
		}
		if ok {
			cliente = guardado
		}
	}
	if cliente.ClientID == "" || cliente.ClientSecret == "" {
		return ConexionEnCurso{}, ErrSinCliente
	}
	disp, autorizo, err := s.pedirPIN(ctx, pin)
	if err != nil {
		return ConexionEnCurso{}, err
	}
	cod, err := s.d.Auth.PedirCodigo(ctx, cliente.ClientID)
	if err != nil {
		s.d.Logger.Warn("drive: no se pudo pedir el codigo de conexion", "motivo", motivo(err))
		return ConexionEnCurso{}, err
	}
	intervalo := max(cod.Intervalo, time.Second)
	c := &enCurso{
		ConexionEnCurso: ConexionEnCurso{
			CodigoUsuario: cod.CodigoUsuario, URLVerificacion: cod.URLVerificacion,
			VenceEn: s.d.Reloj.Ahora().Add(cod.ExpiraEn),
		},
		deviceCode: cod.DeviceCode, cliente: cliente, intervalo: intervalo, disp: disp, autorizo: autorizo,
	}
	bg, cancelar := context.WithCancel(context.Background())
	c.cancelar = cancelar

	s.mu.Lock()
	if s.curso != nil {
		s.curso.cancelar()
	}
	s.curso = c
	s.mu.Unlock()

	if s.d.SondeoAutomatico {
		s.sondeos.Add(1)
		go func() {
			defer s.sondeos.Done()
			defer registro.AtajarPanico(s.d.Logger, "sondeo de Drive")
			s.sondeoAutomatico(bg, c)
		}()
	}
	return c.ConexionEnCurso, nil
}

// sondeoAutomatico sondea el codigo cada `intervalo` hasta que se autoriza,
// se rechaza, vence o se cancela. Un solo sondeo en marcha por conexion.
func (s *Servicio) sondeoAutomatico(ctx context.Context, c *enCurso) {
	for {
		s.mu.Lock()
		espera := c.intervalo
		s.mu.Unlock()
		t := time.NewTimer(espera)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
		hecho, err := s.sondearCurso(ctx, c)
		if hecho || (err != nil && !errors.Is(err, dominio.ErrSinRed) && !errors.Is(err, dominio.ErrServidor) && !errors.As(err, new(dominio.ErrLimite))) {
			return
		}
	}
}

// Sondear hace UN sondeo del codigo. Devuelve true cuando Google autorizo y la
// conexion quedo guardada (secretos + CONECTADA + carpeta + auditoria).
// Sin conexion en curso: ErrSinConexion.
func (s *Servicio) Sondear(ctx context.Context) (bool, error) {
	s.mu.Lock()
	c := s.curso
	s.mu.Unlock()
	return s.sondearCurso(ctx, c)
}

func (s *Servicio) sondearCurso(ctx context.Context, c *enCurso) (bool, error) {
	s.mu.Lock()
	if c == nil || s.curso != c || !c.VenceEn.After(s.d.Reloj.Ahora()) {
		if c != nil && s.curso == c {
			s.cerrarCurso(c)
		}
		s.mu.Unlock()
		return false, ErrSinConexion
	}
	s.mu.Unlock()

	tok, err := s.d.Auth.Sondear(ctx, c.cliente, string(c.deviceCode))
	switch {
	case err == nil:
	case errors.Is(err, dominio.ErrAutorizacionPendiente):
		return false, nil
	case errors.Is(err, dominio.ErrSondearMasLento):
		s.mu.Lock()
		c.intervalo += 5 * time.Second
		s.mu.Unlock()
		return false, nil
	case errors.Is(err, dominio.ErrAccesoDenegado), errors.Is(err, dominio.ErrRechazado), errors.Is(err, dominio.ErrReautorizar):
		s.mu.Lock()
		if s.curso == c {
			s.cerrarCurso(c)
		}
		s.mu.Unlock()
		s.d.Logger.Warn("drive: la conexion no se autorizo", "motivo", motivo(err))
		return false, err
	default:
		s.d.Logger.Warn("drive: no se pudo sondear el codigo", "motivo", motivo(err))
		return false, err
	}

	s.mu.Lock()
	if s.curso != c { // otra conexion la reemplazo o se cancelo mientras sondeaba
		s.mu.Unlock()
		return false, ErrSinConexion
	}
	s.cerrarCurso(c)
	s.mu.Unlock()

	if err := s.completar(ctx, c, tok.RefreshToken); err != nil {
		return false, err
	}
	return true, nil
}

// cerrarCurso descarta la conexion en curso. Con s.mu tomado.
func (s *Servicio) cerrarCurso(c *enCurso) {
	c.cancelar()
	s.curso = nil
}

// completar guarda, en una transaccion, los tres secretos, CONECTADA y la
// auditoria; despues asegura la carpeta (necesita el token, que sale de los
// secretos recien guardados).
func (s *Servicio) completar(ctx context.Context, c *enCurso, refresh registro.Secreto) error {
	ctx = context.WithoutCancel(ctx)
	// Sin la pasada: los secretos se guardan ya, sin esperar a una subida larga
	// (el refresh token no puede quedar solo en memoria).
	var cambio, olvidar bool
	err := s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ahora := s.d.Reloj.Ahora()
		previo, hay, err := s.d.Secretos.Cliente(ctx, tx)
		if err != nil {
			return err
		}
		cambio = hay && previo.ClientID != c.cliente.ClientID
		con, err := s.d.Repo.Conexion(ctx, tx)
		if err != nil {
			return err
		}
		olvidar = cambio || !hay || con.Estado == ConexionReautorizar // puede ser otra cuenta de Google
		if err := s.d.Secretos.Guardar(ctx, tx, ahora, c.cliente, refresh); err != nil {
			return err
		}
		if err := s.d.Repo.FijarConectada(ctx, tx, ahora, cambio); err != nil {
			return err
		}
		if err := s.auditar(ctx, tx, c.disp, c.autorizo, "drive_conectado"); err != nil {
			return err
		}
		if cambio {
			return s.auditar(ctx, tx, c.disp, c.autorizo, "drive_cliente_reemplazado")
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("guardar la conexion con Drive: %w", err)
	}
	// Con la pasada tomada no hay una subida en vuelo: la limpieza no le borra
	// el drive_file_id a una fila SUBIENDO (solo PENDIENTE y ERROR).
	s.pasada.Lock()
	defer s.pasada.Unlock()
	if olvidar { // las sesiones y los IDs pueden ser de otra app o de otra cuenta de Google
		err = s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
			return s.d.Repo.LimpiarIDsPendientes(ctx, tx, s.d.Reloj.Ahora())
		})
		if err != nil {
			return fmt.Errorf("limpiar los IDs de Drive pendientes: %w", err)
		}
		clear(s.sesiones)
	}
	s.invalidarToken()
	s.carpetaOK = ""
	_, err = s.asegurarCarpeta(ctx)
	if err != nil {
		// Queda conectada: el subidor vuelve a intentar la carpeta antes de subir.
		s.d.Logger.Warn("drive: no se pudo crear la carpeta al conectar", "motivo", motivo(err))
	}
	s.Despertar()
	return nil
}

func (s *Servicio) invalidarToken() {
	if s.d.InvalidarToken != nil {
		s.d.InvalidarToken()
	}
}

// Cancelar descarta la conexion en curso.
func (s *Servicio) Cancelar() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.curso != nil {
		s.cerrarCurso(s.curso)
	}
}

// CancelarConPIN es Cancelar pedido por quien no puede sin el Duenio: pide su PIN, como Conectar (F-036).
func (s *Servicio) CancelarConPIN(ctx context.Context, pin registro.Secreto) error {
	if _, _, err := s.pedirPIN(ctx, pin); err != nil {
		return err
	}
	s.Cancelar()
	return nil
}

// Detener es el apagado: cancela la conexion en curso y espera a que termine
// el sondeo automatico, para que no escriba con la base cerrandose.
func (s *Servicio) Detener() {
	s.Cancelar()
	s.sondeos.Wait()
}

// Desconectar (PIN) borra los 3 secretos, pasa a DESCONECTADA, audita
// drive_desconectado y, si hay red, revoca el token. Sin red desconecta igual.
// Lo pendiente queda PENDIENTE y sale al reconectar.
func (s *Servicio) Desconectar(ctx context.Context, pin registro.Secreto) error {
	disp, autorizo, err := s.pedirPIN(ctx, pin)
	if err != nil {
		return err
	}
	refresh, hay, err := s.d.Secretos.RefreshToken(ctx, s.d.Base.Lector())
	if err != nil {
		return err
	}
	err = s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := s.d.Secretos.Borrar(ctx, tx); err != nil {
			return err
		}
		if err := s.d.Repo.FijarDesconectada(ctx, tx, s.d.Reloj.Ahora()); err != nil {
			return err
		}
		return s.auditar(ctx, tx, disp, autorizo, "drive_desconectado")
	})
	if err != nil {
		return fmt.Errorf("desconectar Drive: %w", err)
	}
	s.Cancelar()
	s.invalidarToken()
	if hay {
		rc, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if err := s.d.Auth.Revocar(rc, string(refresh)); err != nil {
			s.d.Logger.Warn("drive: no se pudo revocar el token al desconectar", "motivo", motivo(err))
		}
	}
	return nil
}

// motivo es el codigo corto de un error de Drive para el log: nunca su texto
// (puede traer tokens o la URL de una sesion de subida).
func motivo(err error) string {
	if err == nil {
		return ""
	}
	if r := dominio.Clasificar(err); r.Codigo != "" {
		return r.Codigo
	} else {
		return strings.ToLower(string(r.Accion))
	}
}

// String, GoString y LogValue: la conexion en curso nunca vuelca el cliente ni
// el device_code, aunque se formatee entera.
func (*enCurso) String() string         { return "enCurso{" + registro.Redactado + "}" }
func (c *enCurso) GoString() string     { return c.String() }
func (c *enCurso) LogValue() slog.Value { return slog.StringValue(c.String()) }
