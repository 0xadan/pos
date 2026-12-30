package servicio

import (
	"context"
	"fmt"
	"strings"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// Impuestos de compra con nombre (RF-92).

// ImpuestosCompra devuelve los impuestos activos: primero los de IVA, después por id.
func (s *Servicio) ImpuestosCompra(ctx context.Context) ([]dominio.ImpuestoCompra, error) {
	l, err := s.repo.ListarImpuestosCompra(ctx, s.base.Lector())
	if err != nil {
		return nil, fmt.Errorf("listar impuestos de compra: %w", err)
	}
	return l, nil
}

// resolverCostoNeto controla costo_neto_centavos e ids contra el costo final pedido y devuelve los datos
// con los dos campos normalizados (nil si no hay desglose).
func (s *Servicio) resolverCostoNeto(ctx context.Context, tx db.Ejecutor, d dominio.DatosProducto) (dominio.DatosProducto, error) {
	ids := dominio.IDsUnicos(d.CostoImpuestosIDs)
	if pct := d.CostoPorcentajes; pct != nil {
		if d.CostoNetoCentavos == nil || len(ids) > 0 {
			return d, dominio.DatosInvalidos("Los datos del costo no son válidos.")
		}
		res, err := dominio.CalcularCostoConImpuestos(*d.CostoNetoCentavos, pct.IVAPB, pct.OtrosPB)
		if err != nil {
			return d, err
		}
		if res.Final != d.CostoCentavos {
			return d, dominio.DatosInvalidos(dominio.MsgCostoNoCoincide)
		}
		d.CostoImpuestosIDs = nil
		return d, nil
	}
	if d.CostoNetoCentavos == nil || len(ids) == 0 {
		d.CostoNetoCentavos, d.CostoImpuestosIDs = nil, nil
		return d, nil
	}
	if *d.CostoNetoCentavos < 0 {
		return d, dominio.DatosInvalidos("El costo no puede ser negativo.")
	}
	activos, err := s.repo.ListarImpuestosCompra(ctx, tx)
	if err != nil {
		return d, err
	}
	var elegidos []dominio.ImpuestoCompra
	for _, id := range ids {
		hallado := false
		for _, a := range activos {
			if a.ID == id {
				elegidos, hallado = append(elegidos, a), true
				break
			}
		}
		if !hallado {
			return d, dominio.DatosInvalidos(dominio.MsgRevisarImpuestos)
		}
	}
	iva, otros, err := dominio.SepararImpuestos(elegidos)
	if err != nil {
		return d, err
	}
	res, err := dominio.CalcularCostoConImpuestos(*d.CostoNetoCentavos, iva, otros)
	if err != nil {
		return d, err
	}
	if res.Final != d.CostoCentavos {
		return d, dominio.DatosInvalidos(dominio.MsgCostoNoCoincide)
	}
	d.CostoImpuestosIDs = ids
	return d, nil
}

// sumarIVATx convierte el costo sin impuestos del alta rápida en el costo final con su desglose (RF-92). Con otros
// impuestos se guardan los porcentajes sueltos, como en la ficha de la PC.
func (s *Servicio) sumarIVATx(ctx context.Context, tx db.Ejecutor, d dominio.DatosProducto, iva, otros dinero.PuntosBasicos) (dominio.DatosProducto, error) {
	if err := dominio.ValidarIVA(iva); err != nil {
		return d, err
	}
	if d.CostoCentavos <= 0 {
		return d, dominio.DatosInvalidos("Para sumar los impuestos, escribí el costo.")
	}
	neto := d.CostoCentavos
	res, err := dominio.CalcularCostoConImpuestos(neto, iva, otros)
	if err != nil {
		return d, err
	}
	if otros != 0 {
		d.CostoCentavos, d.CostoNetoCentavos = res.Final, &neto
		d.CostoPorcentajes = &dominio.PorcentajesCosto{IVAPB: iva, OtrosPB: otros}
		return s.resolverCostoNeto(ctx, tx, d)
	}
	activos, err := s.repo.ListarImpuestosCompra(ctx, tx)
	if err != nil {
		return d, err
	}
	for _, a := range activos {
		if a.EsIVA && a.PB == iva {
			d.CostoCentavos, d.CostoNetoCentavos, d.CostoImpuestosIDs = res.Final, &neto, []int64{a.ID}
			return s.resolverCostoNeto(ctx, tx, d)
		}
	}
	return d, dominio.DatosInvalidos(dominio.MsgRevisarImpuestos)
}

// sinCostoNeto quita el desglose: el costo cambió por otro camino y el neto guardado ya no corresponde.
func sinCostoNeto(d dominio.DatosProducto) dominio.DatosProducto {
	d.CostoNetoCentavos, d.CostoImpuestosIDs, d.CostoPorcentajes = nil, nil, nil
	return d
}

// ConfigImpuestosCompra cambia la lista de impuestos que no son de IVA, con PIN y auditoría (RN-21).
type ConfigImpuestosCompra struct {
	s   *Servicio
	pin AutorizadorPIN
}

// NuevaConfigImpuestosCompra arma el caso de uso.
func NuevaConfigImpuestosCompra(s *Servicio, pin AutorizadorPIN) *ConfigImpuestosCompra {
	return &ConfigImpuestosCompra{s: s, pin: pin}
}

// EntradaImpuestoCompra es un renglón del pedido: con ID modifica, sin ID crea.
type EntradaImpuestoCompra struct {
	ID     *int64
	Nombre string
	PB     int64
}

type detalleImpuestosCompra struct {
	Seccion string           `json:"seccion"`
	Campo   string           `json:"campo"`
	Antes   []detalleImpItem `json:"antes"`
	Despues []detalleImpItem `json:"despues"`
}

type detalleImpItem struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
	PB     int64  `json:"pb"`
}

func itemsImp(l []dominio.ImpuestoCompra) []detalleImpItem {
	out := make([]detalleImpItem, 0, len(l))
	for _, i := range l {
		if !i.EsIVA {
			out = append(out, detalleImpItem{i.ID, i.Nombre, int64(i.PB)})
		}
	}
	return out
}

func itemsIVA(l []dominio.ImpuestoCompra) []detalleImpItem {
	out := []detalleImpItem{}
	for _, i := range l {
		if i.EsIVA {
			out = append(out, detalleImpItem{i.ID, i.Nombre, int64(i.PB)})
		}
	}
	return out
}

// CambiosIVA son los renglones de IVA a sacar de la lista (por id) y a volver a ofrecer (por alícuota).
type CambiosIVA struct {
	Quitar  []int64
	Reponer []dinero.PuntosBasicos
}

// IVAQuitados son los renglones de IVA que se sacaron de la lista y se pueden reponer.
func (s *Servicio) IVAQuitados(ctx context.Context) ([]dominio.ImpuestoCompra, error) {
	return s.repo.ListarIVAQuitados(ctx, s.base.Lector())
}

// Reemplazar deja como lista de impuestos que no son de IVA la del pedido (los de IVA de la lista se ignoran:
// se sacan y reponen con iva). Un impuesto con PB 0 es «a mano»: no tiene alícuota y no suma nada solo.
func (c *ConfigImpuestosCompra) Reemplazar(ctx context.Context, entradas []EntradaImpuestoCompra, pin registro.Secreto, iva ...CambiosIVA) ([]dominio.ImpuestoCompra, error) {
	var cambios CambiosIVA
	if len(iva) > 0 {
		cambios = iva[0]
	}
	vistos := map[string]bool{}
	nombres := make([]string, len(entradas))
	for i, e := range entradas {
		n, err := dominio.ValidarNombreImpuestoCompra(e.Nombre)
		if err != nil {
			return nil, err
		}
		if e.PB < 0 || e.PB > 10000 {
			return nil, dominio.DatosInvalidos("El porcentaje va de 0,01 % a 100 %.")
		}
		k := strings.ToLower(n)
		if vistos[k] {
			return nil, dominio.DatosInvalidos("Hay dos impuestos con el mismo nombre.")
		}
		vistos[k] = true
		nombres[i] = n
	}
	quien, err := c.s.actor(ctx, c.s.base.Lector())
	if err != nil {
		return nil, err
	}
	autorizo, err := c.pin.VerificarDueno(ctx, auditoria.AccionConfiguracionCambiada, quien.UsuarioID, quien.DispositivoID, pin)
	if err != nil {
		return nil, err
	}
	var nueva []dominio.ImpuestoCompra
	err = c.s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		antes, err := c.s.repo.ListarImpuestosCompra(ctx, tx)
		if err != nil {
			return err
		}
		viene := map[int64]bool{}
		for _, a := range antes {
			if a.EsIVA {
				continue
			}
			for _, e := range entradas {
				if e.ID != nil && *e.ID == a.ID {
					viene[a.ID] = true
				}
			}
		}
		esIVA := map[int64]bool{}
		for _, a := range antes {
			esIVA[a.ID] = a.EsIVA
			if a.EsIVA && vistos[strings.ToLower(a.Nombre)] {
				return dominio.DatosInvalidos("Hay dos impuestos con el mismo nombre.")
			}
		}
		for _, id := range cambios.Quitar {
			if !esIVA[id] {
				return dominio.ErrNoExiste
			}
			if err := c.s.repo.BajarIVA(ctx, tx, id); err != nil {
				return err
			}
		}
		for _, pb := range cambios.Reponer {
			if err := c.s.repo.ReponerIVA(ctx, tx, pb); err != nil {
				return err
			}
		}
		// Cambiar el porcentaje es dar de baja el impuesto y crear otro (M8): los productos que lo tenían
		// conservan su costo y dejan de tener el tilde. El nombre solo se cambia en el mismo.
		viejos := map[int64]dominio.ImpuestoCompra{}
		for _, a := range antes {
			if !a.EsIVA {
				viejos[a.ID] = a
			}
		}
		seRecrea := func(e EntradaImpuestoCompra) bool {
			return e.ID != nil && viene[*e.ID] && viejos[*e.ID].PB != dinero.PuntosBasicos(e.PB)
		}
		// Primero las bajas, después los cambios de nombre y al final las altas.
		for _, a := range antes {
			if !a.EsIVA && !viene[a.ID] {
				if err := c.s.repo.BajarImpuestoCompra(ctx, tx, a.ID); err != nil {
					return err
				}
			}
		}
		var renombrados []int
		for i, e := range entradas {
			if e.ID == nil || esIVA[*e.ID] {
				continue
			}
			if !viene[*e.ID] {
				return dominio.ErrNoExiste
			}
			if seRecrea(e) {
				if err := c.s.repo.BajarImpuestoCompra(ctx, tx, *e.ID); err != nil {
					return err
				}
			} else if viejos[*e.ID].Nombre != nombres[i] {
				renombrados = append(renombrados, i)
			}
		}
		// En dos vueltas, con un nombre de paso, para poder intercambiar nombres (B2).
		for _, i := range renombrados {
			id := *entradas[i].ID
			if err := c.s.repo.ActualizarImpuestoCompra(ctx, tx, id, fmt.Sprintf("\x01%d", id), viejos[id].PB); err != nil {
				return err
			}
		}
		for _, i := range renombrados {
			id := *entradas[i].ID
			if err := c.s.repo.ActualizarImpuestoCompra(ctx, tx, id, nombres[i], viejos[id].PB); err != nil {
				return err
			}
		}
		for i, e := range entradas {
			if e.ID != nil && !seRecrea(e) {
				continue
			}
			if _, err := c.s.repo.InsertarImpuestoCompra(ctx, tx, nombres[i], dinero.PuntosBasicos(e.PB)); err != nil {
				return err
			}
		}
		if nueva, err = c.s.repo.ListarImpuestosCompra(ctx, tx); err != nil {
			return err
		}
		if len(cambios.Quitar)+len(cambios.Reponer) > 0 {
			if err := c.auditar(ctx, tx, quien, autorizo, detalleImpuestosCompra{"impuestos_compra", "iva", itemsIVA(antes), itemsIVA(nueva)}); err != nil {
				return err
			}
		}
		return c.auditar(ctx, tx, quien, autorizo, detalleImpuestosCompra{"impuestos_compra", "lista", itemsImp(antes), itemsImp(nueva)})
	})
	if err != nil {
		return nil, fmt.Errorf("cambiar los impuestos de compra: %w", err)
	}
	return nueva, nil
}

func (c *ConfigImpuestosCompra) auditar(ctx context.Context, tx db.Ejecutor, quien Actor, autorizo int64, det detalleImpuestosCompra) error {
	_, err := c.s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID: quien.UsuarioID, AutorizadoPor: &autorizo, DispositivoID: quien.DispositivoID,
		Accion: auditoria.AccionConfiguracionCambiada, Entidad: "impuesto_compra", Detalle: det,
	})
	return err
}
