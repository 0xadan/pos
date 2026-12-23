package dominio

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strconv"

	"pos/backend/internal/shared/dinero"
)

// Topes de la tabla de recargos por cuotas (RF-53): hasta 24 cuotas y 300 % de recargo.
const (
	MaxCuotasTarjeta  = 24
	MaxRecargoCuotaPB = 30_000
)

// RecargoCuota es el recargo que fija el Dueño para una cantidad de cuotas (RF-53).
type RecargoCuota struct {
	Cuotas    int                  `json:"cuotas"`
	RecargoPB dinero.PuntosBasicos `json:"recargo_pb"`
}

// TablaRecargos es la tabla cuotas → recargo. Vacía significa que el Dueño no la cargó: el recargo
// lo sigue mandando la caja con el cobro, como antes.
type TablaRecargos []RecargoCuota

// ErrRecargoDistinto: la caja mandó un recargo que no es el de la tabla (cambió con el cobro abierto).
var ErrRecargoDistinto = &Error{"recargo_distinto", "El recargo por cuotas cambió. Volvé a abrir el cobro."}

// Resolver devuelve el recargo que corresponde a cuotas. Con tabla cargada manda la tabla: las cuotas
// tienen que figurar y un recargo pedido distinto se rechaza. Sin tabla, vale el pedido (0 si no vino).
func (t TablaRecargos) Resolver(cuotas int, pedido *dinero.PuntosBasicos) (dinero.PuntosBasicos, error) {
	if len(t) == 0 {
		if pedido == nil {
			return 0, nil
		}
		return *pedido, nil
	}
	i := slices.IndexFunc(t, func(r RecargoCuota) bool { return r.Cuotas == cuotas })
	if i < 0 {
		return 0, DatosInvalidos("Esa cantidad de cuotas no está disponible.")
	}
	if pedido != nil && *pedido != t[i].RecargoPB {
		return 0, ErrRecargoDistinto
	}
	return t[i].RecargoPB, nil
}

type archivoRecargos struct {
	Cuotas TablaRecargos `json:"cuotas"`
}

// DecodificarRecargosCuotas lee y valida recargos_cuotas.json.
func DecodificarRecargosCuotas(b []byte) (TablaRecargos, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var a archivoRecargos
	if err := dec.Decode(&a); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("datos después del objeto")
	}
	if a.Cuotas == nil {
		return nil, errors.New("falta la lista de cuotas")
	}
	vistas := map[int]bool{}
	for _, r := range a.Cuotas {
		if r.Cuotas < 1 || r.Cuotas > MaxCuotasTarjeta {
			return nil, errors.New("las cuotas van de 1 a 24")
		}
		if r.RecargoPB < 0 || r.RecargoPB > MaxRecargoCuotaPB {
			return nil, errors.New("el recargo va de 0 a 300 %")
		}
		if vistas[r.Cuotas] {
			return nil, errors.New("hay cuotas repetidas")
		}
		vistas[r.Cuotas] = true
	}
	if len(a.Cuotas) > 0 && !vistas[1] {
		return nil, errors.New("falta el renglón de 1 cuota")
	}
	slices.SortFunc(a.Cuotas, func(x, y RecargoCuota) int { return x.Cuotas - y.Cuotas })
	return a.Cuotas, nil
}

// SerializarRecargosCuotas arma recargos_cuotas.json.
func SerializarRecargosCuotas(t TablaRecargos) ([]byte, error) {
	if t == nil {
		t = TablaRecargos{}
	}
	b, err := json.MarshalIndent(archivoRecargos{Cuotas: t}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// CuponRepetido es ErrCuponRepetido con la venta que ya usó ese cupón.
type CuponRepetido struct {
	VentaNumeroTicket int64
}

func (e *CuponRepetido) Error() string { return ErrCuponRepetido.Error() }

// Unwrap permite comparar con errors.Is(err, ErrCuponRepetido).
func (e *CuponRepetido) Unwrap() error { return ErrCuponRepetido }

// Mensaje es el texto para el cajero («Ese cupón ya se usó en la venta 1.271.»).
func (e *CuponRepetido) Mensaje() string {
	return "Ese cupón ya se usó en la venta " + miles(e.VentaNumeroTicket) + "."
}

// miles escribe n con punto de miles.
func miles(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0 && s[i-1] != '-'; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}
