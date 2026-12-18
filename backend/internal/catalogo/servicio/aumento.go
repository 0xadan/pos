package servicio

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// FilaAumento es un producto del lote con su precio antes y después.
type FilaAumento struct {
	ProductoID      int64
	Nombre          string
	Campo           dominio.CampoPrecio // PRECIO o PRECIO_KG
	AntesCentavos   dinero.Centavos
	DespuesCentavos dinero.Centavos
}

// VistaAumento es la vista previa del aumento masivo; Huella identifica el
// pedido y los precios actuales (hueco 8).
type VistaAumento struct {
	Filas            []FilaAumento
	PacksConPrecio   int
	MultiploCentavos dinero.Centavos
	Huella           string
}

// ResultadoAumento dice cuántos productos cambiaron.
type ResultadoAumento struct {
	Cambiados int
}

// PrevisualizarAumento calcula el lote sin escribir (pool de lectura). RF-13.
func (s *Servicio) PrevisualizarAumento(ctx context.Context, p dominio.PedidoAumento) (VistaAumento, error) {
	if err := p.Validar(); err != nil {
		return VistaAumento{}, err
	}
	return s.calcularLote(ctx, s.base.Lector(), p)
}

// AplicarAumento recalcula el lote en una sola transacción: fuera de rango →
// aumento_fuera_de_rango; sin productos → nada_para_aumentar; huella distinta
// → vista_previa_vencida. Por producto deja historial AUMENTO_MASIVO,
// PRECIO_CAMBIADO con lote = huella y la etiqueta en cola. Cualquier error
// deshace el lote entero. RF-13 RF-37 RF-40 RN-21.
func (s *Servicio) AplicarAumento(ctx context.Context, p dominio.PedidoAumento, huella string) (ResultadoAumento, error) {
	if err := p.Validar(); err != nil {
		return ResultadoAumento{}, err
	}
	var res ResultadoAumento
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		v, err := s.calcularLote(ctx, tx, p)
		if err != nil {
			return err
		}
		if v.Huella != huella {
			return dominio.ErrVistaPreviaVencida
		}
		for _, f := range v.Filas {
			nuevo := f.DespuesCentavos
			pedido := dominio.PreciosACambiar{PrecioVentaCentavos: &nuevo}
			if f.Campo == dominio.CampoPrecioKg {
				pedido = dominio.PreciosACambiar{PrecioKgCentavos: &nuevo}
			}
			if _, err := s.cambiarPreciosTx(ctx, tx, f.ProductoID, pedido, dominio.OrigenAumentoMasivo, v.Huella); err != nil {
				return fmt.Errorf("aumento de %s: %w", f.Nombre, err)
			}
			res.Cambiados++
		}
		return nil
	})
	if err != nil {
		return ResultadoAumento{}, fmt.Errorf("aplicar aumento: %w", err)
	}
	s.despertarPLU()
	return res, nil
}

// calcularLote selecciona y calcula el lote con el ejecutor dado.
func (s *Servicio) calcularLote(ctx context.Context, q db.Ejecutor, p dominio.PedidoAumento) (VistaAumento, error) {
	cands, err := s.repo.ListarParaAumento(ctx, q, p.Filtro)
	if err != nil {
		return VistaAumento{}, err
	}
	marca := strings.TrimSpace(p.Filtro.Marca)
	v := VistaAumento{Filas: []FilaAumento{}, MultiploCentavos: s.multiplo}
	var lote []FilaAumento // todo lo seleccionado, cambie o no: base de la huella
	for _, c := range cands {
		if marca != "" && (c.Marca == nil || !strings.EqualFold(strings.TrimSpace(*c.Marca), marca)) {
			continue
		}
		f := FilaAumento{ProductoID: c.ProductoID, Nombre: c.Nombre, Campo: dominio.CampoPrecioVenta}
		base := c.PrecioVentaCentavos
		if c.Tipo == dominio.TipoPesable {
			f.Campo, base = dominio.CampoPrecioKg, c.PrecioKgCentavos
		}
		if base == nil {
			continue
		}
		f.AntesCentavos = *base
		f.DespuesCentavos, err = dominio.CalcularAumento(*base, p, s.multiplo)
		if errors.Is(err, dinero.ErrDesborde) || (err == nil && f.DespuesCentavos > dinero.MaxImporteCentavos) {
			return VistaAumento{}, dominio.AumentoFueraDeRango(c.Nombre)
		}
		if err != nil {
			return VistaAumento{}, err
		}
		lote = append(lote, f)
		if f.DespuesCentavos == f.AntesCentavos {
			continue // el aumento no le cambia el precio: no se cuenta ni se escribe
		}
		v.Filas = append(v.Filas, f)
		v.PacksConPrecio += c.PacksConPrecio
	}
	if len(v.Filas) == 0 {
		return VistaAumento{}, dominio.ErrNadaParaAumentar
	}
	v.Huella = huellaAumento(p, s.multiplo, lote)
	return v, nil
}

// huellaAumento es el sha256 del pedido, el múltiplo y cada producto con su
// precio actual.
func huellaAumento(p dominio.PedidoAumento, multiplo dinero.Centavos, filas []FilaAumento) string {
	h := sha256.New()
	i := func(n int64) string { return strconv.FormatInt(n, 10) }
	partes := []string{
		string(p.Tipo), i(int64(p.ValorPB)), i(int64(p.ValorCentavos)),
		i(p.Filtro.CategoriaID), i(p.Filtro.RubroID), strings.ToLower(strings.TrimSpace(p.Filtro.Marca)),
		i(p.Filtro.ProveedorID), i(int64(multiplo)),
	}
	for _, f := range filas {
		partes = append(partes, i(f.ProductoID), string(f.Campo), i(int64(f.AntesCentavos)))
	}
	h.Write([]byte(strings.Join(partes, "\x1f")))
	return hex.EncodeToString(h.Sum(nil))
}

// SugerenciaPrecio es el precio calculado desde el costo con el margen de la
// categoría o el que escribió el Dueño (RF-40, decisión 9; T-DIS-13).
type SugerenciaPrecio struct {
	PrecioCentavos   dinero.Centavos
	MargenPB         dinero.PuntosBasicos
	MultiploCentavos dinero.Centavos
}

// MargenSugeridoMaxPB es el margen propio más alto que acepta PrecioSugerido
// (1.000 %, en puntos básicos).
const MargenSugeridoMaxPB dinero.PuntosBasicos = 100_000

// PrecioSugerido devuelve costo + margen (recargo sobre el costo), redondeado
// hacia arriba al múltiplo. El margen es el propio si viene (gana sobre el de
// la categoría, que entonces no se lee) o el objetivo de la categoría. Solo
// sugiere: el precio se guarda como lo deje el usuario. RF-40.
func (s *Servicio) PrecioSugerido(ctx context.Context, costo dinero.Centavos, categoriaID int64, margen *dinero.PuntosBasicos) (SugerenciaPrecio, error) {
	if costo <= 0 || costo > dinero.MaxImporteCentavos {
		return SugerenciaPrecio{}, dominio.DatosInvalidos("El costo tiene que ser mayor que cero.")
	}
	var m dinero.PuntosBasicos
	if margen != nil {
		if *margen < 0 || *margen > MargenSugeridoMaxPB {
			return SugerenciaPrecio{}, dominio.DatosInvalidos("El margen va de 0 a 1000 %.")
		}
		m = *margen
	} else {
		c, err := s.repo.LeerCategoria(ctx, s.base.Lector(), categoriaID)
		if errors.Is(err, dominio.ErrNoExiste) {
			return SugerenciaPrecio{}, dominio.DatosInvalidos("Esa categoría no existe.")
		}
		if err != nil {
			return SugerenciaPrecio{}, err
		}
		m = c.MargenObjetivoPB
	}
	precio, err := dominio.PrecioDesdeCosto(costo, m, s.multiplo)
	if errors.Is(err, dinero.ErrDesborde) || (err == nil && precio > dinero.MaxImporteCentavos) {
		return SugerenciaPrecio{}, dominio.DatosInvalidos("Con ese costo el precio pasa el máximo.")
	}
	if err != nil {
		return SugerenciaPrecio{}, err
	}
	return SugerenciaPrecio{PrecioCentavos: precio, MargenPB: m, MultiploCentavos: s.multiplo}, nil
}
