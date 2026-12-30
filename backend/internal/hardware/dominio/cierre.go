package dominio

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// TipoCierre distingue el Cierre X (parcial) del Cierre Z (cierra el turno).
type TipoCierre string

const (
	CierreX TipoCierre = "CIERRE_X"
	CierreZ TipoCierre = "CIERRE_Z"
)

// TotalMedio es lo vendido en el turno por un medio (PAGO.medio de 7.2); el
// efectivo va neto de vuelto.
type TotalMedio struct {
	Medio         string
	MontoCentavos dinero.Centavos
}

// TotalCuenta es el neto cobrado en una cuenta de cobro durante el turno.
type TotalCuenta struct {
	CuentaNombre  string
	MontoCentavos dinero.Centavos
}

// LoteCierre es la conciliación de un lote de tarjeta en el cierre Z / F6.
type LoteCierre struct {
	CuentaNombre       string
	Lote               string
	EsperadoCentavos   dinero.Centavos
	DeclaradoCentavos  *dinero.Centavos
	DiferenciaCentavos *dinero.Centavos
	Conciliado         bool
}

// MovimientoCierre es una línea de detalle de MOVIMIENTO_CAJA.
type MovimientoCierre struct {
	Tipo          string // RETIRO, INGRESO, PAGO_PROVEEDOR o GASTO
	MontoCentavos dinero.Centavos
	Concepto      string
	Proveedor     string
}

// DatosCierre es lo que lleva el Cierre X o Z impreso (propuesta 0010). El X
// no imprime esperado, contado ni diferencia (arqueo ciego).
type DatosCierre struct {
	Comercio                     Comercio
	Tipo                         TipoCierre
	TurnoID                      int64     // número del Z
	Apertura                     time.Time // UTC
	Hasta                        time.Time // X: corte; Z: cierre (UTC)
	Operador                     string
	Reimpresion                  bool
	FondoFijoCentavos            dinero.Centavos
	CantidadVentas               int
	VentasPorMedio               []TotalMedio
	VentasPorCuenta              []TotalCuenta
	LotesTarjeta                 []LoteCierre
	CobrosCCEfectivoCentavos     dinero.Centavos
	CobrosAnulados               []TotalCuenta // cobros de cuenta anulados, en positivo; sin cuenta: efectivo
	IngresosCentavos             dinero.Centavos
	RetirosCentavos              dinero.Centavos
	PagosProveedorCentavos       dinero.Centavos
	GastosCentavos               dinero.Centavos
	DevolucionesEfectivoCentavos dinero.Centavos // negativas
	Movimientos                  []MovimientoCierre
	EsperadoCentavos             dinero.Centavos // solo Z: los que quedaron en espera
	TicketsCancelados            int             // solo Z
	Nota                         string          // solo Z
	ContadoCentavos              dinero.Centavos // solo Z
	DiferenciaCentavos           dinero.Centavos // solo Z: contado − esperado
	TicketsEnEspera              int             // solo Z
	// Ventas hechas sin sistema (RN-28): ya sumadas arriba, van en un renglón aparte.
	SinSistemaCantidad                                  int
	SinSistemaCentavos, SinSistemaEfectivoYaContadoCent dinero.Centavos
}

// rotulosMedio son los rótulos de ventas por medio; efectivo y fiado salen
// siempre, los demás solo si vienen.
var rotulosMedio = map[string]string{
	"EFECTIVO":      "Ventas en efectivo",
	"FIADO":         "Ventas fiado",
	"TRANSFERENCIA": "Ventas por transferencia",
	"QR":            "Ventas con QR",
	"TARJETA":       "Ventas con tarjeta",
}

// rotulosMovimiento son los rótulos cortos del detalle de movimientos.
var rotulosMovimiento = map[string]string{
	"RETIRO":         "Retiro",
	"INGRESO":        "Ingreso",
	"PAGO_PROVEEDOR": "Pago",
	"GASTO":          "Gasto",
}

// ImpresoCierre compone y codifica el cierre.
func ImpresoCierre(d DatosCierre, columnas int) ([]byte, error) {
	lineas, err := ComponerCierre(d, columnas)
	if err != nil {
		return nil, err
	}
	return CodificarLineas(lineas), nil
}

// ComponerCierre arma las líneas del Cierre X o Z a columnas (42 o 48).
// Propuesta 0010, RF-20, RN-22, CP-45.
func ComponerCierre(d DatosCierre, columnas int) ([]Linea, error) {
	if err := validarColumnas(columnas); err != nil {
		return nil, fmt.Errorf("componer cierre: %w", err)
	}
	var titulo, rotuloHasta string
	switch d.Tipo {
	case CierreX:
		titulo, rotuloHasta = "CIERRE X", "Hasta"
	case CierreZ:
		titulo, rotuloHasta = "CIERRE Z Nº "+strconv.FormatInt(d.TurnoID, 10), "Cierre"
	default:
		return nil, fmt.Errorf("componer cierre: tipo %q desconocido", d.Tipo)
	}
	n := columnas
	fila := func(izq string, c dinero.Centavos) Linea {
		return izquierda(dosColumnas(izq, dinero.FormatearImpreso(c), n))
	}

	l := encabezadoComercio(d.Comercio, n)
	l = append(l, separadorLinea(n), Linea{Texto: titulo, Alineacion: AlinearCentro, Negrita: true})
	if d.Reimpresion {
		l = append(l, Linea{Texto: "REIMPRESIÓN", Alineacion: AlinearCentro, Negrita: true})
	}
	l = append(l,
		separadorLinea(n),
		izquierda(dosColumnas("Apertura", fechaImpresa(d.Apertura), n)),
		izquierda(dosColumnas(rotuloHasta, fechaImpresa(d.Hasta), n)),
	)
	if op := normalizar(d.Operador); op != "" {
		l = append(l, izquierda(recortar("Operador: "+op, n)))
	}

	l = append(l,
		separadorLinea(n),
		fila("Fondo fijo", d.FondoFijoCentavos),
		izquierda(dosColumnas("Cantidad de ventas", strconv.Itoa(d.CantidadVentas), n)),
	)
	l = append(l, ventasPorMedio(d.VentasPorMedio, fila)...)
	if d.SinSistemaCantidad > 0 {
		l = append(l, fila("  Sin sistema ("+strconv.Itoa(d.SinSistemaCantidad)+")", d.SinSistemaCentavos))
		if d.SinSistemaEfectivoYaContadoCent > 0 {
			l = append(l, fila("  Efectivo ya contado antes", d.SinSistemaEfectivoYaContadoCent))
		}
	}
	if len(d.VentasPorCuenta) > 0 {
		l = append(l, izquierda("Ventas por cuenta"))
		for _, vc := range d.VentasPorCuenta {
			l = append(l, fila("  "+normalizar(vc.CuentaNombre), vc.MontoCentavos))
		}
	}
	// Lo anulado de una cuenta ya resta en «Ventas por cuenta» y no es plata del cajón: va aparte. Lo de efectivo, debajo
	// de los cobros, entre los renglones que suman el esperado.
	const tituloAnulados = "Cobros de cuenta anulados"
	var deCuentas, deEfectivo []Linea
	for _, a := range d.CobrosAnulados {
		if a.CuentaNombre == "" {
			deEfectivo = append(deEfectivo, fila(tituloAnulados, -a.MontoCentavos))
			continue
		}
		deCuentas = append(deCuentas, fila("  "+normalizar(a.CuentaNombre), -a.MontoCentavos))
	}
	if len(deCuentas) > 0 {
		l = append(append(l, izquierda(tituloAnulados)), deCuentas...)
	}
	l = append(append(l, fila("Cobros cuenta corriente", d.CobrosCCEfectivoCentavos)), deEfectivo...)
	l = append(l,
		fila("Ingresos", d.IngresosCentavos),
		fila("Retiros", d.RetirosCentavos),
		fila("Pagos a proveedores", d.PagosProveedorCentavos),
	)
	if d.GastosCentavos != 0 {
		l = append(l, fila("Gastos", d.GastosCentavos))
	}
	if d.DevolucionesEfectivoCentavos != 0 {
		l = append(l, fila("Devoluciones en efectivo", d.DevolucionesEfectivoCentavos))
	}

	if len(d.Movimientos) > 0 {
		l = append(l, separadorLinea(n), izquierda("Movimientos"))
		for _, m := range d.Movimientos {
			l = append(l, izquierda(dosColumnas("  "+detalleMovimiento(m), dinero.FormatearImpreso(m.MontoCentavos), n)))
		}
	}

	if len(d.LotesTarjeta) > 0 {
		l = append(l, separadorLinea(n), izquierda("Lotes de tarjeta"))
		for _, lt := range d.LotesTarjeta {
			monto := lt.EsperadoCentavos
			if lt.DeclaradoCentavos != nil {
				monto = *lt.DeclaradoCentavos
			}
			l = append(l, fila("  "+normalizar(lt.CuentaNombre)+" Lote "+normalizar(lt.Lote), monto))
			if lt.Conciliado {
				det := "    Sin diferencia"
				if lt.DiferenciaCentavos != nil && *lt.DiferenciaCentavos != 0 {
					det = "    Dif. " + dinero.FormatearImpreso(*lt.DiferenciaCentavos)
				}
				l = append(l, izquierda(dosColumnas(det, "Conciliado", n)))
			} else {
				l = append(l, izquierda("    Pendiente"))
			}
		}
	}

	if d.Tipo == CierreZ {
		l = append(l,
			separadorLinea(n),
			fila("Efectivo esperado", d.EsperadoCentavos),
			fila("Efectivo contado", d.ContadoCentavos),
		)
		switch dif := d.DiferenciaCentavos; {
		case dif < 0:
			l = append(l, Linea{Texto: dosColumnas("Faltante", dinero.FormatearImpreso(-dif), n), Negrita: true})
		case dif > 0:
			l = append(l, Linea{Texto: dosColumnas("Sobrante", dinero.FormatearImpreso(dif), n), Negrita: true})
		default:
			l = append(l, Linea{Texto: "Sin diferencia", Negrita: true})
		}
		if d.TicketsEnEspera > 0 {
			aviso := "Hay 1 ticket en espera. Pasa al turno siguiente."
			if d.TicketsEnEspera > 1 {
				aviso = "Hay " + strconv.Itoa(d.TicketsEnEspera) + " tickets en espera. Pasan al turno siguiente."
			}
			for _, r := range partirPorPalabra(aviso, n, renglonesTextoLibre) {
				l = append(l, izquierda(r))
			}
		}
		if d.TicketsCancelados > 0 {
			aviso := "Se canceló 1 ticket en espera."
			if d.TicketsCancelados > 1 {
				aviso = "Se cancelaron " + strconv.Itoa(d.TicketsCancelados) + " tickets en espera."
			}
			for _, r := range partirPorPalabra(aviso, n, renglonesTextoLibre) {
				l = append(l, izquierda(r))
			}
		}
		if d.Nota != "" {
			for _, r := range partirPorPalabra("Nota: "+d.Nota, n, 6) {
				l = append(l, izquierda(r))
			}
		}
	}
	return append(l, separadorLinea(n)), nil
}

// ventasPorMedio suma por medio: efectivo y fiado siempre, los demás si
// vienen, en el orden en que llegan.
func ventasPorMedio(ventas []TotalMedio, fila func(string, dinero.Centavos) Linea) []Linea {
	orden := []string{"EFECTIVO", "FIADO"}
	totales := map[string]dinero.Centavos{}
	for _, v := range ventas {
		m := strings.ToUpper(strings.TrimSpace(v.Medio))
		if _, visto := totales[m]; !visto && m != "EFECTIVO" && m != "FIADO" {
			orden = append(orden, m)
		}
		totales[m] += v.MontoCentavos
	}
	var l []Linea
	for _, m := range orden {
		rotulo, ok := rotulosMedio[m]
		if !ok {
			rotulo = "Ventas " + strings.ToLower(m)
		}
		l = append(l, fila(rotulo, totales[m]))
	}
	return l
}

// detalleMovimiento es "<tipo>: <proveedor o concepto>"; el pago a
// proveedor lleva el proveedor, los demás el concepto.
func detalleMovimiento(m MovimientoCierre) string {
	rotulo, ok := rotulosMovimiento[m.Tipo]
	if !ok {
		rotulo = normalizar(m.Tipo)
	}
	texto := normalizar(m.Concepto)
	if m.Tipo == "PAGO_PROVEEDOR" {
		if p := normalizar(m.Proveedor); p != "" {
			texto = p
		}
	}
	if texto == "" {
		return rotulo
	}
	return rotulo + ": " + texto
}
