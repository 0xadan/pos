// T-PC6-10 (Tanda 1): descubrimiento y parseo exacto de exportes StarPOS
// (doc 1.6, RNF-12, RF-49, RF-59, RN-22). Sin float en ningún importe ni cantidad.
package main

import (
	"cmp"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

type archivosJornadaStarPOS struct {
	Articulos       string
	Cabecera        string
	Detalle         string
	DetalleCabecera string
	Pie             string
	Sintetico       bool
}

type lineaStarPOS struct {
	NroLinea               int
	IDArticulo             string
	CodBarra               string
	CantidadMilesimas      dinero.Milesimas
	CantidadEntera         int64
	Descripcion            string
	TotalCentavos          dinero.Centavos
	PrecioUnitarioCentavos dinero.Centavos
	Tipo                   string
}

type pagoStarPOS struct {
	IDMedioPago   string
	DescMedio     string
	TipoPago      string
	TotalCentavos dinero.Centavos
}

type ventaStarPOS struct {
	IDInterno     string
	NroComp       string
	FechaHora     string
	TotalCentavos dinero.Centavos
	Lineas        []lineaStarPOS
	Pagos         []pagoStarPOS
}

type jornadaStarPOS struct {
	CodificacionDetalle string
	Ventas              []ventaStarPOS
	TotalCentavos       dinero.Centavos
	TotalesPorMedio     map[string]dinero.Centavos
}

var mediosStarPOSReconocidos = map[string]bool{
	"EFECTIVO":     true,
	"MERCADO PAGO": true,
	"VALE OFERTAS": true,
}

// descubrirExportesStarPOS busca un juego completo de exportes reales
// (VENTAS_*.csv, excluyendo VENTAS_DETALLE_CABECERA_* al buscar VENTAS_DETALLE_*)
// o un fixture sintético (cabecera.csv, detalle.csv, pie.csv) en dir.
// Si dir existe y no contiene ningún archivo de ventas, devuelve encontrado=false, err=nil.
func descubrirExportesStarPOS(dir string) (archivosJornadaStarPOS, bool, error) {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return archivosJornadaStarPOS{}, false, fmt.Errorf("leer directorio StarPOS %q: %w", dir, err)
	}

	var (
		cabsReal    []string
		detsReal    []string
		detCabsReal []string
		piesReal    []string
		art1Real    string
		artReal     string

		cabSint    string
		detSint    string
		detCabSint string
		pieSint    string
		artSint    string
	)

	for _, e := range entradas {
		if e.IsDir() {
			continue
		}
		nombre := e.Name()
		ruta := filepath.Join(dir, nombre)

		switch {
		case strings.HasPrefix(nombre, "VENTAS_CABECERA_") && strings.HasSuffix(nombre, ".csv"):
			cabsReal = append(cabsReal, ruta)
		case strings.HasPrefix(nombre, "VENTAS_DETALLE_CABECERA_") && strings.HasSuffix(nombre, ".csv"):
			detCabsReal = append(detCabsReal, ruta)
		case strings.HasPrefix(nombre, "VENTAS_DETALLE_") && !strings.HasPrefix(nombre, "VENTAS_DETALLE_CABECERA_") && strings.HasSuffix(nombre, ".csv"):
			detsReal = append(detsReal, ruta)
		case strings.HasPrefix(nombre, "VENTAS_PIE_") && strings.HasSuffix(nombre, ".csv"):
			piesReal = append(piesReal, ruta)
		case nombre == "ARTICULOS1.csv":
			art1Real = ruta
		case nombre == "ARTICULOS.csv":
			artReal = ruta
		case nombre == "cabecera.csv":
			cabSint = ruta
		case nombre == "detalle.csv":
			detSint = ruta
		case nombre == "detalle_cabecera.csv":
			detCabSint = ruta
		case nombre == "pie.csv":
			pieSint = ruta
		case nombre == "articulos.csv":
			artSint = ruta
		}
	}

	tieneReal := len(cabsReal)+len(detsReal)+len(detCabsReal)+len(piesReal) > 0
	tieneSint := cabSint != "" || detSint != "" || detCabSint != "" || pieSint != ""

	if !tieneReal && !tieneSint {
		return archivosJornadaStarPOS{}, false, nil
	}

	if tieneReal {
		if len(cabsReal) != 1 || len(detsReal) != 1 || len(detCabsReal) != 1 || len(piesReal) != 1 {
			return archivosJornadaStarPOS{}, false, fmt.Errorf(
				"directorio StarPOS incompleto o ambiguo en %q (cabecera=%d, detalle=%d, detalle_cabecera=%d, pie=%d)",
				dir, len(cabsReal), len(detsReal), len(detCabsReal), len(piesReal),
			)
		}
		art := art1Real
		if art == "" {
			art = artReal
		}
		return archivosJornadaStarPOS{
			Articulos:       art,
			Cabecera:        cabsReal[0],
			Detalle:         detsReal[0],
			DetalleCabecera: detCabsReal[0],
			Pie:             piesReal[0],
			Sintetico:       false,
		}, true, nil
	}

	if cabSint == "" || detSint == "" || pieSint == "" {
		return archivosJornadaStarPOS{}, false, fmt.Errorf(
			"fixture sintético StarPOS incompleto en %q (cabecera=%v, detalle=%v, pie=%v)",
			dir, cabSint != "", detSint != "", pieSint != "",
		)
	}
	return archivosJornadaStarPOS{
		Articulos:       artSint,
		Cabecera:        cabSint,
		Detalle:         detSint,
		DetalleCabecera: detCabSint,
		Pie:             pieSint,
		Sintetico:       true,
	}, true, nil
}

func resolverExportesDesdeEnv(envDir, defaultDir string) (archivosJornadaStarPOS, bool, error) {
	if d := strings.TrimSpace(envDir); d != "" {
		arch, ok, err := descubrirExportesStarPOS(d)
		if err != nil {
			return archivosJornadaStarPOS{}, false, err
		}
		if !ok {
			return archivosJornadaStarPOS{}, false, fmt.Errorf("POS_STARPOS_VENTAS_DIR=%q no contiene archivos de ventas StarPOS", d)
		}
		return arch, true, nil
	}
	return descubrirExportesStarPOS(defaultDir)
}

// cargarExportesStarPOSTest resuelve los CSV de StarPOS usando POS_STARPOS_VENTAS_DIR
// (si está seteada exige éxito) o testdata/starpos/ (si faltan VENTAS_*.csv devuelve false para t.Skip).
func cargarExportesStarPOSTest(t *testing.T) (archivosJornadaStarPOS, bool) {
	t.Helper()
	arch, ok, err := resolverExportesDesdeEnv(
		os.Getenv("POS_STARPOS_VENTAS_DIR"),
		filepath.Join(raizRepo, "testdata", "starpos"),
	)
	if err != nil {
		t.Fatalf("exportes StarPOS: %v", err)
	}
	return arch, ok
}

// parsearCentavosExactos convierte un importe decimal a Centavos sin float y sin
// redondear decimales ocultos (exige hasta 2 decimales, RNF-12).
func parsearCentavosExactos(texto string) (dinero.Centavos, error) {
	s := strings.TrimSpace(texto)
	if s == "" {
		return 0, fmt.Errorf("importe vacío")
	}
	sinSigno := strings.TrimPrefix(strings.TrimPrefix(s, "+"), "-")
	if idx := strings.IndexAny(sinSigno, ".,"); idx >= 0 {
		dec := sinSigno[idx+1:]
		if len(dec) > 2 {
			return 0, fmt.Errorf("importe %q tiene más de 2 decimales", texto)
		}
	}
	return dinero.ParsearCentavos(s)
}

// parsearMilesimasExactas convierte una cantidad decimal (ej. "3.0", "0.250") a
// dinero.Milesimas usando solo aritmética entera (RNF-12).
func parsearMilesimasExactas(texto string) (dinero.Milesimas, error) {
	s := strings.TrimSpace(texto)
	if s == "" {
		return 0, fmt.Errorf("cantidad vacía")
	}
	if strings.HasPrefix(s, "-") {
		return 0, fmt.Errorf("cantidad negativa %q", texto)
	}
	s = strings.TrimPrefix(s, "+")

	enteraStr := s
	fracStr := ""
	if ent, fr, ok := strings.Cut(s, "."); ok {
		enteraStr, fracStr = ent, fr
	} else if ent, fr, ok := strings.Cut(s, ","); ok {
		enteraStr, fracStr = ent, fr
	}
	if enteraStr == "" || strings.ContainsAny(fracStr, ".,") {
		return 0, fmt.Errorf("cantidad inválida %q", texto)
	}
	for i := 0; i < len(enteraStr); i++ {
		if enteraStr[i] < '0' || enteraStr[i] > '9' {
			return 0, fmt.Errorf("cantidad inválida %q", texto)
		}
	}
	for i := 0; i < len(fracStr); i++ {
		if fracStr[i] < '0' || fracStr[i] > '9' {
			return 0, fmt.Errorf("cantidad inválida %q", texto)
		}
	}
	if len(fracStr) > 3 {
		for i := 3; i < len(fracStr); i++ {
			if fracStr[i] != '0' {
				return 0, fmt.Errorf("cantidad %q excede milésimas", texto)
			}
		}
		fracStr = fracStr[:3]
	}
	for len(fracStr) < 3 {
		fracStr += "0"
	}

	ent, err := strconv.ParseInt(enteraStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("cantidad inválida %q: %w", texto, err)
	}
	fr, err := strconv.ParseInt(fracStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("cantidad inválida %q: %w", texto, err)
	}
	if ent > (math.MaxInt64-fr)/1000 {
		return 0, fmt.Errorf("cantidad fuera de rango %q", texto)
	}
	total := ent*1000 + fr
	if total <= 0 {
		return 0, fmt.Errorf("cantidad debe ser positiva (%q)", texto)
	}
	return dinero.Milesimas(total), nil
}

func indiceColumnas(cols []string, requeridas ...string) (map[string]int, error) {
	idx := make(map[string]int, len(cols))
	for i, c := range cols {
		k := strings.ToLower(strings.TrimSpace(c))
		if _, dup := idx[k]; !dup {
			idx[k] = i
		}
	}
	for _, req := range requeridas {
		if _, ok := idx[req]; !ok {
			return nil, fmt.Errorf("falta columna requerida %q", req)
		}
	}
	return idx, nil
}

func campoCol(fila dominio.FilaCSV, idx map[string]int, col string) (string, error) {
	i := idx[col]
	if i >= len(fila.Campos) {
		return "", fmt.Errorf("línea %d sin columna %q", fila.Numero, col)
	}
	return strings.TrimSpace(fila.Campos[i]), nil
}

func parsearJornadaStarPOS(arch archivosJornadaStarPOS) (jornadaStarPOS, error) {
	cabBytes, err := os.ReadFile(arch.Cabecera)
	if err != nil {
		return jornadaStarPOS{}, fmt.Errorf("leer cabecera %q: %w", arch.Cabecera, err)
	}
	detBytes, err := os.ReadFile(arch.Detalle)
	if err != nil {
		return jornadaStarPOS{}, fmt.Errorf("leer detalle %q: %w", arch.Detalle, err)
	}
	pieBytes, err := os.ReadFile(arch.Pie)
	if err != nil {
		return jornadaStarPOS{}, fmt.Errorf("leer pie %q: %w", arch.Pie, err)
	}
	return parsearJornadaStarPOSBytes(cabBytes, detBytes, pieBytes)
}

func parsearJornadaStarPOSBytes(cabBytes, detBytes, pieBytes []byte) (jornadaStarPOS, error) {
	cabCSV, err := dominio.ParsearCSVStarPOS(cabBytes)
	if err != nil {
		return jornadaStarPOS{}, fmt.Errorf("parsear cabecera: %w", err)
	}
	detCSV, err := dominio.ParsearCSVStarPOS(detBytes)
	if err != nil {
		return jornadaStarPOS{}, fmt.Errorf("parsear detalle: %w", err)
	}
	pieCSV, err := dominio.ParsearCSVStarPOS(pieBytes)
	if err != nil {
		return jornadaStarPOS{}, fmt.Errorf("parsear pie: %w", err)
	}

	cabIdx, err := indiceColumnas(cabCSV.Columnas, "id_interno", "nro_comp", "fecha_hora", "total")
	if err != nil {
		return jornadaStarPOS{}, fmt.Errorf("cabecera: %w", err)
	}
	detIdx, err := indiceColumnas(detCSV.Columnas, "id_interno", "nro_linea", "id_articulo", "cod_barra", "cant_uni", "descripcion", "total", "tipo")
	if err != nil {
		return jornadaStarPOS{}, fmt.Errorf("detalle: %w", err)
	}
	pieIdx, err := indiceColumnas(pieCSV.Columnas, "id_interno", "id_mediopago", "desc_medio", "tipo_pago", "total")
	if err != nil {
		return jornadaStarPOS{}, fmt.Errorf("pie: %w", err)
	}

	ventasPorID := make(map[string]*ventaStarPOS, len(cabCSV.Filas))
	for _, f := range cabCSV.Filas {
		idInt, err := campoCol(f, cabIdx, "id_interno")
		if err != nil {
			return jornadaStarPOS{}, fmt.Errorf("cabecera: %w", err)
		}
		if idInt == "" {
			return jornadaStarPOS{}, fmt.Errorf("cabecera línea %d: id_interno vacío", f.Numero)
		}
		if _, dup := ventasPorID[idInt]; dup {
			return jornadaStarPOS{}, fmt.Errorf("cabecera línea %d: id_interno duplicado %q", f.Numero, idInt)
		}
		nroComp, err := campoCol(f, cabIdx, "nro_comp")
		if err != nil {
			return jornadaStarPOS{}, fmt.Errorf("cabecera: %w", err)
		}
		fechaHora, err := campoCol(f, cabIdx, "fecha_hora")
		if err != nil {
			return jornadaStarPOS{}, fmt.Errorf("cabecera: %w", err)
		}
		totalStr, err := campoCol(f, cabIdx, "total")
		if err != nil {
			return jornadaStarPOS{}, fmt.Errorf("cabecera: %w", err)
		}
		total, err := parsearCentavosExactos(totalStr)
		if err != nil {
			return jornadaStarPOS{}, fmt.Errorf("cabecera línea %d (%s): %w", f.Numero, idInt, err)
		}
		if total <= 0 {
			return jornadaStarPOS{}, fmt.Errorf("cabecera línea %d (%s): total no positivo %d", f.Numero, idInt, total)
		}
		ventasPorID[idInt] = &ventaStarPOS{
			IDInterno:     idInt,
			NroComp:       nroComp,
			FechaHora:     fechaHora,
			TotalCentavos: total,
		}
	}

	for _, f := range detCSV.Filas {
		idInt, err := campoCol(f, detIdx, "id_interno")
		if err != nil {
			return jornadaStarPOS{}, fmt.Errorf("detalle: %w", err)
		}
		v, ok := ventasPorID[idInt]
		if !ok {
			return jornadaStarPOS{}, fmt.Errorf("detalle línea %d: id_interno %q sin cabecera", f.Numero, idInt)
		}
		nroLineaStr, err := campoCol(f, detIdx, "nro_linea")
		if err != nil {
			return jornadaStarPOS{}, fmt.Errorf("detalle: %w", err)
		}
		nroLinea, err := strconv.Atoi(nroLineaStr)
		if err != nil {
			return jornadaStarPOS{}, fmt.Errorf("detalle línea %d: nro_linea %q inválido: %w", f.Numero, nroLineaStr, err)
		}
		idArt, _ := campoCol(f, detIdx, "id_articulo")
		codBarra, _ := campoCol(f, detIdx, "cod_barra")
		cantStr, err := campoCol(f, detIdx, "cant_uni")
		if err != nil {
			return jornadaStarPOS{}, fmt.Errorf("detalle: %w", err)
		}
		cantMil, err := parsearMilesimasExactas(cantStr)
		if err != nil {
			return jornadaStarPOS{}, fmt.Errorf("detalle línea %d (%s): %w", f.Numero, idInt, err)
		}
		desc, _ := campoCol(f, detIdx, "descripcion")
		totalStr, err := campoCol(f, detIdx, "total")
		if err != nil {
			return jornadaStarPOS{}, fmt.Errorf("detalle: %w", err)
		}
		totalLin, err := parsearCentavosExactos(totalStr)
		if err != nil {
			return jornadaStarPOS{}, fmt.Errorf("detalle línea %d (%s): %w", f.Numero, idInt, err)
		}
		if totalLin <= 0 {
			return jornadaStarPOS{}, fmt.Errorf("detalle línea %d (%s): importe no positivo %d", f.Numero, idInt, totalLin)
		}
		tipo, _ := campoCol(f, detIdx, "tipo")

		var cantEnt int64
		var precioUnit dinero.Centavos
		if cantMil%1000 == 0 {
			cantEnt = int64(cantMil) / 1000
			if int64(totalLin)%cantEnt != 0 {
				return jornadaStarPOS{}, fmt.Errorf(
					"detalle línea %d (%s): total %d no divisible por cant_uni %d",
					f.Numero, idInt, totalLin, cantEnt,
				)
			}
			precioUnit = dinero.Centavos(int64(totalLin) / cantEnt)
		}

		v.Lineas = append(v.Lineas, lineaStarPOS{
			NroLinea:               nroLinea,
			IDArticulo:             idArt,
			CodBarra:               codBarra,
			CantidadMilesimas:      cantMil,
			CantidadEntera:         cantEnt,
			Descripcion:            desc,
			TotalCentavos:          totalLin,
			PrecioUnitarioCentavos: precioUnit,
			Tipo:                   tipo,
		})
	}

	for _, f := range pieCSV.Filas {
		idInt, err := campoCol(f, pieIdx, "id_interno")
		if err != nil {
			return jornadaStarPOS{}, fmt.Errorf("pie: %w", err)
		}
		v, ok := ventasPorID[idInt]
		if !ok {
			return jornadaStarPOS{}, fmt.Errorf("pie línea %d: id_interno %q sin cabecera", f.Numero, idInt)
		}
		idMedio, _ := campoCol(f, pieIdx, "id_mediopago")
		descMedioRaw, _ := campoCol(f, pieIdx, "desc_medio")
		descMedio := strings.ToUpper(strings.TrimSpace(descMedioRaw))
		if !mediosStarPOSReconocidos[descMedio] {
			return jornadaStarPOS{}, fmt.Errorf("pie línea %d (%s): medio de pago desconocido %q", f.Numero, idInt, descMedioRaw)
		}
		tipoPago, _ := campoCol(f, pieIdx, "tipo_pago")
		totalStr, err := campoCol(f, pieIdx, "total")
		if err != nil {
			return jornadaStarPOS{}, fmt.Errorf("pie: %w", err)
		}
		totalPago, err := parsearCentavosExactos(totalStr)
		if err != nil {
			return jornadaStarPOS{}, fmt.Errorf("pie línea %d (%s): %w", f.Numero, idInt, err)
		}
		if totalPago <= 0 {
			return jornadaStarPOS{}, fmt.Errorf("pie línea %d (%s): importe no positivo %d", f.Numero, idInt, totalPago)
		}
		v.Pagos = append(v.Pagos, pagoStarPOS{
			IDMedioPago:   idMedio,
			DescMedio:     descMedio,
			TipoPago:      tipoPago,
			TotalCentavos: totalPago,
		})
	}

	out := jornadaStarPOS{
		CodificacionDetalle: detCSV.Codificacion,
		Ventas:              make([]ventaStarPOS, 0, len(ventasPorID)),
		TotalesPorMedio:     make(map[string]dinero.Centavos),
	}

	for _, v := range ventasPorID {
		if len(v.Lineas) == 0 {
			return jornadaStarPOS{}, fmt.Errorf("venta %s (%s): cabecera sin líneas en detalle", v.NroComp, v.IDInterno)
		}
		if len(v.Pagos) == 0 {
			return jornadaStarPOS{}, fmt.Errorf("venta %s (%s): cabecera sin pagos en pie", v.NroComp, v.IDInterno)
		}

		var sumaDet dinero.Centavos
		for _, l := range v.Lineas {
			sumaDet += l.TotalCentavos
		}
		if sumaDet != v.TotalCentavos {
			return jornadaStarPOS{}, fmt.Errorf(
				"venta %s (%s): suma detalle (%d) != cabecera (%d)",
				v.NroComp, v.IDInterno, sumaDet, v.TotalCentavos,
			)
		}

		var sumaPie dinero.Centavos
		for _, p := range v.Pagos {
			sumaPie += p.TotalCentavos
			out.TotalesPorMedio[p.DescMedio] += p.TotalCentavos
		}
		if sumaPie != v.TotalCentavos {
			return jornadaStarPOS{}, fmt.Errorf(
				"venta %s (%s): suma pie (%d) != cabecera (%d)",
				v.NroComp, v.IDInterno, sumaPie, v.TotalCentavos,
			)
		}

		slices.SortStableFunc(v.Lineas, func(a, b lineaStarPOS) int {
			return cmp.Compare(a.NroLinea, b.NroLinea)
		})

		out.TotalCentavos += v.TotalCentavos
		out.Ventas = append(out.Ventas, *v)
	}

	slices.SortFunc(out.Ventas, func(a, b ventaStarPOS) int {
		return cmp.Or(
			cmp.Compare(a.NroComp, b.NroComp),
			cmp.Compare(a.FechaHora, b.FechaHora),
			cmp.Compare(a.IDInterno, b.IDInterno),
		)
	})

	return out, nil
}

// doc 1.6
func TestDescubrirExportesStarPOS(t *testing.T) {
	t.Run("exportes reales sin confundir DETALLE_CABECERA con DETALLE", func(t *testing.T) {
		dir := t.TempDir()
		archivos := []string{
			"VENTAS_CABECERA_2026-11-27-135454.csv",
			"VENTAS_DETALLE_CABECERA_2026-11-27-135454.csv",
			"VENTAS_DETALLE_2026-11-27-135454.csv",
			"VENTAS_PIE_2026-11-27-135454.csv",
			"ARTICULOS1.csv",
		}
		for _, n := range archivos {
			if err := os.WriteFile(filepath.Join(dir, n), []byte("x\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}

		got, ok, err := descubrirExportesStarPOS(dir)
		if err != nil {
			t.Fatalf("descubrirExportesStarPOS: %v", err)
		}
		if !ok || got.Sintetico {
			t.Fatalf("ok=%v, Sintetico=%v; quiero true, false", ok, got.Sintetico)
		}
		if filepath.Base(got.Detalle) != "VENTAS_DETALLE_2026-11-27-135454.csv" {
			t.Errorf("Detalle = %q; se confundió con DETALLE_CABECERA", filepath.Base(got.Detalle))
		}
		if filepath.Base(got.DetalleCabecera) != "VENTAS_DETALLE_CABECERA_2026-11-27-135454.csv" {
			t.Errorf("DetalleCabecera = %q; quiero VENTAS_DETALLE_CABECERA_*", filepath.Base(got.DetalleCabecera))
		}
		if filepath.Base(got.Cabecera) != "VENTAS_CABECERA_2026-11-27-135454.csv" {
			t.Errorf("Cabecera = %q", filepath.Base(got.Cabecera))
		}
		if filepath.Base(got.Pie) != "VENTAS_PIE_2026-11-27-135454.csv" {
			t.Errorf("Pie = %q", filepath.Base(got.Pie))
		}
		if filepath.Base(got.Articulos) != "ARTICULOS1.csv" {
			t.Errorf("Articulos = %q", filepath.Base(got.Articulos))
		}
	})

	t.Run("directorio vacío devuelve encontrado=false", func(t *testing.T) {
		dir := t.TempDir()
		_, ok, err := descubrirExportesStarPOS(dir)
		if err != nil {
			t.Fatalf("esperaba nil, obtuve %v", err)
		}
		if ok {
			t.Fatalf("esperaba encontrado=false en directorio vacío")
		}
	})

	t.Run("directorio con solo ARTICULOS1.csv sin VENTAS_* devuelve encontrado=false", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "ARTICULOS1.csv"), []byte("x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, ok, err := descubrirExportesStarPOS(dir)
		if err != nil {
			t.Fatalf("esperaba nil, obtuve %v", err)
		}
		if ok {
			t.Fatalf("esperaba encontrado=false sin VENTAS_*.csv")
		}
	})

	t.Run("directorio incompleto devuelve error", func(t *testing.T) {
		dir := t.TempDir()
		for _, n := range []string{
			"VENTAS_CABECERA_2026-11-27.csv",
			"VENTAS_DETALLE_CABECERA_2026-11-27.csv",
		} {
			if err := os.WriteFile(filepath.Join(dir, n), []byte("x\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if _, _, err := descubrirExportesStarPOS(dir); err == nil {
			t.Fatalf("esperaba error por directorio incompleto (sin VENTAS_DETALLE ni VENTAS_PIE)")
		}
	})

	t.Run("POS_STARPOS_VENTAS_DIR inexistente o vacío devuelve error", func(t *testing.T) {
		vacio := t.TempDir()
		if _, _, err := resolverExportesDesdeEnv(vacio, t.TempDir()); err == nil {
			t.Fatalf("esperaba error si POS_STARPOS_VENTAS_DIR no tiene exportes")
		}
		noExiste := filepath.Join(t.TempDir(), "no-existe")
		if _, _, err := resolverExportesDesdeEnv(noExiste, t.TempDir()); err == nil {
			t.Fatalf("esperaba error si POS_STARPOS_VENTAS_DIR no existe")
		}
	})

	t.Run("cargarExportesStarPOSTest lee POS_STARPOS_VENTAS_DIR y testdata/starpos", func(t *testing.T) {
		t.Setenv("POS_STARPOS_VENTAS_DIR", filepath.Join(raizRepo, "testdata", "starpos", "sintetico"))
		arch, ok := cargarExportesStarPOSTest(t)
		if !ok || !arch.Sintetico {
			t.Fatalf("cargarExportesStarPOSTest(sintetico) = (ok=%v, Sintetico=%v); quiero true, true", ok, arch.Sintetico)
		}

		t.Setenv("POS_STARPOS_VENTAS_DIR", "")
		_, _ = cargarExportesStarPOSTest(t)
	})
}

// doc 1.6, RNF-12, RF-49, RF-59, RN-22
func TestParsearJornadaStarPOS(t *testing.T) {
	t.Run("fixture sintético Windows-1252 con totales exactos al centavo", func(t *testing.T) {
		dir := filepath.Join(raizRepo, "testdata", "starpos", "sintetico")
		arch, ok, err := descubrirExportesStarPOS(dir)
		if err != nil {
			t.Fatalf("descubrirExportesStarPOS(%s): %v", dir, err)
		}
		if !ok || !arch.Sintetico || arch.Articulos == "" {
			t.Fatalf("fixture sintético inválido: ok=%v, arch=%+v", ok, arch)
		}

		artBytes, err := os.ReadFile(arch.Articulos)
		if err != nil {
			t.Fatal(err)
		}
		artCSV, err := dominio.ParsearCSVStarPOS(artBytes)
		if err != nil {
			t.Fatalf("ParsearCSVStarPOS(articulos.csv): %v", err)
		}
		if artCSV.Codificacion != dominio.CodificacionWindows1252 || artCSV.Separador != "," {
			t.Errorf("articulos.csv formato = (%q, %q); quiero (%q, \",\")",
				artCSV.Codificacion, artCSV.Separador, dominio.CodificacionWindows1252)
		}

		j, err := parsearJornadaStarPOS(arch)
		if err != nil {
			t.Fatalf("parsearJornadaStarPOS: %v", err)
		}
		if j.CodificacionDetalle != dominio.CodificacionWindows1252 {
			t.Errorf("CodificacionDetalle = %q; quiero %q", j.CodificacionDetalle, dominio.CodificacionWindows1252)
		}
		if len(j.Ventas) != 6 {
			t.Fatalf("len(Ventas) = %d; quiero 6", len(j.Ventas))
		}

		// Verifica decodificación Windows-1252 de acentos y ñ en detalle.
		var descripciones []string
		for _, v := range j.Ventas {
			for _, l := range v.Lineas {
				descripciones = append(descripciones, l.Descripcion)
			}
		}
		for _, esperado := range []string{"Azúcar Sintética 1 kg", "Yerba Cañón Suave 500 g", "Verdulería", "Ñoquis Caseros 500 g"} {
			if !slices.Contains(descripciones, esperado) {
				t.Errorf("falta descripción decodificada %q en %v", esperado, descripciones)
			}
		}

		// Totales exactos por venta en centavos (sin float).
		esperadosPorVenta := map[string]dinero.Centavos{
			"0001-00000001": 545_000,
			"0001-00000002": 565_000,
			"0001-00000003": 495_050,
			"0001-00000004": 870_000,
			"0001-00000005": 530_000,
			"0001-00000006": 250_050,
		}
		for _, v := range j.Ventas {
			if want := esperadosPorVenta[v.NroComp]; v.TotalCentavos != want {
				t.Errorf("venta %s TotalCentavos = %d; quiero %d", v.NroComp, v.TotalCentavos, want)
			}
		}

		if j.TotalCentavos != 3_255_100 {
			t.Errorf("TotalCentavos = %d; quiero 3255100", j.TotalCentavos)
		}
		if got := j.TotalesPorMedio["EFECTIVO"]; got != 1_565_050 {
			t.Errorf("EFECTIVO = %d; quiero 1565050", got)
		}
		if got := j.TotalesPorMedio["MERCADO PAGO"]; got != 1_195_000 {
			t.Errorf("MERCADO PAGO = %d; quiero 1195000", got)
		}
		if got := j.TotalesPorMedio["VALE OFERTAS"]; got != 495_050 {
			t.Errorf("VALE OFERTAS = %d; quiero 495050", got)
		}
	})

	t.Run("casos negativos de parseo y consistencia", func(t *testing.T) {
		cabBase := "id_interno;z;tipo_comp;c_emisor;nro_comp;clisuc;id_usuario;fecha_hora;total;total_sin_imp;hostsequence;host\n" +
			"v-1;100;TK;0001;0001-00000001;0;1;2026-11-27 09:00:00;1000.0;826.45;1;CAJA1\n"
		detBase := "id_interno;tipo_comp;c_emisor;nro_comp;nro_linea;id_articulo;cod_barra;cant_uni;descripcion;total;total_sin_imp;impint;costo;cod_franquicia;tipo;porcentaje_iva\n" +
			"v-1;TK;0001;0001-00000001;1;4001;7799990000017;1.0;Prod;1000.0;826.45;0.0;500.0;;Articulo;21.0\n"
		pieBase := "id_interno;tipo_comp;c_emisor;nro_comp;id_mediopago;desc_medio;tipo_pago;total\n" +
			"v-1;TK;0001;0001-00000001;1;EFECTIVO;Efectivo;1000.0\n"

		casos := []struct {
			nombre string
			cab    string
			det    string
			pie    string
		}{
			{
				nombre: "resto no divisible total % cant != 0",
				cab:    strings.ReplaceAll(cabBase, "1000.0", "1000.01"),
				det: strings.ReplaceAll(
					strings.ReplaceAll(detBase, ";1.0;", ";2.0;"),
					";1000.0;", ";1000.01;",
				),
				pie: strings.ReplaceAll(pieBase, "1000.0", "1000.01"),
			},
			{
				nombre: "importe negativo en detalle",
				cab:    cabBase,
				det:    strings.ReplaceAll(detBase, ";1000.0;", ";-100.0;"),
				pie:    pieBase,
			},
			{
				nombre: "cabecera distinta de suma detalle",
				cab:    strings.ReplaceAll(cabBase, ";1000.0;", ";1001.0;"),
				det:    detBase,
				pie:    strings.ReplaceAll(pieBase, ";1000.0", ";1001.0"),
			},
			{
				nombre: "cabecera distinta de suma pie",
				cab:    cabBase,
				det:    detBase,
				pie:    strings.ReplaceAll(pieBase, ";1000.0", ";999.0"),
			},
			{
				nombre: "medio de pago desconocido",
				cab:    cabBase,
				det:    detBase,
				pie:    strings.ReplaceAll(pieBase, ";EFECTIVO;Efectivo;", ";CRIPTOMONEDA;Otro;"),
			},
		}

		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				if _, err := parsearJornadaStarPOSBytes([]byte(c.cab), []byte(c.det), []byte(c.pie)); err == nil {
					t.Fatalf("esperaba error en caso %q, obtuve nil", c.nombre)
				}
			})
		}
	})

	t.Run("exportes reales con POS_STARPOS_VENTAS_DIR o testdata/starpos", func(t *testing.T) {
		arch, ok := cargarExportesStarPOSTest(t)
		if !ok {
			t.Skip("sin VENTAS_*.csv en testdata/starpos/ ni POS_STARPOS_VENTAS_DIR")
		}
		j, err := parsearJornadaStarPOS(arch)
		if err != nil {
			t.Fatalf("parsearJornadaStarPOS(reales): %v", err)
		}
		if len(j.Ventas) == 0 || j.TotalCentavos <= 0 {
			t.Fatalf("jornada vacía: ventas=%d, total=%d", len(j.Ventas), j.TotalCentavos)
		}
	})
}
