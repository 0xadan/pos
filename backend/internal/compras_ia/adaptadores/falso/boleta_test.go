// RF-41 RNF-08 @PC-5 T-PC5-09 dec. 20: LeerBoleta del LLM falso (para `make dev` y las pruebas).
//
// Firmas esperadas (paquete falso):
//
//	func (f *LLM) LeerBoleta(ctx, clave registro.Secreto, img dominio.ImagenEntrada) ([]dominio.LineaBoletaCruda, error)
//	campo  ResponderBoleta func(context.Context, registro.Secreto, dominio.ImagenEntrada) ([]dominio.LineaBoletaCruda, error)
//	func (f *LLM) LlamadasBoleta() []LlamadaBoleta // type LlamadaBoleta struct{ Clave registro.Secreto; Imagen dominio.ImagenEntrada }
//
// Sin ResponderBoleta devuelve una lectura fija y determinista que ValidarLecturaBoleta acepta entera
// (al menos 2 líneas, todas con descripción, texto de precio y cantidad que se convierten).
package falso_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"pos/backend/internal/compras_ia/adaptadores/falso"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

var fotoFalsa = dominio.ImagenEntrada{MimeType: "image/png", Datos: []byte("\x89PNGfoto")}

func TestFalso_LeerBoleta_PorDefecto(t *testing.T) {
	f := falso.Nuevo()
	a, err := f.LeerBoleta(t.Context(), registro.Secreto("clave-x"), fotoFalsa)
	if err != nil || len(a) < 2 {
		t.Fatalf("LeerBoleta = %d líneas, %v; quiero al menos 2", len(a), err)
	}
	b, _ := f.LeerBoleta(t.Context(), registro.Secreto("clave-x"), fotoFalsa)
	if !reflect.DeepEqual(a, b) {
		t.Error("la lectura por defecto no es determinista")
	}
	lec := dominio.ValidarLecturaBoleta(a, 80)
	if len(lec.Lineas) != len(a) || lec.Descartadas != 0 {
		t.Errorf("ValidarLecturaBoleta = %d líneas y %d descartadas; quiero todas válidas", len(lec.Lineas), lec.Descartadas)
	}
	for _, l := range lec.Lineas {
		if l.PrecioCostoCentavos == nil || l.CantidadMilesimas == nil {
			t.Errorf("línea %q sin costo o cantidad convertibles: %+v", l.Descripcion, l)
		}
	}
	ls := f.LlamadasBoleta()
	if len(ls) != 2 || ls[0].Clave != "clave-x" || ls[0].Imagen.MimeType != "image/png" || string(ls[0].Imagen.Datos) != string(fotoFalsa.Datos) {
		t.Errorf("llamadas = %+v", ls)
	}
	ls[0].Imagen.Datos[0] = 'X'
	if f.LlamadasBoleta()[0].Imagen.Datos[0] == 'X' {
		t.Error("LlamadasBoleta tiene que devolver una copia")
	}
}

func TestFalso_LeerBoleta_Programable(t *testing.T) {
	boom := errors.New("boom")
	f := falso.Nuevo()
	f.ResponderBoleta = func(context.Context, registro.Secreto, dominio.ImagenEntrada) ([]dominio.LineaBoletaCruda, error) {
		return nil, boom
	}
	if got, err := f.LeerBoleta(t.Context(), "k", fotoFalsa); !errors.Is(err, boom) || got != nil {
		t.Errorf("LeerBoleta = %v, %v; quiero el error programado", got, err)
	}
	if n := len(f.LlamadasBoleta()); n != 1 {
		t.Errorf("llamadas = %d; quiero 1 aun con error", n)
	}
}
