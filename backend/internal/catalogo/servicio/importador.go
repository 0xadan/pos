package servicio

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/csvseguro"
	"pos/backend/internal/shared/db"
)

// OrigenImportacionStarPOS identifica las filas de importacion_mapeo de StarPOS.
const OrigenImportacionStarPOS = "STARPOS"

// margenCategoriaImportadaPB es el margen objetivo provisorio (30%) de las
// categorías creadas automáticamente durante la importación (0002_catalogo.sql).
const margenCategoriaImportadaPB = 3000

func (s *Servicio) validarTamanoCSV(csvBytes []byte) error {
	maxBytes := s.cfgImp.MaxArchivoBytes
	if maxBytes <= 0 {
		maxBytes = dominio.ConfigImportadorPorDefecto().MaxArchivoBytes
	}
	if int64(len(csvBytes)) > maxBytes {
		return &dominio.Error{
			Codigo:  dominio.CodigoArchivoMuyGrande,
			Mensaje: dominio.MensajeArchivoMuyGrande(maxBytes),
		}
	}
	return nil
}

func (s *Servicio) cargarEstadoImportacion(ctx context.Context, q db.Ejecutor) (dominio.EstadoCatalogoImportacion, error) {
	prods, err := s.repo.ListarProductosParaImportar(ctx, q)
	if err != nil {
		return dominio.EstadoCatalogoImportacion{}, err
	}
	cods, packs, err := s.repo.ListarCodigosParaImportar(ctx, q)
	if err != nil {
		return dominio.EstadoCatalogoImportacion{}, err
	}
	mapeos, err := s.repo.ListarMapeosImportacion(ctx, q, OrigenImportacionStarPOS)
	if err != nil {
		return dominio.EstadoCatalogoImportacion{}, err
	}
	rubros, err := s.repo.ListarRubros(ctx, q, false)
	if err != nil {
		return dominio.EstadoCatalogoImportacion{}, err
	}
	rubroNombre := make(map[int64]string, len(rubros))
	for _, r := range rubros {
		rubroNombre[r.ID] = r.Nombre
	}
	cats, err := s.repo.ListarCategorias(ctx, q, 0, false)
	if err != nil {
		return dominio.EstadoCatalogoImportacion{}, err
	}
	catsExistentes := make([]dominio.CategoriaExistente, 0, len(cats))
	for _, c := range cats {
		catsExistentes = append(catsExistentes, dominio.CategoriaExistente{
			ID:     c.ID,
			Rubro:  rubroNombre[c.RubroID],
			Nombre: c.Nombre,
		})
	}
	return dominio.EstadoCatalogoImportacion{
		Productos:  prods,
		Codigos:    cods,
		Packs:      packs,
		Mapeos:     mapeos,
		Categorias: catsExistentes,
	}, nil
}

// PrevisualizarImportacionStarPOS analiza un CSV de StarPOS y devuelve el resumen
// proyectado sin escribir nada en la base de datos (RF-49, CP-12).
func (s *Servicio) PrevisualizarImportacionStarPOS(ctx context.Context, csvBytes []byte, opts dominio.OpcionesImportacion) (dominio.ResumenImportacion, error) {
	if err := s.validarTamanoCSV(csvBytes); err != nil {
		return dominio.ResumenImportacion{}, err
	}
	archivo, err := dominio.ParsearCSVStarPOSCon(csvBytes, opts)
	if err != nil {
		return dominio.ResumenImportacion{}, err
	}
	estado, err := s.cargarEstadoImportacion(ctx, s.base.Lector())
	if err != nil {
		return dominio.ResumenImportacion{}, fmt.Errorf("previsualizar importación StarPOS: %w", err)
	}
	plan, err := dominio.PlanificarImportacion(archivo, opts, estado, s.cfgImp)
	if err != nil {
		return dominio.ResumenImportacion{}, err
	}
	return plan.Resumen, nil
}

// filasDeMuestra son las filas que se devuelven al analizar un archivo.
const filasDeMuestra = 10

// AnalizarCSVStarPOS lee un archivo sin escribir nada: formato detectado, columnas, mapeo sugerido y primeras
// filas (RF-49).
func (s *Servicio) AnalizarCSVStarPOS(csvBytes []byte, opts dominio.OpcionesImportacion) (dominio.AnalisisCSV, error) {
	if err := s.validarTamanoCSV(csvBytes); err != nil {
		return dominio.AnalisisCSV{}, err
	}
	archivo, err := dominio.ParsearCSVStarPOSCon(csvBytes, opts)
	if err != nil {
		return dominio.AnalisisCSV{}, err
	}
	a := dominio.AnalisisCSV{
		Codificacion: archivo.Codificacion, Separador: archivo.Separador, Columnas: archivo.Columnas,
		MapeoSugerido: dominio.SugerirMapeo(archivo.Columnas), FilasTotal: len(archivo.Filas), Primeras: [][]string{},
	}
	for _, f := range archivo.Filas[:min(filasDeMuestra, len(archivo.Filas))] {
		a.Primeras = append(a.Primeras, f.Campos)
	}
	return a, nil
}

// ImportarStarPOS importa artículos desde un CSV de StarPOS en una única
// transacción atómica (RF-49, CP-12, RF-37, RN-21).
func (s *Servicio) ImportarStarPOS(ctx context.Context, csvBytes []byte, opts dominio.OpcionesImportacion) (dominio.ResumenImportacion, error) {
	if err := s.validarTamanoCSV(csvBytes); err != nil {
		return dominio.ResumenImportacion{}, err
	}
	archivo, err := dominio.ParsearCSVStarPOSCon(csvBytes, opts)
	if err != nil {
		return dominio.ResumenImportacion{}, err
	}

	var resumen dominio.ResumenImportacion
	err = s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		estado, err := s.cargarEstadoImportacion(ctx, tx)
		if err != nil {
			return err
		}
		plan, err := dominio.PlanificarImportacion(archivo, opts, estado, s.cfgImp)
		if err != nil {
			return err
		}

		ahora := s.ahora()
		catsCreadasID := make(map[string]int64, len(plan.CategoriasACrear))
		catsCreadas := make([]string, 0, len(plan.CategoriasACrear))

		if len(plan.CategoriasACrear) > 0 {
			rubros, err := s.repo.ListarRubros(ctx, tx, false)
			if err != nil {
				return err
			}
			var rubroAlmacenID int64
			for _, r := range rubros {
				if dominio.MismoNombre(r.Nombre, "Almacén") {
					rubroAlmacenID = r.ID
					break
				}
			}
			if rubroAlmacenID == 0 {
				return dominio.ErrPadreInactivo
			}
			for _, nombreCat := range plan.CategoriasACrear {
				catID, err := s.repo.InsertarCategoria(ctx, tx, dominio.DatosCategoria{
					RubroID:          rubroAlmacenID,
					Nombre:           nombreCat,
					MargenObjetivoPB: margenCategoriaImportadaPB,
				}, ahora)
				if err != nil {
					return err
				}
				catsCreadasID[dominio.ClaveNombre(nombreCat)] = catID
				catsCreadas = append(catsCreadas, nombreCat)
			}
		}

		altasPorFila := make(map[int]int64, len(plan.Altas))
		for _, alta := range plan.Altas {
			datos := alta.Datos
			if datos.CategoriaID == 0 {
				datos.CategoriaID = catsCreadasID[dominio.ClaveNombre(alta.CategoriaNombre)]
			}
			datosVal, err := dominio.ValidarProducto(datos)
			if err != nil {
				return err
			}
			var deletedAt *time.Time
			if !alta.Activo {
				t := ahora
				deletedAt = &t
			}
			prod := dominio.Producto{
				DatosProducto:       datosVal,
				CostoReal:           datosVal.CostoCentavos > 0,
				PrecioActualizadoEn: ahora,
				Activo:              alta.Activo,
				CreatedAt:           ahora,
				UpdatedAt:           ahora,
				DeletedAt:           deletedAt,
			}
			prodID, err := s.repo.InsertarProducto(ctx, tx, prod)
			if err != nil {
				return err
			}
			altasPorFila[alta.Fila] = prodID
			if alta.Barra != nil && alta.Activo {
				if err := s.repo.InsertarCodigo(ctx, tx, dominio.CodigoBarra{
					Codigo:     *alta.Barra,
					ProductoID: prodID,
					DatosCodigoBarra: dominio.DatosCodigoBarra{
						UnidadesPorPack: 1,
					},
					CreatedAt: ahora,
					UpdatedAt: ahora,
				}); err != nil {
					return err
				}
			}
			if alta.ClaveOrigen != nil && *alta.ClaveOrigen != "" && alta.Activo {
				if err := s.repo.GuardarMapeoImportacion(ctx, tx, OrigenImportacionStarPOS, *alta.ClaveOrigen, prodID, ahora); err != nil {
					return err
				}
			}
		}

		for _, act := range plan.Actualizaciones {
			if _, err := s.cambiarPreciosTx(ctx, tx, act.ProductoID, act.Precios, dominio.OrigenImportacion, ""); err != nil {
				return err
			}
			if act.Barra != nil {
				if err := s.repo.InsertarCodigo(ctx, tx, dominio.CodigoBarra{
					Codigo: *act.Barra, ProductoID: act.ProductoID,
					DatosCodigoBarra: dominio.DatosCodigoBarra{UnidadesPorPack: 1}, CreatedAt: ahora, UpdatedAt: ahora,
				}); err != nil {
					return err
				}
			}
		}

		resumen = plan.Resumen
		for i := range resumen.Detalle {
			if id, ok := altasPorFila[resumen.Detalle[i].Fila]; ok {
				resumen.Detalle[i].ProductoID = id
			}
		}
		resumen.Totales.CategoriasCreadas = catsCreadas
		resumen.Totales.CategoriasACrear = []string{}
		// Lo que trajo StarPOS queda anotado para la guía del primer uso (T-NUE-67); la planilla suelta no.
		if s.trasStarPOS != nil && !opts.PorNombre && resumen.Totales.Importados > 0 {
			return s.trasStarPOS(ctx, tx, resumen.Totales)
		}
		return nil
	})
	if err != nil {
		return dominio.ResumenImportacion{}, fmt.Errorf("importar StarPOS: %w", err)
	}
	s.despertarPLU()
	return resumen, nil
}

// SubirListaProductos da de alta los productos de una planilla CSV (primer uso, RF-49). Usa el importador, pero nunca
// cambia lo que ya existe y reconoce por nombre lo que no trae referencia ni código, así repetir el archivo no duplica.
func (s *Servicio) SubirListaProductos(ctx context.Context, contenido []byte) (dominio.ResumenImportacion, error) {
	var vacio dominio.ResumenImportacion
	if err := s.validarTamanoCSV(contenido); err != nil {
		return vacio, err
	}
	// .xlsx es un zip y .xls un documento OLE: no se leen.
	if bytes.HasPrefix(contenido, []byte("PK\x03\x04")) || bytes.HasPrefix(contenido, []byte("\xD0\xCF\x11\xE0")) {
		return vacio, dominio.DatosInvalidos("Todavía no se puede subir un Excel. Guardalo como CSV y subilo de nuevo.")
	}
	archivo, err := dominio.ParsearCSVLista(contenido)
	if err != nil {
		return vacio, err
	}
	tiene := func(columna string) bool {
		return slices.ContainsFunc(archivo.Columnas, func(c string) bool { return strings.EqualFold(c, columna) })
	}
	if !tiene("nombre") || !tiene("precio") {
		return vacio, dominio.DatosInvalidos("La primera fila tiene que tener las columnas «nombre» y «precio».")
	}
	no := false
	return s.ImportarStarPOS(ctx, contenido, dominio.OpcionesImportacion{ActualizarExistentes: &no, PorNombre: true})
}

// ExportarResumenStarPOSCSV genera un CSV UTF-8 con los totales del resumen y
// la tabla uniforme de detalle por fila (RF-49, CP-12).
func ExportarResumenStarPOSCSV(res dominio.ResumenImportacion) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	tot := res.Totales
	filas := [][]string{
		{
			"resumen_codificacion", "resumen_separador", "leidos", "importados", "actualizados",
			"sin_cambios", "descartados", "descartados_genericos", "inactivos_omitidos", "renumerados",
			"advertencias", "duplicados", "errores", "categorias_a_crear", "categorias_creadas", "nota",
		},
		{
			csvseguro.Celda(res.Formato.Codificacion),
			csvseguro.Celda(res.Formato.Separador),
			strconv.Itoa(tot.Leidos),
			strconv.Itoa(tot.Importados),
			strconv.Itoa(tot.Actualizados),
			strconv.Itoa(tot.SinCambios),
			strconv.Itoa(tot.Descartados),
			strconv.Itoa(tot.DescartadosGenericos),
			strconv.Itoa(tot.InactivosOmitidos),
			strconv.Itoa(tot.Renumerados),
			strconv.Itoa(tot.Advertencias),
			strconv.Itoa(tot.Duplicados),
			strconv.Itoa(tot.Errores),
			csvseguro.Celda(strings.Join(tot.CategoriasACrear, " | ")),
			csvseguro.Celda(strings.Join(tot.CategoriasCreadas, " | ")),
			"",
		},
		{
			"fila", "resultado", "renumerado", "advertencia", "referencia_original", "referencia_final",
			"barra_original", "barra_final", "nombre", "tipo_csv", "tipo_final", "categoria",
			"marca", "precio_centavos", "costo_centavos", "mensaje",
		},
	}

	for _, f := range filas {
		if err := w.Write(f); err != nil {
			return nil, fmt.Errorf("exportar resumen CSV: %w", err)
		}
	}

	for _, d := range res.Detalle {
		rec := []string{
			strconv.Itoa(d.Fila),
			csvseguro.Celda(string(d.Resultado)),
			strconv.FormatBool(d.Renumerado),
			strconv.FormatBool(d.Advertencia),
			csvseguro.Celda(d.ReferenciaOriginal),
			csvseguro.Celda(d.ReferenciaFinal),
			csvseguro.Celda(d.BarraOriginal),
			csvseguro.Celda(d.BarraFinal),
			csvseguro.Celda(d.Nombre),
			csvseguro.Celda(d.TipoCSV),
			csvseguro.Celda(d.TipoFinal),
			csvseguro.Celda(d.Categoria),
			csvseguro.Celda(d.Marca),
			strconv.FormatInt(int64(d.PrecioCentavos), 10),
			strconv.FormatInt(int64(d.CostoCentavos), 10),
			csvseguro.Celda(d.Mensaje),
		}
		if err := w.Write(rec); err != nil {
			return nil, fmt.Errorf("exportar resumen CSV: %w", err)
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("exportar resumen CSV: %w", err)
	}
	return buf.Bytes(), nil
}
