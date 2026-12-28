package servicio

import (
	"context"
	"fmt"
	"slices"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/cuit"
	"pos/backend/internal/shared/db"
)

// Aptitud para cobrar (T-PC3-05, RF-54, RN-09, RN-16, CP-28): lo que el modal de cobro necesita para preseleccionar
// cuenta y pedir el receptor. Es solo lectura y nunca consulta a ARCA ni a Mercado Pago.

// CuentaAptitud dice si el CUIT de una cuenta puede facturar los rubros del ticket y cuáles le faltan.
type CuentaAptitud struct {
	ID        int64
	CUIT      string
	Apta      bool
	Faltantes []int64
}

// CondicionIVAInfo es una condición IVA del receptor con su texto.
type CondicionIVAInfo struct {
	ID          int
	Descripcion string
}

// AptitudCobro es el resultado de AptitudCobro.
type AptitudCobro struct {
	TopeCentavos       int64
	RubrosTicket       []int64
	Cuentas            []CuentaAptitud
	Cuits              []CuitFacturable
	Condiciones        []CondicionIVAInfo
	ReceptorPrecargado *ReceptorPedido
	ReceptorFijado     *ReceptorPedido
	// T-PC3-09 (RF-11, CP-09): CUIT con más margen frente al tope anual ("" = ninguno) y nivel de cada CUIT apto.
	CuitSugerido     string
	TopesMonotributo []NivelTopeCuit
	// PointAMano son las cuentas con un Point de este ticket pasado a manual: cobran la tarjeta a mano aunque sean «solo Point».
	PointAMano []int64
}

var descripcionesCondicion = map[int]string{
	1: "IVA Responsable Inscripto", 4: "IVA Sujeto Exento", 5: "Consumidor Final",
	6: "Responsable Monotributo", 13: "Monotributista Social", 15: "IVA No Alcanzado", 16: "Monotributista Trabajador Independiente Promovido",
}

// AptitudCobro calcula la aptitud del ticket abierto del dispositivo (EnCurso o con un cobro abierto).
func (s *Servicio) AptitudCobro(ctx context.Context) (AptitudCobro, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return AptitudCobro{}, err
	}
	var res AptitudCobro
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, q); err != nil {
			return err
		}
		v, err := s.repo.LeerEnCurso(ctx, q, disp.ID)
		if err != nil {
			return err
		}
		if v == nil {
			if v, err = s.repo.LeerEsperandoPago(ctx, q, disp.ID); err != nil {
				return err
			}
		}
		if v == nil {
			return dominio.ErrSinTicketCobro
		}
		if s.topeReceptor != nil {
			res.TopeCentavos = int64(s.topeReceptor())
		}
		guardado, err := s.repo.LeerReceptorVenta(ctx, q, v.ID)
		if err != nil {
			return err
		}
		if guardado.Tope != nil { // el congelado manda (dec. 12)
			res.TopeCentavos = *guardado.Tope
		}
		res.ReceptorFijado = guardado.Receptor
		res.RubrosTicket = rubrosDelTicket(v)
		if res.RubrosTicket == nil {
			res.RubrosTicket = []int64{}
		}
		slices.Sort(res.RubrosTicket)
		res.Cuentas = []CuentaAptitud{}
		res.Cuits = []CuitFacturable{}
		res.TopesMonotributo = []NivelTopeCuit{}
		var condiciones []int
		if s.cuitsFact != nil {
			if res.Cuits, err = s.cuitsAptos(ctx, q); err != nil {
				return err
			}
			if condiciones, err = s.cuitsFact.CondicionesIVA(ctx, q); err != nil {
				return err
			}
			if res.Cuentas, err = s.aptitudCuentas(ctx, q, res.RubrosTicket); err != nil {
				return err
			}
			sug, err := s.cuitsFact.SugerenciaTope(ctx, q)
			if err != nil {
				return err
			}
			res.CuitSugerido, res.TopesMonotributo = sug.CuitSugerido, sug.Niveles
		}
		if len(condiciones) == 0 {
			condiciones = condicionesRespaldo
		}
		for _, id := range condiciones {
			d, ok := descripcionesCondicion[id]
			if !ok {
				d = fmt.Sprintf("Condición %d", id)
			}
			res.Condiciones = append(res.Condiciones, CondicionIVAInfo{ID: id, Descripcion: d})
		}
		intentos, err := s.intentosDe(ctx, q, v.ID)
		if err != nil {
			return err
		}
		res.PointAMano = cuentasPointAMano(intentos)
		res.ReceptorPrecargado, err = s.precargarReceptor(ctx, q, v)
		return err
	})
	if err != nil {
		return AptitudCobro{}, err
	}
	return res, nil
}

func (s *Servicio) aptitudCuentas(ctx context.Context, q db.Ejecutor, rubros []int64) ([]CuentaAptitud, error) {
	cuentas, err := s.repo.ListarCuentasCobroActivas(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]CuentaAptitud, 0, len(cuentas))
	habilitadosPorCuit := map[string][]int64{}
	for _, c := range cuentas {
		hab, vista := habilitadosPorCuit[c.CUIT]
		if !vista {
			if hab, err = s.cuitsFact.RubrosHabilitados(ctx, q, c.CUIT); err != nil {
				return nil, err
			}
			habilitadosPorCuit[c.CUIT] = hab
		}
		falt := []int64{}
		if len(hab) > 0 { // sin filas factura todo (dec. 2)
			for _, r := range rubros {
				if !slices.Contains(hab, r) {
					falt = append(falt, r)
				}
			}
		}
		out = append(out, CuentaAptitud{ID: c.ID, CUIT: c.CUIT, Apta: len(falt) == 0, Faltantes: falt})
	}
	return out, nil
}

// precargarReceptor arma el receptor desde el documento del cliente solo si valida; si no, nil (dec. 10).
func (s *Servicio) precargarReceptor(ctx context.Context, q db.Ejecutor, v *dominio.Venta) (*ReceptorPedido, error) {
	if v.ClienteID == nil {
		return nil, nil
	}
	nro, err := s.repo.LeerDocumentoCliente(ctx, q, *v.ClienteID)
	if err != nil || nro == "" {
		return nil, err
	}
	tipo := 96
	if len(nro) == 11 {
		if _, err := cuit.Normalizar(nro); err != nil {
			return nil, nil
		}
		tipo = 80
	}
	r := ReceptorPedido{DocTipo: tipo, DocNro: nro, CondicionIVA: 5}
	if validarReceptor(r, nil) != nil {
		return nil, nil
	}
	return &r, nil
}
