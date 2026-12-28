package servicio

import (
	"context"
	"errors"
	"pos/backend/internal/shared/operador"
	"strings"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

const entidadCuit = "cuit_monotributo"

var errSinDispositivo = errors.New("fiscal: el pedido no trae dispositivo")

func (s *Servicio) ahora() time.Time {
	return s.reloj.Ahora().UTC().Truncate(time.Millisecond)
}

// ListarFiscal devuelve los CUITs activos con sus datos fiscales y certificado.
func (s *Servicio) ListarFiscal(ctx context.Context) ([]dominio.CuitFiscal, error) {
	var lista []dominio.CuitFiscal
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		lista, err = s.repo.ListarFiscal(ctx, q)
		return err
	})
	return lista, err
}

// ObtenerFiscal devuelve un CUIT (dominio.ErrCuitNoExiste si no está).
func (s *Servicio) ObtenerFiscal(ctx context.Context, cuit string) (dominio.CuitFiscal, error) {
	var c dominio.CuitFiscal
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		c, err = s.leer(ctx, q, cuit)
		return err
	})
	return c, err
}

func (s *Servicio) leer(ctx context.Context, q db.Ejecutor, cuit string) (dominio.CuitFiscal, error) {
	c, ok, err := s.repo.ObtenerFiscal(ctx, q, cuit)
	if err != nil {
		return dominio.CuitFiscal{}, err
	}
	if !ok {
		return dominio.CuitFiscal{}, dominio.ErrCuitNoExiste
	}
	return c, nil
}

// verificarPIN valida el PIN del Dueño (RN-21) y devuelve quién opera y quién autoriza.
func (s *Servicio) verificarPIN(ctx context.Context, pin registro.Secreto) (disp sesion.Dispositivo, operadorID, duenoID int64, err error) {
	return s.verificarPINPara(ctx, pin, auditoria.AccionConfiguracionCambiada)
}

// verificarPINPara es verificarPIN para una acción de RN-21 dada (queda en el rechazo del PIN).
func (s *Servicio) verificarPINPara(ctx context.Context, pin registro.Secreto, accion string) (disp sesion.Dispositivo, operadorID, duenoID int64, err error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return sesion.Dispositivo{}, 0, 0, errSinDispositivo
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		operadorID, err = s.repo.DuenoConPIN(ctx, q)
		return err
	}); err != nil {
		return sesion.Dispositivo{}, 0, 0, err
	}
	operadorID = operador.ID(ctx, operadorID)
	if strings.TrimSpace(string(pin)) == "" && !(s.pin != nil && s.pin.DuenoVerificado(ctx)) {
		return sesion.Dispositivo{}, 0, 0, dominio.ErrPINRequerido
	}
	if s.pin == nil {
		return sesion.Dispositivo{}, 0, 0, dominio.ErrFaltaDueno
	}
	duenoID, err = s.pin.VerificarDueno(ctx, accion, operadorID, disp.ID, pin)
	if err != nil {
		return sesion.Dispositivo{}, 0, 0, err
	}
	return disp, operadorID, duenoID, nil
}

func (s *Servicio) auditar(ctx context.Context, tx db.Ejecutor, disp sesion.Dispositivo, operadorID, duenoID int64, detalle map[string]any) error {
	aut := duenoID
	_, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID:     operadorID,
		AutorizadoPor: &aut,
		DispositivoID: disp.ID,
		Accion:        auditoria.AccionConfiguracionCambiada,
		Entidad:       entidadCuit,
		Detalle:       detalle,
	})
	return err
}

// camposCambiados lista, en orden fijo, los datos fiscales que difieren.
func camposCambiados(a, b dominio.DatosFiscalesCuit) []string {
	campos := []string{}
	if a.Domicilio != b.Domicilio {
		campos = append(campos, "domicilio")
	}
	if a.InicioActividades != b.InicioActividades {
		campos = append(campos, "inicio_actividades")
	}
	if a.IIBB != b.IIBB {
		campos = append(campos, "iibb")
	}
	if (a.PuntoVenta == nil) != (b.PuntoVenta == nil) || (a.PuntoVenta != nil && *a.PuntoVenta != *b.PuntoVenta) {
		campos = append(campos, "punto_venta")
	}
	if a.Categoria != b.Categoria {
		campos = append(campos, "categoria")
	}
	return campos
}

// GuardarDatos guarda los datos fiscales con PIN del Dueño y auditoría
// (detalle {accion:"datos_fiscales", campos:[...]}). Si nada cambió, no escribe. Cargar el punto de venta que faltaba con
// facturas en espera pide confirmarAtrasadas (*AtrasadasSinConfirmar).
func (s *Servicio) GuardarDatos(ctx context.Context, cuit string, d dominio.DatosFiscalesCuit, pin registro.Secreto, confirmarAtrasadas bool) (dominio.CuitFiscal, error) {
	d.Domicilio = strings.TrimSpace(d.Domicilio)
	d.IIBB = strings.TrimSpace(d.IIBB)
	d.InicioActividades = strings.TrimSpace(d.InicioActividades)
	d.Categoria = strings.ToUpper(strings.TrimSpace(d.Categoria))
	if err := d.Validar(); err != nil {
		return dominio.CuitFiscal{}, err
	}
	if _, err := s.ObtenerFiscal(ctx, cuit); err != nil {
		return dominio.CuitFiscal{}, err
	}
	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin)
	if err != nil {
		return dominio.CuitFiscal{}, err
	}
	var res dominio.CuitFiscal
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		antes, err := s.leer(ctx, tx, cuit)
		if err != nil {
			return err
		}
		campos := camposCambiados(antes.DatosFiscalesCuit, d)
		if len(campos) == 0 {
			res = antes
			return nil
		}
		detalle := map[string]any{"cuit": cuit, "accion": "datos_fiscales", "campos": campos}
		if antes.PuntoVenta == nil && d.PuntoVenta != nil {
			if err := s.confirmarAtrasadas(ctx, tx, cuit, confirmarAtrasadas, detalle); err != nil {
				return err
			}
		}
		if err := s.repo.GuardarDatos(ctx, tx, cuit, d, s.ahora()); err != nil {
			return err
		}
		if err := s.auditar(ctx, tx, disp, operadorID, duenoID, detalle); err != nil {
			return err
		}
		res, err = s.leer(ctx, tx, cuit)
		return err
	})
	return res, err
}

// CargarCertificado valida y guarda el par (rechaza CUIT de baja) con PIN y
// auditoría (detalle {accion:"certificado_cargado", huella_sha256, vence, reemplazo}). Si el CUIT
// no tenía uno vigente y hay facturas en espera, pide confirmarAtrasadas (*AtrasadasSinConfirmar).
func (s *Servicio) CargarCertificado(ctx context.Context, cuit string, certPEM []byte, clavePEM registro.Secreto, pin registro.Secreto, confirmarAtrasadas bool) (dominio.CuitFiscal, error) {
	actual, err := s.ObtenerFiscal(ctx, cuit)
	if err != nil {
		return dominio.CuitFiscal{}, err
	}
	if !actual.Activo {
		return dominio.CuitFiscal{}, dominio.ErrCuitDeBaja
	}
	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin)
	if err != nil {
		return dominio.CuitFiscal{}, err
	}
	par, err := dominio.ValidarParCertificado(certPEM, []byte(clavePEM), cuit, s.ahora())
	if err != nil {
		return dominio.CuitFiscal{}, err
	}
	var res dominio.CuitFiscal
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		antes, err := s.leer(ctx, tx, cuit)
		if err != nil {
			return err
		}
		if !antes.Activo {
			return dominio.ErrCuitDeBaja
		}
		detalle := map[string]any{
			"cuit": cuit, "accion": "certificado_cargado", "huella_sha256": par.HuellaSHA256,
			"vence": db.Fecha(par.NotAfter), "reemplazo": !antes.CertVence.IsZero(),
		}
		// Sin punto de venta no sale nada todavía: pregunta quien lo cargue. Con un certificado vigente ya salían solas.
		if antes.PuntoVenta != nil && !antes.CertVence.After(s.ahora()) {
			if err := s.confirmarAtrasadas(ctx, tx, cuit, confirmarAtrasadas, detalle); err != nil {
				return err
			}
		}
		if err := s.repo.GuardarCertificado(ctx, tx, cuit, certPEM, clavePEM, par.NotAfter, s.ahora()); err != nil {
			return err
		}
		if err := s.auditar(ctx, tx, disp, operadorID, duenoID, detalle); err != nil {
			return err
		}
		res, err = s.leer(ctx, tx, cuit)
		return err
	})
	return res, err
}

// ProbarConexion pide el TA de wsfe (sin PIN ni auditoría). Rechaza CUIT de baja.
func (s *Servicio) ProbarConexion(ctx context.Context, cuit string) (dominio.TA, error) {
	if s.ta == nil {
		return dominio.TA{}, errors.New("fiscal: sin proveedor de TA")
	}
	return s.ta.ObtenerTA(ctx, cuit, "wsfe")
}

// Entorno es el texto del entorno de ARCA (POS_ARCA) del proveedor de TA.
func (s *Servicio) Entorno() string {
	if s.ta == nil {
		return ""
	}
	return s.ta.entorno
}

// Ahora es la hora del reloj del servicio (para calcular los días de vigencia).
func (s *Servicio) Ahora() time.Time { return s.reloj.Ahora() }

// CuitsParaFacturar devuelve los CUIT activos con certificado y punto de venta, aptos para emitir una factura C
// (T-PC3-04, dec. 3). Lee con el ejecutor de quien llama.
func (s *Servicio) CuitsParaFacturar(ctx context.Context, q db.Ejecutor) ([]dominio.CuitFiscal, error) {
	todos, err := s.repo.ListarFiscal(ctx, q)
	if err != nil {
		return nil, err
	}
	var aptos []dominio.CuitFiscal
	for _, c := range todos {
		if c.Activo && c.PuntoVenta != nil && !c.CertVence.IsZero() {
			aptos = append(aptos, c)
		}
	}
	return aptos, nil
}
