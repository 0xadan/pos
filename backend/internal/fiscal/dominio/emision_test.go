// RN-10, RN-11, CP-24 @PC-3 (T-PC3-03, tanda T2): reglas puras de emisión idempotente.
//
// Contrato fijado (lo implementa dev-backend en dominio/comprobante.go y emision.go; todo es nuevo):
//
//	type EstadoComprobante string con las constantes PendienteCAE, FacturadaCAE, RechazadaARCA, ConNCParcial,
//	  AnuladaConNC, Descartado (valor = nombre, como en la columna `estado`).
//	(EstadoComprobante).PuedePasarA(otro) bool: grafo de 7.4 (el mismo de los triggers de la migración 0019).
//	type Serie struct{ CUIT string; PuntoVenta, Tipo int }
//	type Comprobante struct{ ID int64; CUIT string; PuntoVenta, TipoCbte int; Numero int64 (0 = sin número);
//	  FechaCbte time.Time; DocTipo int; DocNro int64; CondicionIVAReceptor int (0 = 5); MontoCentavos dinero.Centavos;
//	  CAE, CAEVto string; Estado EstadoComprobante; Intentos int }
//	(Comprobante).Serie() Serie; (Comprobante).Solicitud() SolicitudCAE (Nro = Numero, Fecha = FechaCbte).
//	type Decision int con Adoptar, Reenviar, Incierto, Conflicto, RechazoReal.
//	MismoContenido(c Comprobante, a ComprobanteARCA) bool: tipo de cbte, monto, doc tipo/nro y fecha (yyyymmdd BA).
//	DecidirTrasConsulta(c, a ComprobanteARCA, existe bool, ultimo int64) Decision.
//	DecidirTrasRechazo(c, numeroPrevio, a, existe, ultimo) Decision: Intentos==0 y sin número previo -> RechazoReal; Intentos>0 -> misma consulta (v2.1 punto 3);
//	existe con otro contenido -> Conflicto (decisión 5a), no Incierto.
//	Errores *Error con Codigo fijo: ErrSerieOcupada "SERIE_OCUPADA",
//	  ErrConflictoCAE "CONFLICTO_CAE", ErrPVCambiado "PV_CAMBIADO" (mensaje fijo, sin texto de ARCA).
package dominio

import (
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Factura C de $1.500,00 a DNI 30111222, número 8 en el PV 3, ya con número guardado.
func comprobante8() Comprobante {
	return Comprobante{ID: 1, CUIT: "20123456786", PuntoVenta: 3, TipoCbte: 11, Numero: 8, FechaCbte: fechaBase,
		DocTipo: 96, DocNro: 30111222, CondicionIVAReceptor: 5, MontoCentavos: dinero.Centavos(150000), Estado: PendienteCAE}
}

func arcaDe(c Comprobante) ComprobanteARCA {
	return ComprobanteARCA{PtoVta: c.PuntoVenta, CbteTipo: c.TipoCbte, Nro: c.Numero, Resultado: "A", CAE: "63288001286615",
		VenceCAE: "20261221", ImpTotalCentavos: c.MontoCentavos, DocTipo: c.DocTipo, DocNro: c.DocNro, CbteFch: FechaCbte(c.FechaCbte)}
}

// RN-10 CP-24 @PC-3 "La serie es CUIT + PV + tipo"
func TestComprobante_SerieYSolicitud_RN10_RN11(t *testing.T) {
	c := comprobante8()
	if got, quiero := c.Serie(), (Serie{CUIT: "20123456786", PuntoVenta: 3, Tipo: 11}); got != quiero {
		t.Errorf("Serie = %+v; quiero %+v", got, quiero)
	}
	s := c.Solicitud()
	if s.Nro != 8 || s.PtoVta != 3 || s.CbteTipo != 11 || s.DocTipo != 96 || s.DocNro != 30111222 ||
		s.ImpTotalCentavos != 150000 || !s.Fecha.Equal(fechaBase) || s.CondicionIVAReceptorId != 5 {
		t.Errorf("Solicitud = %+v; quiero el comprobante tal cual (Nro 8, $1.500,00, condición 5)", s)
	}
	c.CondicionIVAReceptor = 0
	if got := c.Solicitud().CondicionIVAReceptorId; got != 5 {
		t.Errorf("condición 0 -> %d; quiero 5 (Consumidor Final por defecto, RN-11)", got)
	}
}

// 7.4 @PC-3 "Estados del comprobante fiscal"
func TestEstadoComprobante_PuedePasarA_74(t *testing.T) {
	todos := []EstadoComprobante{PendienteCAE, FacturadaCAE, RechazadaARCA, ConNCParcial, AnuladaConNC, Descartado}
	permitidas := map[[2]EstadoComprobante]bool{
		{PendienteCAE, FacturadaCAE}:  true,
		{PendienteCAE, RechazadaARCA}: true,
		{RechazadaARCA, PendienteCAE}: true,
		{RechazadaARCA, Descartado}:   true,
		{FacturadaCAE, ConNCParcial}:  true,
		{FacturadaCAE, AnuladaConNC}:  true,
		{ConNCParcial, AnuladaConNC}:  true,
	}
	for _, de := range todos {
		for _, a := range todos {
			if got := de.PuedePasarA(a); got != permitidas[[2]EstadoComprobante{de, a}] {
				t.Errorf("%s -> %s = %v; quiero %v", de, a, got, !got)
			}
		}
	}
	if string(PendienteCAE) != "PendienteCAE" || string(AnuladaConNC) != "AnuladaConNC" {
		t.Error("el valor del estado tiene que ser su nombre (columna `estado`)")
	}
}

// RN-10 @PC-3 "Se adopta el CAE solo si ARCA tiene el mismo comprobante"
func TestMismoContenido_RN10(t *testing.T) {
	casos := []struct {
		nombre string
		mod    func(*ComprobanteARCA)
		quiero bool
	}{
		{"igual", func(*ComprobanteARCA) {}, true},
		{"otro monto ($1.500,01)", func(a *ComprobanteARCA) { a.ImpTotalCentavos = 150001 }, false},
		{"otro tipo de documento", func(a *ComprobanteARCA) { a.DocTipo = 99 }, false},
		{"otro número de documento", func(a *ComprobanteARCA) { a.DocNro = 30111223 }, false},
		{"otra fecha", func(a *ComprobanteARCA) { a.CbteFch = "20261210" }, false},
		{"otro tipo de comprobante", func(a *ComprobanteARCA) { a.CbteTipo = 13 }, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			cb := comprobante8()
			a := arcaDe(cb)
			c.mod(&a)
			if got := MismoContenido(cb, a); got != c.quiero {
				t.Errorf("MismoContenido = %v; quiero %v", got, c.quiero)
			}
		})
	}
	t.Run("la fecha se compara en Buenos Aires (02:00 UTC del 12 es todavía el 11)", func(t *testing.T) {
		cb := comprobante8()
		cb.FechaCbte = time.Date(2026, 12, 12, 2, 0, 0, 0, time.UTC)
		a := arcaDe(cb)
		a.CbteFch = "20261212"
		if MismoContenido(cb, a) {
			t.Error("20261212 no es la fecha de Buenos Aires de ese instante (20261211)")
		}
		a.CbteFch = "20261211"
		if !MismoContenido(cb, a) {
			t.Error("20261211 es la fecha de Buenos Aires de ese instante")
		}
	})
}

// RN-10 CP-24 @PC-3 "Respuesta perdida: se consulta antes de reenviar"
func TestDecidirTrasConsulta_RN10_CP24(t *testing.T) {
	c := comprobante8() // N = 8
	otro := arcaDe(c)
	otro.ImpTotalCentavos++
	casos := []struct {
		nombre string
		a      ComprobanteARCA
		existe bool
		ultimo int64
		quiero Decision
	}{
		{"existe con el mismo contenido: adopta el CAE", arcaDe(c), true, 8, Adoptar},
		{"existe, mismo contenido y ARCA ya va por el 9: adopta igual", arcaDe(c), true, 9, Adoptar},
		{"no existe y el último es 7: reenvía el mismo número", ComprobanteARCA{}, false, 7, Reenviar},
		{"no existe y el último es 8 (demora de ARCA): incierto", ComprobanteARCA{}, false, 8, Incierto},
		{"no existe y el último es 9: incierto, no es ajeno automático (v2.4)", ComprobanteARCA{}, false, 9, Incierto},
		{"no existe y el último es 6 (hueco): incierto, no se reenvía", ComprobanteARCA{}, false, 6, Incierto},
		{"existe con otro contenido: conflicto", otro, true, 8, Conflicto},
		{"existe con otro contenido y ARCA va por el 12: conflicto", otro, true, 12, Conflicto},
	}
	for _, c2 := range casos {
		t.Run(c2.nombre, func(t *testing.T) {
			if got := DecidirTrasConsulta(c, c2.a, c2.existe, c2.ultimo); got != c2.quiero {
				t.Errorf("decisión = %v; quiero %v", got, c2.quiero)
			}
		})
	}
}

// RN-10 CP-24 @PC-3 v2.1 punto 3 "Un rechazo tras un envío incierto no libera el número sin consultar"
func TestDecidirTrasRechazo_RN10_CP24(t *testing.T) {
	c := comprobante8()
	otro := arcaDe(c)
	otro.DocNro = 1
	t.Run("primer envío (intentos 0): rechazo real, libera el número", func(t *testing.T) {
		if got := DecidirTrasRechazo(c, false, ComprobanteARCA{}, false, 7); got != RechazoReal {
			t.Errorf("decisión = %v; quiero RechazoReal", got)
		}
	})
	t.Run("intentos 0 pero el número ya estaba guardado: cuenta como envío previo, consulta", func(t *testing.T) {
		if got := DecidirTrasRechazo(c, true, ComprobanteARCA{}, false, 8); got != Incierto {
			t.Errorf("decisión = %v; quiero Incierto", got)
		}
		if got := DecidirTrasRechazo(c, true, ComprobanteARCA{}, false, 7); got != RechazoReal {
			t.Errorf("decisión = %v; quiero RechazoReal", got)
		}
	})
	t.Run("intentos 0 con número previo: si ARCA ya lo tiene con el mismo contenido, adopta", func(t *testing.T) {
		if got := DecidirTrasRechazo(c, true, arcaDe(c), true, 8); got != Adoptar {
			t.Errorf("decisión = %v; quiero Adoptar", got)
		}
	})
	c.Intentos = 1
	casos := []struct {
		nombre string
		previo bool
		a      ComprobanteARCA
		existe bool
		ultimo int64
		quiero Decision
	}{
		{"hubo envío previo y existe con el mismo contenido: adopta el CAE", false, arcaDe(c), true, 8, Adoptar},
		{"hubo envío previo, no existe y el último es N-1: rechazo real", false, ComprobanteARCA{}, false, 7, RechazoReal},
		{"hubo envío previo, no existe y el último es N: incierto", false, ComprobanteARCA{}, false, 8, Incierto},
		{"hubo envío previo, no existe y el último es N-2: incierto", false, ComprobanteARCA{}, false, 6, Incierto},
		{"hubo envío previo y existe con otro contenido: conflicto (decisión 5a)", false, otro, true, 8, Conflicto},
	}
	for _, c2 := range casos {
		t.Run(c2.nombre, func(t *testing.T) {
			if got := DecidirTrasRechazo(c, c2.previo, c2.a, c2.existe, c2.ultimo); got != c2.quiero {
				t.Errorf("decisión = %v; quiero %v", got, c2.quiero)
			}
		})
	}
}

// RN-10 @PC-3 "Los incidentes llevan código fijo y mensaje sin texto de ARCA"
func TestErroresEmision_CodigoFijo_RN10(t *testing.T) {
	casos := []struct {
		err    *Error
		codigo string
	}{
		{ErrSerieOcupada, "SERIE_OCUPADA"},
		{ErrConflictoCAE, "CONFLICTO_CAE"},
		{ErrPVCambiado, "PV_CAMBIADO"},
	}
	vistos := map[string]bool{}
	for _, c := range casos {
		if c.err == nil || c.err.Codigo != c.codigo || strings.TrimSpace(c.err.Mensaje) == "" {
			t.Errorf("%s: %+v; quiero código fijo y mensaje", c.codigo, c.err)
			continue
		}
		var e *Error
		if !errors.As(error(c.err), &e) || vistos[c.err.Mensaje] {
			t.Errorf("%s: mensaje repetido o no es *Error", c.codigo)
		}
		vistos[c.err.Mensaje] = true
	}
}
