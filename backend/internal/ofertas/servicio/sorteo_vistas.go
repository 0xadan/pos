package servicio

// Lo que se muestra del sorteo: lista, ficha, «en marcha», cupones y el costo del premio (RF-100).

import (
	"context"
	"slices"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

const paginaCupones = 50

// VistaGanador es un resultado con lo que se muestra de su venta.
type VistaGanador struct {
	ResultadoSorteo
	Venta *VentaSorteada // nil = cupón gratis
}

// CostoSorteo es cuánto cuesta el premio y cuánto hay que vender de más (nil = todavía no se puede calcular).
type CostoSorteo struct {
	Costo       dinero.Centavos
	Margen      *dinero.PuntosBasicos
	VentasDeMas *dinero.Centavos
	Ejemplos    []EjemploSorteo
}

// EjemploSorteo es cuántos números saca una compra.
type EjemploSorteo struct {
	Compra  dinero.Centavos
	Numeros int
}

// VistaSorteo es la ficha.
type VistaSorteo struct {
	Sorteo
	Situacion   dominio.SituacionSorteo
	RetiraHasta string
	Conteos     ConteosSorteo
	Costo       CostoSorteo
	Ganador     *VistaGanador
	Anteriores  []VistaGanador // del último al primero
	OtroDesde   string         // "" = no corresponde
}

// FilaSorteo es un renglón de la lista.
type FilaSorteo struct {
	Sorteo
	Situacion dominio.SituacionSorteo
	EnJuego   int
	Premio    dinero.Centavos
	Ganador   int // 0 = sin ganador
}

// VistaEnMarcha es lo que ve el Cajero: nunca costos ni margen.
type VistaEnMarcha struct {
	Sorteo     *VistaSorteo // sin costo
	GratisHoy  int
	GratisTope int
}

// VistaCupon es un renglón de la lista de cupones.
type VistaCupon struct {
	CuponSorteo
	Numeros     []NumeroSorteo
	Venta       *VentaSorteada // nil = gratis
	SinImprimir bool
}

// PaginaCuponesSorteo es una página de cupones; ConPlata=false para el Cajero.
type PaginaCuponesSorteo struct {
	Cupones  []VistaCupon
	Total    int
	ConPlata bool
}

func costoDePremio(premio []dominio.PremioSorteo) (dinero.Centavos, error) {
	var total dinero.Centavos
	for _, p := range premio {
		c, err := dinero.ImporteLinea(p.CostoCentavos, p.CantidadMilesimas)
		if err != nil {
			return 0, err
		}
		total += c
	}
	return total, nil
}

// costo completa margen y ventas de más con el mes en curso.
func (s *Sorteos) costo(ctx context.Context, premio []dominio.PremioSorteo) (CostoSorteo, error) {
	var out CostoSorteo
	var err error
	if out.Costo, err = costoDePremio(premio); err != nil {
		return out, err
	}
	margen, ok, err := s.d.Ventas.MargenDelMes(ctx, s.ahora())
	if err != nil || !ok {
		return out, err
	}
	out.Margen = &margen
	if v, ok := dinero.VentasDeMas(out.Costo, margen); ok {
		out.VentasDeMas = &v
	}
	return out, nil
}

// Simular dice cuánto cuesta un premio sin guardar nada.
func (s *Sorteos) Simular(ctx context.Context, premio []dominio.PremioSorteo, monto dinero.Centavos, tope int) (CostoSorteo, error) {
	d, err := normalizar(dominio.DatosSorteo{Premio: premio})
	if err != nil {
		return CostoSorteo{}, err
	}
	if err := s.lector(ctx, func(q db.Ejecutor) error {
		d.Premio, err = s.conCostos(ctx, q, d.Premio)
		return err
	}); err != nil {
		return CostoSorteo{}, err
	}
	for _, p := range d.Premio {
		if p.CostoCentavos <= 0 {
			return CostoSorteo{}, errCampo("premio", "Ese producto no tiene costo cargado.")
		}
	}
	out, err := s.costo(ctx, d.Premio)
	if err != nil {
		return out, err
	}
	if monto > 0 && monto <= dinero.MaxImporteCentavos && tope > 0 {
		for _, compra := range []dinero.Centavos{monto - 100, monto*3 + monto/2, monto * 8} {
			if compra <= 0 {
				continue
			}
			n, _ := dominio.NumerosPorCompra(compra, monto, tope)
			out.Ejemplos = append(out.Ejemplos, EjemploSorteo{compra, n})
		}
	}
	return out, nil
}

// premioConNombres es el premio guardado (costo del momento en que se guardó) con los nombres de hoy.
func (s *Sorteos) premioConNombres(ctx context.Context, id int64) ([]dominio.PremioSorteo, error) {
	var premio []dominio.PremioSorteo
	if err := s.lector(ctx, func(q db.Ejecutor) (err error) {
		premio, err = s.d.Repo.Premio(ctx, q, id)
		return err
	}); err != nil {
		return nil, err
	}
	for i := range premio {
		nombre, err := s.d.Cat.NombreProducto(ctx, premio[i].ProductoID)
		if err != nil {
			return nil, err
		}
		premio[i].Nombre = nombre
	}
	return premio, nil
}

// retiraHasta es el plazo del ganador vigente o, sin ganador, el que va impreso en el cupón.
func retiraHasta(so Sorteo, g *ResultadoSorteo) string {
	if g != nil {
		return g.RetiraHasta
	}
	t, ok := dominio.LeerDia(so.Datos.FechaSorteo)
	if !ok || so.Datos.PlazoDias <= 0 {
		return ""
	}
	return dominio.RetiraHasta(so.Datos.FechaSorteo, t, so.Datos.PlazoDias)
}

// base arma lo común de la ficha y de «en marcha»: sorteo, situación, premio y conteos.
func (s *Sorteos) base(ctx context.Context, id int64) (VistaSorteo, []ResultadoSorteo, error) {
	var out VistaSorteo
	var rs []ResultadoSorteo
	if err := s.lector(ctx, func(q db.Ejecutor) (err error) {
		if out.Sorteo, err = s.leer(ctx, q, id); err != nil {
			return err
		}
		if out.Situacion, rs, err = s.situacion(ctx, q, out.Sorteo); err != nil {
			return err
		}
		out.Conteos, err = s.d.Repo.Conteos(ctx, q, id)
		return err
	}); err != nil {
		return out, nil, err
	}
	premio, err := s.premioConNombres(ctx, id)
	if err != nil {
		return out, nil, err
	}
	out.Datos.Premio = premio
	out.RetiraHasta = retiraHasta(out.Sorteo, vigente(rs))
	return out, rs, nil
}

func ventasDe(resultados []ResultadoSorteo) []int64 {
	var ids []int64
	for _, r := range resultados {
		if r.VentaID != 0 {
			ids = append(ids, r.VentaID)
		}
	}
	return ids
}

func ventaDe(ventas map[int64]VentaSorteada, id int64) *VentaSorteada {
	if v, ok := ventas[id]; ok {
		return &v
	}
	return nil
}

// Ver es la ficha del Dueño.
func (s *Sorteos) Ver(ctx context.Context, id int64) (VistaSorteo, error) {
	out, rs, err := s.base(ctx, id)
	if err != nil {
		return out, err
	}
	if out.Costo, err = s.costo(ctx, out.Datos.Premio); err != nil {
		return out, err
	}
	g := vigente(rs)
	if g == nil {
		return out, nil
	}
	ventas, err := s.d.Ventas.VentasDeCupones(ctx, ventasDe(rs))
	if err != nil {
		return out, err
	}
	out.Ganador = &VistaGanador{*g, ventaDe(ventas, g.VentaID)}
	for _, r := range slices.Backward(rs[:len(rs)-1]) {
		out.Anteriores = append(out.Anteriores, VistaGanador{r, ventaDe(ventas, r.VentaID)})
	}
	if g.Retiro == nil {
		if d, ok := dominio.LeerDia(g.RetiraHasta); ok {
			out.OtroDesde = dominio.DiaAR(d.AddDate(0, 0, 1))
		}
	}
	return out, nil
}

// Listar son todos los sorteos, del último al primero.
func (s *Sorteos) Listar(ctx context.Context) ([]FilaSorteo, error) {
	var out []FilaSorteo
	err := s.lector(ctx, func(q db.Ejecutor) error {
		todos, err := s.d.Repo.Listar(ctx, q)
		if err != nil {
			return err
		}
		for _, so := range todos {
			f := FilaSorteo{Sorteo: so}
			var rs []ResultadoSorteo
			if f.Situacion, rs, err = s.situacion(ctx, q, so); err != nil {
				return err
			}
			if g := vigente(rs); g != nil {
				f.Ganador = g.Numero
			}
			c, err := s.d.Repo.Conteos(ctx, q, so.ID)
			if err != nil {
				return err
			}
			f.EnJuego = c.EnJuego
			premio, err := s.d.Repo.Premio(ctx, q, so.ID)
			if err != nil {
				return err
			}
			if f.Premio, err = costoDePremio(premio); err != nil {
				return err
			}
			out = append(out, f)
		}
		return nil
	})
	return out, err
}

// enMarchaID es el sorteo en marcha ahora (0 = ninguno).
func (s *Sorteos) enMarchaID(ctx context.Context, q db.Ejecutor) (int64, error) {
	ahora := s.ahora()
	so, ok, err := s.d.Repo.ActivosEn(ctx, q, ahora)
	if err != nil || !ok {
		return 0, err
	}
	sit, _, err := s.situacion(ctx, q, so)
	if err != nil || sit != dominio.SorteoEnMarcha {
		return 0, err
	}
	return so.ID, nil
}

// gratisHoy cuenta los cupones gratis del día de Buenos Aires.
func (s *Sorteos) gratisHoy(ctx context.Context, q db.Ejecutor, ahora time.Time) (int, error) {
	ini, _ := dominio.LeerDia(dominio.DiaAR(ahora))
	return s.d.Repo.GratisEntre(ctx, q, ini, ini.AddDate(0, 0, 1))
}

// EnMarcha es el sorteo en marcha, sin plata del negocio.
func (s *Sorteos) EnMarcha(ctx context.Context) (VistaEnMarcha, error) {
	out := VistaEnMarcha{GratisTope: s.d.Config().GratisPorDia}
	var id int64
	if err := s.lector(ctx, func(q db.Ejecutor) (err error) {
		if out.GratisHoy, err = s.gratisHoy(ctx, q, s.ahora()); err != nil {
			return err
		}
		id, err = s.enMarchaID(ctx, q)
		return err
	}); err != nil || id == 0 {
		return out, err
	}
	v, _, err := s.base(ctx, id)
	if err != nil {
		return out, err
	}
	out.Sorteo = &v
	return out, nil
}

// vistaCupon arma el renglón de un cupón.
func (s *Sorteos) vistaCupon(ctx context.Context, q db.Ejecutor, c CuponSorteo) (VistaCupon, error) {
	out := VistaCupon{CuponSorteo: c}
	var err error
	if out.Numeros, err = s.d.Repo.NumerosDeCupon(ctx, q, c.ID); err != nil {
		return out, err
	}
	i, ok, err := s.d.Repo.UltimaImpresion(ctx, q, c.ID)
	if err != nil {
		return out, err
	}
	out.SinImprimir = ok && i.ImpresoEn.IsZero() && slices.ContainsFunc(out.Numeros, func(n NumeroSorteo) bool { return !n.Anulado })
	return out, nil
}

// conVentas completa los datos de la venta de cada cupón.
func (s *Sorteos) conVentas(ctx context.Context, cupones []VistaCupon) error {
	var ids []int64
	for _, c := range cupones {
		if c.VentaID != 0 {
			ids = append(ids, c.VentaID)
		}
	}
	ventas, err := s.d.Ventas.VentasDeCupones(ctx, ids)
	if err != nil {
		return err
	}
	for i := range cupones {
		cupones[i].Venta = ventaDe(ventas, cupones[i].VentaID)
	}
	return nil
}

// Cupones son los del sorteo, de a 50. El Cajero ve solo los del sorteo en marcha y sin importes.
func (s *Sorteos) Cupones(ctx context.Context, sorteoID, antesDe int64) (PaginaCuponesSorteo, error) {
	var out PaginaCuponesSorteo
	quien, err := quienDe(ctx)
	if err != nil {
		return out, err
	}
	out.ConPlata = !quien.cajero
	if err := s.lector(ctx, func(q db.Ejecutor) error {
		if _, err := s.leer(ctx, q, sorteoID); err != nil {
			return err
		}
		if quien.cajero {
			marcha, err := s.enMarchaID(ctx, q)
			if err != nil {
				return err
			}
			if marcha != sorteoID {
				return errSorteoSinPermiso
			}
		}
		cupones, err := s.d.Repo.Cupones(ctx, q, sorteoID, antesDe, paginaCupones)
		if err != nil {
			return err
		}
		for _, c := range cupones {
			v, err := s.vistaCupon(ctx, q, c)
			if err != nil {
				return err
			}
			out.Cupones = append(out.Cupones, v)
		}
		out.Total, err = s.d.Repo.TotalCupones(ctx, q, sorteoID)
		return err
	}); err != nil {
		return out, err
	}
	return out, s.conVentas(ctx, out.Cupones)
}

// cupon es el renglón de un cupón, para la respuesta de cupón gratis y reimprimir.
func (s *Sorteos) cupon(ctx context.Context, id int64) (VistaCupon, error) {
	var v VistaCupon
	if err := s.lector(ctx, func(q db.Ejecutor) error {
		c, ok, err := s.d.Repo.LeerCupon(ctx, q, id)
		if err != nil {
			return err
		}
		if !ok {
			return errCuponNoExiste
		}
		v, err = s.vistaCupon(ctx, q, c)
		return err
	}); err != nil {
		return v, err
	}
	lista := []VistaCupon{v}
	if err := s.conVentas(ctx, lista); err != nil {
		return v, err
	}
	return lista[0], nil
}
