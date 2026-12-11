// RF-09, RNF-04 @PC-3 (T-PC3-01, revisión F4 ronda 1): servicio único, TA coherente con el
// certificado, TA ilegible y certificado vencido.
package servicio_test

import (
	"strings"
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/db"
)

// Un servicio que no es wsfe se rechaza sin llamar a ARCA ni pisar el TA de wsfe.
func TestTAServicioNoSoportado_RF09(t *testing.T) {
	f := nuevoFx(t)
	viejo := f.obtener()
	_, err := f.TA.ObtenerTA(f.Ctx, f.cuit, "wsfex")
	esperarError(t, err, dominio.ErrServicioNoSoportado)
	if f.WSAA.Llamadas() != 1 {
		t.Errorf("llamadas = %d; quiero 1 (la del wsfe)", f.WSAA.Llamadas())
	}
	if again := f.obtener(); f.token(again) != f.token(viejo) || f.WSAA.Llamadas() != 1 {
		t.Errorf("el TA de wsfe cambió")
	}
}

// RNF-04: al reemplazar el certificado se borra el TA guardado en el mismo UPDATE.
func TestGuardarCertificadoBorraTA_RNF04(t *testing.T) {
	f := nuevoFx(t)
	f.obtener()
	if _, ok := f.guardado(); !ok {
		t.Fatal("no se guardó el TA")
	}
	f.GuardarPar(f.cuit, fiscaltest.Par(t, f.cuit, 300))
	if g, ok := f.guardado(); ok {
		t.Errorf("quedó el TA del certificado anterior: %+v", g)
	}
}

// RNF-04: GuardarTA con la huella de otro certificado no guarda y no da error.
func TestGuardarTAHuellaAjena_RNF04(t *testing.T) {
	f := nuevoFx(t)
	cred, _ := leerCred(t, f, f.cuit)
	ta := dominio.TAGuardado{Entorno: fiscaltest.EntornoFalso, Huella: "otra-huella", Token: "t", Sign: "s",
		Generado: f.Reloj.Ahora(), Vence: f.Reloj.Ahora().Add(time.Hour)}
	guardar := func(g dominio.TAGuardado) {
		if err := f.Base.EnTransaccion(f.T.Context(), func(tx db.Ejecutor) error {
			return f.Repo.GuardarTA(f.T.Context(), tx, f.cuit, wsfe, g, f.Reloj.Ahora())
		}); err != nil {
			t.Fatal(err)
		}
	}
	guardar(ta)
	if _, ok := f.guardado(); ok {
		t.Error("guardó un TA con la huella de otro certificado")
	}
	ta.Huella = cred.Huella
	guardar(ta)
	if g, ok := f.guardado(); !ok || g.Huella != cred.Huella {
		t.Errorf("no guardó el TA con la huella vigente: %+v", g)
	}
}

// Un TA guardado que no se puede leer se trata como sin TA: se renueva y se avisa sin secretos.
func TestTAIlegibleSeRenueva_RF09(t *testing.T) {
	f := nuevoFx(t)
	f.obtener()
	f.SQL(`UPDATE cuit_monotributo SET ta_cifrado = 'v1:basura' WHERE cuit = ?`, f.cuit)
	ta, err := f.TA.ObtenerTA(f.Ctx, f.cuit, wsfe)
	if err != nil || f.WSAA.Llamadas() != 2 {
		t.Fatalf("error %v, llamadas %d; quiero renovar (2)", err, f.WSAA.Llamadas())
	}
	if strings.Contains(f.Logs.String(), string(ta.Token)) || strings.Contains(f.Logs.String(), "v1:basura") {
		t.Error("los logs llevan un secreto")
	}
}

// Con el certificado vencido no se llama a ARCA.
func TestTACertificadoVencidoNoLlama_RF09(t *testing.T) {
	f := nuevoFx(t)
	f.Reloj.Avanzar(201 * 24 * time.Hour)
	_, err := f.TA.ObtenerTA(f.Ctx, f.cuit, wsfe)
	esperarError(t, err, dominio.ErrCertificadoGuardadoVencido)
	if f.WSAA.Llamadas() != 0 {
		t.Errorf("llamadas = %d; quiero 0", f.WSAA.Llamadas())
	}
}
