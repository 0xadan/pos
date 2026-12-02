// S5 / 10.1 (backend → interfaz por WebSocket), RN-21 (reemparejar corta las
// conexiones del dispositivo) y RNF-08 (apagado ordenado): el difusor lleva
// el registro de conexiones abiertas; Publicar nunca bloquea (cola de 16 por
// conexión; si se llena, esa conexión se descarta). Plan T-PC1-08 (a),
// "WebSocket (/ws)". Conexiones falsas: sin red. Correr con -race. T-PC1-08 (a).
//
// Contrato que asumen estas pruebas:
//
//	const TamanoCola = 16
//	var ErrCerrado error
//	func NuevoDifusor() *Difusor
//	// Registrar suma una conexión del dispositivo. cerrar lo llama el difusor
//	// (una sola vez) cuando la descarta: cola llena, CerrarDispositivo o
//	// Cerrar. baja la saca sin llamar a cerrar (idempotente). Tras Cerrar
//	// devuelve ErrCerrado.
//	func (*Difusor) Registrar(dispositivoID int64, cerrar func()) (mensajes <-chan []byte, baja func(), err error)
//	// Publicar manda {"tipo":tipo,"datos":datos} a todas; no bloquea.
//	func (*Difusor) Publicar(tipo string, datos any) error
//	func (*Difusor) CerrarDispositivo(id int64)
//	func (*Difusor) Cerrar()
//	func (*Difusor) Cantidad() int
package tiemporeal_test

import (
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/shared/tiemporeal"
)

// conexionFalsa es una conexión registrada en el difusor.
type conexionFalsa struct {
	mensajes <-chan []byte
	baja     func()
	cierres  atomic.Int32
}

func registrar(t *testing.T, d *tiemporeal.Difusor, dispositivo int64) *conexionFalsa {
	t.Helper()
	c := &conexionFalsa{}
	m, baja, err := d.Registrar(dispositivo, func() { c.cierres.Add(1) })
	if err != nil {
		t.Fatalf("Registrar = %v", err)
	}
	c.mensajes, c.baja = m, baja
	return c
}

// leerTodo saca lo que haya en la cola sin esperar.
func (c *conexionFalsa) leerTodo() []string {
	var out []string
	for {
		select {
		case m, ok := <-c.mensajes:
			if !ok {
				return out
			}
			out = append(out, string(m))
		default:
			return out
		}
	}
}

// publicarSinBloquear corre Publicar y falla si tarda más de 2 s.
func publicarSinBloquear(t *testing.T, d *tiemporeal.Difusor, tipo string, datos any) {
	t.Helper()
	fin := make(chan error, 1)
	go func() { fin <- d.Publicar(tipo, datos) }()
	select {
	case err := <-fin:
		if err != nil {
			t.Fatalf("Publicar(%s) = %v", tipo, err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("Publicar(%s) se bloqueó", tipo)
	}
}

func mensaje(t *testing.T, tipo string, n int) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"tipo": tipo, "datos": map[string]int{"n": n}})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// mismoJSON compara dos JSON por valor.
func mismoJSON(t *testing.T, got, quiero string) bool {
	t.Helper()
	var g, q any
	if json.Unmarshal([]byte(got), &g) != nil || json.Unmarshal([]byte(quiero), &q) != nil {
		return false
	}
	gb, _ := json.Marshal(g)
	qb, _ := json.Marshal(q)
	return string(gb) == string(qb)
}

// S5: Publicar llega a todas las conexiones, en orden, con {"tipo","datos"}.
func TestDifusor_PublicarLlegaATodas(t *testing.T) {
	d := tiemporeal.NuevoDifusor()
	t.Cleanup(d.Cerrar)
	cs := []*conexionFalsa{registrar(t, d, 1), registrar(t, d, 1), registrar(t, d, 2)}
	if n := d.Cantidad(); n != 3 {
		t.Fatalf("Cantidad = %d; quiero 3", n)
	}
	for i := 1; i <= 3; i++ {
		publicarSinBloquear(t, d, "prueba", map[string]int{"n": i})
	}
	for k, c := range cs {
		got := c.leerTodo()
		if len(got) != 3 {
			t.Fatalf("conexión %d recibió %d mensajes; quiero 3", k, len(got))
		}
		for i, g := range got {
			if q := mensaje(t, "prueba", i+1); !mismoJSON(t, g, q) {
				t.Errorf("conexión %d, mensaje %d = %s; quiero %s", k, i, g, q)
			}
		}
		if c.cierres.Load() != 0 {
			t.Errorf("conexión %d cerrada sin motivo", k)
		}
	}

	// Datos que no se serializan: error, nada encolado.
	if err := d.Publicar("malo", func() {}); err == nil {
		t.Error("Publicar con datos no serializables = nil; quiero error")
	}
	for _, c := range cs {
		if got := c.leerTodo(); len(got) != 0 {
			t.Errorf("tras un Publicar fallido llegaron %v", got)
		}
	}

	// baja: deja de recibir y no se llama a cerrar; es idempotente.
	cs[0].baja()
	cs[0].baja()
	publicarSinBloquear(t, d, "prueba", map[string]int{"n": 4})
	if got := cs[0].leerTodo(); len(got) != 0 {
		t.Errorf("tras baja recibió %v", got)
	}
	if cs[0].cierres.Load() != 0 || d.Cantidad() != 2 {
		t.Errorf("baja: cierres = %d, Cantidad = %d; quiero 0 y 2", cs[0].cierres.Load(), d.Cantidad())
	}
}

// S5, riesgo "Publicar no bloquea": con 16 mensajes sin leer la conexión
// sigue; con el 17 se descarta (cerrar una vez) y las demás siguen recibiendo.
func TestDifusor_ColaLlenaCierraSoloEsa(t *testing.T) {
	if tiemporeal.TamanoCola != 16 {
		t.Fatalf("TamanoCola = %d; el plan dice 16", tiemporeal.TamanoCola)
	}
	d := tiemporeal.NuevoDifusor()
	t.Cleanup(d.Cerrar)
	lenta := registrar(t, d, 1) // nunca lee
	viva := registrar(t, d, 1)
	var recibidos []string
	for i := 1; i <= tiemporeal.TamanoCola; i++ {
		publicarSinBloquear(t, d, "prueba", map[string]int{"n": i})
		recibidos = append(recibidos, viva.leerTodo()...)
	}
	if n := lenta.cierres.Load(); n != 0 {
		t.Fatalf("con la cola exactamente llena (16) se cerró %d veces; quiero 0", n)
	}
	if d.Cantidad() != 2 {
		t.Fatalf("Cantidad = %d; quiero 2", d.Cantidad())
	}

	publicarSinBloquear(t, d, "prueba", map[string]int{"n": 17})
	recibidos = append(recibidos, viva.leerTodo()...)
	if n := lenta.cierres.Load(); n != 1 {
		t.Fatalf("con 17 sin leer cerrar se llamó %d veces; quiero 1", n)
	}
	if d.Cantidad() != 1 {
		t.Errorf("Cantidad = %d; quiero 1 (la lenta fuera)", d.Cantidad())
	}
	if len(recibidos) != 17 {
		t.Fatalf("la conexión viva recibió %d; quiero 17", len(recibidos))
	}
	for i, g := range recibidos {
		if q := mensaje(t, "prueba", i+1); !mismoJSON(t, g, q) {
			t.Errorf("mensaje %d = %s; quiero %s", i, g, q)
		}
	}

	// Seguir publicando no vuelve a cerrar la lenta ni la vuelve a encolar.
	publicarSinBloquear(t, d, "prueba", map[string]int{"n": 18})
	if n := lenta.cierres.Load(); n != 1 {
		t.Errorf("cerrar de la lenta se llamó %d veces; quiero 1", n)
	}
	lenta.baja() // la baja tardía (la hace el manejador al salir) no rompe nada
	if got := viva.leerTodo(); len(got) != 1 {
		t.Errorf("la viva recibió %d tras la baja; quiero 1", len(got))
	}
}

// RN-21 (reemparejar): CerrarDispositivo corta solo las del dispositivo.
func TestDifusor_CerrarDispositivo(t *testing.T) {
	d := tiemporeal.NuevoDifusor()
	t.Cleanup(d.Cerrar)
	a1, a2, b := registrar(t, d, 1), registrar(t, d, 1), registrar(t, d, 2)
	d.CerrarDispositivo(1)
	if a1.cierres.Load() != 1 || a2.cierres.Load() != 1 {
		t.Errorf("cierres del dispositivo 1 = %d, %d; quiero 1 y 1", a1.cierres.Load(), a2.cierres.Load())
	}
	if b.cierres.Load() != 0 {
		t.Error("cerró la conexión del dispositivo 2")
	}
	if d.Cantidad() != 1 {
		t.Errorf("Cantidad = %d; quiero 1", d.Cantidad())
	}
	publicarSinBloquear(t, d, "prueba", map[string]int{"n": 1})
	if len(a1.leerTodo()) != 0 || len(a2.leerTodo()) != 0 || len(b.leerTodo()) != 1 {
		t.Error("Publicar después de CerrarDispositivo no llegó solo al dispositivo 2")
	}
	d.CerrarDispositivo(1)  // otra vez: nada
	d.CerrarDispositivo(99) // inexistente: nada
	if a1.cierres.Load() != 1 || b.cierres.Load() != 0 {
		t.Error("CerrarDispositivo repetido o inexistente volvió a cerrar")
	}
	// Una conexión nueva del mismo dispositivo después anda (reconexión).
	a3 := registrar(t, d, 1)
	publicarSinBloquear(t, d, "prueba", map[string]int{"n": 2})
	if len(a3.leerTodo()) != 1 {
		t.Error("la conexión nueva del dispositivo 1 no recibe")
	}
}

// RNF-08: Cerrar corta todas; Publicar, Registrar, CerrarDispositivo y
// Cerrar después no entran en pánico ni se cuelgan. Con -race.
func TestDifusor_CerrarAlApagar(t *testing.T) {
	d := tiemporeal.NuevoDifusor()
	cs := []*conexionFalsa{registrar(t, d, 1), registrar(t, d, 2), registrar(t, d, 3)}

	// Publicadores concurrentes mientras se apaga.
	var wg sync.WaitGroup
	parar := make(chan struct{})
	for g := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; ; i++ {
				select {
				case <-parar:
					return
				default:
				}
				_ = d.Publicar("carga", map[string]int{"g": g, "i": i})
			}
		}()
	}
	// Lectores que vacían la cola para no forzar el cierre por cola llena.
	for _, c := range cs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-parar:
					return
				case _, ok := <-c.mensajes:
					if !ok {
						<-parar
						return
					}
				}
			}
		}()
	}

	fin := make(chan struct{})
	go func() { d.Cerrar(); close(fin) }()
	select {
	case <-fin:
	case <-time.After(5 * time.Second):
		t.Fatal("Cerrar se colgó con publicadores activos")
	}
	close(parar)
	wg.Wait()

	for i, c := range cs {
		if n := c.cierres.Load(); n != 1 {
			t.Errorf("conexión %d: cerrar llamado %d veces; quiero 1", i, n)
		}
	}
	if d.Cantidad() != 0 {
		t.Errorf("Cantidad tras Cerrar = %d; quiero 0", d.Cantidad())
	}

	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("pánico después de Cerrar: %v", r)
			}
		}()
		_ = d.Publicar("tarde", map[string]int{"n": 1})
		var cerrada atomic.Int32
		_, _, err := d.Registrar(1, func() { cerrada.Add(1) })
		if !errors.Is(err, tiemporeal.ErrCerrado) {
			t.Errorf("Registrar tras Cerrar = %v; quiero ErrCerrado", err)
		}
		d.CerrarDispositivo(1)
		d.Cerrar()
		for _, c := range cs {
			c.baja()
		}
	}()
	select {
	case <-hecho:
	case <-time.After(5 * time.Second):
		t.Fatal("las llamadas después de Cerrar se colgaron")
	}
	for i, c := range cs {
		if n := c.cierres.Load(); n != 1 {
			t.Errorf("conexión %d: tras el segundo Cerrar, cerrar llamado %d veces; quiero 1", i, n)
		}
	}
}
