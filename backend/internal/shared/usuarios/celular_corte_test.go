// T-AND1-01 tanda 2: cuándo se corta lo que el celular tiene abierto (su WebSocket): cambiar de persona, salir, baja de
// esa persona y vencimiento del Dueño (H4, H5, RF-26, RF-32).
//
// Contrato:
//
//	(*Servicio) AlCambiarCelular(cortar func(dispositivoID int64)) // se llama fuera del candado del servicio
//	(*Servicio) VencerCelulares()                                  // lo llama un tic del servidor
package usuarios_test

import (
	"slices"
	"testing"
	"time"

	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

type cortes struct{ ids []int64 }

func (c *cortes) vaciar() []int64 {
	ids := c.ids
	c.ids = nil
	return ids
}

func conCortes(e *entorno) *cortes {
	c := &cortes{}
	e.svc.AlCambiarCelular(func(id int64) { c.ids = append(c.ids, id) })
	return c
}

func (c *cortes) quiere(t *testing.T, que string, ids ...int64) {
	t.Helper()
	got := c.vaciar()
	slices.Sort(got)
	slices.Sort(ids)
	if !slices.Equal(got, ids) {
		t.Errorf("%s: cortó %v; quiero %v", que, got, ids)
	}
}

func TestCelularCorte_CambiarYSalir(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	ana := e.cajero("Ana")
	cel := e.celular("Celu")
	c := conCortes(e)

	if _, _, err := e.svc.EntrarCelular(t.Context(), cel, ana.ID, "0000"); err == nil {
		t.Fatal("entró con un PIN malo")
	}
	c.quiere(t, "PIN malo")
	e.entrarCajero(cel, ana.ID)
	c.quiere(t, "entrar", cel)
	e.entrarDueno(cel, dueno)
	c.quiere(t, "cambiar de persona", cel)
	if err := e.svc.SalirCelular(t.Context(), cel); err != nil {
		t.Fatal(err)
	}
	c.quiere(t, "salir", cel)
}

// Dar de baja a la persona corta solo los celulares que operaba.
func TestCelularCorte_BajaDeLaPersona(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	ana := e.cajero("Ana")
	uno, dos := e.celular("Uno"), e.celular("Dos")
	e.celular("Otro")
	e.entrarCajero(uno, ana.ID)
	e.entrarCajero(dos, ana.ID)
	c := conCortes(e)
	if err := e.svc.DarDeBajaCajero(t.Context(), ana.ID, usuarios.Autorizacion{AutorizadoPor: dueno}, dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	c.quiere(t, "baja de Ana (Otro no la tenía)", uno, dos)
}

// A los 14:59.999 sigue; a los 15:00 sin pedidos, se corta, una sola vez. Un pedido válido reinicia la cuenta.
func TestCelularCorte_VenceElDueno(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel := e.celular("Celu")
	llave := e.entrarDueno(cel, dueno)
	c := conCortes(e)

	e.reloj.Avanzar(quince - time.Millisecond)
	e.svc.VencerCelulares()
	c.quiere(t, "14:59.999")
	e.reloj.Avanzar(time.Millisecond)
	e.svc.VencerCelulares()
	c.quiere(t, "15:00", cel)
	e.svc.VencerCelulares()
	c.quiere(t, "otra vez")
	op, err := e.svc.OperadorCelular(t.Context(), cel, llave)
	e.sinOperador("la llave vencida", op, err)

	llave = e.entrarDueno(cel, dueno)
	c.vaciar()
	e.reloj.Avanzar(10 * time.Minute)
	if _, err := e.svc.OperadorCelular(t.Context(), cel, llave); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(quince - time.Millisecond)
	e.svc.VencerCelulares()
	c.quiere(t, "reiniciada por un pedido")
}

// El pedido que llega vencido, antes del tic, también corta.
func TestCelularCorte_PedidoVencido(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel := e.celular("Celu")
	llave := e.entrarDueno(cel, dueno)
	c := conCortes(e)
	e.reloj.Avanzar(quince)
	op, err := e.svc.OperadorCelular(t.Context(), cel, llave)
	e.sinOperador("vencido", op, err)
	c.quiere(t, "pedido vencido", cel)
}

// La app que se cerró perdió la llave: la sesión sin ella borra al Dueño y corta. Con la llave correcta, no.
func TestCelularCorte_SesionSinLlave(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel := e.celular("Celu")
	llave := e.entrarDueno(cel, dueno)
	c := conCortes(e)
	if _, err := e.svc.SesionCelular(t.Context(), cel, llave); err != nil {
		t.Fatal(err)
	}
	c.quiere(t, "sesión con la llave")
	op, err := e.svc.SesionCelular(t.Context(), cel, registro.Secreto(""))
	e.sinOperador("sesión sin llave", op, err)
	c.quiere(t, "sesión sin llave", cel)
	_, _ = e.svc.SesionCelular(t.Context(), cel, "")
	c.quiere(t, "sin nadie que sacar")
}
