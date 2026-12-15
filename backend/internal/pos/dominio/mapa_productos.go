package dominio

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Mapa de productos (RF-22): Estrella, Gancho, Inmovilizado y A revisar con reglas fijas.

// CategoriaMapa es la clasificación de un producto en el mapa.
type CategoriaMapa string

const (
	MapaARevisar      CategoriaMapa = "A_REVISAR"
	MapaEstrella      CategoriaMapa = "ESTRELLA"
	MapaGancho        CategoriaMapa = "GANCHO"
	MapaInmovilizado  CategoriaMapa = "INMOVILIZADO"
	MapaSinClasificar CategoriaMapa = "SIN_CLASIFICAR"
)

func (c CategoriaMapa) prioridad() int {
	switch c {
	case MapaARevisar:
		return 0
	case MapaEstrella:
		return 1
	case MapaGancho:
		return 2
	case MapaInmovilizado:
		return 3
	}
	return 4
}

// ConfigRentabilidad son los umbrales de config/rentabilidad.json (valores iniciales del maestro).
type ConfigRentabilidad struct {
	MargenAltoPB         dinero.PuntosBasicos `json:"margen_alto_pb"`
	MargenBajoPB         dinero.PuntosBasicos `json:"margen_bajo_pb"`
	GanchoTicketFactorPB dinero.PuntosBasicos `json:"gancho_ticket_factor_pb"`
	FrecuenciaCortePB    dinero.PuntosBasicos `json:"frecuencia_corte_pb"`
	InmovilizadoAltaDias int                  `json:"inmovilizado_alta_dias"`
}

// ConfigRentabilidadPorDefecto devuelve los valores iniciales del maestro.
func ConfigRentabilidadPorDefecto() ConfigRentabilidad {
	return ConfigRentabilidad{MargenAltoPB: 2500, MargenBajoPB: 1000, GanchoTicketFactorPB: 13000, FrecuenciaCortePB: 2000, InmovilizadoAltaDias: 60}
}

// LeerConfigRentabilidad parsea el JSON; los campos ausentes toman el valor inicial y uno inválido es error.
func LeerConfigRentabilidad(datos []byte) (ConfigRentabilidad, error) {
	cfg := ConfigRentabilidadPorDefecto()
	if len(datos) > 0 {
		dec := json.NewDecoder(bytes.NewReader(datos))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&cfg); err != nil {
			return cfg, fmt.Errorf("rentabilidad.json no es válido: %w", err)
		}
		if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			return cfg, errors.New("rentabilidad.json tiene datos después del objeto")
		}
	}
	switch {
	case cfg.MargenAltoPB < 0 || cfg.MargenAltoPB > 1_000_000,
		cfg.MargenBajoPB < 0 || cfg.MargenBajoPB > cfg.MargenAltoPB,
		cfg.GanchoTicketFactorPB < 10_000 || cfg.GanchoTicketFactorPB > 1_000_000,
		cfg.FrecuenciaCortePB < 1 || cfg.FrecuenciaCortePB > 5_000,
		cfg.InmovilizadoAltaDias < 0 || cfg.InmovilizadoAltaDias > 3650:
		return cfg, fmt.Errorf("rentabilidad.json tiene un umbral fuera de rango")
	}
	return cfg, nil
}

// ProductoMapa es un producto del catálogo para el mapa.
type ProductoMapa struct {
	ID        int64
	Nombre    string
	Activo    bool
	Generico  bool // PRECIO_LIBRE: nunca Inmovilizado
	CreatedAt time.Time
}

// FilaMapa es un producto clasificado.
type FilaMapa struct {
	ProductoID             int64
	Nombre                 string
	Categoria              CategoriaMapa
	Tickets                int
	MontoCentavos          dinero.Centavos
	NetaCentavos           dinero.Centavos
	MargenNetoPB           dinero.PuntosBasicos
	TicketPromedioCentavos dinero.Centavos
	GananciaEstimada       bool
	ComisionEstimada       bool
	ConPagosDigitales      bool
}

// ClasificarMapa clasifica cada producto en una sola categoría (RF-22). La
// frecuencia son tickets distintos; el 20 % superior e inferior se corta por
// (tickets desc, id asc). Es determinista: no usa el reloj salvo `ahora`.
func ClasificarMapa(r Rentabilidad, productos []ProductoMapa, cfg ConfigRentabilidad, ahora time.Time) ([]FilaMapa, error) {
	ventas := map[int64]FilaProductoRentabilidad{}
	var universo []FilaProductoRentabilidad
	for _, p := range r.Productos {
		if p.ProductoID == nil {
			continue
		}
		ventas[*p.ProductoID] = p
		if p.Tickets > 0 {
			universo = append(universo, p)
		}
	}
	slices.SortFunc(universo, func(x, y FilaProductoRentabilidad) int {
		return cmp.Or(cmp.Compare(y.Tickets, x.Tickets), cmp.Compare(*x.ProductoID, *y.ProductoID))
	})
	k := 0
	if n := len(universo); n > 0 {
		v, err := dinero.MultiplicarDividirHaciaArriba(int64(n), int64(cfg.FrecuenciaCortePB), 10_000)
		if err != nil {
			return nil, err
		}
		k = int(v)
	}
	superior, inferior := map[int64]bool{}, map[int64]bool{}
	for i, p := range universo {
		if i < k {
			superior[*p.ProductoID] = true
		}
		if i >= len(universo)-k {
			inferior[*p.ProductoID] = true
		}
	}
	var ticketGeneral dinero.Centavos
	if r.TicketsTotales > 0 {
		v, err := dinero.MultiplicarDividir(int64(r.TicketsSumaCentavos), 1, int64(r.TicketsTotales))
		if err != nil {
			return nil, err
		}
		ticketGeneral = dinero.Centavos(v)
	}
	umbralGancho, err := dinero.AplicarPorcentaje(ticketGeneral, cfg.GanchoTicketFactorPB)
	if err != nil {
		return nil, err
	}
	limiteAlta := ahora.AddDate(0, 0, -cfg.InmovilizadoAltaDias)

	var out []FilaMapa
	vistos := map[int64]bool{}
	armar := func(id int64, nombre string, activo, generico bool, alta time.Time, tieneProducto bool) error {
		v, hay := ventas[id]
		f := FilaMapa{ProductoID: id, Nombre: nombre, Categoria: MapaSinClasificar}
		if hay {
			f.Tickets, f.MontoCentavos, f.NetaCentavos = v.Tickets, v.MontoCentavos, v.NetaCentavos
			f.GananciaEstimada, f.ComisionEstimada, f.ConPagosDigitales = v.GananciaEstimada, v.ComisionEstimada, v.TuvoPagosDigitales
			if v.Tickets > 0 {
				p, err := dinero.MultiplicarDividir(int64(v.SumaTicketsCentavos), 1, int64(v.Tickets))
				if err != nil {
					return err
				}
				f.TicketPromedioCentavos = dinero.Centavos(p)
			}
			if v.MontoCentavos > 0 {
				p, err := dinero.MultiplicarDividir(int64(v.NetaCentavos), 10_000, int64(v.MontoCentavos))
				if err != nil {
					return err
				}
				f.MargenNetoPB = dinero.PuntosBasicos(p)
			}
		}
		positivo := f.MontoCentavos > 0
		// Comparación cruzada, sin redondeo: neta/importe >= umbral/10000.
		margenMayor := func(u dinero.PuntosBasicos) bool {
			return positivo && int64(f.NetaCentavos)*10_000 >= int64(u)*int64(f.MontoCentavos)
		}
		margenMenor := func(u dinero.PuntosBasicos) bool {
			return positivo && int64(f.NetaCentavos)*10_000 < int64(u)*int64(f.MontoCentavos)
		}
		switch {
		case hay && f.NetaCentavos < 0:
			f.Categoria = MapaARevisar
		case hay && superior[id] && margenMayor(cfg.MargenAltoPB):
			f.Categoria = MapaEstrella
		case hay && superior[id] && margenMenor(cfg.MargenBajoPB) && f.TicketPromedioCentavos >= umbralGancho:
			f.Categoria = MapaGancho
		case tieneProducto && activo && !generico && alta.Before(limiteAlta) && (!hay || v.Tickets == 0 || inferior[id]):
			f.Categoria = MapaInmovilizado
		}
		if f.Categoria != MapaSinClasificar || f.Tickets > 0 || f.MontoCentavos != 0 {
			out = append(out, f)
		}
		return nil
	}
	for _, p := range productos {
		vistos[p.ID] = true
		if err := armar(p.ID, p.Nombre, p.Activo, p.Generico, p.CreatedAt, true); err != nil {
			return nil, err
		}
	}
	for id, v := range ventas { // vendidos que ya no están en el catálogo
		if !vistos[id] {
			if err := armar(id, v.Nombre, false, false, time.Time{}, false); err != nil {
				return nil, err
			}
		}
	}
	slices.SortFunc(out, func(x, y FilaMapa) int {
		return cmp.Or(cmp.Compare(x.Categoria.prioridad(), y.Categoria.prioridad()), cmp.Compare(x.ProductoID, y.ProductoID))
	})
	return out, nil
}
