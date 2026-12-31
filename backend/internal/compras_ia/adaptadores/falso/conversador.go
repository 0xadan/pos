package falso

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

// Conversador es el modelo con funciones falso (RF-82, RNF-08): determinista,
// sin red. Orden de prioridad: Error, Responder, Guion y, por último, palabras
// clave. Cuenta las llamadas y guarda lo que recibió (nunca la clave).
//
// Con palabras clave, un pedido de cambio («subí 10% el aceite») se contesta
// con texto y ninguna función (RN-24). Lo único de borrador que entiende es
// «cargala» / «carga la boleta» (cargar_boleta sin argumentos, RF-83).
type Conversador struct {
	// Error, si no es nil, es lo que devuelve cada llamada.
	Error error
	// Responder programa la respuesta; puede bloquear hasta que venza ctx.
	Responder func(context.Context, dominio.PedidoTurno) (dominio.RespuestaTurno, error)
	// Guion son respuestas que se entregan en orden, una por llamada.
	Guion []dominio.RespuestaTurno
	// Hoy da el día para las consultas por fecha (por defecto, la hora UTC actual).
	Hoy func() time.Time

	mu      sync.Mutex
	pedidos []dominio.PedidoTurno
}

var _ dominio.Conversador = (*Conversador)(nil)

// NuevoConversador arma el falso sin guion.
func NuevoConversador() *Conversador { return &Conversador{} }

// Cuenta devuelve cuántas veces se llamó al modelo.
func (c *Conversador) Cuenta() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.pedidos)
}

// Pedidos devuelve lo que recibió el modelo, en orden (copia superficial).
func (c *Conversador) Pedidos() []dominio.PedidoTurno {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.pedidos)
}

// Turno anota el pedido y responde.
func (c *Conversador) Turno(ctx context.Context, _ registro.Secreto, p dominio.PedidoTurno) (dominio.RespuestaTurno, error) {
	c.mu.Lock()
	c.pedidos = append(c.pedidos, copiarTurno(p))
	var guion *dominio.RespuestaTurno
	if len(c.Guion) > 0 {
		g := c.Guion[0]
		c.Guion = c.Guion[1:]
		guion = &g
	}
	errFijo, responder, hoy := c.Error, c.Responder, c.Hoy
	c.mu.Unlock()

	if errFijo != nil {
		return dominio.RespuestaTurno{}, errFijo
	}
	if responder != nil {
		return responder(ctx, p)
	}
	if guion != nil {
		return *guion, nil
	}
	// Sin funciones y con las ofertas como datos es «Proponer con IA» (ADR 0089): un texto fijo, sin números.
	if n := len(p.Historial); len(p.Herramientas) == 0 && n > 0 && strings.HasPrefix(p.Historial[n-1].Texto, `{"ofertas":`) {
		return dominio.RespuestaTurno{Texto: "¡Aprovechá las ofertas del almacén! Te esperamos."}, nil
	}
	if err := ctx.Err(); err != nil {
		return dominio.RespuestaTurno{}, err
	}
	if hoy == nil {
		hoy = func() time.Time { return time.Now().UTC() }
	}
	return porPalabras(p, hoy()), nil
}

func copiarTurno(p dominio.PedidoTurno) dominio.PedidoTurno {
	p.Historial = slices.Clone(p.Historial)
	p.Herramientas = slices.Clone(p.Herramientas)
	return p
}

var sinAcentos = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")

func normalizar(s string) string { return sinAcentos.Replace(strings.ToLower(s)) }

func contiene(s string, claves ...string) bool {
	for _, k := range claves {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

func porPalabras(p dominio.PedidoTurno, hoy time.Time) dominio.RespuestaTurno {
	// Si ya hay un resultado después del último pedido, contesta con él.
	ultimo := -1
	for i, e := range p.Historial {
		if e.Tipo == dominio.EntradaDueno {
			ultimo = i
		}
	}
	if ultimo < 0 {
		return dominio.RespuestaTurno{Texto: "No entendí la consulta."}
	}
	for i := len(p.Historial) - 1; i > ultimo; i-- {
		if e := p.Historial[i]; e.Tipo == dominio.EntradaResultado {
			return dominio.RespuestaTurno{Texto: fraseLegible(e.Nombre, e.JSON)}
		}
	}

	q := normalizar(p.Historial[ultimo].Texto)
	llamar := func(nombre string, args map[string]any) dominio.RespuestaTurno {
		return dominio.RespuestaTurno{Llamadas: []dominio.LlamadaHerramienta{{ID: "falso-1", Nombre: nombre, Argumentos: args}}}
	}
	rango := func() map[string]any {
		if contiene(q, "hoy") {
			return map[string]any{"desde": hoy.Format(time.DateOnly), "hasta": hoy.Format(time.DateOnly)}
		}
		return map[string]any{"desde": hoy.AddDate(0, 0, -6).Format(time.DateOnly), "hasta": hoy.Format(time.DateOnly)}
	}
	switch {
	case contiene(q, "subi", "sube", "baja", "cambia", "modifica", "borra", "elimina", "anula", "cobra", "imprim", "abri el cajon", "corregi", "actualiza"):
		return dominio.RespuestaTurno{Texto: "No puedo cambiar nada: solo consulto. Eso hacelo vos desde el sistema."}
	case contiene(q, "pagos pendientes", "tengo que pagar"):
		return llamar(dominio.HerrPagosPendientes, map[string]any{})
	case contiene(q, "que falta", "reponer", "queda poco"):
		return llamar(dominio.HerrQueFalta, map[string]any{})
	case contiene(q, "vence", "vencid", "vencimiento"):
		return llamar(dominio.HerrVencimientos, map[string]any{})
	case contiene(q, "que hora", "que dia"):
		return llamar(dominio.HerrVentasHoraYDia, rango())
	case contiene(q, "merma"):
		return llamar(dominio.HerrMermas, rango())
	case contiene(q, "fiado", "deben"):
		return llamar(dominio.HerrFiadoTotales, map[string]any{})
	case contiene(q, "tope", "monotributo"):
		return llamar(dominio.HerrFacturadoVsElTope, map[string]any{})
	case contiene(q, "vendido", "mas vendi", "ranking"):
		return llamar(dominio.HerrProductosMasVendidos, map[string]any{"dias": int64(7), "limite": int64(10)})
	case contiene(q, "rentabilidad", "ganancia"):
		return llamar(dominio.HerrRentabilidad, rango())
	case contiene(q, "cargala", "carga la boleta"):
		return llamar(dominio.FuncCargarBoleta, map[string]any{})
	case contiene(q, "compra"):
		return llamar(dominio.HerrComprasResumen, rango())
	case contiene(q, "venta", "vendi", "facturacion"):
		return llamar(dominio.HerrVentasResumen, rango())
	case contiene(q, "etiqueta"):
		return llamar(dominio.HerrEtiquetasPendientes, map[string]any{})
	case contiene(q, "oferta"):
		return llamar(dominio.HerrOfertasVigentes, map[string]any{})
	case contiene(q, "cobro"):
		return llamar(dominio.HerrCobrosRecibidos, rango())
	case contiene(q, "caja", "turno"):
		return llamar(dominio.HerrCajaTurnoActual, map[string]any{})
	case contiene(q, "precio", "busca", "cuanto sale"):
		palabras := strings.Fields(strings.Trim(q, " ?¿!.,"))
		return llamar(dominio.HerrBuscarProducto, map[string]any{"texto": palabras[len(palabras)-1]})
	}
	return dominio.RespuestaTurno{Texto: "No entendí la consulta."}
}

// fraseLegible arma la respuesta final del falso: una frase de una pasada, sin
// Markdown ni JSON, con los textos que ya vienen formateados (nunca recalcula).
func fraseLegible(nombre string, crudo []byte) string {
	var v map[string]json.RawMessage
	if err := json.Unmarshal(crudo, &v); err != nil {
		return "Listo. Mirá los datos que usé."
	}
	if nombre == dominio.HerrProductosMasVendidos {
		var ps []struct {
			Producto string `json:"producto"`
			Cantidad string `json:"cantidad"`
			Monto    string `json:"monto"`
		}
		if json.Unmarshal(v["productos"], &ps) == nil && len(ps) > 0 {
			var desde, hasta string
			_ = json.Unmarshal(v["desde"], &desde)
			_ = json.Unmarshal(v["hasta"], &hasta)
			filas := make([]string, 0, len(ps))
			for i, p := range ps {
				partes := []string{p.Producto}
				for _, x := range []string{p.Cantidad, p.Monto} {
					if x != "" {
						partes = append(partes, x)
					}
				}
				filas = append(filas, fmt.Sprintf("%d. %s", i+1, strings.Join(partes, ", ")))
			}
			encabezado := "Lo más vendido"
			if d, h := ddmm(desde), ddmm(hasta); d != "" && h != "" {
				encabezado += " del " + d + " al " + h
			}
			return encabezado + ": " + strings.Join(filas, "; ") + "."
		}
	}
	for _, crudoCampo := range v {
		var filas []json.RawMessage
		if json.Unmarshal(crudoCampo, &filas) == nil {
			if len(filas) == 1 {
				return "Encontré 1 resultado. Mirá los datos que usé."
			}
			return fmt.Sprintf("Encontré %d resultados. Mirá los datos que usé.", len(filas))
		}
	}
	return "Listo. Mirá los datos que usé."
}

// ddmm pasa AAAA-MM-DD a dd/mm ("" si no es una fecha).
func ddmm(s string) string {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return ""
	}
	return t.Format("02/01")
}
