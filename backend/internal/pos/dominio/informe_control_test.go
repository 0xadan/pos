// RF-76, HU-19 @PC-4 (T-PC4-05): informe de control sobre las filas de auditoría.
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
)

func filaControl(id int64, accion, usuario, autoriza string, venta int64, motivo string, monto int64, desc string) dominio.FilaAuditoriaControl {
	f := dominio.FilaAuditoriaControl{
		ID: id, FechaHora: time.Date(2026, 12, 1, 12, 0, int(id), 0, time.UTC),
		Accion: accion, Usuario: usuario, Autorizante: autoriza, Motivo: motivo, Monto: monto, Descripcion: desc,
	}
	if venta != 0 {
		f.VentaID = &venta
	}
	return f
}

func TestArmarInformeControl_ConteosMontosYResumenPorUsuario_RF76(t *testing.T) {
	inf := dominio.ArmarInformeControl([]dominio.FilaAuditoriaControl{
		filaControl(1, "CAJON_ABIERTO", "Ana", "Dueño", 0, "", 0, ""),
		filaControl(2, "CAJON_ABIERTO", "Ana", "Dueño", 0, "", 0, ""),
		filaControl(3, "DEVOLUCION_REGISTRADA", "Ana", "Dueño", 7, "Vencido", 15000, ""),
		filaControl(4, "DESCUENTO_MANUAL", "Beto", "", 8, "", -2500, "Descuento 10%"),
		filaControl(5, "DEVOLUCION_REGISTRADA", "Beto", "Dueño", 9, "Mal estado", 5000, ""),
	})
	if inf.Cajones != 2 || inf.Anulaciones != 2 || inf.Descuentos != 1 {
		t.Fatalf("conteos = %d/%d/%d; quiero 2/2/1", inf.Cajones, inf.Anulaciones, inf.Descuentos)
	}
	if inf.AnuladoCentavos != 20000 || inf.DescontadoCentavos != 2500 {
		t.Fatalf("montos = %d/%d; quiero 20000/2500", inf.AnuladoCentavos, inf.DescontadoCentavos)
	}
	if len(inf.Eventos) != 5 {
		t.Fatalf("eventos = %d; quiero 5", len(inf.Eventos))
	}
	cajon := inf.Eventos[0]
	if cajon.Tipo != dominio.EventoCajonSinVenta || cajon.Usuario != "Ana" || cajon.Autorizante != "Dueño" ||
		cajon.Motivo != "" || cajon.MontoCentavos != 0 || cajon.VentaID != nil {
		t.Fatalf("cajón = %+v", cajon)
	}
	anul := inf.Eventos[2]
	if anul.Tipo != dominio.EventoAnulacion || anul.Motivo != "Vencido" || anul.MontoCentavos != 15000 ||
		anul.VentaID == nil || *anul.VentaID != 7 {
		t.Fatalf("anulación = %+v", anul)
	}
	desc := inf.Eventos[3]
	if desc.Tipo != dominio.EventoDescuento || desc.MontoCentavos != 2500 || desc.Detalle != "Descuento 10%" || desc.Autorizante != "" {
		t.Fatalf("descuento = %+v", desc)
	}
	if len(inf.Usuarios) != 2 {
		t.Fatalf("usuarios = %+v", inf.Usuarios)
	}
	a, b := inf.Usuarios[0], inf.Usuarios[1]
	if a.Usuario != "Ana" || a.Cajones != 2 || a.Anulaciones != 1 || a.Descuentos != 0 || a.AnuladoCentavos != 15000 {
		t.Fatalf("Ana = %+v", a)
	}
	if b.Usuario != "Beto" || b.Cajones != 0 || b.Anulaciones != 1 || b.Descuentos != 1 ||
		b.AnuladoCentavos != 5000 || b.DescontadoCentavos != 2500 {
		t.Fatalf("Beto = %+v", b)
	}
}

func TestArmarInformeControl_IgnoraAccionesAjenas_RF76(t *testing.T) {
	inf := dominio.ArmarInformeControl([]dominio.FilaAuditoriaControl{
		filaControl(1, "DEVOLUCION_REGISTRADA", "Ana", "Dueño", 0, "", 0, ""),
		filaControl(2, "OTRA_COSA", "Ana", "", 0, "", 0, ""),
	})
	if inf.Anulaciones != 1 || len(inf.Eventos) != 1 || inf.Eventos[0].MontoCentavos != 0 {
		t.Fatalf("inf = %+v", inf)
	}
}

func TestArmarInformeControl_Vacio_ListasNoNulas_RF76(t *testing.T) {
	inf := dominio.ArmarInformeControl(nil)
	if inf.Eventos == nil || inf.Usuarios == nil {
		t.Fatal("las listas vacías tienen que ser no nulas")
	}
}
