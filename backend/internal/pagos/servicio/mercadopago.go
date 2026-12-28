package servicio

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

// Avisos de una cuenta conectada: informan, no bloquean (RF-07).
const (
	AvisoSinCaja      = "sin_caja"
	AvisoCajaSinPDV   = "caja_sin_pdv"
	AvisoCuitDistinto = "cuit_distinto"
)

// ResultadoMP es la cuenta con sus avisos.
type ResultadoMP struct {
	Cuenta dominio.CuentaCobro
	Avisos []string
}

// ConAlReconectarMP registra qué hacer cuando una cuenta se conecta o se verifica bien: la caja
// retoma el poller de esa cuenta si Mercado Pago le había rechazado el token (H12 d).
func (s *Servicio) ConAlReconectarMP(fn func(cuentaID int64)) *Servicio {
	s.alReconectarMP = fn
	return s
}

func (s *Servicio) reconectada(cuentaID int64) {
	if s.alReconectarMP != nil {
		s.alReconectarMP(cuentaID)
	}
}

// ConMercadoPago configura el puerto CuentasMP.
func (s *Servicio) ConMercadoPago(p dominio.CuentasMP) *Servicio {
	s.mp = p
	return s
}

func soloCifras(cuit string) string { return strings.NewReplacer("-", "", " ", "").Replace(cuit) }

func avisos(c dominio.CuentaCobro, cuitMP string) []string {
	var a []string
	if c.MPExternalPosID == nil {
		a = append(a, AvisoSinCaja)
	}
	if n := soloCifras(cuitMP); n != "" && n != c.CUIT {
		a = append(a, AvisoCuitDistinto)
	}
	return a
}

func (s *Servicio) cuentaActiva(ctx context.Context, q db.Ejecutor, id int64) (dominio.CuentaCobro, error) {
	c, ok, err := s.repo.ObtenerCuenta(ctx, q, id)
	switch {
	case err != nil:
		return c, err
	case !ok:
		return c, dominio.ErrCuentaNoExiste
	case !c.Activo:
		return c, dominio.ErrCuentaInactiva
	}
	return c, nil
}

func (s *Servicio) cuentaConectada(ctx context.Context, q db.Ejecutor, id int64) (dominio.CuentaCobro, error) {
	c, err := s.cuentaActiva(ctx, q, id)
	if err == nil && (c.Tipo != dominio.TipoCuentaMP || c.MPUserID == nil) {
		err = dominio.ErrCuentaSinMP
	}
	return c, err
}

// leerConectada devuelve la cuenta conectada y su token para consultar a
// Mercado Pago fuera de la transacción.
func (s *Servicio) leerConectada(ctx context.Context, id int64) (c dominio.CuentaCobro, token registro.Secreto, err error) {
	if s.mp == nil {
		return c, "", dominio.ErrMPSinConexion
	}
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if c, err = s.cuentaConectada(ctx, q, id); err != nil {
			return err
		}
		token, err = s.repo.LeerTokenMP(ctx, q, id)
		return err
	})
	return c, token, err
}

// AccionCuentaConectada es la conexión de una cuenta de Mercado Pago que no la tenía (T-NUE-91).
const AccionCuentaConectada = "CUENTA_COBRO_CONECTADA"

func (s *Servicio) auditarMP(ctx context.Context, tx db.Ejecutor, disp sesion.Dispositivo, operadorID, duenoID int64, c dominio.CuentaCobro, accion string) error {
	id := c.ID
	codigo := auditoria.AccionConfiguracionCambiada
	if accion == "mp_conectada" {
		codigo = AccionCuentaConectada
	}
	_, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID:     operadorID,
		AutorizadoPor: &duenoID,
		DispositivoID: disp.ID,
		Accion:        codigo,
		Entidad:       entidadCuenta,
		EntidadID:     &id,
		Detalle: map[string]any{
			"cuenta_cobro_id":    c.ID,
			"nombre":             c.Nombre,
			"tipo":               c.Tipo,
			"mp_user_id":         c.MPUserID,
			"mp_store_id":        c.MPStoreID,
			"mp_external_pos_id": c.MPExternalPosID,
			"terminal_id":        c.TerminalID,
			"accion":             accion,
		},
	})
	return err
}

// ConectarMP verifica el token y lo guarda cifrado; también sirve para
// reemplazarlo (RF-07, RN-16, RN-21).
func (s *Servicio) ConectarMP(ctx context.Context, id int64, token registro.Secreto, pin registro.Secreto) (ResultadoMP, error) {
	token = registro.Secreto(strings.TrimSpace(string(token)))
	if token == "" {
		return ResultadoMP{}, dominio.DatosInvalidos("Pegá el token de Mercado Pago.")
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		_, err := s.cuentaActiva(ctx, q, id)
		return err
	}); err != nil {
		return ResultadoMP{}, err
	}
	if s.mp == nil {
		return ResultadoMP{}, dominio.ErrMPSinConexion
	}
	usuario, err := s.mp.VerificarToken(ctx, token)
	if err != nil {
		return ResultadoMP{}, err // el token nuevo no se guarda: no dice nada del guardado
	}
	// La clave de otro CUIT se rechaza sin guardar nada: la factura saldría a nombre de otro (RN-16).
	var cuitCuenta string
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		c, err := s.cuentaActiva(ctx, q, id)
		cuitCuenta = c.CUIT
		return err
	}); err != nil {
		return ResultadoMP{}, err
	}
	if otro := soloCifras(usuario.CUIT); otro != "" && otro != cuitCuenta {
		return ResultadoMP{}, dominio.ClaveDeOtroCuit(otro)
	}

	// controlar corre antes de pedir el PIN y de nuevo en la transacción.
	controlar := func(q db.Ejecutor) (actual dominio.CuentaCobro, nuevos dominio.DatosCuentaCobro, err error) {
		if actual, err = s.cuentaActiva(ctx, q, id); err != nil {
			return
		}
		hay, err := s.repo.CuentaTienePagos(ctx, q, id)
		if err != nil {
			return
		}
		if nuevos, err = dominio.AplicarUsuarioMP(actual.DatosCuentaCobro, usuario.ID, hay); err != nil {
			return
		}
		if actual.MPUserID != nil && *actual.MPUserID != usuario.ID {
			// Con otro usuario tampoco se podría consultar un pago tardío sin anotar (T10-10, como quitar y la baja).
			if err = s.sinPlataPendiente(ctx, q, id); err != nil {
				return
			}
		}
		otras, err := s.repo.ListarCuentas(ctx, q, false, "")
		if err != nil {
			return
		}
		for _, o := range otras {
			if o.ID != id && o.Tipo == dominio.TipoCuentaMP && o.MPUserID != nil && *o.MPUserID == usuario.ID {
				return actual, nuevos, dominio.ErrCuentaMPRepetida
			}
		}
		return
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		_, _, err := controlar(q)
		return err
	}); err != nil {
		return ResultadoMP{}, err
	}

	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin, "Ingresá el PIN del Dueño para conectar Mercado Pago.")
	if err != nil {
		return ResultadoMP{}, err
	}

	var cuenta dominio.CuentaCobro
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		actual, nuevos, err := controlar(tx)
		if err != nil {
			return err
		}
		if cuenta, err = s.repo.ConectarMP(ctx, tx, id, nuevos, token, s.ahora()); err != nil {
			return err
		}
		accion := "mp_conectada"
		if actual.Tipo == dominio.TipoCuentaMP {
			accion = "mp_token_reemplazado"
		}
		return s.auditarMP(ctx, tx, disp, operadorID, duenoID, cuenta, accion)
	})
	if err != nil {
		return ResultadoMP{}, err
	}
	s.reconectada(id)
	cuenta.Conexion = s.probadaMP(ctx, id, usuario.CUIT, nil, cuenta.Conexion)
	return ResultadoMP{Cuenta: cuenta, Avisos: avisos(cuenta, usuario.CUIT)}, nil
}

// VerificarMP consulta de nuevo el token guardado; no cambia nada.
func (s *Servicio) VerificarMP(ctx context.Context, id int64) (ResultadoMP, error) {
	c, token, err := s.leerConectada(ctx, id)
	if err != nil {
		return ResultadoMP{}, err
	}
	u, err := s.mp.VerificarToken(ctx, token)
	c.Conexion = s.probadaMP(ctx, id, u.CUIT, err, c.Conexion)
	if err != nil {
		return ResultadoMP{}, err
	}
	s.reconectada(id)
	return ResultadoMP{Cuenta: c, Avisos: avisos(c, u.CUIT)}, nil
}

// SucursalesMP lista las sucursales de la cuenta conectada.
func (s *Servicio) SucursalesMP(ctx context.Context, id int64) ([]dominio.SucursalMP, error) {
	c, token, err := s.leerConectada(ctx, id)
	if err != nil {
		return nil, err
	}
	l, err := s.mp.ListarSucursales(ctx, token, *c.MPUserID)
	s.anotarMP(ctx, id, err)
	return l, err
}

// CajasMP lista las cajas del usuario conectado.
func (s *Servicio) CajasMP(ctx context.Context, id int64) ([]dominio.CajaMP, error) {
	c, token, err := s.leerConectada(ctx, id)
	if err != nil {
		return nil, err
	}
	todas, err := s.mp.ListarCajas(ctx, token)
	s.anotarMP(ctx, id, err)
	if err != nil {
		return nil, err
	}
	propias := []dominio.CajaMP{}
	for _, caja := range todas {
		if caja.UsuarioID == *c.MPUserID {
			propias = append(propias, caja)
		}
	}
	return propias, nil
}

// ElegirCajaMP guarda sucursal y caja (ambas opcionales), reconsultadas en
// Mercado Pago (RF-07, RN-21).
func (s *Servicio) ElegirCajaMP(ctx context.Context, id int64, sucursalID, externalPosID string, pin registro.Secreto) (ResultadoMP, error) {
	var sucursal, caja *string
	if v := strings.TrimSpace(sucursalID); v != "" {
		sucursal = &v
	}
	if v := strings.TrimSpace(externalPosID); v != "" {
		caja = &v
	}
	if caja != nil && sucursal == nil {
		return ResultadoMP{}, dominio.ErrCajaMPNoValida
	}
	var antes dominio.CuentaCobro
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		if antes, err = s.cuentaConectada(ctx, q, id); err != nil {
			return err
		}
		return s.sinCobroAbierto(ctx, q, id)
	}); err != nil {
		return ResultadoMP{}, err
	}

	sinPDV := false
	if sucursal != nil {
		sucursales, err := s.SucursalesMP(ctx, id)
		if err != nil {
			return ResultadoMP{}, err
		}
		if !slices.ContainsFunc(sucursales, func(x dominio.SucursalMP) bool { return x.ID == *sucursal }) {
			return ResultadoMP{}, dominio.ErrCajaMPNoValida
		}
	}
	if caja != nil {
		cajas, err := s.CajasMP(ctx, id)
		if err != nil {
			return ResultadoMP{}, err
		}
		i := slices.IndexFunc(cajas, func(x dominio.CajaMP) bool { return x.ExternalID == *caja && x.SucursalID == *sucursal })
		if i < 0 {
			return ResultadoMP{}, dominio.ErrCajaMPNoValida
		}
		sinPDV = cajas[i].Modo != "pdv"
	}

	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin, "Ingresá el PIN del Dueño para elegir la caja.")
	if err != nil {
		return ResultadoMP{}, err
	}

	var cuenta dominio.CuentaCobro
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		vigente, err := s.cuentaConectada(ctx, tx, id)
		if err != nil {
			return err
		}
		if *vigente.MPUserID != *antes.MPUserID {
			return dominio.ErrCajaMPNoValida
		}
		if err := s.sinCobroAbierto(ctx, tx, id); err != nil {
			return err
		}
		if cuenta, err = s.repo.GuardarCajaMP(ctx, tx, id, sucursal, caja, s.ahora()); err != nil {
			return err
		}
		return s.auditarMP(ctx, tx, disp, operadorID, duenoID, cuenta, "mp_caja_elegida")
	})
	if err != nil {
		return ResultadoMP{}, err
	}
	res := ResultadoMP{Cuenta: cuenta, Avisos: avisos(cuenta, "")}
	if sinPDV {
		res.Avisos = append(res.Avisos, AvisoCajaSinPDV)
	}
	return res, nil
}

// QuitarMP desconecta la cuenta: vuelve a Manual y borra el token (RN-21, RF-46).
func (s *Servicio) QuitarMP(ctx context.Context, id int64, pin registro.Secreto) (dominio.CuentaCobro, error) {
	controlar := func(q db.Ejecutor) error {
		c, ok, err := s.repo.ObtenerCuenta(ctx, q, id)
		switch {
		case err != nil:
			return err
		case !ok:
			return dominio.ErrCuentaNoExiste
		case c.Tipo != dominio.TipoCuentaMP:
			return dominio.ErrCuentaSinMP
		}
		return s.sinPlataPendiente(ctx, q, id)
	}
	if err := s.base.EnLectura(ctx, controlar); err != nil {
		return dominio.CuentaCobro{}, err
	}
	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin, "Ingresá el PIN del Dueño para quitar Mercado Pago.")
	if err != nil {
		return dominio.CuentaCobro{}, err
	}
	var cuenta dominio.CuentaCobro
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := controlar(tx); err != nil {
			return err
		}
		var err error
		if cuenta, err = s.repo.QuitarMP(ctx, tx, id, s.ahora()); err != nil {
			return err
		}
		return s.auditarMP(ctx, tx, disp, operadorID, duenoID, cuenta, "mp_quitada")
	})
	return cuenta, err
}

// ListarTerminalesMP lista las terminales Point de la cuenta conectada (RF-07,
// RF-53). Lee el token fuera de toda transacción y no exige PIN.
func (s *Servicio) ListarTerminalesMP(ctx context.Context, id int64) ([]dominio.TerminalMP, error) {
	_, token, err := s.leerConectada(ctx, id)
	if err != nil {
		return nil, err
	}
	l, err := s.mp.ListarTerminales(ctx, token)
	s.anotarMP(ctx, id, err)
	return l, err
}

// GuardarTerminalMP fija o limpia la terminal Point de la cuenta conectada
// tras validar el PIN del Dueño y auditar CONFIGURACION_CAMBIADA (RF-07, RN-21).
func (s *Servicio) GuardarTerminalMP(ctx context.Context, id int64, terminalID string, pin registro.Secreto) (dominio.CuentaCobro, error) {
	var term *string
	if v := strings.TrimSpace(terminalID); v != "" {
		if utf8.RuneCountInString(v) > dominio.MaxNombre {
			return dominio.CuentaCobro{}, dominio.DatosInvalidos("El identificador de terminal no puede superar los 100 caracteres.")
		}
		term = &v
	}
	controlar := func(q db.Ejecutor) error {
		if _, err := s.cuentaConectada(ctx, q, id); err != nil {
			return err
		}
		return s.sinCobroAbierto(ctx, q, id)
	}
	if err := s.base.EnLectura(ctx, controlar); err != nil {
		return dominio.CuentaCobro{}, err
	}
	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin, "Ingresá el PIN del Dueño para elegir la terminal Point.")
	if err != nil {
		return dominio.CuentaCobro{}, err
	}
	var cuenta dominio.CuentaCobro
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := controlar(tx); err != nil {
			return err
		}
		var err error
		if cuenta, err = s.repo.GuardarTerminalMP(ctx, tx, id, term, s.ahora()); err != nil {
			return err
		}
		return s.auditarMP(ctx, tx, disp, operadorID, duenoID, cuenta, "mp_terminal_elegida")
	})
	return cuenta, err
}
