package servicio

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	catdominio "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
)

// MaxLimite es el tope de productos por lote al sugerir (como "lote" de config/ia.json).
const MaxLimite = loteMax

// PedidoSugerencia es un pedido de sugerencias (RF-62).
type PedidoSugerencia struct {
	CategoriaID *int64 // nil = "General" de "Almacén"
	DesdeID     int64  // exclusivo; 0 = desde el principio
	Limite      int    // 0 = Config.Lote; si no, 1–MaxLimite
}

// ResultadoSugerencia es lo que se muestra para confirmar (no se guarda).
type ResultadoSugerencia struct {
	Sugerencias      []dominio.Sugerencia
	SinSugerencia    []dominio.SinSugerencia
	SiguienteDesdeID *int64
}

// SugerirCategorias pide al LLM rubro, categoría y marca para un lote del
// catálogo y valida la respuesta (RF-62, HU-05). No escribe nada. Orden:
// flag → clave → lote (vacío: no llama) → rubros → LLM con plazo → validar.
// Errores: dominio.ErrPedidoInvalido, ErrIADesactivada, ErrSinClave,
// cifrado.ErrSecretoDanado y los dominio.ErrLLM* del adaptador.
func (s *Servicio) SugerirCategorias(ctx context.Context, p PedidoSugerencia) (ResultadoSugerencia, error) {
	limite := p.Limite
	if limite == 0 {
		limite = s.d.Config.Lote
	}
	if limite < 1 || limite > MaxLimite || p.DesdeID < 0 || (p.CategoriaID != nil && *p.CategoriaID <= 0) {
		return ResultadoSugerencia{}, dominio.ErrPedidoInvalido
	}
	clave, err := s.claveParaSugerir(ctx)
	if err != nil {
		return ResultadoSugerencia{}, err
	}

	generalID, err := s.d.Catalogo.CategoriaGeneral(ctx)
	if err != nil {
		return ResultadoSugerencia{}, fmt.Errorf("sugerir: categoría General: %w", err)
	}
	categoriaID := generalID
	if p.CategoriaID != nil {
		categoriaID = *p.CategoriaID
	}
	lote, siguiente, err := s.d.Catalogo.ProductosACategorizar(ctx, categoriaID, p.DesdeID, limite)
	if err != nil {
		return ResultadoSugerencia{}, fmt.Errorf("sugerir: leer productos: %w", err)
	}
	res := ResultadoSugerencia{SiguienteDesdeID: siguiente}
	if len(lote) == 0 {
		return res, nil
	}
	rubros, err := s.d.Catalogo.RubrosConCategorias(ctx)
	if err != nil {
		return ResultadoSugerencia{}, fmt.Errorf("sugerir: leer rubros: %w", err)
	}

	crudas, err := s.pedirSugerencias(ctx, clave, armarPedido(lote, rubros))
	if err != nil {
		return ResultadoSugerencia{}, err
	}
	res.Sugerencias, res.SinSugerencia = dominio.ValidarSugerencias(lote, rubros, crudas, generalID)
	return res, nil
}

// FilaASugerir es una fila de un archivo que todavía no es producto (importador, RF-62).
type FilaASugerir struct {
	Fila   int64
	Nombre string
	Marca  string
}

// SugerirCategoriasFilas es SugerirCategorias para la vista previa del importador: un lote de filas sin guardar.
// En las respuestas, Producto.ID es el número de fila. No escribe nada.
func (s *Servicio) SugerirCategoriasFilas(ctx context.Context, filas []FilaASugerir) (ResultadoSugerencia, error) {
	var vacio ResultadoSugerencia
	if len(filas) == 0 || len(filas) > MaxLimite {
		return vacio, dominio.ErrPedidoInvalido
	}
	vistas := make(map[int64]bool, len(filas))
	for _, f := range filas {
		n := strings.TrimSpace(f.Nombre)
		if f.Fila <= 0 || vistas[f.Fila] || n == "" || utf8.RuneCountInString(n) > catdominio.MaxNombre ||
			utf8.RuneCountInString(f.Marca) > catdominio.MaxMarca {
			return vacio, dominio.ErrPedidoInvalido
		}
		vistas[f.Fila] = true
	}
	clave, err := s.claveParaSugerir(ctx)
	if err != nil {
		return vacio, err
	}
	generalID, err := s.d.Catalogo.CategoriaGeneral(ctx)
	if err != nil {
		return vacio, fmt.Errorf("sugerir: categoría General: %w", err)
	}
	rubros, err := s.d.Catalogo.RubrosConCategorias(ctx)
	if err != nil {
		return vacio, fmt.Errorf("sugerir: leer rubros: %w", err)
	}
	lote := make([]dominio.ProductoCatalogo, 0, len(filas))
	for _, f := range filas {
		lote = append(lote, dominio.ProductoCatalogo{
			ID: f.Fila, Nombre: strings.TrimSpace(f.Nombre), Marca: strings.TrimSpace(f.Marca),
			CategoriaID: generalID, Categoria: "General",
		})
	}
	crudas, err := s.pedirSugerencias(ctx, clave, armarPedido(lote, rubros))
	if err != nil {
		return vacio, err
	}
	var res ResultadoSugerencia
	res.Sugerencias, res.SinSugerencia = dominio.ValidarSugerencias(lote, rubros, crudas, generalID)
	return res, nil
}

// claveParaSugerir exige la IA habilitada y una clave legible.
func (s *Servicio) claveParaSugerir(ctx context.Context) (registro.Secreto, error) {
	var vacia registro.Secreto
	if !s.iaHabilitada() {
		return vacia, dominio.ErrIADesactivada
	}
	clave, err := s.d.Almacen.Leer(ctx, s.d.Base.Lector())
	if errors.Is(err, cifrado.ErrSecretoDanado) {
		s.d.Logger.Warn("la clave de la IA guardada no se puede descifrar")
	}
	if err != nil {
		return vacia, err
	}

	return clave, nil
}

// pedirSugerencias llama al LLM con plazo, de a uno: repetir mientras contesta no vuelve a llamarlo.
func (s *Servicio) pedirSugerencias(ctx context.Context, clave registro.Secreto, p dominio.PedidoCategorizacion) ([]dominio.SugerenciaCruda, error) {
	if !s.tomarSugerencia() {
		return nil, dominio.ErrSugiriendo
	}
	defer s.soltarSugerencia()
	llmCtx, cancelar := context.WithTimeout(ctx, time.Duration(s.d.Config.TimeoutSegundos)*time.Second)
	defer cancelar()
	p.Modelo = s.modeloTexto(ctx)
	crudas, err := s.d.LLM.SugerirCategorias(llmCtx, clave, p)
	anotarClave(llmCtx, s.d.Base, s.d.Almacen, s.d.Reloj.Ahora(), s.d.Logger, err)
	if err != nil {
		return nil, fmt.Errorf("sugerir: %w", err)
	}
	return crudas, nil
}

func (s *Servicio) tomarSugerencia() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sugiriendo {
		return false
	}
	s.sugiriendo = true
	return true
}

func (s *Servicio) soltarSugerencia() {
	s.mu.Lock()
	s.sugiriendo = false
	s.mu.Unlock()
}

// armarPedido arma lo que ve el LLM: solo nombres (los ids de rubro y producto
// sirven para contestar).
func armarPedido(lote []dominio.ProductoCatalogo, rubros []dominio.RubroCatalogo) dominio.PedidoCategorizacion {
	p := dominio.PedidoCategorizacion{
		Productos: make([]dominio.ProductoACategorizar, 0, len(lote)),
		Rubros:    make([]dominio.RubroDisponible, 0, len(rubros)),
	}
	for _, prod := range lote {
		p.Productos = append(p.Productos, dominio.ProductoACategorizar{
			ID: prod.ID, Nombre: prod.Nombre, Marca: prod.Marca, Categoria: prod.Categoria,
		})
	}
	for _, r := range rubros {
		cats := make([]string, 0, len(r.Categorias))
		for _, c := range r.Categorias {
			cats = append(cats, c.Nombre)
		}
		p.Rubros = append(p.Rubros, dominio.RubroDisponible{ID: r.ID, Nombre: r.Nombre, Categorias: cats})
	}
	return p
}
