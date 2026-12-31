package auditoria

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// La frase de cada entrada del tablero (RF-46): «Faltaron $2.000», «10 % a la venta 1.266». Se arma al leer, con el
// detalle ya redactado; lo guardado no cambia.

// nombresResumen son las consultas de cada cosa que el detalle nombra solo con su id.
var nombresResumen = map[string]string{
	"cliente":   "SELECT nombre FROM cliente WHERE id = ?",
	"proveedor": "SELECT nombre FROM proveedor WHERE id = ?",
	"producto":  "SELECT nombre FROM producto WHERE id = ?",
}

// Contar dice cuántas entradas hay con el filtro, sin paginar.
func (s *Servicio) Contar(ctx context.Context, f FiltroConsulta) (int, error) {
	q := "SELECT COUNT(*) FROM log_auditoria a WHERE a.fecha_hora >= ? AND a.fecha_hora < ?"
	args := []any{db.Fecha(f.Desde), db.Fecha(f.Hasta)}
	if f.Accion != "" {
		q += " AND a.accion = ?"
		args = append(args, f.Accion)
	}
	if f.UsuarioID != 0 {
		q += " AND a.usuario_id = ?"
		args = append(args, f.UsuarioID)
	}
	var n int
	err := s.base.EnLectura(ctx, func(tx db.Ejecutor) error { return tx.QueryRowContext(ctx, q, args...).Scan(&n) })
	if err != nil {
		return 0, fmt.Errorf("contar auditoría: %w", err)
	}
	return n, nil
}

// Resumir completa el Resumen de cada entrada; queda vacío si el detalle no alcanza para una frase.
func (s *Servicio) Resumir(ctx context.Context, entradas []EntradaConsulta) error {
	err := s.base.EnLectura(ctx, func(tx db.Ejecutor) error {
		cache := map[string]string{}
		leer := func(consulta string, id int64) (string, error) {
			clave := consulta + strconv.FormatInt(id, 10)
			if v, ok := cache[clave]; ok {
				return v, nil
			}
			var v string
			if err := tx.QueryRowContext(ctx, consulta, id).Scan(&v); err != nil && !errors.Is(err, sql.ErrNoRows) {
				return "", err
			}
			cache[clave] = v
			return v, nil
		}
		for i := range entradas {
			e := &entradas[i]
			d := detalleResumen{}
			// Un detalle que no es un objeto deja la entrada sin frase.
			if json.Unmarshal(e.Detalle, &d) != nil {
				continue
			}
			if e.Entidad == "comprobante_fiscal" && e.EntidadID != nil {
				if id, ok := d.entero("venta_id"); !ok || id == 0 {
					v, err := leer("SELECT COALESCE(CAST(venta_id AS TEXT), '') FROM comprobante_fiscal WHERE id = ?", *e.EntidadID)
					if err != nil {
						return err
					}
					if v != "" {
						d["venta_id"] = json.RawMessage(v)
					}
				}
			}
			numero, ok := d.entero("numero_ticket")
			if id, hay := d.entero("venta_id"); !ok && hay {
				v, err := leer("SELECT COALESCE(CAST(numero_ticket AS TEXT), '') FROM venta WHERE id = ?", id)
				if err != nil {
					return err
				}
				numero, _ = strconv.ParseInt(v, 10, 64)
			}
			nombre := d.texto("nombre", "titulo", "descripcion")
			for _, clase := range []string{"cliente", "proveedor", "producto"} {
				if nombre != "" {
					break
				}
				id, hay := d.entero(clase + "_id")
				if !hay && e.Entidad == clase && e.EntidadID != nil {
					id, hay = *e.EntidadID, true
				}
				if !hay {
					continue
				}
				v, err := leer(nombresResumen[clase], id)
				if err != nil {
					return err
				}
				nombre = v
			}
			e.Resumen = frase(e.Accion, d, nombre, numero)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("resumir auditoría: %w", err)
	}
	return nil
}

type detalleResumen map[string]json.RawMessage

func (d detalleResumen) entero(claves ...string) (int64, bool) {
	for _, c := range claves {
		var n *int64
		if json.Unmarshal(d[c], &n) == nil && n != nil {
			return *n, true
		}
	}
	return 0, false
}

func (d detalleResumen) texto(claves ...string) string {
	for _, c := range claves {
		var s string
		if json.Unmarshal(d[c], &s) == nil && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

// escalar escribe un valor de configuración; "" si es una lista o un objeto.
func (d detalleResumen) escalar(clave string) string {
	crudo := strings.TrimSpace(string(d[clave]))
	switch {
	case crudo == "" || crudo == "null" || crudo[0] == '{' || crudo[0] == '[':
		return ""
	case crudo == "true":
		return "sí"
	case crudo == "false":
		return "no"
	case crudo[0] == '"':
		return d.texto(clave)
	}
	return crudo // un número, tal como se guardó
}

// pesos es el importe sin signo y sin los ",00".
func pesos(c int64) string {
	if c < 0 {
		c = -c
	}
	return strings.TrimSuffix(dinero.FormatearImpreso(dinero.Centavos(c)), ",00")
}

func unir(partes ...string) string {
	var out []string
	for _, p := range partes {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, " · ")
}

func cuantos(n int64, uno, varios string) string {
	if n == 1 {
		return "1 " + uno
	}
	return strconv.FormatInt(n, 10) + " " + varios
}

func venta(antes string, numero int64) string {
	if numero <= 0 {
		return ""
	}
	t := strconv.FormatInt(numero, 10)
	for i := len(t) - 3; i > 0; i -= 3 {
		t = t[:i] + "." + t[i:]
	}
	return antes + t
}

func frase(accion string, d detalleResumen, nombre string, numero int64) string {
	monto := ""
	if m, ok := d.entero("monto_fiado_centavos", "monto_centavos", "total_centavos", "total_final_centavos", "importe_centavos"); ok {
		monto = pesos(m)
	}
	motivo := d.texto("motivo")
	if strings.Contains(motivo, "_") { // un código interno, no algo que escribió una persona
		motivo = ""
	}
	if motivo != "" {
		motivo = "«" + motivo + "»"
	}
	switch accion {
	case "PIN_RECHAZADO":
		return ""
	case "CIERRE_Z":
		dif, ok := d.entero("diferencia_centavos")
		switch {
		case !ok:
			return ""
		case dif < 0:
			return "Faltaron " + pesos(dif)
		case dif > 0:
			return "Sobraron " + pesos(dif)
		}
		return "Sin diferencia"
	case "TURNO_ABIERTO":
		if f, ok := d.entero("fondo_fijo_centavos"); ok {
			return "Con " + pesos(f)
		}
		return ""
	case "DESCUENTO_MANUAL", "RECARGO_MANUAL":
		cuanto := ""
		valor, _ := d.entero("valor")
		switch d.texto("modo") {
		case "PORCENTAJE": // puntos básicos
			cuanto = strconv.FormatInt(valor/100, 10)
			if r := valor % 100; r != 0 {
				cuanto += "," + strings.TrimRight(fmt.Sprintf("%02d", r), "0")
			}
			cuanto += " %"
		case "IMPORTE":
			cuanto = pesos(valor)
		}
		return strings.TrimSpace(cuanto + " " + venta("a la venta ", numero))
	case "CUENTA_COBRO_CONECTADA":
		return unir("Mercado Pago", nombre)
	case AccionBackupSubido:
		return "Subida a Google Drive"
	case "DEVOLUCION_REGISTRADA":
		return unir(venta("Venta ", numero), monto)
	case "FIADO_SOBRE_LIMITE":
		return unir(nombre, monto)
	case "CUOTAS_DISTINTAS":
		elegidas, _ := d.entero("cuotas_elegidas")
		pagadas, _ := d.entero("cuotas_pagadas")
		recargo := ""
		if r, _ := d.entero("recargo_centavos"); r > 0 {
			recargo = "recargo de " + pesos(r)
		}
		return unir(venta("Venta ", numero), fmt.Sprintf("%d → %d cuotas", elegidas, pagadas), recargo)
	case "AJUSTE_STOCK":
		return unir(nombre, d.texto("antes")+" → "+d.texto("despues"), motivo)
	case "CONTEO_STOCK_APLICADO":
		contados, _ := d.entero("contados")
		ajustes, _ := d.entero("ajustes")
		return unir(cuantos(contados, "producto contado", "productos contados"), cuantos(ajustes, "corregido", "corregidos"))
	case "LOTE_CONTROLADO":
		declarado, _ := d.entero("declarado_centavos")
		cuanto := "Sin diferencia"
		switch dif, _ := d.entero("diferencia_centavos"); {
		case dif < 0:
			cuanto = "Faltaron " + pesos(dif)
		case dif > 0:
			cuanto = "Sobraron " + pesos(dif)
		}
		nota := d.texto("nota")
		if nota != "" {
			nota = "«" + nota + "»"
		}
		return unir("Lote "+d.texto("lote"), nombre, pesos(declarado), cuanto, nota)
	case "COMPRA_PEDIDO_CAMBIADO":
		return unir(nombre, d.texto("compra"), d.texto("antes")+" → "+d.texto("despues"))
	case "CONFIGURACION_CAMBIADA":
		antes, despues := d.escalar("antes"), d.escalar("despues")
		if antes != "" && despues != "" {
			return unir(d.texto("campo"), antes+" → "+despues)
		}
		return unir(d.texto("seccion", "ajuste"), d.texto("campo", "operacion"))
	}
	cambio := ""
	if nuevo, ok := d.entero("nuevo_centavos"); ok {
		if antes, hay := d.entero("anterior_centavos"); hay {
			cambio = pesos(antes) + " → " + pesos(nuevo)
		} else {
			cambio = pesos(nuevo)
		}
	}
	return unir(nombre, venta("Venta ", numero), monto, cambio, motivo)
}
