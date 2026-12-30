package http

import (
	"net/http"
	"strconv"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// Movimientos y cierres de caja (plan T-PC1-18, "API"). El Cierre X nunca
// devuelve el esperado ni la diferencia: aparecen recién al declarar (F2, Z).

var (
	errCuerpoMovimiento = dominio.DatosInvalidos("Revisá los datos del movimiento.")
	errCuerpoCierre     = dominio.DatosInvalidos("Revisá los datos del cierre.")
)

type movimientoEntrada struct {
	Tipo          string  `json:"tipo"`
	MontoCentavos *int64  `json:"monto_centavos"`
	Concepto      *string `json:"concepto"`
	ProveedorID   *int64  `json:"proveedor_id"`
	// Clave por envío, obligatoria: repetirla devuelve el primer movimiento con 200 (ADR 0019).
	ClaveSolicitud *string `json:"clave_solicitud"`
}

type movimientoSalida struct {
	ID              int64   `json:"id"`
	Tipo            string  `json:"tipo"`
	MontoCentavos   int64   `json:"monto_centavos"`
	Concepto        *string `json:"concepto"`
	ProveedorID     *int64  `json:"proveedor_id"`
	ProveedorNombre *string `json:"proveedor_nombre"`
	FechaHora       string  `json:"fecha_hora"`
}

func salidaMovimiento(m dominio.DetalleMovimiento) movimientoSalida {
	return movimientoSalida{
		ID: m.ID, Tipo: string(m.Tipo), MontoCentavos: int64(m.MontoCentavos), Concepto: m.Concepto,
		ProveedorID: m.ProveedorID, ProveedorNombre: m.ProveedorNombre, FechaHora: db.Fecha(m.FechaHora),
	}
}

type medioSalida struct {
	Medio         string `json:"medio"`
	MontoCentavos int64  `json:"monto_centavos"`
}

type ventasDetalleSalida struct {
	Medio          string   `json:"medio"`
	CuentaCobroID  *int64   `json:"cuenta_cobro_id"`
	CuentaNombre   *string  `json:"cuenta_nombre"`
	CantidadVentas int      `json:"cantidad_ventas"`
	MontoCentavos  int64    `json:"monto_centavos"`
	Lotes          []string `json:"lotes"`
}

type ventasCuentaSalida struct {
	CuentaCobroID int64  `json:"cuenta_cobro_id"`
	CuentaNombre  string `json:"cuenta_nombre"`
	MontoCentavos int64  `json:"monto_centavos"`
}

type loteTarjetaSalida struct {
	CuentaCobroID    int64  `json:"cuenta_cobro_id"`
	CuentaNombre     string `json:"cuenta_nombre"`
	Lote             string `json:"lote"`
	CantidadPagos    int    `json:"cantidad_pagos"`
	EsperadoCentavos int64  `json:"esperado_centavos"`
}

// anuladosSalida son los cobros de cuenta anulados en el turno, por medio y cuenta, con el monto en positivo (RN-22).
type anuladosSalida struct {
	Medio         string  `json:"medio"`
	CuentaCobroID *int64  `json:"cuenta_cobro_id"`
	CuentaNombre  *string `json:"cuenta_nombre"`
	Cantidad      int     `json:"cantidad"`
	MontoCentavos int64   `json:"monto_centavos"`
}

// digitalesSalida son las deudas cobradas en el turno sin efectivo, por medio y cuenta (RF-20).
type digitalesSalida struct {
	Medio         string  `json:"medio"`
	CuentaCobroID *int64  `json:"cuenta_cobro_id"`
	CuentaNombre  *string `json:"cuenta_nombre"`
	MontoCentavos int64   `json:"monto_centavos"`
}

// resumenSalida es el resumen del turno, sin esperado ni diferencia.
type resumenSalida struct {
	TurnoID                      int64                 `json:"turno_id"`
	Apertura                     string                `json:"apertura"`
	Hasta                        string                `json:"hasta"`
	Operador                     string                `json:"operador"`
	CantidadVentas               int                   `json:"cantidad_ventas"`
	FondoFijoCentavos            int64                 `json:"fondo_fijo_centavos"`
	VentasPorMedio               []medioSalida         `json:"ventas_por_medio"`
	VentasPorCuenta              []ventasCuentaSalida  `json:"ventas_por_cuenta"`
	VentasDetalle                []ventasDetalleSalida `json:"ventas_detalle"`
	LotesTarjeta                 []loteTarjetaSalida   `json:"lotes_tarjeta"`
	CobrosCCEfectivoCentavos     int64                 `json:"cobros_cc_efectivo_centavos"`
	CobrosCCAnuladosCentavos     int64                 `json:"cobros_cc_anulados_efectivo_centavos"` // en positivo: resta
	CobrosAnulados               []anuladosSalida      `json:"cobros_cc_anulados"`
	CobrosDigitales              []digitalesSalida     `json:"cobros_cc_digitales"`
	IngresosCentavos             int64                 `json:"ingresos_centavos"`
	RetirosCentavos              int64                 `json:"retiros_centavos"`
	PagosProveedorCentavos       int64                 `json:"pagos_proveedor_centavos"`
	GastosCentavos               int64                 `json:"gastos_centavos"`
	DevolucionesEfectivoCentavos int64                 `json:"devoluciones_efectivo_centavos"`
	Movimientos                  []movimientoSalida    `json:"movimientos"`
	SinSistema                   *sinSistemaSalida     `json:"sin_sistema"` // null: ninguna
}

// sinSistemaSalida es el renglón aparte de las ventas sin sistema (RN-28.1 y 28.9); ya están sumadas en lo demás.
type sinSistemaSalida struct {
	Cantidad                  int           `json:"cantidad"`
	MontoCentavos             int64         `json:"monto_centavos"`
	PorMedio                  []medioSalida `json:"por_medio"`
	EfectivoYaContadoCentavos int64         `json:"efectivo_ya_contado_centavos"`
}

func salidaResumen(r dominio.ResumenTurno) resumenSalida {
	c := r.Componentes
	out := resumenSalida{
		TurnoID: r.TurnoID, Apertura: db.Fecha(r.Apertura), Hasta: db.Fecha(r.Hasta), Operador: r.Operador,
		CantidadVentas: r.CantidadVentas, FondoFijoCentavos: int64(c.FondoFijoCentavos),
		VentasPorMedio:               make([]medioSalida, 0, len(r.VentasPorMedio)),
		VentasPorCuenta:              make([]ventasCuentaSalida, 0, len(r.VentasPorCuenta)),
		LotesTarjeta:                 make([]loteTarjetaSalida, 0, len(r.LotesTarjeta)),
		VentasDetalle:                make([]ventasDetalleSalida, 0, len(r.VentasDetalle)),
		CobrosCCEfectivoCentavos:     int64(c.CobrosCCEfectivoCentavos),
		CobrosCCAnuladosCentavos:     int64(c.CobrosCCAnuladosCentavos),
		CobrosAnulados:               make([]anuladosSalida, 0, len(r.CobrosAnulados)),
		CobrosDigitales:              make([]digitalesSalida, 0, len(r.CobrosDigitales)),
		IngresosCentavos:             int64(c.IngresosCentavos),
		RetirosCentavos:              int64(c.RetirosCentavos),
		PagosProveedorCentavos:       int64(c.PagosProveedorCentavos),
		GastosCentavos:               int64(c.GastosCentavos),
		DevolucionesEfectivoCentavos: int64(c.DevolucionesEfectivoCentavos),
		Movimientos:                  make([]movimientoSalida, 0, len(r.Movimientos)),
	}
	for _, v := range r.VentasPorMedio {
		out.VentasPorMedio = append(out.VentasPorMedio, medioSalida{Medio: v.Medio, MontoCentavos: int64(v.MontoCentavos)})
	}
	for _, v := range r.VentasDetalle {
		f := ventasDetalleSalida{Medio: v.Medio, CuentaCobroID: v.CuentaCobroID, CantidadVentas: v.CantidadVentas,
			MontoCentavos: int64(v.MontoCentavos), Lotes: v.Lotes}
		if v.CuentaCobroID != nil {
			f.CuentaNombre = &v.CuentaNombre
		}
		out.VentasDetalle = append(out.VentasDetalle, f)
	}
	for _, vc := range r.VentasPorCuenta {
		out.VentasPorCuenta = append(out.VentasPorCuenta, ventasCuentaSalida{
			CuentaCobroID: vc.CuentaCobroID, CuentaNombre: vc.CuentaNombre, MontoCentavos: int64(vc.MontoCentavos),
		})
	}
	for _, l := range r.LotesTarjeta {
		out.LotesTarjeta = append(out.LotesTarjeta, loteTarjetaSalida{
			CuentaCobroID: l.CuentaCobroID, CuentaNombre: l.CuentaNombre, Lote: l.Lote,
			CantidadPagos: l.CantidadPagos, EsperadoCentavos: int64(l.EsperadoCentavos),
		})
	}
	for _, a := range r.CobrosAnulados {
		f := anuladosSalida{Medio: a.Medio, CuentaCobroID: a.CuentaCobroID, Cantidad: a.Cantidad, MontoCentavos: int64(a.MontoCentavos)}
		if a.CuentaCobroID != nil {
			f.CuentaNombre = &a.CuentaNombre
		}
		out.CobrosAnulados = append(out.CobrosAnulados, f)
	}
	for _, c := range r.CobrosDigitales {
		f := digitalesSalida{Medio: c.Medio, CuentaCobroID: c.CuentaCobroID, MontoCentavos: int64(c.MontoCentavos)}
		if c.CuentaCobroID != nil {
			f.CuentaNombre = &c.CuentaNombre
		}
		out.CobrosDigitales = append(out.CobrosDigitales, f)
	}
	for _, m := range r.Movimientos {
		out.Movimientos = append(out.Movimientos, salidaMovimiento(m))
	}
	if ss := r.SinSistema; ss.Cantidad > 0 {
		f := &sinSistemaSalida{Cantidad: ss.Cantidad, MontoCentavos: int64(ss.MontoCentavos), PorMedio: []medioSalida{}, EfectivoYaContadoCentavos: int64(ss.EfectivoYaContado)}
		for _, v := range ss.PorMedio {
			f.PorMedio = append(f.PorMedio, medioSalida{Medio: v.Medio, MontoCentavos: int64(v.MontoCentavos)})
		}
		out.SinSistema = f
	}
	return out
}

func (m *manejador) registrarMovimiento(w http.ResponseWriter, r *http.Request) {
	var e movimientoEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, errCuerpoMovimiento)
		return
	}
	if e.ClaveSolicitud == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Falta la clave de la solicitud."))
		return
	}
	var monto dinero.Centavos
	if e.MontoCentavos != nil {
		monto = dinero.Centavos(*e.MontoCentavos)
	}
	mov, err := m.svc.RegistrarMovimiento(r.Context(), dominio.PedidoMovimiento{
		Tipo: dominio.TipoMovimiento(e.Tipo), MontoCentavos: monto, Concepto: e.Concepto, ProveedorID: e.ProveedorID,
		ClaveSolicitud: e.ClaveSolicitud,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	estado := http.StatusCreated
	if mov.Repetido {
		estado = http.StatusOK
	}
	servidor.ResponderJSON(w, estado, salidaMovimiento(mov))
}

type cierreXEntrada struct {
	Imprimir bool       `json:"imprimir"`
	Hasta    *time.Time `json:"hasta"`
}

type cierreXSalida struct {
	TurnoID int64         `json:"turno_id"`
	Hasta   string        `json:"hasta"`
	Resumen resumenSalida `json:"resumen"`
}

func (m *manejador) cierreX(w http.ResponseWriter, r *http.Request) {
	var e cierreXEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, errCuerpoCierre)
		return
	}
	res, err := m.svc.CierreX(r.Context(), e.Imprimir, e.Hasta)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, cierreXSalida{TurnoID: res.TurnoID, Hasta: db.Fecha(res.Hasta), Resumen: salidaResumen(res)})
}

type previaEntrada struct {
	ContadoEfectivoCentavos *int64                  `json:"contado_efectivo_centavos"`
	Detalle                 []dominio.RenglonConteo `json:"detalle"`
	Anotar                  bool                    `json:"anotar"` // «Declarar»: deja registrado lo contado
}

type previaSalida struct {
	Resumen                  resumenSalida `json:"resumen"`
	EsperadoEfectivoCentavos int64         `json:"esperado_efectivo_centavos"`
	ContadoEfectivoCentavos  int64         `json:"contado_efectivo_centavos"`
	DiferenciaCentavos       int64         `json:"diferencia_centavos"`
	TicketsEnEspera          int           `json:"tickets_en_espera"`
	// Cobros de cuenta que esperan una transferencia, sin confirmar.
	EsperasCuenta []esperaCuentaSalida `json:"esperas_cuenta"`
	Avisos        []avisoSalida        `json:"avisos"`
}

// ticketsCelular es lo que la pantalla relee mientras un celular traba el cierre: no escribe ni audita.
func (m *manejador) ticketsCelular(w http.ResponseWriter, r *http.Request) {
	tickets, err := m.svc.TicketsCelular(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"tickets": salidaTickets(tickets)})
}

func (m *manejador) previaZ(w http.ResponseWriter, r *http.Request) {
	var e previaEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.ContadoEfectivoCentavos == nil {
		m.responderFallo(w, r, dominio.ErrContadoInvalido)
		return
	}
	if err := dominio.ValidarConteo(e.Detalle, dinero.Centavos(*e.ContadoEfectivoCentavos)); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	contado := dinero.Centavos(*e.ContadoEfectivoCentavos)
	var p dominio.PreviaCierre
	var err error
	if e.Anotar {
		p, err = m.svc.DeclararArqueo(r.Context(), contado, e.Detalle)
	} else {
		p, err = m.svc.PreviaZ(r.Context(), contado)
	}
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, previaSalida{
		Resumen: salidaResumen(p.Resumen), EsperadoEfectivoCentavos: int64(p.EsperadoCentavos),
		ContadoEfectivoCentavos: int64(p.ContadoCentavos), DiferenciaCentavos: int64(p.DiferenciaCentavos),
		TicketsEnEspera: p.TicketsEnEspera, EsperasCuenta: salidaEsperasCuenta(p.EsperasCuenta), Avisos: salidaAvisos(p.Avisos),
	})
}

type declaracionLoteEntrada struct {
	CuentaCobroID     int64  `json:"cuenta_cobro_id"`
	Lote              string `json:"lote"`
	DeclaradoCentavos *int64 `json:"declarado_centavos"`
	Conciliado        bool   `json:"conciliado"`
}

type conciliacionLoteSalida struct {
	CuentaCobroID      int64  `json:"cuenta_cobro_id"`
	CuentaNombre       string `json:"cuenta_nombre"`
	Lote               string `json:"lote"`
	CantidadPagos      int    `json:"cantidad_pagos"`
	EsperadoCentavos   int64  `json:"esperado_centavos"`
	DeclaradoCentavos  *int64 `json:"declarado_centavos"`
	DiferenciaCentavos *int64 `json:"diferencia_centavos"`
	Conciliado         bool   `json:"conciliado"`
}

type cierreZEntrada struct {
	ContadoEfectivoCentavos *int64                   `json:"contado_efectivo_centavos"`
	EsperadoVistoCentavos   *int64                   `json:"esperado_visto_centavos"`
	ConciliacionesLote      []declaracionLoteEntrada `json:"conciliaciones_lote"`
	Detalle                 []dominio.RenglonConteo  `json:"detalle"` // billete por billete, opcional
	// FraseBackup se acepta y se ignora (H12 de PC-6, RNF-04): la frase solo se carga con PIN en /api/backups/frase.
	FraseBackup string `json:"frase_backup"`
	Nota        string `json:"nota"`
	// CobrosVistos: los ids de «se_facturan» de la vista previa. Sin el campo se factura todo lo limpio.
	CobrosVistos []int64 `json:"cobros_vistos"`
}

type cierreZSalida struct {
	TurnoID                  int64                    `json:"turno_id"`
	Resumen                  resumenSalida            `json:"resumen"`
	EsperadoEfectivoCentavos int64                    `json:"esperado_efectivo_centavos"`
	ContadoEfectivoCentavos  int64                    `json:"contado_efectivo_centavos"`
	DiferenciaCentavos       int64                    `json:"diferencia_centavos"`
	Cierre                   string                   `json:"cierre"`
	TicketsEnEspera          int                      `json:"tickets_en_espera"`
	TicketsCancelados        int                      `json:"tickets_cancelados"`
	FacturasCobros           facturasCobrosSalida     `json:"facturas_de_cobros"`
	Nota                     string                   `json:"nota"`
	LotesPendientes          int                      `json:"lotes_pendientes"`
	LotesConDiferencia       int                      `json:"lotes_con_diferencia"`
	ConciliacionesLote       []conciliacionLoteSalida `json:"conciliaciones_lote"`
	Avisos                   []avisoSalida            `json:"avisos"`
	Backup                   backupZSalida            `json:"backup"`
	Detalle                  []dominio.RenglonConteo  `json:"detalle"`
}

// facturasCobrosSalida son las facturas de cobros recibidos que pidió este Z (ADR 0114); las emite el worker.
type facturasCobrosSalida struct {
	Pedidas       int   `json:"pedidas"`
	MontoCentavos int64 `json:"monto_centavos"`
	ARevisar      int   `json:"a_revisar"`
}

// backupZSalida es el backup de este Z (T-PC6-14); estado y texto, como en el resumen diario.
type backupZSalida struct {
	Estado        string `json:"estado"`
	Texto         string `json:"texto"`
	FraseIgnorada bool   `json:"frase_ignorada"`
}

func (m *manejador) cierreZ(w http.ResponseWriter, r *http.Request) {
	var e cierreZEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.ContadoEfectivoCentavos == nil || e.EsperadoVistoCentavos == nil {
		m.responderFallo(w, r, errCuerpoCierre)
		return
	}
	decls := make([]dominio.DeclaracionLote, 0, len(e.ConciliacionesLote))
	for _, d := range e.ConciliacionesLote {
		var dec *dinero.Centavos
		if d.DeclaradoCentavos != nil {
			v := dinero.Centavos(*d.DeclaradoCentavos)
			dec = &v
		}
		decls = append(decls, dominio.DeclaracionLote{
			CuentaCobroID:     d.CuentaCobroID,
			Lote:              d.Lote,
			DeclaradoCentavos: dec,
			Conciliado:        d.Conciliado,
		})
	}
	z, err := m.svc.CerrarZViendo(r.Context(), dinero.Centavos(*e.ContadoEfectivoCentavos), dinero.Centavos(*e.EsperadoVistoCentavos),
		decls, e.Detalle, e.Nota, "", e.CobrosVistos)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	conc := make([]conciliacionLoteSalida, 0, len(z.ConciliacionesLote))
	for _, l := range z.ConciliacionesLote {
		var dec, dif *int64
		if l.DeclaradoCentavos != nil {
			v := int64(*l.DeclaradoCentavos)
			dec = &v
		}
		if l.DiferenciaCentavos != nil {
			v := int64(*l.DiferenciaCentavos)
			dif = &v
		}
		conc = append(conc, conciliacionLoteSalida{
			CuentaCobroID:      l.CuentaCobroID,
			CuentaNombre:       l.CuentaNombre,
			Lote:               l.Lote,
			CantidadPagos:      l.CantidadPagos,
			EsperadoCentavos:   int64(l.EsperadoCentavos),
			DeclaradoCentavos:  dec,
			DiferenciaCentavos: dif,
			Conciliado:         l.Conciliado,
		})
	}
	servidor.ResponderJSON(w, http.StatusOK, cierreZSalida{
		TurnoID: z.Resumen.TurnoID, Resumen: salidaResumen(z.Resumen),
		EsperadoEfectivoCentavos: int64(z.EsperadoCentavos), ContadoEfectivoCentavos: int64(z.ContadoCentavos),
		DiferenciaCentavos: int64(z.DiferenciaCentavos), Cierre: db.Fecha(z.Cierre), TicketsEnEspera: z.TicketsEnEspera,
		TicketsCancelados: z.TicketsCancelados, Nota: z.Nota,
		FacturasCobros:  facturasCobrosSalida{Pedidas: z.FacturasCobros, MontoCentavos: int64(z.MontoFacturasCobros), ARevisar: z.CobrosARevisar},
		LotesPendientes: z.LotesPendientes, LotesConDiferencia: z.LotesConDiferencia, ConciliacionesLote: conc,
		Avisos: salidaAvisos(z.Avisos), Detalle: conteoSalida(e.Detalle),
		Backup: backupZSalida{Estado: z.Backup.Estado, Texto: z.Backup.Texto, FraseIgnorada: z.FraseIgnorada},
	})
}

type cierreSalida struct {
	TurnoID            int64  `json:"turno_id"`
	Apertura           string `json:"apertura"`
	Cierre             string `json:"cierre"`
	DiferenciaCentavos int64  `json:"diferencia_centavos"`
	AbiertoPor         string `json:"abierto_por"`
	CerradoPor         string `json:"cerrado_por"`
	// ContadoEfectivoCentavos es lo que quedó en el cajón al cerrar.
	ContadoEfectivoCentavos int64  `json:"contado_efectivo_centavos"`
	VendidoCentavos         int64  `json:"vendido_centavos"`
	CantidadVentas          int    `json:"cantidad_ventas"`
	Nota                    string `json:"nota"`
	// Detalle es el conteo billete por billete; null si no se cargó.
	Detalle []dominio.RenglonConteo `json:"detalle"`
}

// conteoSalida deja en null tanto el conteo ausente como el vacío.
func conteoSalida(c []dominio.RenglonConteo) []dominio.RenglonConteo {
	if len(c) == 0 {
		return nil
	}
	return c
}

func (m *manejador) listarCierres(w http.ResponseWriter, r *http.Request) {
	limite := 0
	if raw := r.URL.Query().Get("limite"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			m.responderFallo(w, r, dominio.DatosInvalidos("El límite tiene que ser un número mayor que cero."))
			return
		}
		limite = n
	}
	l, err := m.svc.ListarCierres(r.Context(), limite)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]cierreSalida, 0, len(l))
	for _, c := range l {
		out = append(out, cierreSalida{TurnoID: c.TurnoID, Apertura: db.Fecha(c.Apertura), Cierre: db.Fecha(c.Cierre),
			DiferenciaCentavos: int64(c.DiferenciaCentavos), AbiertoPor: c.Operador, CerradoPor: c.CerradoPor,
			ContadoEfectivoCentavos: int64(c.ContadoCentavos), VendidoCentavos: int64(c.VendidoCentavos), CantidadVentas: c.CantidadVentas, Nota: c.Nota, Detalle: c.Conteo})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// ultimoCierreSalida: la diferencia va en null cuando el Cajero mira el cierre de otro (RN-21).
type ultimoCierreSalida struct {
	Cierre                  string `json:"cierre"`
	CerradoPor              string `json:"cerrado_por"`
	ContadoEfectivoCentavos int64  `json:"contado_efectivo_centavos"`
	DiferenciaCentavos      *int64 `json:"diferencia_centavos"`
}

// ultimoCierre es GET /api/caja/ultimo-cierre: {"ultimo": null} si todavía no hubo ninguno.
func (m *manejador) ultimoCierre(w http.ResponseWriter, r *http.Request) {
	c, err := m.svc.UltimoCierre(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	var out *ultimoCierreSalida
	if c != nil {
		out = &ultimoCierreSalida{Cierre: db.Fecha(c.Cierre), CerradoPor: c.CerradoPor, ContadoEfectivoCentavos: int64(c.ContadoCentavos)}
		if c.VeDiferencia {
			d := int64(c.DiferenciaCentavos)
			out.DiferenciaCentavos = &d
		}
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]*ultimoCierreSalida{"ultimo": out})
}

func (m *manejador) reimprimirCierre(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.ErrCierreNoExiste)
		return
	}
	if err := m.svc.ReimprimirCierre(r.Context(), id); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}
