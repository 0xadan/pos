// RN-11 dec. 8 (T-PC3-05, tanda 2b): caché persistida de condiciones IVA del receptor. Reloj falso, SQLite temporal y
// fuente falsa (nunca ARCA). Sin Sleep: el refresco se espera con Esperar().
//
// Contrato fijado (stubs en servicio/stubs_t_pc3_05_2b.go):
//
//	servicio.NuevasCondiciones(b *db.Base, fuente FuenteCondiciones, r reloj.Reloj) *Condiciones
//	(*Condiciones).Listar(ctx, q) ([]dominio.CondicionIVA, error) // persistidas, o respaldo {1,4,5,6}; nunca llama a la fuente
//	(*Condiciones).Disparar(cuit)  // no bloquea; gorutina propia; a lo sumo una vez por día; ctx con timeout <= 10 s; clase "C"
//	(*Condiciones).Esperar()       // espera los refrescos en vuelo
//	(*Servicio).ConCondiciones(c) *Servicio
//	Tabla arca_condicion_iva: se reemplaza entera en una transacción; si la fuente falla queda lo persistido.
package servicio_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
)

type fuenteCond struct {
	mu        sync.Mutex
	llamadas  int
	cuits     []string
	clases    []string
	sinPlazo  bool
	plazoMax  time.Duration
	devuelve  []dominio.CondicionIVA
	err       error
	bloqueada chan struct{} // si no es nil, espera acá antes de devolver
}

func (f *fuenteCond) CondicionesIVAReceptor(ctx context.Context, cuit, clase string) ([]dominio.CondicionIVA, error) {
	f.mu.Lock()
	f.llamadas++
	f.cuits, f.clases = append(f.cuits, cuit), append(f.clases, clase)
	if dl, ok := ctx.Deadline(); !ok {
		f.sinPlazo = true
	} else if d := time.Until(dl); d > f.plazoMax {
		f.plazoMax = d
	}
	b, err, out := f.bloqueada, f.err, f.devuelve
	f.mu.Unlock()
	if b != nil {
		<-b
	}
	return out, err
}

func (f *fuenteCond) n() int { f.mu.Lock(); defer f.mu.Unlock(); return f.llamadas }

func ids(cs []dominio.CondicionIVA) []int {
	out := make([]int, 0, len(cs))
	for _, c := range cs {
		out = append(out, c.ID)
	}
	slices.Sort(out)
	return out
}

func listar(t *testing.T, e *fiscaltest.Entorno, c *servicio.Condiciones) []int {
	t.Helper()
	var out []dominio.CondicionIVA
	if err := e.Base.EnLectura(e.Ctx, func(q db.Ejecutor) (err error) {
		out, err = c.Listar(e.Ctx, q)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return ids(out)
}

func TestCondiciones_Refresco(t *testing.T) {
	desdeARCA := []dominio.CondicionIVA{{ID: 1, Desc: "IVA Responsable Inscripto", Clase: "C"}, {ID: 5, Desc: "Consumidor Final", Clase: "C"},
		{ID: 6, Desc: "Responsable Monotributo", Clase: "C"}, {ID: 13, Desc: "Monotributista Social", Clase: "C"}}
	nuevo := func(t *testing.T) (*fiscaltest.Entorno, *servicio.Condiciones, *fuenteCond) {
		e := fiscaltest.Nuevo(t)
		f := &fuenteCond{devuelve: desdeARCA}
		return e, servicio.NuevasCondiciones(e.Base, f, e.Reloj), f
	}

	t.Run("sin caché rige el respaldo y listar no llama a ARCA", func(t *testing.T) {
		e, c, f := nuevo(t)
		if got := listar(t, e, c); !slices.Equal(got, []int{1, 4, 5, 6}) {
			t.Fatalf("condiciones = %v; quiero el respaldo [1 4 5 6]", got)
		}
		if f.n() != 0 {
			t.Fatalf("la fuente recibió %d llamadas al listar; quiero 0 (abrir el cobro no consulta ARCA)", f.n())
		}
	})

	t.Run("disparar persiste, clase C, con plazo de 10 s a lo sumo", func(t *testing.T) {
		e, c, f := nuevo(t)
		c.Disparar(fiscaltest.CuitA)
		c.Esperar()
		if f.n() != 1 || f.cuits[0] != fiscaltest.CuitA || f.clases[0] != "C" {
			t.Fatalf("llamadas = %d cuits %v clases %v; quiero 1 de CUIT A, clase C", f.n(), f.cuits, f.clases)
		}
		if f.sinPlazo || f.plazoMax > 10*time.Second {
			t.Errorf("contexto sin plazo (%v) o con plazo %v; quiero <= 10 s", f.sinPlazo, f.plazoMax)
		}
		if n := e.Contar(`SELECT count(*) FROM arca_condicion_iva`); n != 4 {
			t.Errorf("filas persistidas = %d; quiero 4", n)
		}
		if got := listar(t, e, c); !slices.Equal(got, []int{1, 5, 6, 13}) {
			t.Errorf("condiciones = %v; quiero las de ARCA [1 5 6 13]", got)
		}
	})

	t.Run("a lo sumo una vez por día", func(t *testing.T) {
		_, c, f := nuevo(t)
		c.Disparar(fiscaltest.CuitA)
		c.Esperar()
		c.Disparar(fiscaltest.CuitB)
		c.Esperar()
		if f.n() != 1 {
			t.Fatalf("llamadas el mismo día = %d; quiero 1", f.n())
		}
	})

	t.Run("pasado un día vuelve a consultar y reemplaza entera", func(t *testing.T) {
		e, c, f := nuevo(t)
		c.Disparar(fiscaltest.CuitA)
		c.Esperar()
		e.Reloj.Avanzar(24*time.Hour + time.Minute)
		f.mu.Lock()
		f.devuelve = []dominio.CondicionIVA{{ID: 5, Desc: "Consumidor Final", Clase: "C"}}
		f.mu.Unlock()
		c.Disparar(fiscaltest.CuitA)
		c.Esperar()
		if f.n() != 2 {
			t.Fatalf("llamadas tras 24 h = %d; quiero 2", f.n())
		}
		if got := listar(t, e, c); !slices.Equal(got, []int{5}) {
			t.Errorf("condiciones = %v; quiero solo [5] (se reemplaza entera)", got)
		}
	})

	t.Run("si la fuente falla (timeout) queda lo persistido", func(t *testing.T) {
		e, c, f := nuevo(t)
		c.Disparar(fiscaltest.CuitA)
		c.Esperar()
		e.Reloj.Avanzar(25 * time.Hour)
		f.mu.Lock()
		f.err, f.devuelve = context.DeadlineExceeded, nil
		f.mu.Unlock()
		c.Disparar(fiscaltest.CuitA)
		c.Esperar()
		if f.n() != 2 {
			t.Fatalf("llamadas = %d; quiero 2 (se intentó)", f.n())
		}
		if got := listar(t, e, c); !slices.Equal(got, []int{1, 5, 6, 13}) {
			t.Errorf("condiciones = %v; quiero las persistidas [1 5 6 13]", got)
		}
	})

	t.Run("falla sin caché previa: sigue el respaldo", func(t *testing.T) {
		e, c, f := nuevo(t)
		f.err, f.devuelve = errors.New("sin red"), nil
		c.Disparar(fiscaltest.CuitA)
		c.Esperar()
		if got := listar(t, e, c); !slices.Equal(got, []int{1, 4, 5, 6}) {
			t.Errorf("condiciones = %v; quiero el respaldo [1 4 5 6]", got)
		}
	})

	t.Run("disparar no bloquea aunque ARCA tarde", func(t *testing.T) {
		_, c, f := nuevo(t)
		f.bloqueada = make(chan struct{})
		hecho := make(chan struct{})
		go func() { c.Disparar(fiscaltest.CuitA); close(hecho) }()
		select {
		case <-hecho:
		case <-time.After(2 * time.Second):
			close(f.bloqueada)
			t.Fatal("Disparar quedó esperando a ARCA; quiero que vuelva enseguida (gorutina propia, fuera de la cola)")
		}
		close(f.bloqueada)
		c.Esperar()
	})
}

// H9 de PC-3: el log de un refresco fallido no lleva el error crudo del WSFE (URL, transporte), solo código o tipo.
func TestCondiciones_ErrorNoSeLoguea(t *testing.T) {
	casos := map[string]error{
		"crudo":   errors.New(`Post "https://wsfe.invalido.test/service.asmx?token=SECRETO": dial tcp: lookup`),
		"dominio": &dominio.Error{Codigo: "wsfe_caido", Mensaje: "texto https://x.test/?token=SECRETO"},
	}
	for nombre, causa := range casos {
		t.Run(nombre, func(t *testing.T) {
			e := fiscaltest.Nuevo(t)
			c := servicio.NuevasCondiciones(e.Base, &fuenteCond{err: causa}, e.Reloj)
			c.Disparar(fiscaltest.CuitA)
			c.Esperar()
			logs := e.Logs.String()
			if !strings.Contains(logs, "no se pudieron actualizar las condiciones IVA") {
				t.Fatalf("falta el aviso; logs: %s", logs)
			}
			for _, malo := range []string{"SECRETO", "wswhomo", "dial tcp"} {
				if strings.Contains(logs, malo) {
					t.Errorf("el log lleva %q: %s", malo, logs)
				}
			}
			if nombre == "dominio" && !strings.Contains(logs, "wsfe_caido") {
				t.Errorf("falta el código; logs: %s", logs)
			}
		})
	}
}

type condConPanico struct{}

func (condConPanico) CondicionesIVAReceptor(context.Context, string, string) ([]dominio.CondicionIVA, error) {
	panic("falla provocada")
}

// B-056: un pánico en el refresco no tira el programa ni deja el refresco «en vuelo».
func TestCondiciones_PanicoNoTiraElPrograma(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	c := servicio.NuevasCondiciones(e.Base, condConPanico{}, e.Reloj)
	c.Disparar(fiscaltest.CuitA)
	c.Esperar()
	c.Disparar(fiscaltest.CuitA)
	c.Esperar()
}
