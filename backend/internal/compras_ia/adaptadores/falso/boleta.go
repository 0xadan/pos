package falso

import (
	"context"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

// LlamadaBoleta es un pedido de LeerBoleta recibido por el falso.
type LlamadaBoleta struct {
	Clave  registro.Secreto
	Imagen dominio.ImagenEntrada
}

func entero(v int) *int { return &v }

// lecturaFija es la lectura por defecto: determinista y con textos que
// ValidarLecturaBoleta convierte enteros.
func lecturaFija() []dominio.LineaBoletaCruda {
	return []dominio.LineaBoletaCruda{
		{Descripcion: "Yerba Playadito 1 kg", Codigo: "7790387000013", PrecioTexto: "$ 3.200", CantidadTexto: "24", PackTexto: "x12", Confianza: entero(95)},
		{Descripcion: "Fideos Matarazzo 500 g", PrecioTexto: "1.150,50", CantidadTexto: "12", Confianza: entero(90)},
		{Descripcion: "Jamón cocido", PrecioTexto: "8.000,00", CantidadTexto: "2,350 kg", Confianza: entero(60)},
	}
}

// LeerBoleta anota la llamada y responde (RF-41). Sin ResponderBoleta
// devuelve una lectura fija.
func (f *LLM) LeerBoleta(ctx context.Context, clave registro.Secreto, img dominio.ImagenEntrada) ([]dominio.LineaBoletaCruda, error) {
	f.mu.Lock()
	f.llamadasBoleta = append(f.llamadasBoleta, LlamadaBoleta{
		Clave:  clave,
		Imagen: dominio.ImagenEntrada{MimeType: img.MimeType, Datos: append([]byte(nil), img.Datos...)},
	})
	responder := f.ResponderBoleta
	f.mu.Unlock()

	if responder != nil {
		return responder(ctx, clave, img)
	}
	return lecturaFija(), nil
}

// LlamadasBoleta devuelve una copia de los pedidos de LeerBoleta.
func (f *LLM) LlamadasBoleta() []LlamadaBoleta {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]LlamadaBoleta, len(f.llamadasBoleta))
	for i, l := range f.llamadasBoleta {
		out[i] = LlamadaBoleta{Clave: l.Clave, Imagen: dominio.ImagenEntrada{MimeType: l.Imagen.MimeType, Datos: append([]byte(nil), l.Imagen.Datos...)}}
	}
	return out
}
