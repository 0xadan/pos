package falso

import (
	"context"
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
// con texto y ninguna función: el asistente solo consulta (RN-24).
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
			return dominio.RespuestaTurno{Texto: "Esto encontré: " + string(e.JSON)}
		}
	}

	q := normalizar(p.Historial[ultimo].Texto)
	llamar := func(nombre string, args map[string]any) dominio.RespuestaTurno {
		return dominio.RespuestaTurno{Llamadas: []dominio.LlamadaHerramienta{{ID: "falso-1", Nombre: nombre, Argumentos: args}}}
	}
	rango := func() map[string]any {
		return map[string]any{"desde": hoy.AddDate(0, 0, -6).Format(time.DateOnly), "hasta": hoy.Format(time.DateOnly)}
	}
	switch {
	case contiene(q, "subi", "sube", "baja", "cambia", "modifica", "borra", "elimina", "anula", "cobra", "imprim", "abri el cajon", "corregi", "actualiza"):
		return dominio.RespuestaTurno{Texto: "No puedo cambiar nada: solo consulto. Eso hacelo vos desde el sistema."}
	case contiene(q, "vendido", "mas vendi", "ranking"):
		return llamar(dominio.HerrProductosMasVendidos, map[string]any{"dias": int64(7), "limite": int64(10)})
	case contiene(q, "rentabilidad", "ganancia"):
		return llamar(dominio.HerrRentabilidad, rango())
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
