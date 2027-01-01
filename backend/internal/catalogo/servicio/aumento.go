package servicio

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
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
	// CostoAntes y CostoDespues solo difieren con «Aumentar también el costo».
	CostoAntes   dinero.Centavos
	CostoDespues dinero.Centavos
	// PackUnidades es el pack con precio propio, que no cambia (0 = no tiene).
	PackUnidades int
	// GrupoPrecioID y GrupoNombre son el grupo de precio del producto (RF-93); 0 y "" = sin grupo.
	GrupoPrecioID int64
	GrupoNombre   string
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
	err := s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		v, err := s.calcularLote(ctx, tx, p)
		if err != nil {
			return err
		}
		if v.Huella != huella {
			return dominio.ErrVistaPreviaVencida
		}
		hechos := map[int64]bool{} // grupos ya aumentados: el aumento se aplica una vez por grupo (RF-93)
		for _, f := range v.Filas {
			if f.GrupoPrecioID != 0 {
				if hechos[f.GrupoPrecioID] {
					continue // ya lo cambió la propagación del grupo (y quedó contado)
				}
				hechos[f.GrupoPrecioID] = true
			}
			nuevo, costo := f.DespuesCentavos, f.CostoDespues
			pedido := dominio.PreciosACambiar{PrecioVentaCentavos: &nuevo}
			if f.Campo == dominio.CampoPrecioKg {
				pedido = dominio.PreciosACambiar{PrecioKgCentavos: &nuevo}
			}
			if f.CostoDespues != f.CostoAntes {
				pedido.CostoCentavos = &costo
			}
			_, n, err := s.cambiarPreciosContandoTx(ctx, tx, f.ProductoID, pedido, dominio.OrigenAumentoMasivo, v.Huella)
			if err != nil {
				return fmt.Errorf("aumento de %s: %w", f.Nombre, err)
			}
			res.Cambiados += n // solo los productos realmente guardados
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
	multiplo := s.multiplo()
	if p.Multiplo != nil {
		multiplo = *p.Multiplo
	}
	v := VistaAumento{Filas: []FilaAumento{}, MultiploCentavos: multiplo}
	var lote []FilaAumento // todo lo seleccionado, cambie o no: base de la huella
	sel := make([]CandidatoAumento, 0, len(cands))
	for _, c := range cands {
		if marca != "" && (c.Marca == nil || !strings.EqualFold(strings.TrimSpace(*c.Marca), marca)) {
			continue
		}
		sel = append(sel, c)
	}
	sel, err = s.conHermanosDeGrupo(ctx, q, sel)
	if err != nil {
		return VistaAumento{}, err
	}
	type precioGrupo struct{ antes, despues, costo, costoNuevo dinero.Centavos }
	porGrupo := map[int64]precioGrupo{} // un solo precio base y un solo resultado por grupo (RF-93)
	for _, c := range sel {
		f := FilaAumento{ProductoID: c.ProductoID, Nombre: c.Nombre, Campo: dominio.CampoPrecioVenta,
			GrupoPrecioID: c.GrupoPrecioID, GrupoNombre: c.GrupoNombre, PackUnidades: c.PackUnidades}
		base := c.PrecioVentaCentavos
		if c.Tipo == dominio.TipoPesable {
			f.Campo, base = dominio.CampoPrecioKg, c.PrecioKgCentavos
		}
		if base == nil {
			continue
		}
		if g, visto := porGrupo[c.GrupoPrecioID]; c.GrupoPrecioID != 0 && visto {
			f.AntesCentavos, f.DespuesCentavos, f.CostoAntes, f.CostoDespues = g.antes, g.despues, g.costo, g.costoNuevo
		} else {
			if c.GrupoPrecioID != 0 && f.Campo == dominio.CampoPrecioVenta {
				gr, err := s.repo.LeerGrupoPrecio(ctx, q, c.GrupoPrecioID)
				if err != nil {
					return VistaAumento{}, err
				}
				if gr.PrecioVentaCentavos != nil {
					base = gr.PrecioVentaCentavos // el precio base es el del grupo, no el de cada copia
				}
				if gr.CostoCentavos != nil {
					c.CostoCentavos = *gr.CostoCentavos
				}
			}
			f.AntesCentavos = *base
			f.CostoAntes, f.CostoDespues = c.CostoCentavos, c.CostoCentavos
			if p.AumentarCosto {
				f.CostoDespues, err = dominio.CalcularCosto(c.CostoCentavos, p)
				if errors.Is(err, dinero.ErrDesborde) || (err == nil && f.CostoDespues > dinero.MaxImporteCentavos) {
					return VistaAumento{}, dominio.AumentoFueraDeRango(c.Nombre)
				}
				if err != nil {
					return VistaAumento{}, err
				}
			}
			f.DespuesCentavos, err = dominio.CalcularAumento(*base, f.CostoDespues, p, multiplo)
			if errors.Is(err, dinero.ErrDesborde) || (err == nil && f.DespuesCentavos > dinero.MaxImporteCentavos) {
				return VistaAumento{}, dominio.AumentoFueraDeRango(c.Nombre)
			}
			if err != nil {
				return VistaAumento{}, err
			}
			if f.DespuesCentavos <= 0 {
				return VistaAumento{}, dominio.DatosInvalidos("Con esa baja " + c.Nombre + " quedaría sin precio.")
			}
			if c.GrupoPrecioID != 0 {
				porGrupo[c.GrupoPrecioID] = precioGrupo{f.AntesCentavos, f.DespuesCentavos, f.CostoAntes, f.CostoDespues}
			}
		}
		lote = append(lote, f)
		if f.DespuesCentavos == f.AntesCentavos && f.CostoDespues == f.CostoAntes {
			continue // el aumento no le cambia el precio: no se cuenta ni se escribe
		}
		v.Filas = append(v.Filas, f)
		v.PacksConPrecio += c.PacksConPrecio
	}
	if len(v.Filas) == 0 {
		return VistaAumento{}, dominio.ErrNadaParaAumentar
	}
	v.Huella = huellaAumento(p, multiplo, lote)
	return v, nil
}

// conHermanosDeGrupo suma a la selección los productos activos de los grupos que alcanzó, aunque queden
// fuera del filtro y de la marca (RF-13, RF-93: el aumento alcanza al grupo entero). Sale en orden de id.
func (s *Servicio) conHermanosDeGrupo(ctx context.Context, q db.Ejecutor, sel []CandidatoAumento) ([]CandidatoAumento, error) {
	var grupos []int64
	vistos := map[int64]bool{}
	presentes := map[int64]bool{}
	for _, c := range sel {
		presentes[c.ProductoID] = true
		if c.GrupoPrecioID != 0 && !vistos[c.GrupoPrecioID] {
			vistos[c.GrupoPrecioID] = true
			grupos = append(grupos, c.GrupoPrecioID)
		}
	}
	if len(grupos) == 0 {
		return sel, nil
	}
	hermanos, err := s.repo.ListarActivosDeGrupos(ctx, q, grupos)
	if err != nil {
		return nil, err
	}
	for _, h := range hermanos {
		if !presentes[h.ProductoID] {
			sel = append(sel, h)
		}
	}
	slices.SortFunc(sel, func(a, b CandidatoAumento) int { return cmp.Compare(a.ProductoID, b.ProductoID) })
	return sel, nil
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
		if p.AumentarCosto {
			partes = append(partes, "c"+i(int64(f.CostoAntes)))
		}
		if f.GrupoPrecioID != 0 { // el grupo entra en la huella (RF-93); sin grupo queda igual que antes
			partes = append(partes, "g"+i(f.GrupoPrecioID))
		}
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
	// Las filas de «Cómo sale el precio»: costo + margen = sin redondear; + redondeo = precio.
	MargenCentavos       dinero.Centavos
	SinRedondearCentavos dinero.Centavos
	RedondeoCentavos     dinero.Centavos
}

// MargenSugeridoMaxPB es el margen propio más alto que acepta PrecioSugerido
// (1.000 %, en puntos básicos).
const MargenSugeridoMaxPB dinero.PuntosBasicos = 100_000

// PrecioSugerido devuelve costo + margen (recargo sobre el costo), redondeado
// al múltiplo más cercano. El margen es el propio si viene (gana sobre el de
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
	multiplo := s.multiplo()
	precio, err := dominio.PrecioDesdeCosto(costo, m, multiplo)
	if errors.Is(err, dinero.ErrDesborde) || (err == nil && precio > dinero.MaxImporteCentavos) {
		return SugerenciaPrecio{}, dominio.DatosInvalidos("Con ese costo el precio pasa el máximo.")
	}
	if err != nil {
		return SugerenciaPrecio{}, err
	}
	exacto, err := dominio.PrecioDesdeCosto(costo, m, 0)
	if err != nil {
		return SugerenciaPrecio{}, err
	}
	return SugerenciaPrecio{PrecioCentavos: precio, MargenPB: m, MultiploCentavos: multiplo,
		MargenCentavos: exacto - costo, SinRedondearCentavos: exacto, RedondeoCentavos: precio - exacto}, nil
}
