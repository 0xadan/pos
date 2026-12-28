package servicio

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"slices"
	"strconv"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/csvseguro"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
)

// Conciliación del mes para el contador y exportación mensual por CUIT (T-PC5-08, RF-48, RF-89, CP-68, CP-69).
// Solo lee la base local: nunca consulta a Mercado Pago ni a ARCA y nunca factura, marca ni anula (ADR 0056).

// RepoConciliacion lee, sin escribir, lo que cruza la conciliación.
type RepoConciliacion interface {
	DatosConciliacion(ctx context.Context, q db.Ejecutor, mes dominio.Mes) (dominio.EntradaConciliacion, error)
}

// FuenteTope da el avance del tope anual de cada CUIT (RN-02, RF-11).
type FuenteTope interface {
	ResumenTopesAl(ctx context.Context, al time.Time) (ResumenTope, error)
}

// Conciliador arma la conciliación y el paquete del mes.
type Conciliador struct {
	base  *db.Base
	repo  RepoConciliacion
	topes FuenteTope
	reloj reloj.Reloj
}

// NuevoConciliador arma el servicio; topes es normalmente el *Servicio fiscal.
func NuevoConciliador(b *db.Base, repo RepoConciliacion, topes FuenteTope, r reloj.Reloj) *Conciliador {
	return &Conciliador{base: b, repo: repo, topes: topes, reloj: r}
}

// CuitConciliado son los totales de un CUIT con su avance del tope anual.
type CuitConciliado struct {
	dominio.TotalesCuit
	RazonSocial string
	Tope        *CuitTope // nil si el CUIT no figura entre los activos
}

// Conciliacion es lo que ve la pantalla: el cruce del mes, filtrado por CUIT si se pidió.
type Conciliacion struct {
	Mes   dominio.Mes
	CUIT  string
	Cuits []CuitConciliado
	dominio.Resultado
	// Aclaracion repite qué mide el tope (no son los ingresos brutos que usa ARCA).
	Aclaracion string
}

type cargado struct {
	entrada dominio.EntradaConciliacion
	res     Conciliacion
}

func (c *Conciliador) cargar(ctx context.Context, mesTexto, cuit string) (cargado, error) {
	mes, err := dominio.ParsearMes(mesTexto)
	if err != nil {
		return cargado{}, err
	}
	var e dominio.EntradaConciliacion
	if err := c.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		e, err = c.repo.DatosConciliacion(ctx, q, mes)
		return err
	}); err != nil {
		return cargado{}, err
	}
	e.Ahora = c.reloj.Ahora()
	r := dominio.Conciliar(e)
	// El tope es el del mes consultado: en un mes cerrado, la ventana de 12 meses que termina en su último día.
	al := e.Ahora
	if fin := mes.Fin(); fin.Before(al) {
		al = fin
	}
	tope, err := c.topes.ResumenTopesAl(ctx, al)
	if err != nil {
		return cargado{}, err
	}
	out := Conciliacion{Mes: mes, CUIT: cuit, Resultado: r, Aclaracion: AclaracionTope}
	porCuit := map[string]CuitConciliado{}
	for _, t := range r.Totales {
		porCuit[t.CUIT] = CuitConciliado{TotalesCuit: t}
	}
	for i := range tope.Cuits {
		t := tope.Cuits[i]
		x := porCuit[t.CUIT]
		x.CUIT, x.RazonSocial, x.Tope = t.CUIT, t.RazonSocial, &tope.Cuits[i]
		porCuit[t.CUIT] = x
	}
	for _, x := range porCuit {
		if cuit == "" || x.CUIT == cuit {
			out.Cuits = append(out.Cuits, x)
		}
	}
	slices.SortFunc(out.Cuits, func(a, b CuitConciliado) int { return compararTexto(a.CUIT, b.CUIT) })
	if cuit != "" {
		out.Resultado = filtrarPorCuit(out.Resultado, cuit)
	}
	out.Medios = dominio.SumarMedios(out.Medios)
	return cargado{entrada: e, res: out}, nil
}

func compararTexto(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func filtrarPorCuit(r dominio.Resultado, cuit string) dominio.Resultado {
	r.Medios = slices.DeleteFunc(slices.Clone(r.Medios), func(t dominio.TotalMedio) bool { return t.CUIT != cuit })
	r.Totales = slices.DeleteFunc(slices.Clone(r.Totales), func(t dominio.TotalesCuit) bool { return t.CUIT != cuit })
	r.Inconsistencias = slices.DeleteFunc(slices.Clone(r.Inconsistencias), func(i dominio.Inconsistencia) bool { return i.CUIT != cuit })
	r.OtroMes = slices.DeleteFunc(slices.Clone(r.OtroMes), func(o dominio.FacturadoOtroMes) bool { return o.CUIT != cuit })
	r.NotasCredito = slices.DeleteFunc(slices.Clone(r.NotasCredito), func(c dominio.ComprobanteConc) bool { return c.CUIT != cuit })
	r.Devoluciones = slices.DeleteFunc(slices.Clone(r.Devoluciones), func(d dominio.DevolucionConc) bool { return !slices.Contains(d.CUITs(), cuit) })
	r.CobrosAnulados = slices.DeleteFunc(slices.Clone(r.CobrosAnulados), func(c dominio.CobroAnuladoConc) bool { return c.CUIT != cuit })
	r.Consultas = slices.DeleteFunc(slices.Clone(r.Consultas), func(c dominio.ConsultaCuenta) bool { return c.CUIT != cuit })
	return r
}

// Conciliar devuelve la conciliación del mes (RF-89) para un CUIT o, con cuit vacío, para todos.
func (c *Conciliador) Conciliar(ctx context.Context, mes, cuit string) (Conciliacion, error) {
	x, err := c.cargar(ctx, mes, cuit)
	return x.res, err
}

var cabeceraComprobantes = []string{"fecha", "tipo", "numero", "cae", "receptor_tipo_doc", "receptor_documento",
	"condicion_iva_receptor", "importe", "estado", "origen", "venta", "comprobante_asociado"}

func nombreDoc(t int) string {
	switch t {
	case 99:
		return "Consumidor Final"
	case 96:
		return "DNI"
	case 80:
		return "CUIT"
	case 86:
		return "CUIL"
	}
	return strconv.Itoa(t)
}

func origenDe(c dominio.ComprobanteConc) string {
	switch {
	case c.CobroRecibidoID != 0:
		return "Cobro recibido"
	case c.EsNC() && c.VentaID != 0:
		return "Devolución de venta"
	case c.VentaID != 0 && c.PagoID == 0:
		return "Factura a pedido (efectivo o fiado)"
	case c.VentaID != 0:
		return "Venta con " + c.Medio
	case c.PagoID != 0:
		return "Cobro de cuenta corriente"
	}
	return ""
}

// filasComprobantes arma el CSV de RF-48: facturas y NC con CAE del mes de un CUIT; el importe de la NC va con signo
// negativo para que la suma de la columna sea el facturado del mes.
func filasComprobantes(cs []dominio.ComprobanteConc, cuit string) [][]string {
	filas := [][]string{cabeceraComprobantes}
	for _, c := range cs {
		if c.CUIT != cuit {
			continue
		}
		tipo, importe := "Factura C", c.Monto
		if c.EsNC() {
			tipo, importe = "Nota de Crédito C", -c.Monto
		}
		venta := ""
		if c.VentaID != 0 {
			venta = strconv.FormatInt(c.VentaID, 10)
		}
		filas = append(filas, []string{c.FechaCbte, tipo, c.Numero, c.CAE, nombreDoc(c.DocTipo), csvseguro.Celda(c.DocNro),
			strconv.Itoa(c.Condicion), dinero.FormatearCSV(importe), c.Estado, origenDe(c), venta, c.NumeroAsociado})
	}
	return filas
}

func escribirCSV(filas [][]string) ([]byte, error) {
	buf := bytes.NewBufferString("\ufeff") // Excel reconoce UTF-8 por la marca
	w := csv.NewWriter(buf)
	w.Comma = ';'
	w.UseCRLF = true
	if err := w.WriteAll(filas); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ComprobantesCSV es la exportación mensual de RF-48 para un CUIT.
func (c *Conciliador) ComprobantesCSV(ctx context.Context, mes, cuit string) ([]byte, error) {
	if cuit == "" {
		return nil, &dominio.Error{Codigo: dominio.CodigoDatosInvalidos, Mensaje: "Elegí un CUIT."}
	}
	x, err := c.cargar(ctx, mes, cuit)
	if err != nil {
		return nil, err
	}
	return escribirCSV(filasComprobantes(x.entrada.ConCAE, cuit))
}

var etiquetaInconsistencia = map[string]string{
	dominio.IncSinComprobante:    "Cobrado sin comprobante",
	dominio.IncPendienteVencido:  "Comprobante en trámite hace más de 24 horas",
	dominio.IncRechazado:         "Comprobante rechazado por ARCA",
	dominio.IncDescartado:        "Comprobante descartado por el Dueño",
	dominio.IncAnuladaSinRehacer: "Factura anulada y sin rehacer",
	dominio.IncCobroSinFactura:   "Cobro recibido sin factura",
	dominio.IncMontoDistinto:     "El monto del comprobante no coincide",
	dominio.IncDobleComprobante:  "El pago tiene más de un comprobante vigente",
	dominio.IncCuitDistinto:      "El comprobante es de otro CUIT que la cuenta del pago",
	dominio.IncDevolucionSinNC:   "Devolución de un pago facturado sin Nota de Crédito",
}

var etiquetaAccion = map[string]string{
	dominio.AccionFacturar:      "Facturar",
	dominio.AccionMarcarNoVenta: "Marcar «No es venta»",
	dominio.AccionRevisar:       "Revisar",
}

func filasResumen(c Conciliacion) [][]string {
	filas := [][]string{{"cuit", "razon_social", "facturas", "notas_de_credito", "facturado", "facturado_por_C", "cobrado_digital",
		"facturas_cantidad", "notas_de_credito_cantidad", "tope_anual", "facturado_12_meses"}}
	for _, x := range c.Cuits {
		tope, f12 := "", ""
		if x.Tope != nil {
			f12 = dinero.FormatearCSV(x.Tope.Facturado)
			if x.Tope.TopeAnualCentavos != nil {
				tope = dinero.FormatearCSV(*x.Tope.TopeAnualCentavos)
			}
		}
		filas = append(filas, []string{x.CUIT, csvseguro.Celda(x.RazonSocial), dinero.FormatearCSV(x.Facturas), dinero.FormatearCSV(x.NotasCredito),
			dinero.FormatearCSV(x.Facturado), dinero.FormatearCSV(x.FacturadoPorC), dinero.FormatearCSV(x.CobradoDigital),
			strconv.Itoa(x.CantFacturas), strconv.Itoa(x.CantNC), tope, f12})
	}
	return filas
}

func filasInconsistencias(c Conciliacion) [][]string {
	filas := [][]string{{"cuit", "fecha", "tipo", "detalle", "monto", "monto_comprobante", "accion_sugerida", "pago", "venta", "cobro_recibido", "devolucion"}}
	num := func(n int64) string {
		if n == 0 {
			return ""
		}
		return strconv.FormatInt(n, 10)
	}
	for _, i := range c.Inconsistencias {
		mc := ""
		if i.MontoComprobante != nil {
			mc = dinero.FormatearCSV(*i.MontoComprobante)
		}
		acciones := ""
		for k, a := range i.Acciones {
			if k > 0 {
				acciones += " o "
			}
			acciones += etiquetaAccion[a]
		}
		filas = append(filas, []string{i.CUIT, i.Fecha, etiquetaInconsistencia[i.Tipo], i.Detalle, dinero.FormatearCSV(i.Monto), mc, acciones,
			num(i.Ref.PagoID), num(i.Ref.VentaID), num(i.Ref.CobroRecibidoID), num(i.Ref.DevolucionID)})
	}
	return filas
}

// Paquete arma el paquete del mes (RF-89): un ZIP con el CSV de RF-48 de cada CUIT, el resumen y las inconsistencias abiertas.
// El contenido es determinista: mismos datos, mismos bytes. El envío al contador es manual.
func (c *Conciliador) Paquete(ctx context.Context, mes, cuit string) (nombre string, datos []byte, err error) {
	x, err := c.cargar(ctx, mes, cuit)
	if err != nil {
		return "", nil, err
	}
	buf := &bytes.Buffer{}
	z := zip.NewWriter(buf)
	fijo := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	agregar := func(n string, filas [][]string) error {
		b, err := escribirCSV(filas)
		if err != nil {
			return err
		}
		w, err := z.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Deflate, Modified: fijo})
		if err != nil {
			return err
		}
		_, err = w.Write(b)
		return err
	}
	m := string(x.res.Mes)
	for _, k := range x.res.Cuits {
		if k.CUIT == "" { // nunca un archivo sin CUIT (H19 c)
			continue
		}
		if err := agregar(fmt.Sprintf("comprobantes-%s-%s.csv", k.CUIT, m), filasComprobantes(x.entrada.ConCAE, k.CUIT)); err != nil {
			return "", nil, err
		}
	}
	if err := agregar("resumen-"+m+".csv", filasResumen(x.res)); err != nil {
		return "", nil, err
	}
	if err := agregar("inconsistencias-"+m+".csv", filasInconsistencias(x.res)); err != nil {
		return "", nil, err
	}
	if err := z.Close(); err != nil {
		return "", nil, err
	}
	nombre = "paquete-contador-" + m
	if cuit != "" {
		nombre += "-" + cuit
	}
	return nombre + ".zip", buf.Bytes(), nil
}
