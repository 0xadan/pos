// T-NUE-160 (F4): huecos de la prueba de mutación, por la API. RF-14, RF-33, RF-84, RN-08, RN-18, RN-21, RNF-14,
// CP-136, CP-144.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// mtRevPausa exige el total, el descuento por monto y los $500 en pausa (o ninguno).
func mtRevPausa(t *testing.T, donde string, v mtVenta, total, descuento int64, enPausa bool) {
	t.Helper()
	exigirMonto(t, donde, v, total, descuento)
	if enPausa && (len(v.Pausa) != 1 || v.Pausa[0].Importe != -50_000) || !enPausa && len(v.Pausa) != 0 {
		t.Errorf("%s: en pausa = %+v", donde, v.Pausa)
	}
}

// mtRevRecuperar deja el ticket en espera, lo descarta, lo recupera y lo retoma.
func mtRevRecuperar(t *testing.T, c cajaOfertas) mtVenta {
	t.Helper()
	s, b := c.post("/api/caja/ticket/espera", nil)
	if s != http.StatusOK {
		t.Fatalf("espera = %d %s", s, b)
	}
	ruta := fmt.Sprintf("/api/ventas/%d/", idDe(t, b, "pausada"))
	if s, b := c.post(ruta+"descartar", map[string]any{"motivo": "otro"}); s >= 300 {
		t.Fatalf("descartar = %d %s", s, b)
	}
	v := c.mtPost(ruta+"recuperar", nil)
	return c.mtPost(fmt.Sprintf("/api/caja/espera/%d/retomar", v.ID), nil)
}

// RN-18 RNF-14: descartado y recuperado, los $500 siguen en pausa y vuelven a contar cuando el monto cae.
func TestMontoRev_RecuperarConservaLaPausa(t *testing.T) {
	e := armarCP136(t)
	c := e.c
	e.ticket()
	c.mtPost(mtAjustes, mtConPIN(mtAMano(50_000)))
	v := mtRevRecuperar(t, c)
	mtRevPausa(t, "recuperado", v, 3_125_000, -75_000, true)
	yerba := v.lineas("Yerba")[0].ID
	if c.marcas(yerba) != 1 {
		t.Error("la Yerba perdió la marca")
	}
	mtRevPausa(t, "con una Yerba menos vale el de mano", c.mtAccion(yerba, "supr"), 2_400_000, 0, false)
}

// RN-18 RF-02: Supr y «Deshacer»: vuelven el descuento por monto, la pausa y las marcas.
func TestMontoRev_DeshacerRestauraLaPausaYLasMarcas(t *testing.T) {
	e := armarCP136(t)
	c := e.c
	e.ticket()
	v := c.mtPost(mtAjustes, mtConPIN(mtAMano(50_000)))
	mtRevPausa(t, "antes", v, 3_125_000, -75_000, true)
	yerba := v.lineas("Yerba")[0].ID
	mtRevPausa(t, "con una Yerba menos", c.mtAccion(yerba, "supr"), 2_400_000, 0, false)
	v = c.mtPost(fmt.Sprintf("/api/ventas/%d/items/%d/restaurar", v.ID, yerba), nil)
	mtRevPausa(t, "deshecho", v, 3_125_000, -75_000, true)
	if c.marcas(yerba) != 1 {
		t.Error("la Yerba perdió la marca")
	}
	s, b := c.get("/api/caja/ticket")
	var r struct {
		Venta mtVenta `json:"venta"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil {
		t.Fatalf("ticket = %d %s", s, b)
	}
	mtRevPausa(t, "releído", r.Venta, 3_125_000, -75_000, true)
}

// RN-18 decisión 36: oferta terminada y ticket bajo el monto; recuperado, al volver a llegar recupera el descuento.
func TestMontoRev_RecuperarBajoElMontoConLaOfertaTerminada(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Cajón", "NORMAL", 2_000_000, 1_000_000, mtCodYerba, 0)
	id := c.crearMonto(3_000_000, 500, nil)
	v := c.mtLeer(mtCodYerba, 2)
	exigirMonto(t, "2 cajones", v, 3_800_000, -200_000)
	cajon := v.lineas("Cajón")[0].ID
	if s, b := c.post(fmt.Sprintf("/api/ofertas/%d/finalizar", id), nil); s != http.StatusOK {
		t.Fatalf("finalizar = %d %s", s, b)
	}
	exigirMonto(t, "bajo el monto", c.mtAccion(cajon, "supr"), 2_000_000, 0)
	v = mtRevRecuperar(t, c)
	exigirMonto(t, "recuperado", v, 2_000_000, 0)
	l := v.lineas("Cajón")
	if len(l) != 1 || c.marcas(l[0].ID) != 1 {
		t.Fatalf("renglones = %+v", l)
	}
	// La unidad nueva no recibe (oferta terminada); la que lo tenía, lo recupera al llegar.
	v = c.mtAccion(l[0].ID, "sumar")
	exigirMonto(t, "vuelve a llegar", v, 3_900_000, -100_000)
	if n := v.porRenglon(); n[l[0].ID] != -100_000 {
		t.Errorf("por renglón = %v", n)
	}
}

// RN-18 RN-21: el descuento que queda en pausa se audita por lo pedido, no por $0.
func TestMontoRev_AuditaElDescuentoEnPausa_RN21(t *testing.T) {
	e := armarCP136(t)
	c := e.c
	e.ticket()
	c.mtPost(mtAjustes, mtConPIN(mtAMano(50_000)))
	if n := consultar(t, c.dir, `SELECT json_extract(detalle_json, '$.importe_centavos') FROM log_auditoria
		WHERE accion = 'DESCUENTO_MANUAL'`); n != -50_000 {
		t.Errorf("auditado = %d; quiero -50000", n)
	}
}

type mtRevAviso struct {
	Aviso *struct {
		OfertaID   int64  `json:"oferta_id"`
		Tipo       string `json:"tipo"`
		Descuento  int64  `json:"descuento_centavos"`
		YaMostrado bool   `json:"ya_mostrado"`
	} `json:"aviso"`
}

func mtRevLeerAviso(t *testing.T, c cajaOfertas) mtRevAviso {
	t.Helper()
	s, b := c.get("/api/caja/ofertas/aviso")
	var a mtRevAviso
	if s != http.StatusOK || json.Unmarshal(b, &a) != nil || a.Aviso == nil {
		t.Fatalf("aviso = %d %s", s, b)
	}
	return a
}

// RF-84: entre la cruzada y el monto se avisa la que más ahorra. El 5 % de $27.600 son $1.380.
func TestMontoRev_AvisoGanaElQueMasAhorra_RF84(t *testing.T) {
	for _, caso := range []struct {
		nombre             string
		cruzada, descuento int64
		tipo               string
	}{
		{"la cruzada ahorra $1.500", 150_000, 150_000, "CRUZADA"},
		{"la cruzada ahorra $500", 50_000, 138_000, "MONTO"},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			c := arrancarOfertas(t)
			casi := c.producto("Casi", "NORMAL", 2_760_000, 1_000_000, mtCodYerba, 0)
			// Con «Otro» el ticket queda en $29.600: no llega, y el ahorro es solo el de la cruzada.
			otro := c.producto("Otro", "NORMAL", 200_000, 20_000, mtCodAceite, 0)
			c.crearMonto(3_000_000, 500, nil)
			if s, b := c.post("/api/ofertas", ofertaBody("Casi + otro", "CRUZADA",
				[]itemOf{{casi, 1000, "DISPARADOR"}, {otro, 1000, "COMPLEMENTO"}},
				map[string]any{"descuento_centavos": caso.cruzada})); s != http.StatusCreated {
				t.Fatalf("cruzada = %d %s", s, b)
			}
			c.mtLeer(mtCodYerba, 1)
			if a := mtRevLeerAviso(t, c).Aviso; a.Tipo != caso.tipo || a.Descuento != caso.descuento {
				t.Errorf("aviso = %+v; quiero %s por %d", a, caso.tipo, caso.descuento)
			}
		})
	}
}

// RF-84: después de «mostrado», el aviso vuelve marcado como ya mostrado.
func TestMontoRev_AvisoYaMostrado_RF84(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Casi", "NORMAL", 2_760_000, 1_000_000, mtCodYerba, 0)
	id := c.crearMonto(3_000_000, 500, nil)
	c.mtLeer(mtCodYerba, 1)
	if a := mtRevLeerAviso(t, c).Aviso; a.YaMostrado || a.OfertaID != id {
		t.Fatalf("antes = %+v", a)
	}
	if s, b := c.post("/api/caja/ofertas/aviso/mostrado", map[string]any{"oferta_id": id}); s >= 300 {
		t.Fatalf("mostrado = %d %s", s, b)
	}
	if a := mtRevLeerAviso(t, c).Aviso; !a.YaMostrado || a.Tipo != "MONTO" {
		t.Errorf("después = %+v", a)
	}
}

// RN-18 RF-33: partir un «2 por» en una venta con descuento por monto da en la previa el mismo 409 que al devolver.
func TestMontoRev_PreviaNoDejaPartirUn2Por(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Cajón", "NORMAL", 3_500_000, 1_000_000, mtCodYerba, 0)
	fideos := c.producto("Fideos", "NORMAL", 150_000, 70_000, mtCodAceite, 0)
	if s, b := c.post("/api/ofertas", ofertaBody("2 Fideos a $2.400", "CANTIDAD", []itemOf{{fideos, 1000, "ITEM"}},
		map[string]any{"precio_centavos": 240_000, "cantidad_minima": 2})); s != http.StatusCreated {
		t.Fatalf("2 por = %d %s", s, b)
	}
	c.crearMonto(3_000_000, 500, nil)
	c.mtLeer(mtCodYerba, 1)
	v := c.mtLeer(mtCodAceite, 2)
	if v.Descuento == nil {
		t.Fatalf("sin descuento por monto: %+v", v.Items)
	}
	c.cobrarEfectivo(v.Total)
	items := mtItems(v.lineas("Fideos")[0].ID, 1000)
	var error409 struct {
		Error struct{ Codigo, Mensaje string } `json:"error"`
	}
	s, _, b := c.previaDev(v.ID, false, items)
	if s != http.StatusConflict || json.Unmarshal(b, &error409) != nil || error409.Error.Codigo == "" {
		t.Fatalf("previa = %d %s; quiero 409", s, b)
	}
	s, b = c.post(fmt.Sprintf("/api/ventas/%d/devoluciones", v.ID), mtCuerpoDev("dos-por", false, items))
	if s != http.StatusConflict {
		t.Fatalf("devolución = %d %s; quiero 409", s, b)
	}
	errorHTTP(t, b, error409.Error.Codigo, error409.Error.Mensaje)
}

// RN-08 CP-144: débito + efectivo y se devuelve justo lo que hay en un medio: la previa llena primero el efectivo.
func TestMontoRev_PreviaEfectivoPrimero(t *testing.T) {
	e := armarCP136(t)
	c := e.c
	configurarFacturaC(t, c)
	if s, b := c.post("/api/cuentas-cobro", map[string]any{"cuit": "20123456786", "tipo": "MANUAL", "nombre": "Posnet",
		"admite_tarjeta": true, "pin": pinBueno}); s != http.StatusCreated {
		t.Fatalf("cuenta = %d %s", s, b)
	}
	cuenta := consultar(t, c.dir, "SELECT max(id) FROM cuenta_cobro")
	v := e.ticket()
	// $11.250 en efectivo (justo lo que da la devolución) y $20.000 con tarjeta de débito.
	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "TARJETA", "monto_centavos": 2_000_000, "cuenta_cobro_id": cuenta, "marca_tarjeta": "Visa", "cuotas": 1},
		{"medio": "EFECTIVO", "monto_centavos": 1_125_000, "efectivo_recibido_centavos": 1_125_000},
	}}); s != http.StatusOK {
		t.Fatalf("cobro = %d %s", s, b)
	}
	mtEsperarNC(t, c, v.ID, 11, 1) // la factura del pago con tarjeta
	s, b := c.post(fmt.Sprintf("/api/ventas/%d/devoluciones/previa", v.ID),
		map[string]any{"total": false, "items": mtItems(v.lineas("Aceite")[0].ID, 3000)})
	var p struct {
		Medios []struct {
			Medio string `json:"medio"`
			Monto int64  `json:"monto_centavos"`
		} `json:"medios"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &p) != nil || len(p.Medios) != 1 || p.Medios[0].Medio != "EFECTIVO" ||
		p.Medios[0].Monto != 1_125_000 {
		t.Errorf("previa = %d %s; quiero todo en efectivo", s, b)
	}
}

// RF-38 CP-144: la previa de una venta facturada avisa que sale Nota de Crédito; la de una sin factura, no.
func TestMontoRev_PreviaAvisaLaNotaDeCredito(t *testing.T) {
	for _, facturada := range []bool{true, false} {
		t.Run(fmt.Sprintf("facturada_%v", facturada), func(t *testing.T) {
			e := armarCP136(t)
			c := e.c
			configurarFacturaC(t, c)
			v := e.ticket()
			if s, b := c.pedir("PUT", "/api/caja/ticket/factura", map[string]any{"facturar": facturada}, c.origin); s != http.StatusOK {
				t.Fatalf("facturar = %d %s", s, b)
			}
			c.cobrarEfectivo(3_125_000)
			if facturada {
				mtEsperarNC(t, c, v.ID, 11, 1)
			}
			s, b := c.post(fmt.Sprintf("/api/ventas/%d/devoluciones/previa", v.ID),
				map[string]any{"total": false, "items": mtItems(v.lineas("Aceite")[0].ID, 3000)})
			var p struct {
				Monto int64 `json:"monto_centavos"`
				NC    *bool `json:"nota_credito"`
			}
			if s != http.StatusOK || json.Unmarshal(b, &p) != nil || p.Monto != 1_125_000 || p.NC == nil || *p.NC != facturada {
				t.Errorf("previa = %d %s; quiero nota_credito %v", s, b, facturada)
			}
		})
	}
}
