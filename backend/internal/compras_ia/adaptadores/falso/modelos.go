package falso

import (
	"context"
	"slices"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

// Modelos del falso (T-NUE-156): los de fábrica, uno nuevo y uno que falla al probarlo.
const (
	ModeloNuevo       = "gemini-falso-nuevo"
	ModeloRoto        = "gemini-falso-roto"
	ModeloImagenNuevo = "gemini-falso-imagen"
)

var modelosFalsos = []dominio.ModeloDisponible{
	{ID: "gemini-3.5-flash-lite", Nombre: "Gemini 3.5 Flash-Lite", Texto: true},
	{ID: ModeloNuevo, Nombre: "Falso nuevo", Texto: true},
	{ID: ModeloRoto, Nombre: "Falso que falla", Texto: true},
	{ID: "gemini-nano-banana-3", Nombre: "Gemini Nano Banana 3", Imagen: true},
	{ID: ModeloImagenNuevo, Nombre: "Falso de imágenes", Imagen: true},
}

var _ dominio.ProveedorModelos = (*LLM)(nil)

// ListarModelos devuelve la lista fija, o ErrorModelos si está programado.
func (f *LLM) ListarModelos(context.Context, registro.Secreto) ([]dominio.ModeloDisponible, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ErrorModelos != nil {
		return nil, f.ErrorModelos
	}
	return slices.Clone(modelosFalsos), nil
}

// ProbarModelo anota la prueba: ModeloRoto no sirve, un nombre fuera de la lista no existe.
func (f *LLM) ProbarModelo(_ context.Context, _ registro.Secreto, modelo string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ErrorModelos != nil {
		return f.ErrorModelos
	}
	f.probados = append(f.probados, modelo)
	if modelo == ModeloRoto {
		return dominio.ErrModeloNoSirve
	}
	if !slices.ContainsFunc(modelosFalsos, func(m dominio.ModeloDisponible) bool { return m.ID == modelo && m.Texto }) {
		return dominio.ErrModeloNoExiste
	}
	return nil
}

// Probados son los modelos que se probaron, en orden.
func (f *LLM) Probados() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.probados)
}
