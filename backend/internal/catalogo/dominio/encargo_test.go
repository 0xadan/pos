// RF-78, HU-10, CP-108 (T-AND2-03): la cuenta de una compra encargada. Los casos los comparte el celular.
package dominio_test

import (
	"encoding/json"
	"os"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

func TestEncargo_VectoresCompartidos_HU10(t *testing.T) {
	b, err := os.ReadFile("../../../../testdata/compras/encargo.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Renglones []struct {
			Nombre   string
			Precio   int64 `json:"precio_bulto_centavos"`
			Unidades int64 `json:"unidades_por_bulto"`
			Cantidad int64 `json:"cantidad_milesimas"`
			Importe  int64 `json:"importe_centavos"`
		}
		Aumentos []struct {
			Nombre    string
			Precio    int64 `json:"precio_bulto_centavos"`
			Unidades  int64 `json:"unidades_por_bulto"`
			Ultimo    int64 `json:"ultimo_costo_centavos"`
			Desde     int64 `json:"consultar_desde_pb"`
			Variacion int64 `json:"variacion_pb"`
			Consultar bool
		}
		Bultos []struct {
			Nombre   string
			Tipo     string
			Cantidad int64 `json:"cantidad_milesimas"`
			Pack     int64 `json:"unidades_por_pack"`
			Bulto    int64 `json:"unidades_por_bulto"`
		}
	}
	if err := json.Unmarshal(b, &v); err != nil || len(v.Renglones) < 4 || len(v.Aumentos) < 6 || len(v.Bultos) < 4 {
		t.Fatalf("vectores = %+v, %v", v, err)
	}
	for _, c := range v.Renglones {
		if got, err := dominio.ImporteEncargo(dinero.Centavos(c.Precio), dinero.Milesimas(c.Cantidad), c.Unidades); err != nil || int64(got) != c.Importe {
			t.Errorf("%s = %d, %v; quiero %d", c.Nombre, got, err, c.Importe)
		}
	}
	for _, c := range v.Aumentos {
		got, consultar, err := dominio.AumentoEncargo(dinero.Centavos(c.Precio), dinero.Centavos(c.Ultimo), c.Unidades, dinero.PuntosBasicos(c.Desde))
		if err != nil || int64(got) != c.Variacion || consultar != c.Consultar {
			t.Errorf("%s = %d, %v, %v; quiero %d, %v", c.Nombre, got, consultar, err, c.Variacion, c.Consultar)
		}
	}
	for _, c := range v.Bultos {
		if got := dominio.UnidadesPorBulto(dominio.Tipo(c.Tipo), dinero.Milesimas(c.Cantidad), c.Pack); got != c.Bulto {
			t.Errorf("%s = %d; quiero %d", c.Nombre, got, c.Bulto)
		}
	}
}

func TestEncargo_ValidarRespuesta_RF78(t *testing.T) {
	aceite := dominio.ItemPedido{ID: 7, ProductoID: 1, Tipo: dominio.TipoNormal, Cantidad: 24_000, UnidadesPorPack: 12}
	queso := dominio.ItemPedido{ID: 8, ProductoID: 2, Tipo: dominio.TipoPesable, Cantidad: 4_500, UnidadesPorPack: 1}
	r := func(res dominio.ResultadoCompra, cant, uni, precio, otro int64) dominio.RespuestaCompra {
		return dominio.RespuestaCompra{Resultado: res, Cantidad: dinero.Milesimas(cant), UnidadesPorBulto: uni, PrecioBulto: dinero.Centavos(precio), ReemplazoID: otro}
	}
	for nombre, c := range map[string]struct {
		item dominio.ItemPedido
		r    dominio.RespuestaCompra
		bien bool
	}{
		"lo llevé":                   {aceite, r(dominio.CompraLlevado, 24_000, 12, 3_420_000, 0), true},
		"lo llevé con menos":         {aceite, r(dominio.CompraLlevado, 12_000, 12, 3_420_000, 0), false},
		"lo llevé sin precio":        {aceite, r(dominio.CompraLlevado, 24_000, 12, 0, 0), false},
		"otro bulto":                 {aceite, r(dominio.CompraLlevado, 24_000, 6, 3_420_000, 0), false},
		"llevé menos":                {aceite, r(dominio.CompraMenos, 12_000, 12, 3_420_000, 0), true},
		"llevé menos, medio bulto":   {aceite, r(dominio.CompraMenos, 6_000, 12, 3_420_000, 0), false},
		"llevé menos, todo":          {aceite, r(dominio.CompraMenos, 24_000, 12, 3_420_000, 0), false},
		"llevé menos, nada":          {aceite, r(dominio.CompraMenos, 0, 12, 3_420_000, 0), false},
		"menos kilos":                {queso, r(dominio.CompraMenos, 4_235, 1, 900_000, 0), true},
		"no había":                   {aceite, r(dominio.CompraNoHabia, 0, 12, 0, 0), true},
		"no había con cantidad":      {aceite, r(dominio.CompraNoHabia, 12_000, 12, 0, 0), false},
		"estaba caro, con precio":    {aceite, r(dominio.CompraCaro, 0, 12, 3_420_000, 0), true},
		"estaba caro, precio malo":   {aceite, r(dominio.CompraCaro, 0, 12, -1, 0), false},
		"llevé otro":                 {aceite, r(dominio.CompraReemplazo, 30_000, 15, 2_900_000, 9), true},
		"llevé otro, sin decir":      {aceite, r(dominio.CompraReemplazo, 30_000, 15, 2_900_000, 0), false},
		"llevé otro, el mismo":       {aceite, r(dominio.CompraReemplazo, 24_000, 12, 2_900_000, 1), false},
		"llevé otro, sin cantidad":   {aceite, r(dominio.CompraReemplazo, 0, 12, 2_900_000, 9), false},
		"reemplazo donde no va":      {aceite, r(dominio.CompraLlevado, 24_000, 12, 3_420_000, 9), false},
		"respuesta que no se conoce": {aceite, r("OTRA", 0, 12, 0, 0), false},
	} {
		if err := dominio.ValidarRespuesta(c.item, c.r); (err == nil) != c.bien {
			t.Errorf("%s: %v", nombre, err)
		}
	}
}

// CP-108: de $250.000,00 gastó $241.850,00 y vuelven $8.150,00. «Estaba caro» no suma aunque tenga precio.
func TestEncargo_Rendicion_CP108(t *testing.T) {
	e := dominio.Encargo{Efectivo: 25_000_000, Renglones: []dominio.RenglonEncargo{
		{Respuesta: &dominio.RespuestaCompra{Resultado: dominio.CompraLlevado, Cantidad: 24_000, UnidadesPorBulto: 12, PrecioBulto: 10_000_000}},
		{Respuesta: &dominio.RespuestaCompra{Resultado: dominio.CompraReemplazo, Cantidad: 1_000, UnidadesPorBulto: 1, PrecioBulto: 4_185_000}},
		{Respuesta: &dominio.RespuestaCompra{Resultado: dominio.CompraCaro, UnidadesPorBulto: 12, PrecioBulto: 3_420_000}},
		{},
	}}
	gastado, err := e.Gastado()
	if err != nil || gastado != 24_185_000 || e.Efectivo-gastado != 815_000 || e.Respondidos() != 3 {
		t.Errorf("gastado = %d, %v; respondidos %d", gastado, err, e.Respondidos())
	}
}

func TestMotivoReposicion_RF18(t *testing.T) {
	m := func(n int64) *dinero.Milesimas { x := dinero.Milesimas(n); return &x }
	for nombre, c := range map[string]struct {
		it     dominio.ItemReposicion
		quiero dominio.MotivoPedido
	}{
		"anotado se acabó":     {dominio.ItemReposicion{Anotado: &dominio.Faltante{Nivel: dominio.NivelAcabado}, StockMilesimas: m(9000)}, dominio.MotivoSeAcabo},
		"anotado queda poco":   {dominio.ItemReposicion{Anotado: &dominio.Faltante{Nivel: dominio.NivelPoco}, StockMilesimas: m(0)}, dominio.MotivoQuedaPoco},
		"sin stock":            {dominio.ItemReposicion{StockMilesimas: m(0), StockMinimoMilesimas: m(5000)}, dominio.MotivoSeAcabo},
		"en el mínimo":         {dominio.ItemReposicion{StockMilesimas: m(5000), StockMinimoMilesimas: m(5000)}, dominio.MotivoQuedaPoco},
		"sobre el mínimo":      {dominio.ItemReposicion{StockMilesimas: m(5001), StockMinimoMilesimas: m(5000)}, dominio.MotivoSeVende},
		"sin control de stock": {dominio.ItemReposicion{Vendido: 3000}, dominio.MotivoSeVende},
	} {
		if got := c.it.Motivo(); got != c.quiero {
			t.Errorf("%s = %s; quiero %s", nombre, got, c.quiero)
		}
	}
}
