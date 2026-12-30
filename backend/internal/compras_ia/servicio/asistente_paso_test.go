package servicio_test

import (
	"context"
	"strings"
	"testing"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
)

// T-NUE-63, RF-83: la consulta en curso dice en qué paso va y qué mira; al terminar, nada.
func TestAsistente_PasoEnCurso(t *testing.T) {
	var a *entAsist
	var durante servicio.EstadoAsistente
	h := nuevaHerr(dominio.HerrVentasResumen, func(context.Context, dominio.Argumentos) (dominio.Resultado, error) {
		var err error
		if durante, err = a.svc.Estado(a.ctx); err != nil {
			t.Error(err)
		}
		return dominio.Resultado{Datos: map[string]any{}}, nil
	})
	a = nuevoAsistente(t, []dominio.Herramienta{h}, nil)
	a.conv.Guion = []dominio.RespuestaTurno{llamada(dominio.HerrVentasResumen, map[string]any{}), fin("Listo.")}
	if _, err := a.preguntar("¿cuánto vendí?"); err != nil {
		t.Fatal(err)
	}
	if !durante.Ocupado || durante.ConversacionID == 0 || durante.PasoActual != 1 || durante.Buscando != "ventas" {
		t.Errorf("durante = %+v; quiero ocupado, paso 1, ventas", durante)
	}
	despues, err := a.svc.Estado(a.ctx)
	if err != nil || despues.Ocupado || despues.ConversacionID != 0 || despues.PasoActual != 0 || despues.Buscando != "" {
		t.Errorf("después = %+v, %v", despues, err)
	}
}

// T-NUE-63, RF-83, CP-54: el adjunto guarda el nombre del archivo (sin carpetas, no va al modelo) y la
// compra a revisar trae el total de las líneas leídas.
func TestAsistente_AdjuntoConNombreYTotal(t *testing.T) {
	b := nuevoBorradores(t, nil)
	b.programar(lecturaBoleta())
	b.conv.Guion = []dominio.RespuestaTurno{llamada(dominio.FuncCargarBoleta, map[string]any{}), fin("Listo.")}
	r, err := b.asis.Consultar(b.ctx, servicio.PedidoConsulta{Texto: "Cargá esta boleta", Foto: jpegMinimo,
		NombreFoto: "/home/x/boleta-paladini-2212.jpg", ProveedorID: b.prov})
	if err != nil {
		t.Fatal(err)
	}
	c, err := b.asis.Conversacion(b.ctx, r.ConversacionID)
	if err != nil {
		t.Fatal(err)
	}
	if ad := c.Mensajes[0].Adjunto; ad == nil || ad.Nombre != "boleta-paladini-2212.jpg" || r.Adjunto.Nombre != ad.Nombre {
		t.Errorf("adjunto = %+v", ad)
	}
	if v := loQueVioElModelo(b.conv); strings.Contains(v, "paladini-2212") {
		t.Error("el nombre del archivo no va al modelo")
	}
	lp, err := b.svc.LecturaPendiente(conCaja(t), r.Borradores[0].LecturaID)
	if err != nil {
		t.Fatal(err)
	}
	var quiero int64
	for _, l := range lp.Lineas {
		if p := l.Propuesta; p != nil {
			quiero += int64(p.CostoUnitario) * int64(p.CantidadMilesimas) / 1000
		} else if l.PrecioCostoCentavos != nil && l.CantidadMilesimas != nil {
			quiero += int64(*l.PrecioCostoCentavos) * int64(*l.CantidadMilesimas) / 1000
		}
	}
	bs := b.asis.CompletarTotales(b.ctx, r.Borradores)
	if quiero <= 0 || bs[0].TotalCentavos == nil || int64(*bs[0].TotalCentavos) != quiero {
		t.Errorf("total = %v; quiero %d", bs[0].TotalCentavos, quiero)
	}
}
