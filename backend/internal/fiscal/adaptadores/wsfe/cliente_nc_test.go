// RF-38, CP-11, RN-11, RN-10 @PC-3 (T-PC3-07, tanda 1): la Nota de Crédito C (tipo 13) en el cliente WSFE real,
// contra httptest (nunca ARCA). Usa los helpers de cliente_test.go.
//
// Contrato fijado: SolicitarCAE con SolicitudCAE.Asociado != nil agrega, DESPUÉS de <CondicionIVAReceptorId> y dentro de
// <FECAEDetRequest>, <CbtesAsoc><CbteAsoc><Tipo/><PtoVta/><Nro/><Cuit/><CbteFch/></CbteAsoc></CbtesAsoc> (orden del WSDL).
// ConsultarComprobante lee <CbtesAsoc> de ResultGet en ComprobanteARCA.Asociados (sin él, Asociados queda vacío).
package wsfe_test

import (
	"fmt"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/dominio"
)

// NC de $1.200,00 número 3 contra la Factura C 00001-00000008 del 10/12/2026 del CUIT emisor.
func solicitudNC() dominio.SolicitudCAE {
	return dominio.NuevaNotaCreditoC(1, 3, hoy, 96, 30111222, 120000, 0,
		dominio.CbteAsoc{Tipo: 11, PtoVta: 1, Nro: 8, Cuit: cuitWF, CbteFch: "20261210"})
}

// RF-38 CP-11 RN-11 @PC-3 "La NC lleva la factura asociada"
func TestSolicitarCAEConCbtesAsoc(t *testing.T) {
	r := okResp()
	r.Tipo, r.Desde, r.Hasta = "13", "3", "3"
	s := nuevoServidor(t, texto(200, r.xml()))
	resp, err := cliente(s).SolicitarCAE(t.Context(), auth, solicitudNC())
	if err != nil || resp.CAE != caeBueno {
		t.Fatalf("CAE = %q, error = %v", resp.CAE, err)
	}
	doc := s.body()
	igual(t, "FeCabReq", hijos(t, doc, "FeCabReq"), []string{"CantReg=1", "PtoVta=1", "CbteTipo=13"})
	igual(t, "FECAEDetRequest", hijos(t, doc, "FECAEDetRequest"), []string{
		"Concepto=1", "DocTipo=96", "DocNro=30111222", "CbteDesde=3", "CbteHasta=3", "CbteFch=20261211",
		"ImpTotal=1200.00", "ImpTotConc=0", "ImpNeto=1200.00", "ImpOpEx=0", "ImpTrib=0", "ImpIVA=0",
		"MonId=PES", "MonCotiz=1", "CondicionIVAReceptorId=5", "CbtesAsoc=",
	})
	igual(t, "CbtesAsoc", hijos(t, doc, "CbtesAsoc"), []string{"CbteAsoc="})
	igual(t, "CbteAsoc", hijos(t, doc, "CbteAsoc"), []string{"Tipo=11", "PtoVta=1", "Nro=8", "Cuit=" + cuitWF, "CbteFch=20261210"})
	for _, n := range []string{"CbtesAsoc", "CbteAsoc", "Tipo", "Nro", "Cuit"} {
		for _, ns := range elementos(t, doc, n) {
			if ns != nsFEV1 {
				t.Errorf("<%s> en el namespace %q; quiero %s", n, ns, nsFEV1)
			}
		}
	}
	if !strings.Contains(resp.RequestXML, "<CbtesAsoc>") || strings.Contains(resp.RequestXML, tokenWF) {
		t.Errorf("el XML guardado tiene que llevar CbtesAsoc y nunca el Token: %.200s", resp.RequestXML)
	}
}

// RF-38 @PC-3: una NC sin asociado ni sale (cero requests).
func TestSolicitarCAENCSinAsociadoNoSale(t *testing.T) {
	s := nuevoServidor(t, texto(200, okResp().xml()))
	sol := solicitudNC()
	sol.Asociado = nil
	if _, err := cliente(s).SolicitarCAE(t.Context(), auth, sol); err == nil {
		t.Fatal("esperaba error por falta de asociado")
	}
	if s.pedidos.Load() != 0 {
		t.Errorf("pedidos = %d; quiero 0", s.pedidos.Load())
	}
}

// RN-11 @PC-3: la Factura C no lleva CbtesAsoc (el pedido de siempre no cambia).
func TestSolicitarCAEFacturaSinCbtesAsoc(t *testing.T) {
	s := nuevoServidor(t, texto(200, okResp().xml()))
	if _, err := cliente(s).SolicitarCAE(t.Context(), auth, solicitud()); err != nil {
		t.Fatal(err)
	}
	if n := elementos(t, s.body(), "CbtesAsoc"); len(n) != 0 {
		t.Errorf("la Factura C no lleva <CbtesAsoc>, vino %v", n)
	}
}

func consultaNCResp(extra string) string {
	return strings.Replace(consultaResp("3", "1", extra), "<CbteTipo>11</CbteTipo>", "<CbteTipo>13</CbteTipo>", 1)
}

// RF-38 RN-10 @PC-3: FECompConsultar devuelve el asociado de la NC, para comparar antes de adoptar.
func TestConsultarLeeCbtesAsoc(t *testing.T) {
	asoc := `<CbtesAsoc><CbteAsoc><Tipo>11</Tipo><PtoVta>1</PtoVta><Nro>8</Nro><Cuit>` + cuitWF +
		`</Cuit><CbteFch>20261210</CbteFch></CbteAsoc></CbtesAsoc>`
	t.Run("con asociado", func(t *testing.T) {
		s := nuevoServidor(t, texto(200, consultaNCResp(asoc)))
		c, ok, err := cliente(s).ConsultarComprobante(t.Context(), auth, 1, 13, 3)
		if err != nil || !ok {
			t.Fatalf("ok=%v err=%v", ok, err)
		}
		quiero := []dominio.CbteAsoc{{Tipo: 11, PtoVta: 1, Nro: 8, Cuit: cuitWF, CbteFch: "20261210"}}
		if fmt.Sprint(c.Asociados) != fmt.Sprint(quiero) || c.CbteTipo != 13 {
			t.Errorf("Asociados = %+v, tipo %d; quiero %+v, 13", c.Asociados, c.CbteTipo, quiero)
		}
	})
	t.Run("sin asociado: lista vacía", func(t *testing.T) {
		s := nuevoServidor(t, texto(200, consultaNCResp("")))
		c, ok, err := cliente(s).ConsultarComprobante(t.Context(), auth, 1, 13, 3)
		if err != nil || !ok || len(c.Asociados) != 0 {
			t.Errorf("ok=%v err=%v Asociados=%+v; quiero ok y vacío", ok, err, c.Asociados)
		}
	})
	t.Run("la Factura C existente no cambia", func(t *testing.T) {
		s := nuevoServidor(t, texto(200, consultaResp("8", "1", "")))
		c, ok, err := cliente(s).ConsultarComprobante(t.Context(), auth, 1, 11, 8)
		if err != nil || !ok || len(c.Asociados) != 0 {
			t.Errorf("ok=%v err=%v Asociados=%+v", ok, err, c.Asociados)
		}
	})
}
