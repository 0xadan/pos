// Package tiemporeal lleva los avisos del backend a las pantallas por
// WebSocket (S5, 10.1; T-PC1-08): el difusor con las conexiones abiertas y
// la ruta GET /ws. En PC-1 solo hay el saludo; los eventos de negocio llegan
// en T-PC2-04 y T-PC5-05.
package tiemporeal

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
)

// TamanoCola es cuántos mensajes sin mandar se guardan por conexión. Si se
// llena, la conexión se descarta (el cliente reconecta y pide el estado).
const TamanoCola = 16

// ErrCerrado: el difusor ya se cerró (apagado).
var ErrCerrado = errors.New("difusor cerrado")

// conexion es una conexión registrada.
type conexion struct {
	dispositivo int64
	tipo        string
	rol         func() string
	cola        chan []byte
	cerrar      func()
}

// Difusor reparte mensajes a las conexiones abiertas. Publicar nunca bloquea.
type Difusor struct {
	mu      sync.Mutex
	conns   map[*conexion]struct{}
	cerrado bool
}

// NuevoDifusor devuelve un difusor vacío.
func NuevoDifusor() *Difusor {
	return &Difusor{conns: make(map[*conexion]struct{})}
}

// Registrar suma una conexión de la caja. Es RegistrarConexion con Tipo "CAJA".
func (d *Difusor) Registrar(dispositivoID int64, cerrar func()) (<-chan []byte, func(), error) {
	return d.RegistrarConexion(Conexion{Dispositivo: dispositivoID, Tipo: "CAJA"}, cerrar)
}

// RegistrarConexion suma una conexión de un dispositivo. cerrar lo llama el difusor
// una sola vez cuando la descarta (cola llena, CerrarDispositivo o Cerrar);
// tiene que ser rápido y no llamar al difusor. baja la saca sin llamar a
// cerrar y se puede llamar varias veces. Tras Cerrar devuelve ErrCerrado.
func (d *Difusor) RegistrarConexion(datos Conexion, cerrar func()) (<-chan []byte, func(), error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cerrado {
		return nil, nil, ErrCerrado
	}
	c := &conexion{dispositivo: datos.Dispositivo, tipo: datos.Tipo, rol: datos.Rol,
		cola: make(chan []byte, TamanoCola), cerrar: cerrar}
	d.conns[c] = struct{}{}
	baja := func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		delete(d.conns, c)
	}
	return c.cola, baja, nil
}

// mensaje es lo que viaja por el WebSocket.
type mensaje struct {
	Tipo  string `json:"tipo"`
	Datos any    `json:"datos"`
}

// Publicar manda {"tipo":tipo,"datos":datos} a las conexiones que les toca
// (ver avisos.go), en orden. No bloquea: la conexión con la cola llena se descarta.
func (d *Difusor) Publicar(tipo string, datos any) error {
	b, err := json.Marshal(mensaje{Tipo: tipo, Datos: datos})
	if err != nil {
		return fmt.Errorf("publicar %s: %w", tipo, err)
	}
	var descartadas []*conexion
	d.mu.Lock()
	for c := range d.conns {
		if !c.recibe(tipo) {
			continue
		}
		select {
		case c.cola <- b:
		default:
			delete(d.conns, c)
			descartadas = append(descartadas, c)
		}
	}
	d.mu.Unlock()
	cerrarTodas(descartadas)
	return nil
}

// CerrarDispositivo corta las conexiones del dispositivo (reemparejar).
func (d *Difusor) CerrarDispositivo(id int64) {
	var cortadas []*conexion
	d.mu.Lock()
	for c := range d.conns {
		if c.dispositivo == id {
			delete(d.conns, c)
			cortadas = append(cortadas, c)
		}
	}
	d.mu.Unlock()
	cerrarTodas(cortadas)
}

// Cerrar corta todas las conexiones y no acepta más (apagado). Idempotente.
func (d *Difusor) Cerrar() {
	d.mu.Lock()
	if d.cerrado {
		d.mu.Unlock()
		return
	}
	d.cerrado = true
	cortadas := make([]*conexion, 0, len(d.conns))
	for c := range d.conns {
		cortadas = append(cortadas, c)
	}
	clear(d.conns)
	d.mu.Unlock()
	cerrarTodas(cortadas)
}

// Cantidad es la cantidad de conexiones registradas.
func (d *Difusor) Cantidad() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.conns)
}

// cerrarTodas llama a cerrar fuera del candado (cada conexión ya salió del mapa: una sola vez).
func cerrarTodas(cs []*conexion) {
	for _, c := range cs {
		if c.cerrar != nil {
			c.cerrar()
		}
	}
}
