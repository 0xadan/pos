package usuarios

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
)

// Quién opera un celular (T-AND1-01). A diferencia de la caja, sin Cajero elegido no opera nadie: el Dueño existe solo
// en memoria, atado a una llave que la app guarda en una variable, y vence.

// vencimientoDueno es cuánto dura el Dueño verificado en un celular sin pedidos (propuesta: solo en PWA).
const vencimientoDueno = 15 * time.Minute

// verificacion es el Dueño verificado en un dispositivo. En la caja, llave es nil y no vence.
type verificacion struct {
	dueno int64
	llave *[sha256.Size]byte // huella de la llave del celular
	phc   string             // hash del PIN con el que se abrió en el celular
	usado time.Time          // último pedido válido del celular
}

// vigente dice si la verificación sigue en pie.
func (v verificacion) vigente(ahora time.Time) bool {
	return v.llave == nil || ahora.Sub(v.usado) < vencimientoDueno
}

// abreCon dice si es la llave de esta verificación (compara huellas en tiempo constante).
func (v verificacion) abreCon(llave registro.Secreto) bool {
	if v.llave == nil || llave == "" {
		return false
	}
	h := sha256.Sum256([]byte(llave))
	return subtle.ConstantTimeCompare(h[:], v.llave[:]) == 1
}

// EntrarCelular pone como operador del celular al usuario elegido, con SU PIN (mismos errores que en la caja; los fallos
// se cuentan aparte, ver pin_celular.go). Al Cajero lo guarda en el dispositivo. Al Dueño no: devuelve la llave con la
// que sigue pidiendo.
func (s *Servicio) EntrarCelular(ctx context.Context, dispositivoID, usuarioID int64, pin registro.Secreto) (operador.Operador, registro.Secreto, error) {
	rol, phc, err := s.identificarCelular(ctx, dispositivoID, usuarioID, pin)
	if err != nil {
		return operador.Operador{}, "", err
	}
	cambio := false
	defer func() { // corre después de soltar el candado
		if cambio {
			s.avisarCambioCelular(dispositivoID)
		}
	}()
	s.mcel.Lock()
	defer s.mcel.Unlock()
	// Mientras se escribe no hay Dueño en este celular: ante la duda, sin operador.
	cambio = s.olvidarDuenoCelular(dispositivoID)
	if err := s.guardarOperador(ctx, dispositivoID, usuarioID, rol,
		" AND tipo = 'PWA' AND activo = 1 AND deleted_at IS NULL", phc); err != nil {
		return operador.Operador{}, "", err
	}
	cambio = true
	op := operador.Operador{UsuarioID: usuarioID, Rol: rol, DispositivoID: dispositivoID}
	s.mu.Lock()
	defer s.mu.Unlock()
	if rol != rolDueno {
		delete(s.verificados, dispositivoID)
		return op, "", nil
	}
	llave := registro.Secreto(rand.Text())
	h := sha256.Sum256([]byte(llave))
	s.verificados[dispositivoID] = verificacion{dueno: usuarioID, llave: &h, phc: phc, usado: s.reloj.Ahora()}
	op.DuenoVerificado = true
	return op, llave, nil
}

// OperadorCelular es quién hace un pedido desde el celular. Con la llave vigente es el Dueño y arranca de nuevo la
// cuenta; sin ella, el Cajero guardado o operador.ErrSinOperador.
func (s *Servicio) OperadorCelular(ctx context.Context, dispositivoID int64, llave registro.Secreto) (operador.Operador, error) {
	return s.operadorCelular(ctx, dispositivoID, llave, true)
}

// OperadorCelularSinUso es lo mismo para lo que la app pide sola: no arranca de nuevo los 15 minutos del Dueño.
func (s *Servicio) OperadorCelularSinUso(ctx context.Context, dispositivoID int64, llave registro.Secreto) (operador.Operador, error) {
	return s.operadorCelular(ctx, dispositivoID, llave, false)
}

func (s *Servicio) operadorCelular(ctx context.Context, dispositivoID int64, llave registro.Secreto, renovar bool) (operador.Operador, error) {
	s.mu.Lock()
	v, hay := s.verificados[dispositivoID]
	vencio := hay && !v.vigente(s.reloj.Ahora())
	if vencio {
		delete(s.verificados, dispositivoID)
	}
	s.mu.Unlock()
	if vencio {
		s.avisarCambioCelular(dispositivoID)
	} else if hay && v.abreCon(llave) {
		sigue, err := s.duenoSigue(ctx, dispositivoID, v, renovar)
		if err != nil {
			return operador.Operador{}, err
		}
		if sigue {
			return duenoEnCelular(v.dueno, dispositivoID), nil
		}
	}
	return s.OperadorDe(ctx, dispositivoID)
}

// pinVigente dice si el Dueño sigue siendo el mismo y con el PIN con el que se abrió v. Lo puede haber cambiado otro
// proceso (el restablecimiento por terminal), así que se lee de la base.
func pinVigente(d filaDueno, v verificacion) bool {
	return d.Activo && d.ID == v.dueno && d.pinHash.String == v.phc
}

// duenoSigue confirma la llave ya aceptada contra el PIN de la base; con renovar arranca de nuevo los 15 minutos. Si el
// PIN cambió, borra la verificación y avisa. false también si mientras tanto salió o entró otro.
func (s *Servicio) duenoSigue(ctx context.Context, dispositivoID int64, v verificacion, renovar bool) (bool, error) {
	d, err := leerDueno(ctx, s.base.Lector())
	if err != nil && !errors.Is(err, ErrSinDueno) {
		return false, err
	}
	vale := err == nil && pinVigente(d, v)
	s.mu.Lock()
	actual, hay := s.verificados[dispositivoID]
	mismo := hay && actual.llave == v.llave
	switch {
	case mismo && !vale:
		delete(s.verificados, dispositivoID)
	case mismo && renovar:
		actual.usado = s.reloj.Ahora()
		s.verificados[dispositivoID] = actual
	}
	s.mu.Unlock()
	if mismo && !vale {
		s.avisarCambioCelular(dispositivoID)
	}
	return mismo && vale, nil
}

// olvidarDuenoCelular borra al Dueño de un celular (nunca la verificación de la caja) y dice si había uno.
func (s *Servicio) olvidarDuenoCelular(dispositivoID int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.verificados[dispositivoID].llave == nil {
		return false
	}
	delete(s.verificados, dispositivoID)
	return true
}

// SesionCelular es lo que mira la app al abrir: no reinicia la cuenta, y sin la llave correcta borra la verificación
// (la app se cerró y la perdió).
func (s *Servicio) SesionCelular(ctx context.Context, dispositivoID int64, llave registro.Secreto) (operador.Operador, error) {
	s.mu.Lock()
	v, hay := s.verificados[dispositivoID]
	if hay && v.vigente(s.reloj.Ahora()) && v.abreCon(llave) {
		s.mu.Unlock()
		sigue, err := s.duenoSigue(ctx, dispositivoID, v, false)
		if err != nil {
			return operador.Operador{}, err
		}
		if sigue {
			return duenoEnCelular(v.dueno, dispositivoID), nil
		}
		return s.OperadorDe(ctx, dispositivoID)
	}
	delete(s.verificados, dispositivoID)
	s.mu.Unlock()
	if hay {
		s.avisarCambioCelular(dispositivoID)
	}
	return s.OperadorDe(ctx, dispositivoID)
}

// SalirCelular deja el celular sin operador.
func (s *Servicio) SalirCelular(ctx context.Context, dispositivoID int64) error {
	defer s.avisarCambioCelular(dispositivoID) // corre después de soltar el candado
	s.mcel.Lock()
	defer s.mcel.Unlock()
	s.olvidarDuenoCelular(dispositivoID)
	if _, err := s.base.Escritor().ExecContext(ctx,
		"UPDATE dispositivo SET operador_usuario_id = NULL, updated_at = ? WHERE id = ? AND tipo = 'PWA'",
		db.Fecha(s.reloj.Ahora()), dispositivoID); err != nil {
		return fmt.Errorf("salir del celular: %w", err)
	}
	return nil
}

// AlCambiarCelular fija a quién avisar cuando cambia quién opera un celular (cambiar de persona, salir, baja de esa
// persona o vencimiento del Dueño), para cortar lo que tenga abierto. Se llama antes de atender pedidos.
func (s *Servicio) AlCambiarCelular(cortar func(dispositivoID int64)) { s.cortarCelular = cortar }

// avisarCambioCelular va sin s.mu tomado.
func (s *Servicio) avisarCambioCelular(dispositivoID int64) {
	if s.cortarCelular != nil {
		s.cortarCelular(dispositivoID)
	}
}

// VencerCelulares olvida a los Dueños que llevan 15 minutos sin pedidos, o cuyo PIN cambió, y avisa de cada uno. Lo
// llama un tic del servidor: sin pedidos, nada más lo haría. Lee la base solo si hay algún Dueño en un celular; si no la
// puede leer, los saca.
func (s *Servicio) VencerCelulares() {
	var vencidos []int64
	abiertos := map[int64]verificacion{}
	s.mu.Lock()
	ahora := s.reloj.Ahora()
	for id, v := range s.verificados {
		switch {
		case !v.vigente(ahora):
			delete(s.verificados, id)
			vencidos = append(vencidos, id)
		case v.llave != nil:
			abiertos[id] = v
		}
	}
	s.mu.Unlock()
	for _, id := range vencidos {
		s.avisarCambioCelular(id)
	}
	if len(abiertos) == 0 {
		return
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	for id, v := range abiertos {
		if _, err := s.duenoSigue(ctx, id, v, false); err != nil && s.olvidarDuenoCelular(id) {
			s.avisarCambioCelular(id)
		}
	}
}

func duenoEnCelular(dueno, dispositivoID int64) operador.Operador {
	return operador.Operador{UsuarioID: dueno, Rol: rolDueno, DispositivoID: dispositivoID, DuenoVerificado: true}
}
