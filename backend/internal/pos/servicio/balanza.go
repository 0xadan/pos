package servicio

import (
	"context"
	"strconv"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Rango de PLU de pesables (maestro RN-20 y 10.4): 100 a 399. Fuera de ese
// rango la etiqueta no puede ser de un pesable cargado.
const (
	pluPesableMin = 100
	pluPesableMax = 399
)

// FijarFormatoBalanza fija (en caliente) el formato de las etiquetas EAN-13 de
// la balanza (RF-03). Sin formato fijado, el lector solo busca en CODIGO_BARRA.
func (s *Servicio) FijarFormatoBalanza(f dominio.FormatoBalanza) {
	f.Prefijos = append([]string(nil), f.Prefijos...)
	s.muBalanza.Lock()
	s.formatoBalanza = &f
	s.muBalanza.Unlock()
}

func (s *Servicio) formatoDeBalanza() *dominio.FormatoBalanza {
	s.muBalanza.RLock()
	defer s.muBalanza.RUnlock()
	return s.formatoBalanza
}

// etiquetaResuelta es una etiqueta de la balanza ya cruzada con su pesable.
type etiquetaResuelta struct {
	prod    dominio.ProductoTicket
	importe *dinero.Centavos
	gramos  *dinero.Milesimas
}

// resolverEtiqueta (RN-20, RF-03): solo con origen lector. Un producto activo
// con CODIGO_BARRA igual al código gana (devuelve false: sigue la búsqueda
// normal); si no, un EAN-13 con prefijo de balanza es una etiqueta. Verificador
// inválido o PLU sin pesable cargado se rechazan. paraConsulta (consultor V) deja
// pasar un pesable sin precio por kilo y completa importe y gramos.
func (s *Servicio) resolverEtiqueta(ctx context.Context, q db.Ejecutor, codigo string, origen dominio.OrigenCodigo, paraConsulta bool) (etiquetaResuelta, bool, error) {
	f := s.formatoDeBalanza()
	if f == nil || origen != dominio.OrigenLector {
		return etiquetaResuelta{}, false, nil
	}
	etq, es, errLeer := dominio.LeerEtiquetaBalanza(codigo, *f)
	if !es {
		return etiquetaResuelta{}, false, nil
	}
	if _, ok, err := s.cat.BuscarActivoPorCodigoBarra(ctx, q, codigo); err != nil {
		return etiquetaResuelta{}, false, err
	} else if ok {
		return etiquetaResuelta{}, false, nil
	}
	if errLeer != nil {
		return etiquetaResuelta{}, true, errLeer
	}
	pluTxt := strconv.FormatInt(etq.PLU, 10)
	if etq.PLU < pluPesableMin || etq.PLU > pluPesableMax {
		return etiquetaResuelta{}, true, dominio.PLUNoCargado(pluTxt)
	}
	prod, ok, err := s.cat.BuscarActivoPorPLU(ctx, q, etq.PLU)
	if err != nil {
		return etiquetaResuelta{}, true, err
	}
	if !ok || prod.Tipo != "PESABLE" {
		return etiquetaResuelta{}, true, dominio.PLUNoCargado(pluTxt)
	}
	tienePrecio := prod.PrecioKgCentavos != nil && *prod.PrecioKgCentavos > 0
	if !tienePrecio && !paraConsulta {
		return etiquetaResuelta{}, true, dominio.ErrPesableSinPrecio
	}
	r := etiquetaResuelta{prod: prod, importe: etq.ImporteCentavos, gramos: etq.GramosMilesimas}
	if !tienePrecio || !paraConsulta {
		return r, true, nil
	}
	// Para mostrar en el consultor: el dato que la etiqueta no trae, al precio
	// que rige (el de la oferta por kilo, si hay; RN-06). Si el cálculo falla (desborde), el dato queda sin completar: el
	// consultor muestra solo lo que trae la etiqueta, y no corta la consulta.
	if err := s.conPrecioDeOferta(ctx, q, &r.prod); err != nil {
		return etiquetaResuelta{}, true, err
	}
	precioKg := *prod.PrecioKgCentavos
	if r.prod.EnOferta != nil {
		precioKg = r.prod.EnOferta.PrecioCentavos
	}
	if r.importe != nil && r.gramos == nil {
		// Con el importe en la etiqueta, una categoría no descuenta: los gramos salen sin ella (RN-31).
		ofertas, err := s.ofertasVigentes(ctx, q)
		if err != nil {
			return etiquetaResuelta{}, true, err
		}
		precioKg = *prod.PrecioKgCentavos
		if m := dominio.EnOferta(dominio.SinCategorias(ofertas), prod.ProductoID, prod.Tipo, prod.PrecioVentaCentavos, prod.PrecioKgCentavos, false); m != nil {
			precioKg = m.PrecioCentavos
		}
		if g, err := dinero.GramosPorImporte(*r.importe, precioKg); err == nil {
			r.gramos = &g
		} // err ignorado a propósito: ver el comentario de arriba
	} else if r.gramos != nil && r.importe == nil {
		if i, err := dinero.ImporteLinea(precioKg, *r.gramos); err == nil {
			r.importe = &i
		} // err ignorado a propósito: ver el comentario de arriba
	}
	return r, true, nil
}
