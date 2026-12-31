// Package falso es el LLM falso para pruebas y `make dev` (RNF-08).
package falso

import (
	"context"
	"slices"
	"sync"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

// Valores de la respuesta por defecto.
const (
	categoriaGeneral    = "General"
	categoriaVarios     = "Varios" // puede ser nueva: es a propósito
	confianzaPorDefecto = 50
)

// Llamada es un pedido recibido por el falso.
type Llamada struct {
	Clave  registro.Secreto
	Pedido dominio.PedidoCategorizacion
}

// LLM es el falso. Sin Responder, sugiere para cada producto el primer
// rubro, su primera categoría distinta de "General" (o "Varios"), sin marca
// y con confianza 50. Con Responder, contesta lo programado.
type LLM struct {
	Responder func(context.Context, registro.Secreto, dominio.PedidoCategorizacion) ([]dominio.SugerenciaCruda, error)

	// ResponderFondo programa QuitarFondo (RF-56).
	ResponderFondo func(context.Context, registro.Secreto, dominio.ImagenEntrada) ([]byte, error)

	// ResponderBoleta programa LeerBoleta (RF-41).
	ResponderBoleta func(context.Context, registro.Secreto, dominio.ImagenEntrada) ([]dominio.LineaBoletaCruda, error)

	// ResponderLista programa LeerLista (RF-17).
	ResponderLista func(context.Context, registro.Secreto, dominio.DocumentoEntrada) ([]dominio.LineaListaCruda, error)

	// ErrorModelos programa la falla de listar y probar modelos (T-NUE-156).
	ErrorModelos error

	mu             sync.Mutex
	probados       []string
	llamadasLista  []LlamadaLista
	llamadas       []Llamada
	llamadasFondo  []LlamadaFondo
	llamadasBoleta []LlamadaBoleta
}

var _ dominio.LLM = (*LLM)(nil)

// Nuevo arma el falso sin Responder.
func Nuevo() *LLM { return &LLM{} }

// SugerirCategorias anota la llamada y responde.
func (f *LLM) SugerirCategorias(ctx context.Context, clave registro.Secreto, p dominio.PedidoCategorizacion) ([]dominio.SugerenciaCruda, error) {
	f.mu.Lock()
	f.llamadas = append(f.llamadas, Llamada{Clave: clave, Pedido: copiarPedido(p)})
	responder := f.Responder
	f.mu.Unlock()

	if responder != nil {
		return responder(ctx, clave, p)
	}
	if len(p.Productos) == 0 || len(p.Rubros) == 0 {
		return nil, nil
	}
	rubro := p.Rubros[0]
	categoria := categoriaVarios
	for _, c := range rubro.Categorias {
		if c != categoriaGeneral {
			categoria = c
			break
		}
	}
	out := make([]dominio.SugerenciaCruda, 0, len(p.Productos))
	for _, prod := range p.Productos {
		out = append(out, dominio.SugerenciaCruda{
			ProductoID: prod.ID, RubroID: rubro.ID, Categoria: categoria, ConfianzaPct: confianzaPorDefecto,
		})
	}
	return out, nil
}

// Llamadas devuelve una copia de los pedidos recibidos.
func (f *LLM) Llamadas() []Llamada {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]Llamada, len(f.llamadas))
	for i, l := range f.llamadas {
		out[i] = Llamada{Clave: l.Clave, Pedido: copiarPedido(l.Pedido)}
	}
	return out
}

func copiarPedido(p dominio.PedidoCategorizacion) dominio.PedidoCategorizacion {
	c := dominio.PedidoCategorizacion{Productos: slices.Clone(p.Productos)}
	if p.Rubros != nil {
		c.Rubros = make([]dominio.RubroDisponible, len(p.Rubros))
		for i, r := range p.Rubros {
			r.Categorias = slices.Clone(r.Categorias)
			c.Rubros[i] = r
		}
	}
	return c
}
