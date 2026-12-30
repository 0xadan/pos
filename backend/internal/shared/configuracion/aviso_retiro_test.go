// T-NUE-130, RF-20 (propuesta 0135): el monto del aviso de retiro lo ve y lo cambia solo el Dueño que entró con su
// PIN. A los demás no les llega ni se puede deducir de la huella, y guardar otra llave no lo pierde.
package configuracion_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/shared/configuracion"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

const (
	claveAviso = "efectivo_aviso_retiro_centavos"
	montoAviso = 20_000_000
)

type miradas struct {
	*entorno
	verificado, sinPIN, cajero context.Context
}

func conMiradas(t *testing.T) *miradas {
	t.Helper()
	e := normal(t)
	c, err := e.usu.CrearUsuario(t.Context(), "CAJERO", "Ana", registro.Secreto("4321"), usuarios.Autorizacion{AutorizadoPor: e.dueno}, e.dueno, 1)
	if err != nil {
		t.Fatal(err)
	}
	m := &miradas{entorno: e}
	// Otra pantalla, donde el Dueño no puso su PIN: la verificación es por dispositivo.
	m.sinPIN = operador.Con(e.ctx, operador.Operador{UsuarioID: e.dueno, Rol: operador.RolDueno, DispositivoID: 2})
	m.cajero = operador.Con(e.ctx, operador.Operador{UsuarioID: c.ID, Rol: operador.RolCajero, DispositivoID: 1})
	op, err := e.usu.CambiarOperador(e.ctx, 1, e.dueno, registro.Secreto(pin))
	if err != nil {
		t.Fatal(err)
	}
	m.verificado = operador.Con(e.ctx, op)
	return m
}

func (m *miradas) leerComo(ctx context.Context) (configuracion.Estado, map[string]any) {
	m.t.Helper()
	est, err := m.svc.LeerPara(ctx, "flags")
	if err != nil {
		m.t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(est.Contenido, &v); err != nil {
		m.t.Fatal(err)
	}
	return est, v
}

func (m *miradas) guardarComo(ctx context.Context, huella string, valores map[string]any) (configuracion.Resultado, error) {
	m.t.Helper()
	b, err := json.Marshal(valores)
	if err != nil {
		m.t.Fatal(err)
	}
	return m.svc.Guardar(ctx, configuracion.Pedido{Seccion: "flags", Contenido: b, Huella: huella, PIN: pin})
}

func (m *miradas) fijarAviso(monto int64) {
	m.t.Helper()
	est, v := m.leerComo(m.verificado)
	v[claveAviso] = monto
	res, err := m.guardarComo(m.verificado, est.Huella, v)
	if err != nil {
		m.t.Fatalf("el Dueño verificado fija el monto: %v", err)
	}
	if res.PendienteReinicio {
		m.t.Error("el aviso rige al instante (10.5)")
	}
}

func (m *miradas) enDisco() int64 {
	m.t.Helper()
	f, err := flags.Cargar(filepath.Join(m.dir, "features.json"))
	if err != nil {
		m.t.Fatal(err)
	}
	return f.EfectivoAvisoRetiroCentavos
}

func TestAvisoRetiro_SoloLoVeElDuenoVerificado(t *testing.T) {
	m := conMiradas(t)
	m.fijarAviso(montoAviso)
	if got := m.aplicados[len(m.aplicados)-1].EfectivoAvisoRetiroCentavos; got != montoAviso {
		t.Errorf("en uso = %d; quiero %d", got, montoAviso)
	}
	if n := m.contar("CONFIGURACION_CAMBIADA"); n != 1 {
		t.Errorf("auditoría = %d; quiero 1 (RN-21)", n)
	}
	if _, v := m.leerComo(m.verificado); v[claveAviso] != float64(montoAviso) {
		t.Errorf("Dueño verificado: %v", v[claveAviso])
	}
	for nombre, ctx := range map[string]context.Context{"Cajero": m.cajero, "Dueño sin PIN": m.sinPIN} {
		est, v := m.leerComo(ctx)
		if _, hay := v[claveAviso]; hay || strings.Contains(string(est.Contenido), "20000000") {
			t.Errorf("%s: le llegó el monto: %s", nombre, est.Contenido)
		}
		if v["impresion_modo"] != "preguntar" || len(est.Ocultas) != 1 || est.Ocultas[0] != claveAviso {
			t.Errorf("%s: el resto tiene que llegar igual: %v, ocultas %v", nombre, v, est.Ocultas)
		}
	}
}

// La huella es un hash de lo guardado: si cambiara con el monto, se podría ir probando montos hasta acertar.
func TestAvisoRetiro_LaHuellaDelCajeroNoDependeDelMonto(t *testing.T) {
	m := conMiradas(t)
	antes, _ := m.leerComo(m.cajero)
	m.fijarAviso(montoAviso)
	despues, _ := m.leerComo(m.cajero)
	if antes.Huella != despues.Huella {
		t.Error("la huella del Cajero cambió con el monto")
	}
	dueno, _ := m.leerComo(m.verificado)
	if dueno.Huella == despues.Huella {
		t.Error("la huella del Dueño verificado tiene que cambiar con el monto")
	}
	// Tampoco sirve probar huellas armadas con un monto: la de verdad se rechaza igual que cualquier otra.
	_, v := m.leerComo(m.cajero)
	v["impresion_modo"] = "siempre"
	if _, err := m.guardarComo(m.cajero, dueno.Huella, v); !errors.Is(err, configuracion.ErrHuella) {
		t.Errorf("Cajero con la huella completa: %v; quiero ErrHuella", err)
	}
}

func TestAvisoRetiro_GuardarOtraLlaveNoLoPierde(t *testing.T) {
	m := conMiradas(t)
	m.fijarAviso(montoAviso)
	modos := []string{"siempre", "nunca"}
	for i, ctx := range []context.Context{m.cajero, m.sinPIN} {
		est, v := m.leerComo(ctx)
		v["impresion_modo"] = modos[i]
		res, err := m.guardarComo(ctx, est.Huella, v)
		if err != nil {
			t.Fatal(err)
		}
		if got := m.enDisco(); got != montoAviso {
			t.Fatalf("en disco = %d; quiero %d", got, montoAviso)
		}
		ahora, vAhora := m.leerComo(ctx)
		if ctx == m.cajero {
			if res.Huella != ahora.Huella {
				t.Error("la huella devuelta no es la de su lectura")
			}
		} else {
			// ADR 0133: el PIN bueno de ese guardado dejó al Dueño verificado en su pantalla. La respuesta trae la
			// huella de lo que él veía (sin el monto); la lectura siguiente ya es la completa, y con la huella
			// devuelta se puede seguir guardando sin perder el monto.
			if vAhora[claveAviso] != float64(montoAviso) || len(ahora.Ocultas) != 0 {
				t.Errorf("Dueño ya verificado: monto %v, ocultas %v", vAhora[claveAviso], ahora.Ocultas)
			}
			if res.Huella == ahora.Huella {
				t.Error("la huella devuelta tiene que ser la de la vista sin el monto")
			}
			v["impresion_default"] = "imprimir"
			if _, err := m.guardarComo(ctx, res.Huella, v); err != nil || m.enDisco() != montoAviso {
				t.Errorf("guardar otra vez con la huella devuelta: %v, en disco %d", err, m.enDisco())
			}
		}
		// Sin cambios, la respuesta tampoco trae la huella completa.
		est, v = m.leerComo(ctx)
		if res, err = m.guardarComo(ctx, est.Huella, v); err != nil || !res.SinCambios || res.Huella != est.Huella {
			t.Errorf("sin cambios = %+v, %v", res, err)
		}
	}
	// Leyó sin verificar y entró con su PIN antes de guardar: se guarda igual y el monto queda.
	m.usu.OlvidarVerificacion(2) // el guardado de arriba lo dejó verificado (ADR 0133)
	est, v := m.leerComo(m.sinPIN)
	if _, hay := v[claveAviso]; hay {
		t.Fatal("sin verificar no tiene que ver el monto")
	}
	v["impresion_modo"] = "preguntar"
	if _, err := m.guardarComo(m.verificado, est.Huella, v); err != nil || m.enDisco() != montoAviso {
		t.Errorf("verificado con la lectura anterior: %v, en disco %d", err, m.enDisco())
	}
}

// Mandar la clave sin ser el Dueño verificado se rechaza siempre igual, acierte o no el monto: si no, «sin cambios»
// diría que acertó.
func TestAvisoRetiro_SoloLoCambiaElDuenoVerificado(t *testing.T) {
	m := conMiradas(t)
	m.fijarAviso(montoAviso)
	for nombre, ctx := range map[string]context.Context{"Cajero": m.cajero, "Dueño sin PIN": m.sinPIN} {
		est, v := m.leerComo(ctx)
		for _, monto := range []any{montoAviso, 0, 1, -1, nil} {
			v[claveAviso] = monto
			if _, err := m.guardarComo(ctx, est.Huella, v); !errors.Is(err, configuracion.ErrReservada) {
				t.Errorf("%s con %v: %v; quiero ErrReservada", nombre, monto, err)
			}
		}
		// Con otras mayúsculas json la toma igual: se ignora y queda la guardada.
		delete(v, claveAviso)
		v["EFECTIVO_AVISO_RETIRO_CENTAVOS"] = 5
		if res, err := m.guardarComo(ctx, est.Huella, v); err != nil || !res.SinCambios {
			t.Errorf("%s con otras mayúsculas: %+v, %v", nombre, res, err)
		}
	}
	if got := m.enDisco(); got != montoAviso {
		t.Errorf("en disco = %d", got)
	}
	est, v := m.leerComo(m.verificado)
	v[claveAviso] = int64(10_000_000_001)
	if _, err := m.guardarComo(m.verificado, est.Huella, v); !errors.Is(err, configuracion.ErrDatosInvalidos) {
		t.Errorf("monto sobre el tope: %v; quiero ErrDatosInvalidos", err)
	}
}

// La PC ya instalada no tiene la clave: vale 0, no pide reiniciar y no ensucia la auditoría al guardar otra llave.
func TestAvisoRetiro_ArchivoSinLaClave(t *testing.T) {
	m := conMiradas(t)
	var v map[string]any
	if err := json.Unmarshal(original(t), &v); err != nil {
		t.Fatal(err)
	}
	delete(v, claveAviso)
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(m.dir, "features.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	if m.svc, err = configuracion.Nuevo(m.base, m.dir, m.usu, m.aud, configuracion.SeccionFlags(func(flags.Features) error { return nil })); err != nil {
		t.Fatal(err)
	}
	est, leido := m.leerComo(m.verificado)
	if est.PendienteReinicio || leido[claveAviso] != float64(0) {
		t.Errorf("pendiente_reinicio = %v, monto = %v; quiero false y 0", est.PendienteReinicio, leido[claveAviso])
	}
	leido["impresion_modo"] = "siempre"
	if _, err := m.guardarComo(m.verificado, est.Huella, leido); err != nil {
		t.Fatal(err)
	}
	if n := m.contar("CONFIGURACION_CAMBIADA"); n != 1 {
		t.Errorf("auditoría = %d; quiero solo impresion_modo", n)
	}
}
