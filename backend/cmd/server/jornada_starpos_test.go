// T-PC6-10 (Tanda 2): repetición completa de una jornada exportada de StarPOS
// contra el servidor HTTP real (run con SQLite temporal y adaptadores falsos).
// doc 1.6, RN-22, RF-20, RF-60, RF-49, RF-59, RF-77, RN-21, RNF-12.
package main

import (
	"bytes"
	"cmp"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/fiscal/certprueba"
	"pos/backend/internal/shared/dinero"
)

type cfgEquivalenciasStarPOS struct {
	Equivalencias struct {
		Prefijos map[string]string `json:"prefijos"`
		Exactos  map[string]string `json:"exactos"`
	} `json:"equivalencias"`
}

type productoCatalogoAPI struct {
	ID                  int64   `json:"id"`
	Referencia          *string `json:"referencia"`
	Nombre              string  `json:"nombre"`
	Marca               *string `json:"marca"`
	CategoriaID         int64   `json:"categoria_id"`
	ProveedorID         *int64  `json:"proveedor_id"`
	Tipo                string  `json:"tipo"`
	CodigoGenerico      *string `json:"codigo_generico"`
	PLU                 *int64  `json:"plu"`
	CostoCentavos       int64   `json:"costo_centavos"`
	PrecioVentaCentavos *int64  `json:"precio_venta_centavos"`
	PrecioKgCentavos    *int64  `json:"precio_kg_centavos"`
	MargenEstimadoPB    *int64  `json:"margen_estimado_pb"`
	CodigoPrincipal     *string `json:"codigo_principal"`
}

type productoPayloadAPI struct {
	Referencia          *string `json:"referencia"`
	Nombre              string  `json:"nombre"`
	Marca               *string `json:"marca"`
	CategoriaID         int64   `json:"categoria_id"`
	ProveedorID         *int64  `json:"proveedor_id"`
	Tipo                string  `json:"tipo"`
	CodigoGenerico      *string `json:"codigo_generico"`
	PLU                 *int64  `json:"plu"`
	CostoCentavos       int64   `json:"costo_centavos"`
	PrecioVentaCentavos *int64  `json:"precio_venta_centavos"`
	PrecioKgCentavos    *int64  `json:"precio_kg_centavos"`
	MargenEstimadoPB    *int64  `json:"margen_estimado_pb"`
}

type codigoPayloadAPI struct {
	Codigo             string `json:"codigo"`
	UnidadesPorPack    int64  `json:"unidades_por_pack"`
	PrecioPackCentavos *int64 `json:"precio_pack_centavos"`
}

type productoResuelto struct {
	ID              int64
	CodigoEscaneado string
	PuedeEscanear   bool
}

type ticketVentaRespAPI struct {
	Venta *struct {
		ID                 int64  `json:"id"`
		NumeroTicket       int64  `json:"numero_ticket"`
		TotalFinalCentavos int64  `json:"total_final_centavos"`
		Estado             string `json:"estado"`
		Items              []struct {
			ID                int64  `json:"id"`
			ProductoID        *int64 `json:"producto_id"`
			Tipo              string `json:"tipo"`
			CantidadMilesimas int64  `json:"cantidad_milesimas"`
			ImporteCentavos   int64  `json:"importe_centavos"`
		} `json:"items"`
	} `json:"venta"`
}

type cierreZRespAPI struct {
	TurnoID                  int64 `json:"turno_id"`
	EsperadoEfectivoCentavos int64 `json:"esperado_efectivo_centavos"`
	ContadoEfectivoCentavos  int64 `json:"contado_efectivo_centavos"`
	DiferenciaCentavos       int64 `json:"diferencia_centavos"`
	Resumen                  struct {
		CantidadVentas    int   `json:"cantidad_ventas"`
		FondoFijoCentavos int64 `json:"fondo_fijo_centavos"`
		VentasPorMedio    []struct {
			Medio         string `json:"medio"`
			MontoCentavos int64  `json:"monto_centavos"`
		} `json:"ventas_por_medio"`
		VentasPorCuenta []struct {
			CuentaCobroID int64  `json:"cuenta_cobro_id"`
			CuentaNombre  string `json:"cuenta_nombre"`
			MontoCentavos int64  `json:"monto_centavos"`
		} `json:"ventas_por_cuenta"`
	} `json:"resumen"`
}

func leerEquivalenciasStarPOS(t *testing.T, dirConfig string) cfgEquivalenciasStarPOS {
	t.Helper()
	ruta := filepath.Join(raizRepo, "config", "importador_starpos.json")
	raw, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("leer %s: %v", ruta, err)
	}
	if err := os.WriteFile(filepath.Join(dirConfig, "importador_starpos.json"), raw, 0o600); err != nil {
		t.Fatalf("copiar importador_starpos.json: %v", err)
	}
	var cfg cfgEquivalenciasStarPOS
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("parsear importador_starpos.json: %v", err)
	}
	return cfg
}

func resolverGenericoStarPOS(cfg cfgEquivalenciasStarPOS, codBarra, idArt string) (string, bool) {
	for _, candidato := range []string{strings.TrimSpace(codBarra), strings.TrimSpace(idArt)} {
		if candidato == "" {
			continue
		}
		if g, ok := cfg.Equivalencias.Exactos[candidato]; ok {
			return g, true
		}
		if len(candidato) == 2 && candidato[0] == '0' && candidato[1] >= '1' && candidato[1] <= '9' {
			return candidato, true
		}
		prefijos := make([]string, 0, len(cfg.Equivalencias.Prefijos))
		for p := range cfg.Equivalencias.Prefijos {
			prefijos = append(prefijos, p)
		}
		slices.SortFunc(prefijos, func(a, b string) int {
			return cmp.Or(cmp.Compare(len(b), len(a)), cmp.Compare(a, b))
		})
		for _, pref := range prefijos {
			if strings.HasPrefix(candidato, pref) {
				return cfg.Equivalencias.Prefijos[pref], true
			}
		}
	}
	return "", false
}

func nombreValidoProducto(desc, fallback string) string {
	s := strings.TrimSpace(desc)
	if s == "" {
		s = fallback
	}
	if s == "" {
		s = "Producto StarPOS"
	}
	if utf8.RuneCountInString(s) > 100 {
		runes := []rune(s)
		s = string(runes[:100])
	}
	return s
}

func categoriaGeneralID(t *testing.T, c clienteAPI) int64 {
	t.Helper()
	s, b := c.pedir("GET", "/api/rubros", nil, nil)
	if s != http.StatusOK {
		t.Fatalf("GET /api/rubros = %d %s", s, b)
	}
	var rubros []struct {
		ID     int64  `json:"id"`
		Nombre string `json:"nombre"`
	}
	if err := json.Unmarshal(b, &rubros); err != nil || len(rubros) == 0 {
		t.Fatalf("rubros = %s (%v)", b, err)
	}
	rubroID := rubros[0].ID
	for _, r := range rubros {
		if r.Nombre == "Almacén" {
			rubroID = r.ID
			break
		}
	}
	s, b = c.pedir("GET", fmt.Sprintf("/api/categorias?rubro_id=%d", rubroID), nil, nil)
	if s != http.StatusOK {
		t.Fatalf("GET /api/categorias = %d %s", s, b)
	}
	var cats []struct {
		ID     int64  `json:"id"`
		Nombre string `json:"nombre"`
	}
	if err := json.Unmarshal(b, &cats); err != nil || len(cats) == 0 {
		t.Fatalf("categorias = %s (%v)", b, err)
	}
	return cats[0].ID
}

func listarCatalogoCompleto(t *testing.T, c clienteAPI) []productoCatalogoAPI {
	t.Helper()
	var todos []productoCatalogoAPI
	var desde int64
	for {
		s, b := c.pedir("GET", fmt.Sprintf("/api/productos?limite=500&desde_id=%d", desde), nil, nil)
		if s != http.StatusOK {
			t.Fatalf("GET /api/productos = %d %s", s, b)
		}
		var pagina []productoCatalogoAPI
		if err := json.Unmarshal(b, &pagina); err != nil {
			t.Fatalf("parsear /api/productos: %v", err)
		}
		todos = append(todos, pagina...)
		if len(pagina) < 500 {
			break
		}
		desde = pagina[len(pagina)-1].ID
	}
	return todos
}

func productoTieneCodigo(t *testing.T, c clienteAPI, prodID int64, codigo string) bool {
	t.Helper()
	s, b := c.pedir("GET", fmt.Sprintf("/api/productos/%d/codigos", prodID), nil, nil)
	if s != http.StatusOK {
		t.Fatalf("GET /api/productos/%d/codigos = %d %s", prodID, s, b)
	}
	var cods []struct {
		Codigo string `json:"codigo"`
	}
	if err := json.Unmarshal(b, &cods); err != nil {
		t.Fatalf("parsear códigos producto %d: %v", prodID, err)
	}
	for _, cd := range cods {
		if cd.Codigo == codigo {
			return true
		}
	}
	return false
}

func esperarOutboxDrenado(t *testing.T, dir string) {
	t.Helper()
	ruta := "file:" + filepath.Join(dir, "pos.db") + "?mode=ro&_pragma=busy_timeout(1000)"
	c, err := sql.Open("sqlite", ruta)
	if err != nil {
		t.Fatalf("abrir SQLite RO: %v", err)
	}
	defer c.Close()

	esperarQue(t, "drenado completo del outbox", func() bool {
		var pend, errs int
		if err := c.QueryRowContext(t.Context(), `
			SELECT
				count(*) FILTER (WHERE estado IN ('PENDIENTE', 'EN_PROCESO')),
				count(*) FILTER (WHERE estado = 'ERROR')
			FROM outbox`).Scan(&pend, &errs); err != nil {
			return false
		}
		if errs > 0 {
			t.Fatalf("outbox tiene %d filas en ERROR mientras drena", errs)
		}
		return pend == 0
	})
}

func reproducirJornadaStarPOS(t *testing.T, arch archivosJornadaStarPOS) {
	t.Helper()

	j, err := parsearJornadaStarPOS(arch)
	if err != nil {
		t.Fatalf("parsearJornadaStarPOS: %v", err)
	}
	if len(j.Ventas) == 0 {
		t.Fatalf("jornada sin ventas")
	}

	env, dir := envMigrada(t)
	env["POS_IMPRESORA"] = "falso"
	env["POS_MP"] = "falso"
	env["POS_ARCA"] = "falso"
	env["POS_EAN"] = "falso"
	env["POS_DRIVE"] = "falso"
	env["POS_LLM"] = "falso"
	cfgEquiv := leerEquivalenciasStarPOS(t, env["POS_DIR_CONFIG"])
	fijarPINPrevio(t, env)

	e := arrancar(t, env)
	apagado := false
	t.Cleanup(func() {
		if !apagado {
			apagar(t, e)
		}
	})
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 10 * time.Second}, cookie: sembrarSesion(t, dir)}
	origin := map[string]string{"Origin": "http://" + e.addr}

	// 1) Importar catálogo StarPOS si el archivo existe.
	if arch.Articulos != "" {
		artBytes, err := os.ReadFile(arch.Articulos)
		if err != nil {
			t.Fatalf("leer %s: %v", arch.Articulos, err)
		}
		s, b := c.pedirMultipart("/api/catalogo/importar/starpos", filepath.Base(arch.Articulos), artBytes, "", origin)
		if s != http.StatusOK {
			t.Fatalf("POST /api/catalogo/importar/starpos = %d %s", s, b)
		}
	}

	// 2) Validar consistencia de precios de líneas no genéricas y preparar catálogo.
	catDefault := categoriaGeneralID(t, c)
	catalogo := listarCatalogoCompleto(t, c)
	porCodigo := make(map[string]*productoCatalogoAPI, len(catalogo))
	porRef := make(map[string]*productoCatalogoAPI, len(catalogo))
	porGenerico := make(map[string]*productoCatalogoAPI, 10)
	for i := range catalogo {
		p := &catalogo[i]
		if p.CodigoPrincipal != nil && *p.CodigoPrincipal != "" {
			porCodigo[*p.CodigoPrincipal] = p
		}
		if p.Referencia != nil && *p.Referencia != "" {
			porRef[*p.Referencia] = p
		}
		if p.CodigoGenerico != nil && *p.CodigoGenerico != "" {
			porGenerico[*p.CodigoGenerico] = p
		}
	}

	preciosPorClave := make(map[string]dinero.Centavos)
	resueltos := make(map[string]productoResuelto)

	for _, v := range j.Ventas {
		for _, l := range v.Lineas {
			if l.CantidadEntera <= 0 || l.CantidadMilesimas%1000 != 0 || l.PrecioUnitarioCentavos <= 0 {
				t.Fatalf("venta %s línea %d: cantidad/precio no entero (milesimas=%d, unit=%d)",
					v.NroComp, l.NroLinea, l.CantidadMilesimas, l.PrecioUnitarioCentavos)
			}
			if gen, esGen := resolverGenericoStarPOS(cfgEquiv, l.CodBarra, l.IDArticulo); esGen {
				if porGenerico[gen] == nil {
					margen := int64(3000)
					s, b := c.pedir("POST", "/api/productos", productoPayloadAPI{
						Nombre:           "Genérico " + gen,
						CategoriaID:      catDefault,
						Tipo:             string(dominio.TipoPrecioLibre),
						CodigoGenerico:   &gen,
						MargenEstimadoPB: &margen,
					}, origin)
					if s != http.StatusCreated {
						t.Fatalf("alta genérico %s = %d %s", gen, s, b)
					}
					var creado productoCatalogoAPI
					if err := json.Unmarshal(b, &creado); err != nil {
						t.Fatal(err)
					}
					porGenerico[gen] = &creado
				}
				continue
			}

			clave := l.CodBarra
			if clave == "" {
				clave = "ref:" + l.IDArticulo
			}
			if prev, visto := preciosPorClave[clave]; visto {
				if prev != l.PrecioUnitarioCentavos {
					t.Fatalf("código %q con precios distintos en la jornada: %d vs %d", clave, prev, l.PrecioUnitarioCentavos)
				}
				continue
			}
			preciosPorClave[clave] = l.PrecioUnitarioCentavos

			codValido := l.CodBarra != "" && dominio.ValidarCodigoBarra(l.CodBarra) == nil

			var prod *productoCatalogoAPI
			if l.CodBarra != "" {
				prod = porCodigo[l.CodBarra]
			}
			if prod == nil && l.IDArticulo != "" {
				prod = porRef[l.IDArticulo]
			}

			if prod != nil {
				if prod.Tipo != string(dominio.TipoNormal) {
					t.Fatalf("producto %d (%q) encontrado con tipo=%s; esperaba NORMAL", prod.ID, clave, prod.Tipo)
				}
				precioTarget := int64(l.PrecioUnitarioCentavos)
				if prod.PrecioVentaCentavos == nil || *prod.PrecioVentaCentavos != precioTarget {
					s, b := c.pedir("PUT", fmt.Sprintf("/api/productos/%d", prod.ID), productoPayloadAPI{
						Referencia:          prod.Referencia,
						Nombre:              prod.Nombre,
						Marca:               prod.Marca,
						CategoriaID:         prod.CategoriaID,
						ProveedorID:         prod.ProveedorID,
						Tipo:                prod.Tipo,
						CodigoGenerico:      prod.CodigoGenerico,
						PLU:                 prod.PLU,
						CostoCentavos:       prod.CostoCentavos,
						PrecioVentaCentavos: &precioTarget,
						PrecioKgCentavos:    prod.PrecioKgCentavos,
						MargenEstimadoPB:    prod.MargenEstimadoPB,
					}, origin)
					if s != http.StatusOK {
						t.Fatalf("PUT /api/productos/%d = %d %s", prod.ID, s, b)
					}
					var act productoCatalogoAPI
					if err := json.Unmarshal(b, &act); err != nil {
						t.Fatal(err)
					}
					*prod = act
				}
				if codValido && porCodigo[l.CodBarra] == nil && !productoTieneCodigo(t, c, prod.ID, l.CodBarra) {
					s, b := c.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", prod.ID), codigoPayloadAPI{
						Codigo:          l.CodBarra,
						UnidadesPorPack: 1,
					}, origin)
					if s != http.StatusCreated {
						t.Fatalf("POST /api/productos/%d/codigos (%s) = %d %s", prod.ID, l.CodBarra, s, b)
					}
					porCodigo[l.CodBarra] = prod
				}
			} else {
				var refPtr *string
				if l.IDArticulo != "" && dominio.ValidarReferencia(l.IDArticulo) == nil && porRef[l.IDArticulo] == nil {
					r := l.IDArticulo
					refPtr = &r
				}
				precioTarget := int64(l.PrecioUnitarioCentavos)
				s, b := c.pedir("POST", "/api/productos", productoPayloadAPI{
					Referencia:          refPtr,
					Nombre:              nombreValidoProducto(l.Descripcion, l.CodBarra),
					CategoriaID:         catDefault,
					Tipo:                string(dominio.TipoNormal),
					PrecioVentaCentavos: &precioTarget,
				}, origin)
				if s != http.StatusCreated {
					t.Fatalf("POST /api/productos (%s) = %d %s", clave, s, b)
				}
				var creado productoCatalogoAPI
				if err := json.Unmarshal(b, &creado); err != nil {
					t.Fatal(err)
				}
				prod = &creado
				if creado.Referencia != nil {
					porRef[*creado.Referencia] = prod
				}
				if codValido {
					s, b := c.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", prod.ID), codigoPayloadAPI{
						Codigo:          l.CodBarra,
						UnidadesPorPack: 1,
					}, origin)
					if s != http.StatusCreated {
						t.Fatalf("POST /api/productos/%d/codigos (%s) = %d %s", prod.ID, l.CodBarra, s, b)
					}
					porCodigo[l.CodBarra] = prod
				}
			}

			resueltos[clave] = productoResuelto{
				ID:              prod.ID,
				CodigoEscaneado: l.CodBarra,
				PuedeEscanear:   codValido,
			}
		}
	}

	// 3) Configurar entorno fiscal fake (CUIT + PV 1 + certprueba, sin filas en CUIT_RUBRO),
	// cuenta MP manual (admite_qr: true) y cliente "Vale Ofertas" (limite_centavos: 0).
	const cuitPrueba = "20123456786"
	if s, b := c.pedir("POST", "/api/cuits", map[string]any{
		"cuit": cuitPrueba, "razon_social": "Almacén StarPOS", "pin": pinBueno,
	}, origin); s != http.StatusCreated {
		t.Fatalf("POST /api/cuits = %d %s", s, b)
	}
	if s, b := c.pedir("PUT", "/api/fiscal/cuits/"+cuitPrueba, map[string]any{
		"domicilio":          "Calle Falsa 123",
		"inicio_actividades": "2020-01-01",
		"iibb":               "901-000001-0",
		"punto_venta":        1,
		"categoria":          "C",
		"pin":                pinBueno,
	}, origin); s != http.StatusOK {
		t.Fatalf("PUT /api/fiscal/cuits = %d %s", s, b)
	}
	par, err := certprueba.Generar(cuitPrueba, time.Now().AddDate(0, 0, 200))
	if err != nil {
		t.Fatalf("certprueba.Generar: %v", err)
	}
	if s, b := c.pedir("POST", "/api/fiscal/cuits/"+cuitPrueba+"/certificado", map[string]any{
		"cert_pem":  string(par.CertPEM),
		"clave_pem": string(par.ClavePEM),
		"pin":       pinBueno,
	}, origin); s != http.StatusOK {
		t.Fatalf("POST /api/fiscal/cuits/certificado = %d %s", s, b)
	}

	sCuenta, bCuenta := c.pedir("POST", "/api/cuentas-cobro", map[string]any{
		"cuit": cuitPrueba, "tipo": "MANUAL", "nombre": "MP Mostrador", "admite_qr": true, "pin": pinBueno,
	}, origin)
	if sCuenta != http.StatusCreated {
		t.Fatalf("POST /api/cuentas-cobro = %d %s", sCuenta, bCuenta)
	}
	var cuentaResp struct {
		Cuenta struct {
			ID int64 `json:"id"`
		} `json:"cuenta"`
	}
	if err := json.Unmarshal(bCuenta, &cuentaResp); err != nil || cuentaResp.Cuenta.ID <= 0 {
		t.Fatalf("parsear cuenta = %s (%v)", bCuenta, err)
	}
	cuentaMPID := cuentaResp.Cuenta.ID

	sCli, bCli := c.pedir("POST", "/api/clientes", map[string]any{
		"nombre": "Vale Ofertas", "limite_centavos": 0,
	}, origin)
	if sCli != http.StatusCreated {
		t.Fatalf("POST /api/clientes = %d %s", sCli, bCli)
	}
	var cliResp struct {
		Cliente struct {
			ID int64 `json:"id"`
		} `json:"cliente"`
	}
	if err := json.Unmarshal(bCli, &cliResp); err != nil || cliResp.Cliente.ID <= 0 {
		t.Fatalf("parsear cliente = %s (%v)", bCli, err)
	}
	clienteValeID := cliResp.Cliente.ID

	// 4) Abrir turno con fondo_fijo_centavos = 2_000_000 ($20.000,00).
	const fondoFijoCentavos int64 = 2_000_000
	if s, b := c.pedir("POST", "/api/caja/turno/apertura", map[string]any{
		"fondo_fijo_centavos": fondoFijoCentavos,
	}, origin); s != http.StatusCreated {
		t.Fatalf("POST /api/caja/turno/apertura = %d %s", s, b)
	}

	// 5) Reproducir cada venta en orden.
	var (
		cantidadPagosQR   int
		cantidadVentasMP  int
		sumaVentasConfirm int64
	)

	for _, v := range j.Ventas {
		var ultimoResp ticketVentaRespAPI
		conteoNoGen := make(map[int64]int)
		sumCantNoGen := make(map[int64]int64)

		for _, l := range v.Lineas {
			var bTicket []byte
			if gen, esGen := resolverGenericoStarPOS(cfgEquiv, l.CodBarra, l.IDArticulo); esGen {
				s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
					"codigo":           gen,
					"origen":           "teclado",
					"multiplicador":    l.CantidadEntera,
					"importe_centavos": int64(l.PrecioUnitarioCentavos),
				}, origin)
				if s != http.StatusOK {
					t.Fatalf("venta %s línea %d (genérico %s): %d %s", v.NroComp, l.NroLinea, gen, s, b)
				}
				bTicket = b
			} else {
				clave := l.CodBarra
				if clave == "" {
					clave = "ref:" + l.IDArticulo
				}
				pr, ok := resueltos[clave]
				if !ok {
					t.Fatalf("venta %s línea %d: producto %q no resuelto", v.NroComp, l.NroLinea, clave)
				}
				conteoNoGen[pr.ID]++
				sumCantNoGen[pr.ID] += int64(l.CantidadMilesimas)

				if pr.PuedeEscanear {
					s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
						"codigo":        pr.CodigoEscaneado,
						"origen":        "lector",
						"multiplicador": l.CantidadEntera,
					}, origin)
					if s != http.StatusOK {
						t.Fatalf("venta %s línea %d (escanear %s): %d %s", v.NroComp, l.NroLinea, pr.CodigoEscaneado, s, b)
					}
					bTicket = b
				} else {
					s, b := c.pedir("POST", "/api/caja/ticket/productos", map[string]any{
						"producto_id":   pr.ID,
						"multiplicador": l.CantidadEntera,
					}, origin)
					if s != http.StatusOK {
						t.Fatalf("venta %s línea %d (producto_id %d): %d %s", v.NroComp, l.NroLinea, pr.ID, s, b)
					}
					bTicket = b
				}
			}

			if err := json.Unmarshal(bTicket, &ultimoResp); err != nil || ultimoResp.Venta == nil {
				t.Fatalf("venta %s línea %d: parsear ticket = %s (%v)", v.NroComp, l.NroLinea, bTicket, err)
			}
		}

		// RF-60: comprobar agrupación explícita cuando hay líneas repetidas del mismo producto no genérico.
		hayRepetidoNoGen := false
		for prodID, veces := range conteoNoGen {
			if veces < 2 {
				continue
			}
			hayRepetidoNoGen = true
			hallados := 0
			var sumaMil int64
			for _, it := range ultimoResp.Venta.Items {
				if it.ProductoID != nil && *it.ProductoID == prodID {
					hallados++
					sumaMil += it.CantidadMilesimas
				}
			}
			if hallados != 1 || sumaMil != sumCantNoGen[prodID] {
				t.Fatalf("venta %s RF-60 producto %d: items=%d (quiero 1), milesimas=%d (quiero %d)",
					v.NroComp, prodID, hallados, sumaMil, sumCantNoGen[prodID])
			}
		}
		if hayRepetidoNoGen && len(ultimoResp.Venta.Items) >= len(v.Lineas) {
			t.Fatalf("venta %s RF-60: ticket tiene %d líneas, CSV tiene %d; esperaba agrupación",
				v.NroComp, len(ultimoResp.Venta.Items), len(v.Lineas))
		}

		if ultimoResp.Venta.TotalFinalCentavos != int64(v.TotalCentavos) {
			t.Fatalf("venta %s total ticket antes de cobrar = %d; quiero %d",
				v.NroComp, ultimoResp.Venta.TotalFinalCentavos, v.TotalCentavos)
		}

		tieneVale := false
		tieneMP := false
		tramos := make([]map[string]any, 0, len(v.Pagos))
		for _, p := range v.Pagos {
			switch p.DescMedio {
			case "EFECTIVO":
				tramos = append(tramos, map[string]any{
					"medio":                      "EFECTIVO",
					"monto_centavos":             int64(p.TotalCentavos),
					"efectivo_recibido_centavos": int64(p.TotalCentavos),
				})
			case "MERCADO PAGO":
				tieneMP = true
				cantidadPagosQR++
				tramos = append(tramos, map[string]any{
					"medio":           "QR",
					"monto_centavos":  int64(p.TotalCentavos),
					"cuenta_cobro_id": cuentaMPID,
				})
			case "VALE OFERTAS":
				tieneVale = true
				tramos = append(tramos, map[string]any{
					"medio":          "FIADO",
					"monto_centavos": int64(p.TotalCentavos),
				})
			default:
				t.Fatalf("venta %s: medio no soportado %q", v.NroComp, p.DescMedio)
			}
		}
		if tieneMP {
			cantidadVentasMP++
		}
		if tieneVale {
			if s, b := c.pedir("POST", "/api/caja/ticket/cliente", map[string]any{
				"cliente_id": clienteValeID,
			}, origin); s != http.StatusOK {
				t.Fatalf("venta %s asignar Vale Ofertas = %d %s", v.NroComp, s, b)
			}
		}

		sCob, bCob := c.pedir("POST", "/api/caja/ticket/cobrar", map[string]any{
			"pagos": tramos,
		}, origin)
		if sCob != http.StatusOK {
			t.Fatalf("venta %s cobrar = %d %s", v.NroComp, sCob, bCob)
		}
		var cobResp struct {
			Venta struct {
				TotalFinalCentavos int64  `json:"total_final_centavos"`
				Estado             string `json:"estado"`
			} `json:"venta"`
			VueltoCentavos int64 `json:"vuelto_centavos"`
		}
		if err := json.Unmarshal(bCob, &cobResp); err != nil {
			t.Fatalf("venta %s parsear cobro: %v", v.NroComp, err)
		}
		if cobResp.Venta.Estado != "Confirmada" ||
			cobResp.Venta.TotalFinalCentavos != int64(v.TotalCentavos) ||
			cobResp.VueltoCentavos != 0 {
			t.Fatalf("venta %s cobro = %+v; quiero Confirmada, total %d, vuelto 0",
				v.NroComp, cobResp, v.TotalCentavos)
		}
		sumaVentasConfirm += cobResp.Venta.TotalFinalCentavos
	}

	if sumaVentasConfirm != int64(j.TotalCentavos) {
		t.Fatalf("suma ventas confirmadas = %d; quiero %d", sumaVentasConfirm, j.TotalCentavos)
	}

	// 6) Esperar drenado completo del outbox tras las ventas y verificar comprobante_fiscal.
	esperarOutboxDrenado(t, dir)

	// RF-55 (auditoría M174): se imprime una factura; con POS_ARCA=falso tiene que llevar la leyenda de prueba.
	var ventaFact, compFact int64
	if err := abrirBase(t, dir).Lector().QueryRowContext(t.Context(),
		`SELECT venta_id, id FROM comprobante_fiscal WHERE estado = 'FacturadaCAE' ORDER BY id LIMIT 1`).Scan(&ventaFact, &compFact); err != nil {
		t.Fatal(err)
	}
	if s, b := c.pedir("POST", fmt.Sprintf("/api/ventas/%d/comprobantes/%d/imprimir", ventaFact, compFact), nil, origin); s/100 != 2 {
		t.Fatalf("imprimir la factura = %d %s", s, b)
	}

	// 7) Ejecutar Cierre X, previa Z y Cierre Z declarando contado = fondo_fijo + total_efectivo_csv.
	if s, b := c.pedir("POST", "/api/caja/turno/cierre-x", map[string]any{"imprimir": true}, origin); s != http.StatusOK {
		t.Fatalf("POST /api/caja/turno/cierre-x = %d %s", s, b)
	}

	totalEfectivoCSV := int64(j.TotalesPorMedio["EFECTIVO"])
	totalMPCSV := int64(j.TotalesPorMedio["MERCADO PAGO"])
	totalValeCSV := int64(j.TotalesPorMedio["VALE OFERTAS"])
	contado := fondoFijoCentavos + totalEfectivoCSV

	sPrev, bPrev := c.pedir("POST", "/api/caja/turno/cierre-z/previa", map[string]any{
		"contado_efectivo_centavos": contado,
	}, origin)
	if sPrev != http.StatusOK {
		t.Fatalf("POST /api/caja/turno/cierre-z/previa = %d %s", sPrev, bPrev)
	}
	var previa struct {
		EsperadoEfectivoCentavos int64 `json:"esperado_efectivo_centavos"`
		DiferenciaCentavos       int64 `json:"diferencia_centavos"`
	}
	if err := json.Unmarshal(bPrev, &previa); err != nil {
		t.Fatal(err)
	}
	if previa.EsperadoEfectivoCentavos != contado || previa.DiferenciaCentavos != 0 {
		t.Fatalf("previa Z = %+v; quiero esperado=%d diferencia=0", previa, contado)
	}

	sZ, bZ := c.pedir("POST", "/api/caja/turno/cierre-z", map[string]any{
		"contado_efectivo_centavos": contado,
		"esperado_visto_centavos":   previa.EsperadoEfectivoCentavos,
	}, origin)
	if sZ != http.StatusOK {
		t.Fatalf("POST /api/caja/turno/cierre-z = %d %s", sZ, bZ)
	}
	var zResp cierreZRespAPI
	if err := json.Unmarshal(bZ, &zResp); err != nil {
		t.Fatalf("parsear cierre Z: %v", err)
	}

	if zResp.Resumen.CantidadVentas != len(j.Ventas) {
		t.Errorf("Cierre Z CantidadVentas = %d; quiero %d", zResp.Resumen.CantidadVentas, len(j.Ventas))
	}
	if zResp.Resumen.FondoFijoCentavos != fondoFijoCentavos {
		t.Errorf("Cierre Z FondoFijo = %d; quiero %d", zResp.Resumen.FondoFijoCentavos, fondoFijoCentavos)
	}
	if zResp.EsperadoEfectivoCentavos != contado || zResp.DiferenciaCentavos != 0 {
		t.Errorf("Cierre Z esperado=%d diferencia=%d; quiero esperado=%d diferencia=0",
			zResp.EsperadoEfectivoCentavos, zResp.DiferenciaCentavos, contado)
	}

	porMedioZ := make(map[string]int64, len(zResp.Resumen.VentasPorMedio))
	var totalMediosZ int64
	for _, m := range zResp.Resumen.VentasPorMedio {
		porMedioZ[m.Medio] += m.MontoCentavos
		totalMediosZ += m.MontoCentavos
	}
	if porMedioZ["EFECTIVO"] != totalEfectivoCSV {
		t.Errorf("Cierre Z EFECTIVO = %d; quiero %d", porMedioZ["EFECTIVO"], totalEfectivoCSV)
	}
	if porMedioZ["QR"] != totalMPCSV {
		t.Errorf("Cierre Z QR = %d; quiero %d", porMedioZ["QR"], totalMPCSV)
	}
	if porMedioZ["FIADO"] != totalValeCSV {
		t.Errorf("Cierre Z FIADO = %d; quiero %d", porMedioZ["FIADO"], totalValeCSV)
	}
	if totalMediosZ != int64(j.TotalCentavos) {
		t.Errorf("Cierre Z total ventas_por_medio = %d; quiero %d", totalMediosZ, j.TotalCentavos)
	}

	var cuentaMPZ, totalCuentasZ int64
	for _, vc := range zResp.Resumen.VentasPorCuenta {
		if vc.CuentaCobroID == cuentaMPID {
			cuentaMPZ += vc.MontoCentavos
		}
		totalCuentasZ += vc.MontoCentavos
	}
	if cuentaMPZ != totalMPCSV {
		t.Errorf("Cierre Z ventas_por_cuenta MP = %d; quiero %d", cuentaMPZ, totalMPCSV)
	}
	if totalCuentasZ != totalMPCSV {
		t.Errorf("Cierre Z total ventas_por_cuenta = %d; quiero %d", totalCuentasZ, totalMPCSV)
	}

	// Esperar drenado del outbox incluyendo CIERRE_X / CIERRE_Z antes de apagar.
	esperarOutboxDrenado(t, dir)
	apagar(t, e)
	apagado = true

	// 8) Verificaciones finales en SQLite: outbox, comprobante_fiscal y LOG_AUDITORIA (RN-21).
	base := abrirBase(t, dir)
	defer func() { _ = base.Cerrar() }()

	var pendOut, errOut, procOut, ventasOut, cajaImprOut int
	if err := base.Lector().QueryRowContext(t.Context(), `
		SELECT
			count(*) FILTER (WHERE estado IN ('PENDIENTE', 'EN_PROCESO')),
			count(*) FILTER (WHERE estado = 'ERROR'),
			count(*) FILTER (WHERE estado = 'PROCESADO'),
			count(*) FILTER (WHERE estado = 'PROCESADO' AND evento = 'VentaConfirmada'),
			count(*) FILTER (WHERE estado = 'PROCESADO' AND evento = 'CajaImpresionPedida')
		FROM outbox`).Scan(&pendOut, &errOut, &procOut, &ventasOut, &cajaImprOut); err != nil {
		t.Fatal(err)
	}
	if pendOut != 0 || errOut != 0 || procOut == 0 {
		t.Errorf("outbox final = (pend=%d, err=%d, proc=%d); quiero pend=0, err=0, proc>0", pendOut, errOut, procOut)
	}
	if ventasOut != len(j.Ventas) {
		t.Errorf("outbox VentaConfirmada PROCESADO = %d; quiero %d", ventasOut, len(j.Ventas))
	}
	if cajaImprOut != 2 {
		t.Errorf("outbox CajaImpresionPedida PROCESADO = %d; quiero 2 (Cierre X + Cierre Z)", cajaImprOut)
	}

	var totalComp, emitidosComp int
	var sumComp int64
	if err := base.Lector().QueryRowContext(t.Context(), `
		SELECT
			count(*),
			count(*) FILTER (WHERE estado = 'FacturadaCAE' AND cae IS NOT NULL AND length(cae) = 14 AND numero > 0 AND cuit = ? AND punto_venta = 1),
			COALESCE(SUM(monto_centavos), 0)
		FROM comprobante_fiscal`, cuitPrueba).Scan(&totalComp, &emitidosComp, &sumComp); err != nil {
		t.Fatal(err)
	}
	if totalComp != cantidadPagosQR || emitidosComp != cantidadPagosQR || sumComp != totalMPCSV {
		t.Errorf("comprobante_fiscal = (total=%d, emitidos=%d, suma=%d); quiero (%d, %d, %d)",
			totalComp, emitidosComp, sumComp, cantidadPagosQR, cantidadPagosQR, totalMPCSV)
	}
	// RF-55 (auditoría M174): la factura impresa en el paso 6 lleva la leyenda de prueba.
	impreso, err := os.ReadFile(filepath.Join(dir, "impresora-falsa.bin"))
	if err != nil {
		t.Fatal(err)
	}
	facturas, leyendas := bytes.Count(impreso, []byte("FACTURA C")), bytes.Count(impreso, []byte("PRUEBA - SIN VALIDEZ FISCAL"))
	if facturas != 1 || leyendas != 1 {
		t.Errorf("facturas impresas = %d, leyendas de prueba = %d; quiero 1 y 1", facturas, leyendas)
	}

	for accion, quiero := range map[string]int{
		"TURNO_ABIERTO":        1,
		"COBRO_DIGITAL_MANUAL": cantidadVentasMP,
		"CIERRE_X":             1,
		"CIERRE_Z":             1,
	} {
		if got := filasAuditoria(t, base, accion); got != quiero {
			t.Errorf("LOG_AUDITORIA %s = %d; quiero %d", accion, got, quiero)
		}
	}
}

// doc 1.6, RN-22, RF-20, RF-60, RF-49, RF-59, RF-77, RN-21, RNF-12
func TestJornadaStarPOS(t *testing.T) {
	t.Run("sintetico", func(t *testing.T) {
		dir := filepath.Join(raizRepo, "testdata", "starpos", "sintetico")
		arch, ok, err := descubrirExportesStarPOS(dir)
		if err != nil || !ok {
			t.Fatalf("descubrirExportesStarPOS(%s) = (ok=%v, err=%v)", dir, ok, err)
		}
		reproducirJornadaStarPOS(t, arch)
	})

	t.Run("real_59_ventas", func(t *testing.T) {
		arch, ok := cargarExportesStarPOSTest(t)
		if !ok {
			t.Skip("sin VENTAS_*.csv en testdata/starpos/ (no se versionan); para correrla en desarrollo usá POS_STARPOS_VENTAS_DIR=<ruta> go test -v ./cmd/server -run TestJornadaStarPOS")
		}
		if arch.Sintetico {
			t.Fatalf("real_59_ventas recibió un fixture sintético (%s); apuntá POS_STARPOS_VENTAS_DIR a un exporte real", arch.Cabecera)
		}
		reproducirJornadaStarPOS(t, arch)
	})
}
