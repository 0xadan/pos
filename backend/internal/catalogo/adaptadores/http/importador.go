package http

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"mime"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

type equivalenciasSalida struct {
	Prefijos map[string]string `json:"prefijos"`
	Exactos  map[string]string `json:"exactos"`
}

type configImportadorSalida struct {
	Equivalencias        equivalenciasSalida `json:"equivalencias"`
	SumarIVAAlCosto      bool                `json:"sumar_iva_al_costo"`
	IncluirInactivos     bool                `json:"incluir_inactivos"`
	ActualizarExistentes bool                `json:"actualizar_existentes"`
	ReferenciaInicial    int64               `json:"referencia_inicial"`
	MaxArchivoBytes      int64               `json:"max_archivo_bytes"`
}

type opcionesEntrada struct {
	Mapeo                map[string]string `json:"mapeo"`
	SumarIVAAlCosto      *bool             `json:"sumar_iva_al_costo"`
	IncluirInactivos     *bool             `json:"incluir_inactivos"`
	ActualizarExistentes *bool             `json:"actualizar_existentes"`
	Separador            string            `json:"separador"`
	Codificacion         string            `json:"codificacion"`
}

type formatoJSON struct {
	Codificacion       string            `json:"codificacion"`
	Separador          string            `json:"separador"`
	ColumnasDetectadas []string          `json:"columnas_detectadas"`
	MapeoAplicado      map[string]string `json:"mapeo_aplicado"`
}

type totalesJSON struct {
	Leidos               int      `json:"leidos"`
	Importados           int      `json:"importados"`
	Actualizados         int      `json:"actualizados"`
	SinCambios           int      `json:"sin_cambios"`
	Descartados          int      `json:"descartados"`
	DescartadosGenericos int      `json:"descartados_genericos"`
	InactivosOmitidos    int      `json:"inactivos_omitidos"`
	Renumerados          int      `json:"renumerados"`
	Advertencias         int      `json:"advertencias"`
	Duplicados           int      `json:"duplicados"`
	Errores              int      `json:"errores"`
	CategoriasACrear     []string `json:"categorias_a_crear"`
	CategoriasCreadas    []string `json:"categorias_creadas"`
	// Agrupados para la pantalla: nuevos + existentes + errores + descartados = leidos.
	Nuevos     int `json:"nuevos"`
	Existentes int `json:"existentes"`
	ConError   int `json:"con_error"`
}

type detalleFilaJSON struct {
	Fila               int    `json:"fila"`
	ProductoID         int64  `json:"producto_id,omitempty"`
	Resultado          string `json:"resultado"`
	Estado             string `json:"estado"`
	Renumerado         bool   `json:"renumerado"`
	Advertencia        bool   `json:"advertencia"`
	ReferenciaOriginal string `json:"referencia_original"`
	ReferenciaFinal    string `json:"referencia_final"`
	BarraOriginal      string `json:"barra_original"`
	BarraFinal         string `json:"barra_final"`
	Nombre             string `json:"nombre"`
	TipoCSV            string `json:"tipo_csv"`
	TipoFinal          string `json:"tipo_final"`
	Categoria          string `json:"categoria"`
	Marca              string `json:"marca"`
	PrecioCentavos     int64  `json:"precio_centavos"`
	CostoCentavos      int64  `json:"costo_centavos"`
	Mensaje            string `json:"mensaje"`
}

type resumenJSON struct {
	Formato formatoJSON       `json:"formato"`
	Totales totalesJSON       `json:"totales"`
	Detalle []detalleFilaJSON `json:"detalle"`
}

// estadoFila resume el resultado de una fila para la vista previa; el motivo va en "mensaje".
func estadoFila(r dominio.ResultadoFila) string {
	switch r {
	case dominio.ResultadoImportado:
		return "nuevo"
	case dominio.ResultadoActualizado, dominio.ResultadoOmitido:
		return "existe"
	case dominio.ResultadoDescartado:
		return "descartado"
	}
	return "error"
}

func aResumenJSON(r dominio.ResumenImportacion) resumenJSON {
	cols := slices.Clone(r.Formato.ColumnasDetectadas)
	if cols == nil {
		cols = []string{}
	}
	mapeo := maps.Clone(r.Formato.MapeoAplicado)
	if mapeo == nil {
		mapeo = map[string]string{}
	}
	aCrear := slices.Clone(r.Totales.CategoriasACrear)
	if aCrear == nil {
		aCrear = []string{}
	}
	creadas := slices.Clone(r.Totales.CategoriasCreadas)
	if creadas == nil {
		creadas = []string{}
	}
	det := make([]detalleFilaJSON, 0, len(r.Detalle))
	for _, d := range r.Detalle {
		det = append(det, detalleFilaJSON{
			Fila:               d.Fila,
			ProductoID:         d.ProductoID,
			Resultado:          string(d.Resultado),
			Estado:             estadoFila(d.Resultado),
			Renumerado:         d.Renumerado,
			Advertencia:        d.Advertencia,
			ReferenciaOriginal: d.ReferenciaOriginal,
			ReferenciaFinal:    d.ReferenciaFinal,
			BarraOriginal:      d.BarraOriginal,
			BarraFinal:         d.BarraFinal,
			Nombre:             d.Nombre,
			TipoCSV:            d.TipoCSV,
			TipoFinal:          d.TipoFinal,
			Categoria:          d.Categoria,
			Marca:              d.Marca,
			PrecioCentavos:     int64(d.PrecioCentavos),
			CostoCentavos:      int64(d.CostoCentavos),
			Mensaje:            d.Mensaje,
		})
	}
	return resumenJSON{
		Formato: formatoJSON{
			Codificacion:       r.Formato.Codificacion,
			Separador:          r.Formato.Separador,
			ColumnasDetectadas: cols,
			MapeoAplicado:      mapeo,
		},
		Totales: totalesJSON{
			Leidos:               r.Totales.Leidos,
			Importados:           r.Totales.Importados,
			Actualizados:         r.Totales.Actualizados,
			SinCambios:           r.Totales.SinCambios,
			Descartados:          r.Totales.Descartados,
			DescartadosGenericos: r.Totales.DescartadosGenericos,
			InactivosOmitidos:    r.Totales.InactivosOmitidos,
			Renumerados:          r.Totales.Renumerados,
			Advertencias:         r.Totales.Advertencias,
			Duplicados:           r.Totales.Duplicados,
			Errores:              r.Totales.Errores,
			CategoriasACrear:     aCrear,
			CategoriasCreadas:    creadas,
			Nuevos:               r.Totales.Importados,
			Existentes:           r.Totales.Actualizados + r.Totales.SinCambios,
			ConError:             r.Totales.Errores + r.Totales.Duplicados,
		},
		Detalle: det,
	}
}

func aResumenDominio(r resumenJSON) dominio.ResumenImportacion {
	det := make([]dominio.DetalleFilaImportacion, 0, len(r.Detalle))
	for _, d := range r.Detalle {
		det = append(det, dominio.DetalleFilaImportacion{
			Fila:               d.Fila,
			ProductoID:         d.ProductoID,
			Resultado:          dominio.ResultadoFila(d.Resultado),
			Renumerado:         d.Renumerado,
			Advertencia:        d.Advertencia,
			ReferenciaOriginal: d.ReferenciaOriginal,
			ReferenciaFinal:    d.ReferenciaFinal,
			BarraOriginal:      d.BarraOriginal,
			BarraFinal:         d.BarraFinal,
			Nombre:             d.Nombre,
			TipoCSV:            d.TipoCSV,
			TipoFinal:          d.TipoFinal,
			Categoria:          d.Categoria,
			Marca:              d.Marca,
			PrecioCentavos:     dinero.Centavos(d.PrecioCentavos),
			CostoCentavos:      dinero.Centavos(d.CostoCentavos),
			Mensaje:            d.Mensaje,
		})
	}
	return dominio.ResumenImportacion{
		Formato: dominio.FormatoImportacion{
			Codificacion:       r.Formato.Codificacion,
			Separador:          r.Formato.Separador,
			ColumnasDetectadas: r.Formato.ColumnasDetectadas,
			MapeoAplicado:      r.Formato.MapeoAplicado,
		},
		Totales: dominio.TotalesImportacion{
			Leidos:               r.Totales.Leidos,
			Importados:           r.Totales.Importados,
			Actualizados:         r.Totales.Actualizados,
			SinCambios:           r.Totales.SinCambios,
			Descartados:          r.Totales.Descartados,
			DescartadosGenericos: r.Totales.DescartadosGenericos,
			InactivosOmitidos:    r.Totales.InactivosOmitidos,
			Renumerados:          r.Totales.Renumerados,
			Advertencias:         r.Totales.Advertencias,
			Duplicados:           r.Totales.Duplicados,
			Errores:              r.Totales.Errores,
			CategoriasACrear:     r.Totales.CategoriasACrear,
			CategoriasCreadas:    r.Totales.CategoriasCreadas,
		},
		Detalle: det,
	}
}

func archivoMuyGrande(w http.ResponseWriter, maxBytes int64) {
	servidor.ResponderError(w, http.StatusRequestEntityTooLarge, dominio.CodigoArchivoMuyGrande, dominio.MensajeArchivoMuyGrande(maxBytes))
}

func leerLimite(r io.Reader, max int64) ([]byte, bool, error) {
	b, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return nil, false, err
	}
	if int64(len(b)) > max {
		return nil, true, nil
	}
	return b, false, nil
}

func decodificarJSONEstricto(b []byte, destino any) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("datos extra después del objeto JSON")
	}
	return nil
}

func (m *manejador) maxArchivoBytes() int64 {
	if max := m.svc.ConfigImportador().MaxArchivoBytes; max > 0 {
		return max
	}
	return dominio.ConfigImportadorPorDefecto().MaxArchivoBytes
}

func (m *manejador) leerEntradaStarPOS(w http.ResponseWriter, r *http.Request) ([]byte, dominio.OpcionesImportacion, bool) {
	maxArchivo := m.maxArchivoBytes()
	mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))

	switch mt {
	case "multipart/form-data":
		r.Body = http.MaxBytesReader(w, r.Body, maxArchivo+int64(servidor.MaxCuerpo)+(256<<10))
		mr, err := r.MultipartReader()
		if err != nil {
			invalido(w, "El envío multipart no es válido.")
			return nil, dominio.OpcionesImportacion{}, false
		}
		var (
			csvBytes     []byte
			tieneArchivo bool
			opts         dominio.OpcionesImportacion
		)
		for {
			part, err := mr.NextPart()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
					archivoMuyGrande(w, maxArchivo)
					return nil, dominio.OpcionesImportacion{}, false
				}
				invalido(w, "No se pudo leer el envío multipart.")
				return nil, dominio.OpcionesImportacion{}, false
			}
			nombre := part.FormName()
			switch nombre {
			case "archivo":
				b, excedido, err := leerLimite(part, maxArchivo)
				_ = part.Close()
				if err != nil {
					if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
						archivoMuyGrande(w, maxArchivo)
						return nil, dominio.OpcionesImportacion{}, false
					}
					invalido(w, "No se pudo leer el archivo CSV.")
					return nil, dominio.OpcionesImportacion{}, false
				}
				if excedido {
					archivoMuyGrande(w, maxArchivo)
					return nil, dominio.OpcionesImportacion{}, false
				}
				csvBytes = b
				tieneArchivo = true
			case "opciones":
				b, excedido, err := leerLimite(part, servidor.MaxCuerpo)
				_ = part.Close()
				if err != nil || excedido {
					invalido(w, "Las opciones enviadas no son válidas o superan el límite.")
					return nil, dominio.OpcionesImportacion{}, false
				}
				if len(bytes.TrimSpace(b)) > 0 {
					var oe opcionesEntrada
					if err := decodificarJSONEstricto(b, &oe); err != nil {
						invalido(w, "Las opciones de importación no son válidas.")
						return nil, dominio.OpcionesImportacion{}, false
					}
					opts = dominio.OpcionesImportacion{
						Mapeo:                oe.Mapeo,
						SumarIVAAlCosto:      oe.SumarIVAAlCosto,
						IncluirInactivos:     oe.IncluirInactivos,
						ActualizarExistentes: oe.ActualizarExistentes,
						Separador:            oe.Separador,
						Codificacion:         oe.Codificacion,
					}
				}
			default:
				_ = part.Close()
			}
		}
		if !tieneArchivo {
			invalido(w, "Falta el archivo CSV.")
			return nil, dominio.OpcionesImportacion{}, false
		}
		return csvBytes, opts, true

	case "text/csv", "text/plain":
		csvBytes, excedido, err := leerLimite(r.Body, maxArchivo)
		if err != nil {
			invalido(w, "No se pudo leer el archivo CSV.")
			return nil, dominio.OpcionesImportacion{}, false
		}
		if excedido {
			archivoMuyGrande(w, maxArchivo)
			return nil, dominio.OpcionesImportacion{}, false
		}
		var opts dominio.OpcionesImportacion
		q := r.URL.Query()
		leerBoolPtr := func(clave string) (*bool, bool) {
			if !q.Has(clave) {
				return nil, true
			}
			v, err := strconv.ParseBool(q.Get(clave))
			if err != nil {
				invalido(w, "Usá true o false en "+clave+".")
				return nil, false
			}
			return &v, true
		}
		opts.Separador, opts.Codificacion = q.Get("separador"), q.Get("codificacion")
		var ok bool
		if opts.SumarIVAAlCosto, ok = leerBoolPtr("sumar_iva_al_costo"); !ok {
			return nil, dominio.OpcionesImportacion{}, false
		}
		if opts.IncluirInactivos, ok = leerBoolPtr("incluir_inactivos"); !ok {
			return nil, dominio.OpcionesImportacion{}, false
		}
		if opts.ActualizarExistentes, ok = leerBoolPtr("actualizar_existentes"); !ok {
			return nil, dominio.OpcionesImportacion{}, false
		}
		return csvBytes, opts, true

	default:
		invalido(w, "Mandá el CSV como multipart/form-data o text/csv.")
		return nil, dominio.OpcionesImportacion{}, false
	}
}

func (m *manejador) configImportadorStarPOS(w http.ResponseWriter, _ *http.Request) {
	cfg := m.svc.ConfigImportador()
	prefijos := maps.Clone(cfg.Equivalencias.Prefijos)
	if prefijos == nil {
		prefijos = map[string]string{}
	}
	exactos := maps.Clone(cfg.Equivalencias.Exactos)
	if exactos == nil {
		exactos = map[string]string{}
	}
	servidor.ResponderJSON(w, http.StatusOK, configImportadorSalida{
		Equivalencias: equivalenciasSalida{
			Prefijos: prefijos,
			Exactos:  exactos,
		},
		SumarIVAAlCosto:      cfg.SumarIVAAlCosto,
		IncluirInactivos:     cfg.IncluirInactivos,
		ActualizarExistentes: cfg.ActualizarExistentes,
		ReferenciaInicial:    cfg.ReferenciaInicial,
		MaxArchivoBytes:      cfg.MaxArchivoBytes,
	})
}

type analisisJSON struct {
	Codificacion  string            `json:"codificacion"`
	Separador     string            `json:"separador"`
	Columnas      []string          `json:"columnas"`
	MapeoSugerido map[string]string `json:"mapeo_sugerido"`
	FilasTotal    int               `json:"filas_total"`
	Primeras      [][]string        `json:"primeras_filas"`
}

// analizarImportacionStarPOS es POST /api/catalogo/importar/starpos/analizar (RF-49).
func (m *manejador) analizarImportacionStarPOS(w http.ResponseWriter, r *http.Request) {
	csvBytes, opts, ok := m.leerEntradaStarPOS(w, r)
	if !ok {
		return
	}
	a, err := m.svc.AnalizarCSVStarPOS(csvBytes, opts)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, analisisJSON(a))
}

func (m *manejador) previsualizarImportacionStarPOS(w http.ResponseWriter, r *http.Request) {
	csvBytes, opts, ok := m.leerEntradaStarPOS(w, r)
	if !ok {
		return
	}
	res, err := m.svc.PrevisualizarImportacionStarPOS(r.Context(), csvBytes, opts)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, aResumenJSON(res))
}

func (m *manejador) importarStarPOS(w http.ResponseWriter, r *http.Request) {
	csvBytes, opts, ok := m.leerEntradaStarPOS(w, r)
	if !ok {
		return
	}
	res, err := m.svc.ImportarStarPOS(r.Context(), csvBytes, opts)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, aResumenJSON(res))
}

// maxErroresLista acota las filas con error que se devuelven; con_error trae el total.
const maxErroresLista = 50

type errorFilaJSON struct {
	Fila    int    `json:"fila"`
	Mensaje string `json:"mensaje"`
}

type listaSubidaJSON struct {
	Productos   int             `json:"productos"`
	ConError    int             `json:"con_error"`
	SinCambios  int             `json:"sin_cambios"`
	Duplicados  int             `json:"duplicados"`
	Descartados int             `json:"descartados"`
	Errores     []errorFilaJSON `json:"errores"`
}

// subirListaProductos es POST /api/productos/importar (multipart "archivo", RF-49). No acepta opciones.
func (m *manejador) subirListaProductos(w http.ResponseWriter, r *http.Request) {
	contenido, _, ok := m.leerEntradaStarPOS(w, r)
	if !ok {
		return
	}
	res, err := m.svc.SubirListaProductos(r.Context(), contenido)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	t := res.Totales
	out := listaSubidaJSON{Productos: t.Importados, ConError: t.Errores, SinCambios: t.SinCambios,
		Duplicados: t.Duplicados, Descartados: t.Descartados, Errores: []errorFilaJSON{}}
	for _, d := range res.Detalle {
		if d.Resultado == dominio.ResultadoError && len(out.Errores) < maxErroresLista {
			out.Errores = append(out.Errores, errorFilaJSON{d.Fila, d.Mensaje})
		}
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) exportarResumenStarPOS(w http.ResponseWriter, r *http.Request) {
	formato := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("formato")))
	if formato == "" {
		formato = "csv"
	}
	if formato != "csv" && formato != "json" {
		invalido(w, "El formato tiene que ser csv o json.")
		return
	}

	maxResumen := m.maxArchivoBytes()
	b, excedido, err := leerLimite(r.Body, maxResumen)
	if err != nil {
		invalido(w, "No se pudo leer el resumen.")
		return
	}
	if excedido {
		archivoMuyGrande(w, maxResumen)
		return
	}
	var res resumenJSON
	if err := decodificarJSONEstricto(b, &res); err != nil {
		invalido(w, "El resumen enviado no es válido.")
		return
	}

	if formato == "json" {
		servidor.ResponderJSON(w, http.StatusOK, res)
		return
	}

	csvBytes, err := servicio.ExportarResumenStarPOSCSV(aResumenDominio(res))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="resumen-importacion.csv"`)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(csvBytes)
}
