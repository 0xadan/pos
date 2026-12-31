package dominio

import (
	"context"

	"pos/backend/internal/shared/registro"
)

// ProductoACategorizar es un producto del lote que se manda al LLM.
type ProductoACategorizar struct {
	ID        int64
	Nombre    string
	Marca     string
	Categoria string
}

// RubroDisponible es un rubro activo con los nombres de sus categorías.
type RubroDisponible struct {
	ID         int64
	Nombre     string
	Categorias []string
}

// PedidoCategorizacion es un lote de productos y los rubros posibles.
type PedidoCategorizacion struct {
	Modelo    string // el de texto en uso; "" = el de ia.json
	Productos []ProductoACategorizar
	Rubros    []RubroDisponible
}

// SugerenciaCruda es una fila tal como la devuelve el LLM, sin validar.
type SugerenciaCruda struct {
	ProductoID   int64
	RubroID      int64
	Categoria    string
	Marca        string
	ConfianzaPct int
}

// LLM es el puerto del modelo de lenguaje (RNF-07). Errores:
// ErrLLMClaveRechazada, ErrLLMNoDisponible, ErrLLMRespuestaInvalida.
type LLM interface {
	SugerirCategorias(ctx context.Context, clave registro.Secreto, p PedidoCategorizacion) ([]SugerenciaCruda, error)
	// QuitarFondo devuelve la foto sin fondo como PNG sin validar (RF-56).
	QuitarFondo(ctx context.Context, clave registro.Secreto, img ImagenEntrada) ([]byte, error)
	// LeerBoleta devuelve las líneas de la foto de una boleta como texto
	// literal, sin validar ni convertir (RF-41, RN-24). Son datos hostiles.
	LeerBoleta(ctx context.Context, clave registro.Secreto, img ImagenEntrada) ([]LineaBoletaCruda, error)
	// LeerLista devuelve las líneas de una lista de precios de un corredor (PDF, JPG o PNG) como
	// texto literal, sin validar ni convertir (RF-17, RN-24). Son datos hostiles.
	LeerLista(ctx context.Context, clave registro.Secreto, doc DocumentoEntrada) ([]LineaListaCruda, error)
}
