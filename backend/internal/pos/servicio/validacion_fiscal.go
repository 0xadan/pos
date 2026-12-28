package servicio

import (
	"context"
	"pos/backend/internal/shared/operador"
	"slices"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cuit"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Validaciones fiscales al abrir el cobro (T-PC3-05, RF-54, RN-09, RN-11, RN-16, ADR 0041). Todo ocurre en la misma
// transacción que abre el cobro, antes del intento, de cualquier llamada a Mercado Pago y de cualquier paso de estado.

// ReceptorPedido es el receptor que manda la caja al abrir el cobro (RN-09, RN-11). El documento va sin guiones.
type ReceptorPedido struct {
	DocTipo      int
	DocNro       string
	CondicionIVA int
}

// ReceptorGuardado es lo que la venta tiene fijado: el receptor (nil = Consumidor Final) y el tope congelado (nil = sin congelar).
type ReceptorGuardado struct {
	Receptor *ReceptorPedido
	Tope     *int64
}

// ConTopeReceptor conecta el tope de RN-09 (centavos; 0 = sin tope), que se lee en cada cobro (hoy, el de config/features.json
// al arrancar), y la regla que lo aplica
// (fiscal/dominio.ExigeIdentificacion, inyectada en main.go para que RN-09 viva en un solo lugar).
func (s *Servicio) ConTopeReceptor(tope func() dinero.Centavos, exige func(monto, tope dinero.Centavos) bool) *Servicio {
	s.topeReceptor = tope
	s.exigeReceptor = exige
	return s
}

// exigeIdentificacion aplica RN-09 con la regla inyectada. Tope 0 = sin tope (no se consulta la regla); sin regla
// conectada y tope > 0 (por ejemplo, el congelado en la venta) falla cerrado: exige receptor.
func (s *Servicio) exigeIdentificacion(monto dinero.Centavos, tope int64) bool {
	if tope <= 0 {
		return false
	}
	if s.exigeReceptor == nil {
		return true
	}
	return s.exigeReceptor(monto, dinero.Centavos(tope))
}

// comprobanteApertura es un comprobante que va a generar el cobro: CUIT emisor y monto (con recargo en tarjeta).
type comprobanteApertura struct {
	CUIT     string
	Monto    dinero.Centavos
	CuentaID int64 // cuenta que cobra el tramo digital; 0 = la C del efectivo/fiado (se identifica por CUIT)
}

// aperturaFiscal es lo que se valida al abrir el cobro.
type aperturaFiscal struct {
	Comprobantes []comprobanteApertura
	Receptor     *ReceptorPedido
	// ConfirmadasCuentas y ConfirmadosC: confirmaciones de rubro del cajero, solo para esas cuentas y esos CUIT de la C
	// (F2, C5): una confirmación nunca vale para otro comprobante.
	ConfirmadasCuentas []int64
	ConfirmadosC       []string
}

// confirmacionRubro es una confirmación de rubro que se usó (rastro de auditoría, sin datos del cliente).
type confirmacionRubro struct {
	CuentaID int64
	CUIT     string
}

// detalleRubroConfirmado es el detalle de auditoría RUBRO_CONFIRMADO: ids y CUIT del emisor, nunca el documento del cliente.
type detalleRubroConfirmado struct {
	VentaID int64    `json:"venta_id"`
	Cuentas []int64  `json:"cuentas"`
	CuitsC  []string `json:"cuits_c,omitempty"`
}

// decisionApertura es lo que hay que guardar en la venta si la validación pasó.
type decisionApertura struct {
	tope          *int64          // a congelar (nil = ya estaba congelado o nada que hacer)
	receptor      *ReceptorPedido // receptor resultante
	escribirRecep bool
	confirmadas   []confirmacionRubro // confirmaciones de rubro que hicieron falta
}

// evaluarApertura valida rubros, tope y receptor sin escribir. Sin política de facturación o sin comprobantes no hace nada
// (el efectivo o fiado sin C no genera comprobante: el receptor se ignora, dec. 6).
func (s *Servicio) evaluarApertura(ctx context.Context, q db.Ejecutor, v *dominio.Venta, a aperturaFiscal) (decisionApertura, error) {
	if s.clavePolitica == "" || len(a.Comprobantes) == 0 {
		return decisionApertura{}, nil
	}
	guardado, err := s.repo.LeerReceptorVenta(ctx, q, v.ID)
	if err != nil {
		return decisionApertura{}, err
	}
	// 2. Rubros del ticket contra los del CUIT de cada comprobante (dec. 1-4). La confirmación del cajero vale solo para
	// la cuenta (o el CUIT de la C) que nombra.
	var d decisionApertura
	if s.cuitsFact != nil {
		rubros := rubrosDelTicket(v)
		for _, c := range a.Comprobantes {
			habilitados, err := s.cuitsFact.RubrosHabilitados(ctx, q, c.CUIT)
			if err != nil {
				return decisionApertura{}, err
			}
			if len(habilitados) == 0 {
				continue // sin filas: factura todo (dec. 2)
			}
			for _, r := range rubros {
				if slices.Contains(habilitados, r) {
					continue
				}
				switch {
				case c.CuentaID != 0 && slices.Contains(a.ConfirmadasCuentas, c.CuentaID):
				case c.CuentaID == 0 && slices.Contains(a.ConfirmadosC, c.CUIT):
				case c.CuentaID == 0:
					return decisionApertura{}, dominio.ErrRubroNoHabilitadoC
				default:
					return decisionApertura{}, dominio.ErrRubroNoHabilitado
				}
				d.confirmadas = append(d.confirmadas, confirmacionRubro{CuentaID: c.CuentaID, CUIT: c.CUIT})
				break // un comprobante confirmado una vez, aunque falten varios rubros
			}
		}
	}
	// 3. Tope congelado: el de la venta si ya está, si no el vigente (dec. 12).
	tope := int64(0)
	if guardado.Tope != nil {
		tope = *guardado.Tope
	} else {
		if s.topeReceptor != nil {
			tope = int64(s.topeReceptor())
		}
		d.tope = &tope
	}
	exige := false
	for _, c := range a.Comprobantes {
		exige = exige || s.exigeIdentificacion(c.Monto, tope)
	}
	// 4. Receptor efectivo (dec. 11; ADR 0137): en EnCurso el que llega pisa, se valida y se guarda siempre, también bajo
	// el tope (el cliente pidió la factura a su nombre); sin nuevo, el guardado se conserva: al reabrir, la pantalla lo
	// muestra como «Cliente identificado» y no lo vuelve a mandar. En EsperandoPago NULL→valor, el mismo se reutiliza y
	// uno distinto se rechaza: uno solo por venta.
	var efectivo, nuevoAValidar *ReceptorPedido
	switch {
	case v.Estado == dominio.VentaEsperandoPago && guardado.Receptor != nil:
		if a.Receptor != nil && *a.Receptor != *guardado.Receptor {
			return decisionApertura{}, dominio.ErrReceptorFijado
		}
		efectivo = guardado.Receptor // el fijado no se revalida (dec. 19)
	case a.Receptor != nil:
		efectivo, nuevoAValidar = a.Receptor, a.Receptor
	default:
		efectivo = guardado.Receptor
	}
	if nuevoAValidar != nil {
		var condiciones []int
		if s.cuitsFact != nil {
			if condiciones, err = s.cuitsFact.CondicionesIVA(ctx, q); err != nil {
				return decisionApertura{}, err
			}
		}
		if err := validarReceptor(*nuevoAValidar, condiciones); err != nil {
			return decisionApertura{}, err
		}
	}
	if exige && efectivo == nil {
		return decisionApertura{}, dominio.ErrFaltaReceptor
	}
	if !mismoReceptor(efectivo, guardado.Receptor) {
		d.receptor, d.escribirRecep = efectivo, true
	}
	return d, nil
}

// validarYGuardarApertura valida y deja receptor y tope en la venta, dentro de la transacción que abre el cobro.
func (s *Servicio) validarYGuardarApertura(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, a aperturaFiscal) error {
	d, err := s.evaluarApertura(ctx, tx, v, a)
	if err != nil {
		return err
	}
	if d.tope != nil || d.escribirRecep {
		if err := s.repo.GuardarReceptorVenta(ctx, tx, v.ID, d.escribirRecep, d.receptor, d.tope); err != nil {
			return err
		}
	}
	return s.auditarRubrosConfirmados(ctx, tx, v, d.confirmadas)
}

// auditarRubrosConfirmados deja rastro (RN-21, sin PIN) de que el cajero cobró igual con un CUIT sin el rubro del ticket.
func (s *Servicio) auditarRubrosConfirmados(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, cs []confirmacionRubro) error {
	if len(cs) == 0 || s.aud == nil {
		return nil
	}
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return err
	}
	det := detalleRubroConfirmado{VentaID: v.ID, Cuentas: []int64{}}
	for _, c := range cs {
		if c.CuentaID != 0 {
			det.Cuentas = append(det.Cuentas, c.CuentaID)
		} else {
			det.CuitsC = append(det.CuitsC, c.CUIT)
		}
	}
	entID := v.ID
	_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: operador.ID(ctx, v.UsuarioID), DispositivoID: disp.ID, Accion: AccionRubroConfirmado,
		Entidad: entidadVenta, EntidadID: &entID, Detalle: det})
	return err
}

func mismoReceptor(a, b *ReceptorPedido) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// rubrosDelTicket son los rubros distintos de los ítems activos; los ítems sin rubro no cuentan (dec. 3).
func rubrosDelTicket(v *dominio.Venta) []int64 {
	var out []int64
	for _, it := range v.Items {
		if it.CantidadMilesimas <= 0 || it.RubroID == nil || *it.RubroID <= 0 || slices.Contains(out, *it.RubroID) {
			continue
		}
		out = append(out, *it.RubroID)
	}
	return out
}

var condicionesRespaldo = []int{1, 4, 5, 6}

// validarReceptor valida documento (DNI 7–8 dígitos; CUIT/CUIL 11 con DV, sin guiones) y condición IVA (dec. 7).
// Mismas reglas que fiscal/dominio.ValidarReceptor: pos no importa fiscal. Sin caché rige el respaldo.
func validarReceptor(r ReceptorPedido, condiciones []int) error {
	malDoc := dominio.DatosInvalidos("Revisá el documento del cliente.")
	switch r.DocTipo {
	case 96:
		if n := len(r.DocNro); n < 7 || n > 8 || !soloDigitos(r.DocNro) {
			return malDoc
		}
	case 80, 86:
		if len(r.DocNro) != 11 {
			return malDoc
		}
		if _, err := cuit.Normalizar(r.DocNro); err != nil {
			return malDoc
		}
	default:
		return malDoc
	}
	if len(condiciones) == 0 {
		condiciones = condicionesRespaldo
	}
	if !slices.Contains(condiciones, r.CondicionIVA) {
		return dominio.DatosInvalidos("Esa condición frente al IVA no es válida.")
	}
	if (r.CondicionIVA == 1 || r.CondicionIVA == 4 || r.CondicionIVA == 6) && r.DocTipo != 80 {
		return dominio.DatosInvalidos("Con esa condición hace falta el CUIT.")
	}
	return nil
}

func soloDigitos(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// aperturaIntegrada valida la apertura de un tramo integrado (QR, Point, transferencia) con el CUIT de su cuenta.
func (s *Servicio) aperturaIntegrada(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, cuentaID int64,
	monto dinero.Centavos, receptor *ReceptorPedido, confirmoRubro bool) error {
	if s.clavePolitica == "" || s.pagos == nil {
		return nil
	}
	cuenta, ok, err := s.pagos.ObtenerCuenta(ctx, tx, cuentaID)
	if err != nil {
		return err
	}
	if !ok {
		return dominio.DatosInvalidos("Esa cuenta de cobro no existe.")
	}
	a := aperturaFiscal{Comprobantes: []comprobanteApertura{{CUIT: cuenta.CUIT, Monto: monto, CuentaID: cuentaID}}, Receptor: receptor}
	if confirmoRubro {
		a.ConfirmadasCuentas = []int64{cuentaID}
	}
	return s.validarYGuardarApertura(ctx, tx, v, a)
}

// aperturaDeCierre arma lo que genera el cierre de CobrarTicket: un comprobante por tramo digital (con el recargo de
// la tarjeta, RN-04) y, con C, uno por el efectivo neto de vuelto más el fiado (dec. 5). Una cuenta que no está en el
// mapa o un recargo inválido cortan con error: nunca se saltea la validación (P3).
func (s *Servicio) aperturaDeCierre(res dominio.ResumenCobro, cuentas map[int64]dominio.CuentaCobro, cuitC string, p CobrarPedido) (aperturaFiscal, error) {
	a := aperturaFiscal{Receptor: p.Receptor, ConfirmadasCuentas: p.RubrosConfirmados, ConfirmadosC: p.RubrosConfirmadosC}
	for _, tr := range res.Tramos {
		if tr.CuentaCobroID == nil || (tr.Medio != dominio.MedioTransferencia && tr.Medio != dominio.MedioQR && tr.Medio != dominio.MedioTarjeta) {
			continue
		}
		cuenta, ok := cuentas[*tr.CuentaCobroID]
		if !ok {
			return aperturaFiscal{}, dominio.DatosInvalidos("Esa cuenta de cobro no existe.")
		}
		monto := tr.MontoCentavos
		if tr.Medio == dominio.MedioTarjeta {
			rec, err := dominio.CalcularRecargoCuotas(tr.MontoCentavos, tr.RecargoPB)
			if err != nil {
				return aperturaFiscal{}, err
			}
			monto += rec
		}
		a.Comprobantes = append(a.Comprobantes, comprobanteApertura{CUIT: cuenta.CUIT, Monto: monto, CuentaID: *tr.CuentaCobroID})
	}
	if cuitC != "" {
		a.Comprobantes = append(a.Comprobantes, comprobanteApertura{CUIT: cuitC, Monto: res.EfectivoCentavos + res.FiadoCentavos})
	}
	return a, nil
}

// topeCongelado devuelve el tope guardado en la venta para el evento (nil = nunca se congeló: evento sin el campo).
func (s *Servicio) topeCongelado(ctx context.Context, q db.Ejecutor, ventaID int64) (*int64, error) {
	g, err := s.repo.LeerReceptorVenta(ctx, q, ventaID)
	if err != nil {
		return nil, err
	}
	return g.Tope, nil
}
