package servicio

import (
	"context"
	"slices"
	"strings"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

// Tope anual del monotributo (T-PC3-09, RF-11, RF-70, RN-02). Todo sale de la base local: nada llama a ARCA.

const (
	entidadTope = "tope_monotributo"
	// AclaracionTope aclara qué mide el número (no son los ingresos brutos que usa ARCA).
	AclaracionTope = "Mide lo facturado desde este sistema en los últimos 12 meses, no los ingresos brutos que usa ARCA."
)

// CuitTope es el estado de un CUIT frente a su tope.
type CuitTope struct {
	CUIT, RazonSocial, Categoria string
	TopeAnualCentavos            *dinero.Centavos
	Facturado, EnTramite         dinero.Centavos
	CategoriaInvalida            bool
	Estado                       dominio.EstadoTopeCuit
}

// ResumenTope es lo que muestra Configuración → CUITs.
type ResumenTope struct {
	Aclaracion   string
	Desde, Hasta string
	Cuits        []CuitTope
	CuitSugerido string
	Recordatorio *dominio.RecordatorioTope
}

// NivelTopeCuit es el nivel de un CUIT apto para facturar; PorcentajePB es nil sin tope.
type NivelTopeCuit struct {
	CUIT         string
	Nivel        dominio.NivelTope
	PorcentajePB *dinero.PuntosBasicos
}

// SugerenciaTope es el CUIT con más margen y el nivel de cada CUIT apto.
type SugerenciaTope struct {
	CuitSugerido string
	Niveles      []NivelTopeCuit
}

// ListarTopes devuelve los topes por categoría.
func (s *Servicio) ListarTopes(ctx context.Context) ([]dominio.TopeMonotributo, error) {
	var l []dominio.TopeMonotributo
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		l, err = s.repo.ListarTopes(ctx, q)
		return err
	})
	return l, err
}

func validarFechaTope(v string) bool {
	t, err := time.Parse("2006-01-02", v)
	return err == nil && t.Format("2006-01-02") == v
}

func detalleTope(accion string, t dominio.TopeMonotributo) map[string]any {
	return map[string]any{
		"accion": accion, "categoria": t.Categoria, "vigencia_desde": t.VigenciaDesde, "tope_anual_centavos": int64(t.TopeAnualCentavos),
	}
}

// AltaTope guarda un tope con PIN del Dueño y auditoría en la misma transacción (RN-21).
func (s *Servicio) AltaTope(ctx context.Context, t dominio.TopeMonotributo, pin registro.Secreto) (dominio.TopeMonotributo, error) {
	cat, _ := dominio.NormalizarCategoria(t.Categoria) // inválida → "" y Validar la rechaza
	t.Categoria = cat
	if err := t.Validar(); err != nil {
		return dominio.TopeMonotributo{}, dominio.ErrTopeInvalido
	}
	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin)
	if err != nil {
		return dominio.TopeMonotributo{}, err
	}
	var res dominio.TopeMonotributo
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		if res, err = s.repo.InsertarTope(ctx, tx, t, s.ahora()); err != nil {
			return err
		}
		return s.auditarEntidad(ctx, tx, disp, operadorID, duenoID, entidadTope, &res.ID, detalleTope("tope_alta", res))
	})
	if err != nil {
		return dominio.TopeMonotributo{}, err
	}
	return res, nil
}

// EditarTope cambia monto y vigencia de un tope con PIN y auditoría (detalle con el antes).
func (s *Servicio) EditarTope(ctx context.Context, id int64, tope dinero.Centavos, vigenciaDesde string, pin registro.Secreto) (dominio.TopeMonotributo, error) {
	if tope <= 0 || !validarFechaTope(vigenciaDesde) {
		return dominio.TopeMonotributo{}, dominio.ErrTopeInvalido
	}
	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin)
	if err != nil {
		return dominio.TopeMonotributo{}, err
	}
	var res dominio.TopeMonotributo
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		antes, err := s.repo.ObtenerTope(ctx, tx, id)
		if err != nil {
			return err
		}
		if res, err = s.repo.ActualizarTope(ctx, tx, id, tope, vigenciaDesde, s.ahora()); err != nil {
			return err
		}
		d := detalleTope("tope_editado", res)
		d["antes"] = map[string]any{"tope_anual_centavos": int64(antes.TopeAnualCentavos), "vigencia_desde": antes.VigenciaDesde}
		return s.auditarEntidad(ctx, tx, disp, operadorID, duenoID, entidadTope, &res.ID, d)
	})
	if err != nil {
		return dominio.TopeMonotributo{}, err
	}
	return res, nil
}

type calculoTope struct {
	desde, hasta string
	cuits        []CuitTope
	sugerido     string
	niveles      []NivelTopeCuit
}

// calcular arma el estado de cada CUIT activo y la sugerencia (solo CUIT aptos para facturar con certificado vigente).
func (s *Servicio) calcular(ctx context.Context, q db.Ejecutor) (calculoTope, error) {
	return s.calcularAl(ctx, q, s.ahora())
}

// calcularAl es calcular con la ventana de 12 meses terminada en ahora (la conciliación de un mes pasado, H19 d de PC-5).
func (s *Servicio) calcularAl(ctx context.Context, q db.Ejecutor, ahora time.Time) (calculoTope, error) {
	desde, hasta := dominio.VentanaTope(ahora)
	topes, err := s.repo.ListarTopes(ctx, q)
	if err != nil {
		return calculoTope{}, err
	}
	acum, err := s.repo.FacturadoPorCuit(ctx, q, desde, hasta)
	if err != nil {
		return calculoTope{}, err
	}
	todos, err := s.repo.ListarFiscal(ctx, q)
	if err != nil {
		return calculoTope{}, err
	}
	aptos, err := s.CuitsParaFacturar(ctx, q)
	if err != nil {
		return calculoTope{}, err
	}
	esApto := map[string]dominio.CuitFiscal{}
	for _, c := range aptos {
		esApto[c.CUIT] = c
	}
	res := calculoTope{desde: desde, hasta: hasta}
	var cands []dominio.CandidatoTope
	for _, c := range todos {
		if !c.Activo {
			continue
		}
		a := acum[c.CUIT]
		cat, okCat := dominio.NormalizarCategoria(c.Categoria)
		if !okCat {
			cat = strings.TrimSpace(c.Categoria)
		}
		x := CuitTope{CUIT: c.CUIT, RazonSocial: c.RazonSocial, Categoria: cat, CategoriaInvalida: !okCat, Facturado: a.Facturado, EnTramite: a.EnTramite}
		var tope dinero.Centavos
		if okCat {
			if t, ok := dominio.TopeVigente(topes, cat, hasta); ok {
				tope = t.TopeAnualCentavos
				x.TopeAnualCentavos = &tope
			}
		}
		dias, err := diasDeRitmo(a.PrimeraFactura, desde, hasta)
		if err != nil {
			return calculoTope{}, err
		}
		if x.Estado, err = dominio.EstadoTope(a.Facturado, a.EnTramite, tope, dias); err != nil {
			return calculoTope{}, err
		}
		res.cuits = append(res.cuits, x)
		if _, apto := esApto[c.CUIT]; apto {
			vencido, _ := dominio.EstadoCertificado(c.CertVence, ahora)
			cands = append(cands, dominio.CandidatoTope{CUIT: c.CUIT, Facturado: a.Facturado, EnTramite: a.EnTramite, Tope: tope,
				CertificadoVencido: vencido == dominio.Vencido})
			n := NivelTopeCuit{CUIT: c.CUIT, Nivel: x.Estado.Nivel}
			if x.TopeAnualCentavos != nil {
				pb := x.Estado.PorcentajePB
				n.PorcentajePB = &pb
			}
			res.niveles = append(res.niveles, n)
		}
	}
	slices.SortFunc(res.cuits, func(a, b CuitTope) int { return strings.Compare(a.CUIT, b.CUIT) })
	slices.SortFunc(res.niveles, func(a, b NivelTopeCuit) int { return strings.Compare(a.CUIT, b.CUIT) })
	if c, ok := dominio.ElegirSugerido(cands); ok {
		res.sugerido = c
	}
	return res, nil
}

// diasDeRitmo son los días desde la primera factura hasta hoy, ambos inclusive, con tope en los de la ventana.
// Sin factura con fecha (solo en trámite sin número) cuenta el día de hoy.
func diasDeRitmo(primera, desde, hasta string) (int, error) {
	h, err := time.Parse("2006-01-02", hasta)
	if err != nil {
		return 0, err
	}
	d, err := time.Parse("2006-01-02", desde)
	if err != nil {
		return 0, err
	}
	p := h
	if primera != "" {
		if p, err = time.Parse("2006-01-02", primera); err != nil {
			return 0, err
		}
	}
	dias := int(h.Sub(p)/(24*time.Hour)) + 1
	if max := int(h.Sub(d) / (24 * time.Hour)); dias > max {
		dias = max
	}
	return dias, nil
}

// ResumenTopes arma el bloque «Tope anual» desde la base local.
func (s *Servicio) ResumenTopes(ctx context.Context) (ResumenTope, error) {
	return s.ResumenTopesAl(ctx, s.ahora())
}

// ResumenTopesAl arma el bloque «Tope anual» con la ventana de 12 meses que termina en ese instante (en hora de Buenos
// Aires). El recordatorio sigue siendo el de hoy.
func (s *Servicio) ResumenTopesAl(ctx context.Context, al time.Time) (ResumenTope, error) {
	var c calculoTope
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		c, err = s.calcularAl(ctx, q, al)
		return err
	}); err != nil {
		return ResumenTope{}, err
	}
	r := ResumenTope{Aclaracion: AclaracionTope, Desde: c.desde, Hasta: c.hasta, Cuits: c.cuits, CuitSugerido: c.sugerido}
	if rec, ok := dominio.Recordatorio(s.ahora()); ok {
		r.Recordatorio = &rec
	}
	return r, nil
}

// SugerenciaTope es la sugerencia para el cobro; lee con el ejecutor de quien llama.
func (s *Servicio) SugerenciaTope(ctx context.Context, q db.Ejecutor) (SugerenciaTope, error) {
	c, err := s.calcular(ctx, q)
	if err != nil {
		return SugerenciaTope{}, err
	}
	return SugerenciaTope{CuitSugerido: c.sugerido, Niveles: c.niveles}, nil
}

func (s *Servicio) auditarEntidad(ctx context.Context, tx db.Ejecutor, disp sesion.Dispositivo, operadorID, duenoID int64, entidad string, id *int64, detalle map[string]any) error {
	aut := duenoID
	_, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID: operadorID, AutorizadoPor: &aut, DispositivoID: disp.ID,
		Accion: auditoria.AccionConfiguracionCambiada, Entidad: entidad, EntidadID: id, Detalle: detalle,
	})
	return err
}
