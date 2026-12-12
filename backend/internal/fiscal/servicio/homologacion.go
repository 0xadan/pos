package servicio

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"pos/backend/internal/fiscal/adaptadores/cortes"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Esperado es lo que la siembra de homologación dice que tiene que haber quedado autorizado: la única fuente del
// esperado (CP-24). 0 en un identificador = no tiene.
type Esperado struct {
	ComprobanteID   int64
	CUIT            string
	PV, Tipo        int
	Monto           dinero.Centavos
	CobroRecibidoID int64
	PagoID          int64
	AsociadoID      int64
}

// Informe es el resultado de verificar una corrida. Sin secretos: solo CUIT, números, CAE y montos.
type Informe struct {
	Fallas       []string
	Series       int // series verificadas
	Comprobantes int // comprobantes esperados
}

// OK dice si la corrida salió sin fallas.
func (i Informe) OK() bool { return len(i.Fallas) == 0 }

func (i *Informe) falla(formato string, args ...any) {
	i.Fallas = append(i.Fallas, fmt.Sprintf(formato, args...))
}

// filaComprobante es lo que la base guarda de un comprobante esperado.
type filaComprobante struct {
	estado         string
	numero         sql.NullInt64
	fechaCbte      sql.NullString
	cae            sql.NullString
	monto          dinero.Centavos
	docTipo        int
	docNro         string
	asociadoNumero sql.NullInt64
}

func leerFila(ctx context.Context, q db.Ejecutor, id int64) (filaComprobante, bool, error) {
	var f filaComprobante
	var monto int64
	err := q.QueryRowContext(ctx, `SELECT c.estado, c.numero, c.fecha_cbte, c.cae, c.monto_centavos, c.doc_tipo, c.doc_nro, a.numero
		FROM comprobante_fiscal c LEFT JOIN comprobante_fiscal a ON a.id = c.cbte_asociado_id WHERE c.id = ?`, id).
		Scan(&f.estado, &f.numero, &f.fechaCbte, &f.cae, &monto, &f.docTipo, &f.docNro, &f.asociadoNumero)
	if errors.Is(err, sql.ErrNoRows) {
		return f, false, nil
	}
	f.monto = dinero.Centavos(monto)
	return f, err == nil, err
}

func serieDe(e Esperado) dominio.Serie {
	return dominio.Serie{CUIT: e.CUIT, PuntoVenta: e.PV, Tipo: e.Tipo}
}

// VerificarSeries compara lo sembrado y lo autorizado (RN-10, RN-16, RF-38, CP-23, CP-24) y devuelve todas las
// fallas de contenido en el Informe; el error es solo de infraestructura. inicio es el último autorizado de cada
// serie antes de la corrida (si falta la clave, 0). Es el mismo código para el falso y para homologación real.
func VerificarSeries(ctx context.Context, b *db.Base, cli *ClienteWSFE, esperados []Esperado, reg []cortes.Llamada,
	inicio map[dominio.Serie]int64) (Informe, error) {
	inf := Informe{Comprobantes: len(esperados)}
	porSerie := map[dominio.Serie][]Esperado{}
	var orden []dominio.Serie
	for _, e := range esperados {
		s := serieDe(e)
		if _, ok := porSerie[s]; !ok {
			orden = append(orden, s)
		}
		porSerie[s] = append(porSerie[s], e)
	}
	inf.Series = len(orden)

	filas := map[int64]filaComprobante{}
	err := b.EnLectura(ctx, func(q db.Ejecutor) error {
		for _, e := range esperados {
			f, ok, err := leerFila(ctx, q, e.ComprobanteID)
			if err != nil {
				return err
			}
			if !ok {
				inf.falla("pendiente: el comprobante %d (%s/%d tipo %d) no existe en la base", e.ComprobanteID, e.CUIT, e.PV, e.Tipo)
				continue
			}
			filas[e.ComprobanteID] = f
			if err := verificarUnicidad(ctx, q, e, &inf); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return inf, fmt.Errorf("homologación: leer la base: %w", err)
	}

	for _, s := range orden {
		if err := verificarSerie(ctx, cli, s, porSerie[s], filas, inicio[s], &inf); err != nil {
			return inf, err
		}
	}
	verificarAutorizaciones(esperados, filas, reg, &inf)
	return inf, nil
}

// verificarUnicidad: un solo comprobante con CAE por pago o cobro (Factura C), y los esperados con su CUIT.
func verificarUnicidad(ctx context.Context, q db.Ejecutor, e Esperado, inf *Informe) error {
	if e.Tipo != 11 {
		return nil
	}
	for _, c := range []struct {
		campo string
		id    int64
	}{{"pago_id", e.PagoID}, {"cobro_recibido_id", e.CobroRecibidoID}} {
		if c.id == 0 {
			continue
		}
		var n int
		if err := q.QueryRowContext(ctx, `SELECT count(*) FROM comprobante_fiscal WHERE `+c.campo+` = ? AND tipo_cbte = 11 AND cae IS NOT NULL`, c.id).Scan(&n); err != nil {
			return err
		}
		if n > 1 {
			inf.falla("autorizaciones repetidas: %d facturas con CAE para %s %d", n, c.campo, c.id)
		}
	}
	return nil
}

func verificarSerie(ctx context.Context, cli *ClienteWSFE, s dominio.Serie, esp []Esperado, filas map[int64]filaComprobante,
	inicio int64, inf *Informe) error {
	ultimo, err := cli.UltimoEnPV(ctx, s.CUIT, s.PuntoVenta, s.Tipo)
	if err != nil {
		return fmt.Errorf("homologación: último autorizado de %s/%d tipo %d: %w", s.CUIT, s.PuntoVenta, s.Tipo, err)
	}
	if ultimo-inicio != int64(len(esp)) {
		inf.falla("serie %s/%d tipo %d: ARCA avanzó %d números (de %d a %d) y se esperaban %d (hueco o repetido)",
			s.CUIT, s.PuntoVenta, s.Tipo, ultimo-inicio, inicio, ultimo, len(esp))
	}
	vistos := map[int64]int64{}
	for _, e := range esp {
		f, ok := filas[e.ComprobanteID]
		if !ok {
			continue
		}
		etiqueta := fmt.Sprintf("comprobante %d (%s/%d tipo %d)", e.ComprobanteID, e.CUIT, e.PV, e.Tipo)
		if !f.cae.Valid || f.cae.String == "" || !f.numero.Valid {
			inf.falla("pendiente: %s sin CAE (estado %s)", etiqueta, f.estado)
			continue
		}
		if f.monto != e.Monto {
			inf.falla("monto: %s guarda %d y se esperaban %d", etiqueta, f.monto, e.Monto)
		}
		n := f.numero.Int64
		if n <= inicio || n > ultimo {
			inf.falla("serie: %s tiene el número %d fuera de %d..%d", etiqueta, n, inicio+1, ultimo)
		}
		if otro, rep := vistos[n]; rep {
			inf.falla("serie: el número %d de %s/%d tipo %d lo llevan los comprobantes %d y %d", n, e.CUIT, e.PV, e.Tipo, otro, e.ComprobanteID)
		}
		vistos[n] = e.ComprobanteID
		if err := verificarContraARCA(ctx, cli, e, f, etiqueta, inf); err != nil {
			return err
		}
	}
	return nil
}

func verificarContraARCA(ctx context.Context, cli *ClienteWSFE, e Esperado, f filaComprobante, etiqueta string, inf *Informe) error {
	n := f.numero.Int64
	c, existe, err := cli.ConsultarEnPV(ctx, e.CUIT, e.PV, e.Tipo, n)
	if err != nil {
		return fmt.Errorf("homologación: consultar %s número %d: %w", etiqueta, n, err)
	}
	if !existe {
		inf.falla("serie: ARCA no tiene el número %d de %s", n, etiqueta)
		return nil
	}
	if c.CAE != f.cae.String {
		inf.falla("cae: %s guarda %s y ARCA tiene %s", etiqueta, f.cae.String, c.CAE)
	}
	if c.ImpTotalCentavos != f.monto {
		inf.falla("monto: %s guarda %d y ARCA tiene %d", etiqueta, f.monto, c.ImpTotalCentavos)
	}
	docNro, _ := strconv.ParseInt(f.docNro, 10, 64)
	if c.DocTipo != f.docTipo || c.DocNro != docNro {
		inf.falla("doc: el receptor de %s guarda %d/%s y ARCA tiene %d/%d", etiqueta, f.docTipo, f.docNro, c.DocTipo, c.DocNro)
	}
	if f.fechaCbte.Valid && c.CbteFch != strings.ReplaceAll(f.fechaCbte.String, "-", "") {
		inf.falla("fecha: %s guarda %s y ARCA tiene %s", etiqueta, f.fechaCbte.String, c.CbteFch)
	}
	if e.Tipo == 13 {
		ok := false
		for _, a := range c.Asociados {
			if a.Tipo == 11 && a.PtoVta == e.PV && a.Cuit == e.CUIT && f.asociadoNumero.Valid && a.Nro == f.asociadoNumero.Int64 {
				ok = true
			}
		}
		if !ok {
			inf.falla("asoc: la NC %s no tiene en ARCA su factura asociada (número %d)", etiqueta, f.asociadoNumero.Int64)
		}
	}
	return nil
}

// verificarAutorizaciones compara las autorizaciones del registro (SolicitarCAE con CAE del interno) con lo
// esperado: cantidad, biyección por monto, Σ por CUIT y condición IVA del receptor en cada una (CP-23).
func verificarAutorizaciones(esperados []Esperado, filas map[int64]filaComprobante, reg []cortes.Llamada, inf *Informe) {
	var auts []cortes.Llamada
	for _, l := range reg {
		if l.Op == cortes.OpSolicitarCAE && l.LlegoAlInterno && l.CAE != "" {
			auts = append(auts, l)
		}
	}
	if len(auts) != len(esperados) {
		inf.falla("autorizaciones: el registro tiene %d y se esperaban %d", len(auts), len(esperados))
	}
	porMonto := map[dinero.Centavos]Esperado{}
	for _, e := range esperados {
		porMonto[e.Monto] = e
	}
	usado := map[dinero.Centavos]bool{}
	sumaAut, sumaEsp := map[string]dinero.Centavos{}, map[string]dinero.Centavos{}
	for _, a := range auts {
		sumaAut[a.CUIT] += a.Monto
		if a.CondicionIVA <= 0 {
			inf.falla("condición IVA: la autorización %s/%d tipo %d número %d salió sin condición del receptor", a.CUIT, a.PV, a.Tipo, a.Nro)
		}
		e, ok := porMonto[a.Monto]
		switch {
		case !ok:
			inf.falla("autorizaciones: la autorización de %d (%s/%d tipo %d número %d) no corresponde a ningún esperado", a.Monto, a.CUIT, a.PV, a.Tipo, a.Nro)
		case usado[a.Monto]:
			inf.falla("autorizaciones: el monto %d se autorizó más de una vez", a.Monto)
		case e.CUIT != a.CUIT || e.PV != a.PV || e.Tipo != a.Tipo:
			inf.falla("autorizaciones: el monto %d se autorizó en %s/%d tipo %d y se esperaba en %s/%d tipo %d", a.Monto, a.CUIT, a.PV, a.Tipo, e.CUIT, e.PV, e.Tipo)
		default:
			if f, ok := filas[e.ComprobanteID]; ok && f.numero.Valid && f.numero.Int64 != a.Nro {
				inf.falla("autorizaciones: el monto %d se autorizó con el número %d y la base guarda %d", a.Monto, a.Nro, f.numero.Int64)
			}
		}
		usado[a.Monto] = true
	}
	for _, e := range esperados {
		sumaEsp[e.CUIT] += e.Monto
	}
	cuits := make([]string, 0, len(sumaEsp))
	for c := range sumaEsp {
		cuits = append(cuits, c)
	}
	sort.Strings(cuits)
	for _, c := range cuits {
		if sumaEsp[c] != sumaAut[c] {
			inf.falla("monto: la suma de %s autorizada es %d y la sembrada %d", c, sumaAut[c], sumaEsp[c])
		}
	}
}

// claveNro identifica un número dentro de una serie.
type claveNro struct {
	serie dominio.Serie
	nro   int64
}

type estadoNro int

const (
	nroLibre      estadoNro = iota // sin pedido en vuelo: se puede (volver a) pedir
	nroIncierto                    // pedido con resultado incierto: lo próximo es consultar
	nroEncontrado                  // la consulta lo encontró en ARCA
	nroConCAE                      // el pedido volvió con CAE
)

// VerificarSecuencia revisa "consultar antes de reintentar" (RN-10, CP-24, ADR 0039) sobre el registro: tras un
// SolicitarCAE incierto, lo próximo sobre ese número es consultarlo; nunca un segundo SolicitarCAE de un número que
// llegó con CAE o que la consulta encontró; solo se vuelve a pedir tras un rechazo firme, un corte previo al envío
// o una consulta que dijo «no existe». No depende del 10016 del falso. Vacío = bien.
func VerificarSecuencia(reg []cortes.Llamada) []string {
	estado := map[claveNro]estadoNro{}
	var out []string
	for i, l := range reg {
		k := claveNro{dominio.Serie{CUIT: l.CUIT, PuntoVenta: l.PV, Tipo: l.Tipo}, l.Nro}
		switch l.Op {
		case cortes.OpSolicitarCAE:
			switch estado[k] {
			case nroIncierto:
				out = append(out, fmt.Sprintf("llamada %d: se volvió a pedir el número %d de %s/%d tipo %d sin consultar tras un resultado incierto", i+1, l.Nro, l.CUIT, l.PV, l.Tipo))
			case nroEncontrado:
				out = append(out, fmt.Sprintf("llamada %d: se volvió a pedir el número %d de %s/%d tipo %d que la consulta ya había encontrado", i+1, l.Nro, l.CUIT, l.PV, l.Tipo))
			case nroConCAE:
				out = append(out, fmt.Sprintf("llamada %d: se volvió a pedir el número %d de %s/%d tipo %d que ya tenía CAE", i+1, l.Nro, l.CUIT, l.PV, l.Tipo))
			}
			switch {
			case l.Err == nil:
				estado[k] = nroConCAE
			case errors.Is(l.Err, dominio.ErrResultadoIncierto) || (l.LlegoAlInterno && !esRechazo(l.Err)):
				estado[k] = nroIncierto
			default:
				estado[k] = nroLibre
			}
		case cortes.OpConsultarComprobante:
			switch {
			case l.Err != nil:
				// La consulta no resolvió nada: el número sigue como estaba.
			case l.Existe:
				estado[k] = nroEncontrado
			default:
				estado[k] = nroLibre
			}
		}
	}
	return out
}

func esRechazo(err error) bool {
	var r *dominio.RechazoARCA
	return errors.As(err, &r)
}
