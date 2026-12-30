// RF-95, RN-28 @AND-2 (T-AND2-04): la forma de una venta hecha sin sistema y su huella.
package dominio

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/shared/dinero"
)

var ahoraCont = time.Date(2026, 12, 30, 21, 0, 0, 0, time.UTC)

func ventaCont() VentaContingencia {
	return VentaContingencia{Clave: "c-1", Hora: ahoraCont.Add(-2 * time.Hour), UsuarioID: 1, SinComprobar: true,
		Renglones: []RenglonContingencia{
			{Tipo: ItemProducto, ProductoID: ptr(int64(5)), Descripcion: "Yerba", Cantidad: 2000, UnidadesPorPack: 1, PrecioUnitario: 190_000, Importe: 380_000},
			{Tipo: ItemPesable, ProductoID: ptr(int64(6)), Descripcion: "Queso", Cantidad: 333, UnidadesPorPack: 1, PrecioUnitario: 1_000_000, Importe: 333_000},
			{Tipo: ItemAjuste, OfertaID: ptr(int64(3)), AjustaA: ptr(0), Descripcion: "2 yerbas", Cantidad: 1000, UnidadesPorPack: 1, PrecioUnitario: -30_000, Importe: -30_000},
		},
		Total: 683_000, Medio: MedioEfectivo, Recibido: ptr(dinero.Centavos(700_000))}
}

// descontar cambia lo que descuenta la oferta de la yerba.
func (v *VentaContingencia) descontar(imp dinero.Centavos) {
	v.Total += imp - v.Renglones[2].Importe
	v.Renglones[2].Importe, v.Renglones[2].PrecioUnitario = imp, imp
}

func TestVentaContingencia_Validar(t *testing.T) {
	casos := []struct {
		nombre string
		cambio func(*VentaContingencia)
		ok     bool
	}{
		{"como sale del celular", func(*VentaContingencia) {}, true},
		{"sin clave", func(v *VentaContingencia) { v.Clave = "" }, false},
		{"sin hora", func(v *VentaContingencia) { v.Hora = time.Time{} }, false},
		{"el reloj del celular adelantado 5 minutos", func(v *VentaContingencia) { v.Hora = ahoraCont.Add(5 * time.Minute) }, true},
		{"más adelantado", func(v *VentaContingencia) { v.Hora = ahoraCont.Add(5*time.Minute + time.Millisecond) }, false},
		{"sin renglones", func(v *VentaContingencia) { v.Renglones = nil }, false},
		{"el total no es la suma", func(v *VentaContingencia) { v.Total++ }, false},
		{"un renglón no cierra", func(v *VentaContingencia) { v.Renglones[0].Importe++; v.Total++ }, false},
		{"pesable por importe: manda el importe", func(v *VentaContingencia) {
			v.Renglones[1].PorImporte, v.Renglones[1].Importe = true, 333_333
			v.Total += 333
		}, true},
		{"por importe solo en un pesable", func(v *VentaContingencia) { v.Renglones[0].PorImporte = true }, false},
		{"por importe: los gramos salen del importe", func(v *VentaContingencia) {
			v.Renglones[1].PorImporte, v.Renglones[1].Cantidad = true, 334
		}, false},
		{"pack más grande que el del catálogo", func(v *VentaContingencia) { v.Renglones[0].UnidadesPorPack = 10_001 }, false},
		{"el pack más grande", func(v *VentaContingencia) { v.Renglones[0].UnidadesPorPack = 10_000 }, true},
		{"la oferta descuenta todo su renglón", func(v *VentaContingencia) { v.descontar(-380_000) }, true},
		{"la oferta descuenta más que su renglón", func(v *VentaContingencia) { v.descontar(-380_001) }, false},
		{"dos ofertas descuentan más que su renglón", func(v *VentaContingencia) {
			v.descontar(-200_000)
			otra := v.Renglones[2]
			v.Renglones = append(v.Renglones, otra)
			v.Total -= 200_000
		}, false},
		{"producto sin id", func(v *VentaContingencia) { v.Renglones[0].ProductoID = nil }, false},
		{"cantidad cero", func(v *VentaContingencia) { v.Renglones[0].Cantidad = 0 }, false},
		{"unidad partida", func(v *VentaContingencia) {
			v.Renglones[0].Cantidad, v.Renglones[0].Importe = 1500, 285_000
			v.Total = 588_000
		}, false},
		{"un descuento que no es de una oferta", func(v *VentaContingencia) { v.Renglones[2].OfertaID = nil }, false},
		{"una oferta que suma", func(v *VentaContingencia) {
			v.Renglones[2].Importe, v.Renglones[2].PrecioUnitario = 30_000, 30_000
			v.Total = 743_000
			v.Recibido = ptr(dinero.Centavos(743_000))
		}, false},
		{"ajusta a uno que no existe", func(v *VentaContingencia) { v.Renglones[2].AjustaA = ptr(7) }, false},
		{"ajusta a otro ajuste", func(v *VentaContingencia) { v.Renglones[2].AjustaA = ptr(2) }, false},
		{"seña: no se vende sin sistema", func(v *VentaContingencia) { v.Renglones[0].Tipo = ItemSena }, false},
		{"recibió menos", func(v *VentaContingencia) { v.Recibido = ptr(dinero.Centavos(682_999)) }, false},
		{"efectivo sin recibido", func(v *VentaContingencia) { v.Recibido = nil }, false},
		{"efectivo con cuenta", func(v *VentaContingencia) { v.CuentaCobroID = ptr(int64(1)) }, false},
		{"fiado", func(v *VentaContingencia) { v.Medio, v.Recibido, v.ClienteID = MedioFiado, nil, ptr(int64(9)) }, true},
		{"fiado sin cliente", func(v *VentaContingencia) { v.Medio, v.Recibido = MedioFiado, nil }, false},
		{"QR", func(v *VentaContingencia) { v.Medio, v.Recibido, v.CuentaCobroID = MedioQR, nil, ptr(int64(1)) }, true},
		{"QR sin cuenta", func(v *VentaContingencia) { v.Medio, v.Recibido = MedioQR, nil }, false},
		{"transferencia con efectivo recibido", func(v *VentaContingencia) { v.Medio, v.CuentaCobroID = MedioTransferencia, ptr(int64(1)) }, false},
		{"tarjeta sin marca", func(v *VentaContingencia) {
			v.Medio, v.Recibido, v.CuentaCobroID, v.Cuotas = MedioTarjeta, nil, ptr(int64(1)), ptr(1)
		}, false},
		{"tarjeta", func(v *VentaContingencia) {
			v.Medio, v.Recibido, v.CuentaCobroID, v.Cuotas, v.Marca = MedioTarjeta, nil, ptr(int64(1)), ptr(1), ptr("Visa")
		}, true},
		{"tarjeta en 3 cuotas: el recargo lo pone la caja", func(v *VentaContingencia) {
			v.Medio, v.Recibido, v.CuentaCobroID, v.Cuotas, v.Marca = MedioTarjeta, nil, ptr(int64(1)), ptr(3), ptr("Visa")
		}, false},
		{"tarjeta con lote y sin cupón", func(v *VentaContingencia) {
			v.Medio, v.Recibido, v.CuentaCobroID, v.Cuotas, v.Marca, v.Lote = MedioTarjeta, nil, ptr(int64(1)), ptr(1), ptr("Visa"), ptr("12")
		}, false},
		{"un medio que no existe", func(v *VentaContingencia) { v.Medio = "CHEQUE" }, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			v := ventaCont()
			c.cambio(&v)
			err := v.Validar(ahoraCont)
			if c.ok && err != nil {
				t.Fatalf("Validar = %v; quiero que valga", err)
			}
			if e, esDominio := errors.AsType[*Error](err); !c.ok && (!esDominio || e.Codigo != CodigoDatosInvalidos) {
				t.Fatalf("Validar = %v; quiero %s", err, CodigoDatosInvalidos)
			}
		})
	}
}

// CP-109: la misma clave con otros datos no es la misma venta. Elegir otro cobro no la cambia.
func TestVentaContingencia_Huella(t *testing.T) {
	base := ventaCont().Huella()
	if len(base) != 64 || base != ventaCont().Huella() {
		t.Fatalf("huella = %q; quiero 64 letras y siempre la misma", base)
	}
	igual := ventaCont()
	igual.CobroRecibidoID, igual.NingunCobro = ptr(int64(8)), true
	igual.Receptor = &ReceptorContingencia{DocTipo: 96, DocNro: "30111222", CondicionIVA: 5}
	igual.Hora = igual.Hora.In(time.FixedZone("BA", -3*3600))
	if igual.Huella() != base {
		t.Error("elegir el cobro o el huso de la hora cambió la huella")
	}
	for nombre, cambio := range map[string]func(*VentaContingencia){
		"total":         func(v *VentaContingencia) { v.Total++ },
		"medio":         func(v *VentaContingencia) { v.Medio = MedioFiado },
		"cuenta":        func(v *VentaContingencia) { v.CuentaCobroID = ptr(int64(2)) },
		"cliente":       func(v *VentaContingencia) { v.ClienteID = ptr(int64(2)) },
		"quién":         func(v *VentaContingencia) { v.UsuarioID = 2 },
		"hora":          func(v *VentaContingencia) { v.Hora = v.Hora.Add(time.Second) },
		"recibido":      func(v *VentaContingencia) { v.Recibido = ptr(dinero.Centavos(700_001)) },
		"marca":         func(v *VentaContingencia) { v.Marca = ptr("Visa") },
		"lote":          func(v *VentaContingencia) { v.Lote = ptr("1") },
		"cupón":         func(v *VentaContingencia) { v.Cupon = ptr("1") },
		"cuotas":        func(v *VentaContingencia) { v.Cuotas = ptr(1) },
		"sin comprobar": func(v *VentaContingencia) { v.SinComprobar = false },
		"clave":         func(v *VentaContingencia) { v.Clave = "c-2" },

		"descripción de un renglón": func(v *VentaContingencia) { v.Renglones[1].Descripcion = "Otro" },
		"tipo de un renglón":        func(v *VentaContingencia) { v.Renglones[1].Tipo = ItemGenerico },
		"producto":                  func(v *VentaContingencia) { v.Renglones[0].ProductoID = ptr(int64(7)) },
		"oferta":                    func(v *VentaContingencia) { v.Renglones[2].OfertaID = ptr(int64(4)) },
		"a qué ajusta":              func(v *VentaContingencia) { v.Renglones[2].AjustaA = ptr(1) },
		"cantidad":                  func(v *VentaContingencia) { v.Renglones[0].Cantidad = 3000 },
		"pack":                      func(v *VentaContingencia) { v.Renglones[0].UnidadesPorPack = 6 },
		"precio":                    func(v *VentaContingencia) { v.Renglones[0].PrecioUnitario++ },
		"importe":                   func(v *VentaContingencia) { v.Renglones[0].Importe++ },
		"por importe":               func(v *VentaContingencia) { v.Renglones[1].PorImporte = true },
		"un renglón de menos":       func(v *VentaContingencia) { v.Renglones = v.Renglones[:2] },
	} {
		v := ventaCont()
		cambio(&v)
		if v.Huella() == base {
			t.Errorf("cambiar %s no cambió la huella", nombre)
		}
	}
}

func TestVentaContingencia_AVenta(t *testing.T) {
	v := ventaCont().AVenta(ahoraCont)
	if v.Estado != VentaConfirmada || v.TotalBrutoCentavos != 713_000 || v.AjustesCentavos != -30_000 || v.TotalFinalCentavos != 683_000 {
		t.Errorf("venta = %s %d %d %d", v.Estado, v.TotalBrutoCentavos, v.AjustesCentavos, v.TotalFinalCentavos)
	}
	if !v.FechaHora.Equal(ahoraCont.Add(-2*time.Hour)) || !v.CreatedAt.Equal(ahoraCont) {
		t.Errorf("fechas = %s y %s; quiero la hora de la venta y la de pasarla", v.FechaHora, v.CreatedAt)
	}
	if len(v.Items) != 3 || v.Items[2].ImporteCentavos != -30_000 || v.Items[2].PrecioUnitarioCentavos != -30_000 {
		t.Errorf("ítems = %+v", v.Items)
	}
}
