package falso

import (
	"context"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

// LlamadaLista es un pedido de LeerLista recibido por el falso.
type LlamadaLista struct {
	Clave     registro.Secreto
	Documento dominio.DocumentoEntrada
}

// listaFija es la lectura por defecto (RF-17): determinista; sirve para dos proveedores distintos
// (mismas descripciones, packs y precios distintos según el archivo subido: devuelve la
// variante A si el último byte es par y la B si es impar).
func listaFija(datos []byte) []dominio.LineaListaCruda {
	if len(datos) > 0 && datos[len(datos)-1]%2 == 1 {
		return []dominio.LineaListaCruda{
			{Descripcion: "Yerba Playadito 1 kg", Codigo: "YP-1", PrecioTexto: "$ 3.120", PackTexto: "x10", Confianza: entero(95)},
			{Descripcion: "Fideos Matarazzo 500 g", PrecioTexto: "1.080,00", Confianza: entero(90)},
			{Descripcion: "Producto dudoso", PrecioTexto: "500", PackTexto: "x2", Confianza: entero(40)},
		}
	}
	return []dominio.LineaListaCruda{
		{Descripcion: "Yerba Playadito 1 kg", Codigo: "7790387000013", PrecioTexto: "$ 3.200", PackTexto: "x12", Confianza: entero(95)},
		{Descripcion: "Fideos Matarazzo 500 g", PrecioTexto: "1.150,50", Confianza: entero(90)},
		{Descripcion: "Producto dudoso", PrecioTexto: "500", PackTexto: "x2", Confianza: entero(40)},
	}
}

// LeerLista anota la llamada y responde (RF-17). Sin ResponderLista devuelve una lectura fija que
// depende de la paridad del último byte del archivo (dos proveedores distintos, sin red).
func (f *LLM) LeerLista(ctx context.Context, clave registro.Secreto, doc dominio.DocumentoEntrada) ([]dominio.LineaListaCruda, error) {
	f.mu.Lock()
	f.llamadasLista = append(f.llamadasLista, LlamadaLista{
		Clave:     clave,
		Documento: dominio.DocumentoEntrada{MimeType: doc.MimeType, Datos: append([]byte(nil), doc.Datos...)},
	})
	responder := f.ResponderLista
	f.mu.Unlock()

	if responder != nil {
		return responder(ctx, clave, doc)
	}
	return listaFija(doc.Datos), nil
}

// LlamadasLista devuelve una copia de los pedidos de LeerLista.
func (f *LLM) LlamadasLista() []LlamadaLista {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]LlamadaLista, len(f.llamadasLista))
	for i, l := range f.llamadasLista {
		out[i] = LlamadaLista{Clave: l.Clave, Documento: dominio.DocumentoEntrada{MimeType: l.Documento.MimeType, Datos: append([]byte(nil), l.Documento.Datos...)}}
	}
	return out
}
