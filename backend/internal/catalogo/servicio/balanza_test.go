// RF-03 10.4 RF-40 "Exportación de PLU a la balanza" (T-PC4-01, Tanda 2,
// 02-plan.md). SQLite en t.TempDir(), reloj falso, outbox real y destinos
// falsos o el adaptador de archivo real en carpetas temporales.
//
// Contrato que asumen estas pruebas:
//
//	catalogo/dominio:
//		const CodigoExportacionPLUFallida = "exportacion_plu_fallida"
//		// ErrExportacionPLUFallida: «No se pudo escribir el archivo de la balanza. Revisá la carpeta en Configuración.»
//	catalogo/servicio:
//		const EventoPLUBalanzaExportacionPedida = "PLUBalanzaExportacionPedida"
//		type DestinoPLU interface { Escribir(ctx, ruta string, contenido []byte) (cambiado bool, err error) }
//		type PublicadorPLU interface {
//			PublicarSiNoHayPendiente(ctx, tx db.Ejecutor, tipo string, payload any) (int64, bool, error)
//			Despertar()
//		}
//		type ResultadoExportacion struct { Archivo string; Cantidad, SinPrecio int; Formato string; Cambiado bool }
//		func (*Servicio) FijarBalanza(d DestinoPLU, p PublicadorPLU, cfg dominio.ConfigBalanza) // p nil = no publica
//		func (*Servicio) ExportarPLU(ctx) (ResultadoExportacion, error) // sin destino fijado: error
//		func (*Servicio) ManejadorPLU() outbox.Manejador                // = ExportarPLU, idempotente
//	catalogo/adaptadores/falso:
//		func NuevoDestinoPLU() *DestinoPLU
//		// Escribir guarda ruta y contenido; solo cuenta una escritura (y devuelve true) si el contenido cambió.
//		// Contenido() []byte; Ruta() string; Escrituras() int; FallarCon(err error) (nil: vuelve a andar).
//	catalogo/adaptadores/balanza:
//		func NuevoArchivo() *Archivo // implementa servicio.DestinoPLU; ver archivo_test.go
package servicio_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/catalogo/adaptadores/balanza"
	"pos/backend/internal/catalogo/adaptadores/falso"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/outbox"
)

const goldenGenerico1 = "../dominio/testdata/plu/generico-1.csv"

// sembrarCuatroPesables deja los pesables del golden (plan, «Golden files»).
func (e *entorno) sembrarCuatroPesables() []dominio.Producto {
	e.t.Helper()
	cat := e.categoria("Fiambrería", "Fiambrería")
	datos := []struct {
		nombre string
		plu    int64
		precio int64
	}{{"Jamón Cocido", 101, 1_200_000}, {"Queso Cremoso", 102, 985_050}, {"Pan Francés", 201, 320_000}, {"Tomate", 301, 249_000}}
	var out []dominio.Producto
	for _, d := range datos {
		out = append(out, e.crear(dominio.DatosProducto{
			Nombre: d.nombre, CategoriaID: cat, Tipo: dominio.TipoPesable,
			PLU: ptr(d.plu), PrecioKgCentavos: centavos(d.precio), CostoCentavos: 500_000,
		}))
	}
	return out
}

func (e *entorno) leerGolden() []byte {
	e.t.Helper()
	b, err := os.ReadFile(goldenGenerico1)
	if err != nil {
		e.t.Fatal(err)
	}
	return b
}

func cfgPLU(ruta string) dominio.ConfigBalanza {
	return dominio.ConfigBalanza{ArchivoPLU: ruta, FormatoPLU: dominio.FormatoPLUGenerico1}
}

// tiendaPLU suma el outbox real y un destino falso al entorno del catálogo.
type tiendaPLU struct {
	*entorno
	ob      *outbox.Outbox
	destino *falso.DestinoPLU
	ruta    string
}

func nuevaTiendaPLU(t *testing.T) *tiendaPLU {
	t.Helper()
	e := nuevoEntorno(t, true)
	ob := outbox.Nuevo(e.base, e.reloj, slog.New(slog.DiscardHandler))
	ob.Registrar(servicio.EventoPLUBalanzaExportacionPedida, e.svc.ManejadorPLU(), outbox.Politica{})
	return &tiendaPLU{entorno: e, ob: ob, destino: falso.NuevoDestinoPLU(), ruta: filepath.Join(t.TempDir(), "balanza", "plu.csv")}
}

// activar conecta la exportación; lo sembrado antes no publica eventos.
func (s *tiendaPLU) activar() { s.svc.FijarBalanza(s.destino, s.ob, cfgPLU(s.ruta)) }

func (e *entorno) eventosPLU(estado string) int {
	e.t.Helper()
	return e.contar("SELECT count(*) FROM outbox WHERE evento = ? AND estado = ?", servicio.EventoPLUBalanzaExportacionPedida, estado)
}

// 10.4 RF-03: cuatro pesables en la base → archivo real (carpeta inexistente
// incluida) igual al golden.
func TestExportarPLU_EscribeArchivo_10_4(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.sembrarCuatroPesables()
	ruta := filepath.Join(t.TempDir(), "balanza", "plu.csv")
	e.svc.FijarBalanza(balanza.NuevoArchivo(), nil, cfgPLU(ruta))

	r, err := e.svc.ExportarPLU(conCaja(t))
	if err != nil {
		t.Fatalf("ExportarPLU: %v", err)
	}
	if r.Cantidad != 4 || r.SinPrecio != 0 || !r.Cambiado || r.Archivo != ruta || r.Formato != "generico-1" {
		t.Errorf("resultado = %+v; quiero {4, 0, cambiado, %s, generico-1}", r, ruta)
	}
	got, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, e.leerGolden()) {
		t.Errorf("archivo = %q; quiero el golden", got)
	}
}

// 10.4: pesables sin precio/kg no salen en el archivo y se cuentan aparte.
func TestExportarPLU_SinPrecio_Informa(t *testing.T) {
	e := nuevoEntorno(t, true)
	cat := e.categoria("Fiambrería", "Fiambrería")
	for i, plu := range []int64{110, 111, 112} {
		e.crear(dominio.DatosProducto{Nombre: "Sin precio " + string(rune('A'+i)), CategoriaID: cat, Tipo: dominio.TipoPesable,
			PLU: ptr(plu), PrecioKgCentavos: centavos(0)})
	}
	d := falso.NuevoDestinoPLU()
	e.svc.FijarBalanza(d, nil, cfgPLU("/tmp/no-se-usa/plu.csv"))
	r, err := e.svc.ExportarPLU(conCaja(t))
	if err != nil {
		t.Fatal(err)
	}
	if r.SinPrecio != 3 || r.Cantidad != 0 {
		t.Errorf("resultado = %+v; quiero sin_precio 3 y cantidad 0", r)
	}
	if string(d.Contenido()) != "PLU;NOMBRE;PRECIO_KG;TIPO\r\n" {
		t.Errorf("contenido = %q; quiero solo el encabezado", d.Contenido())
	}
	// T-NUE-30: el estado dice cuántos hay y cuáles quedan sin precio.
	est, err := e.svc.EstadoPLU(conCaja(t))
	if err != nil || est.Pesables != 3 || est.ConPLU != 3 || est.SinPrecio != 3 || len(est.ProductosSinPrecio) != 3 {
		t.Errorf("estado = %+v (%v)", est, err)
	}
}

// Idempotencia: una segunda corrida sin cambios no escribe (mtime y bytes
// iguales con el archivo real; 0 escrituras en el falso).
func TestExportarPLU_Idempotente(t *testing.T) {
	t.Run("archivo real", func(t *testing.T) {
		e := nuevoEntorno(t, true)
		e.sembrarCuatroPesables()
		ruta := filepath.Join(t.TempDir(), "plu.csv")
		e.svc.FijarBalanza(balanza.NuevoArchivo(), nil, cfgPLU(ruta))
		if _, err := e.svc.ExportarPLU(conCaja(t)); err != nil {
			t.Fatal(err)
		}
		viejo := time.Date(2001, 1, 2, 3, 4, 5, 0, time.UTC)
		if err := os.Chtimes(ruta, viejo, viejo); err != nil {
			t.Fatal(err)
		}
		antes, _ := os.ReadFile(ruta)
		r, err := e.svc.ExportarPLU(conCaja(t))
		if err != nil || r.Cambiado || r.Cantidad != 4 {
			t.Fatalf("segunda corrida = %+v, %v; quiero cambiado=false y 4 pesables", r, err)
		}
		st, _ := os.Stat(ruta)
		despues, _ := os.ReadFile(ruta)
		if !st.ModTime().Equal(viejo) || !bytes.Equal(antes, despues) {
			t.Errorf("se reescribió el archivo (mtime %v)", st.ModTime())
		}
	})
	t.Run("destino falso", func(t *testing.T) {
		e := nuevoEntorno(t, true)
		e.sembrarCuatroPesables()
		d := falso.NuevoDestinoPLU()
		e.svc.FijarBalanza(d, nil, cfgPLU("/tmp/no-se-usa/plu.csv"))
		for range 2 {
			if _, err := e.svc.ExportarPLU(conCaja(t)); err != nil {
				t.Fatal(err)
			}
		}
		if d.Escrituras() != 1 {
			t.Errorf("escrituras = %d; quiero 1", d.Escrituras())
		}
	})
}

// Mutex: 8 exportaciones a la vez dejan el archivo íntegro (correr con -race).
func TestExportarPLU_Concurrente(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.sembrarCuatroPesables()
	ruta := filepath.Join(t.TempDir(), "plu.csv")
	e.svc.FijarBalanza(balanza.NuevoArchivo(), nil, cfgPLU(ruta))
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := e.svc.ExportarPLU(conCaja(t)); err != nil {
				t.Errorf("ExportarPLU concurrente: %v", err)
			}
		}()
	}
	wg.Wait()
	got, err := os.ReadFile(ruta)
	if err != nil || !bytes.Equal(got, e.leerGolden()) {
		t.Errorf("archivo final = %q, %v; quiero el golden", got, err)
	}
}

// 10.4: falla del destino → exportacion_plu_fallida con su mensaje.
func TestExportarPLU_FallaDelDestino_Codigo(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.sembrarCuatroPesables()
	d := falso.NuevoDestinoPLU()
	d.FallarCon(errors.New("disco lleno"))
	e.svc.FijarBalanza(d, nil, cfgPLU("/tmp/no-se-usa/plu.csv"))
	_, err := e.svc.ExportarPLU(conCaja(t))
	var de *dominio.Error
	if !errors.As(err, &de) || de.Codigo != dominio.CodigoExportacionPLUFallida ||
		de.Mensaje != "No se pudo escribir el archivo de la balanza. Revisá la carpeta en Configuración." {
		t.Errorf("err = %v; quiero exportacion_plu_fallida con su mensaje", err)
	}
}

// 10.4 hueco 4: qué cambios de catálogo piden exportar (1 evento PENDIENTE en
// la misma transacción) y cuáles no.
func TestCambioPesable_PublicaEvento(t *testing.T) {
	const csvPrecio = "referencia;nombre;barra;precio;costo;iva;categoria_nombre;marca_nombre\n5001;Jamón Cocido;;130.0;60.0;0;Fiambrería;\n"
	actualizar := true
	casos := []struct {
		nombre string
		hacer  func(t *testing.T, s *tiendaPLU, jamon dominio.Producto) error
		quiero int
	}{
		{"crear PESABLE", func(t *testing.T, s *tiendaPLU, _ dominio.Producto) error {
			_, err := s.svc.CrearProducto(conCaja(t), dominio.DatosProducto{Nombre: "Queso", CategoriaID: s.categoria("Fiambrería", "Fiambrería"),
				Tipo: dominio.TipoPesable, PLU: ptr(int64(102)), PrecioKgCentavos: centavos(985_050)})
			return err
		}, 1},
		{"cambiar precio/kg", func(t *testing.T, s *tiendaPLU, j dominio.Producto) error {
			_, err := s.svc.CambiarPrecios(conCaja(t), j.ID, dominio.PreciosACambiar{PrecioKgCentavos: centavos(1_300_000)}, dominio.OrigenManual)
			return err
		}, 1},
		{"cambiar PLU", func(t *testing.T, s *tiendaPLU, j dominio.Producto) error {
			d := datosDe(j)
			d.PLU = ptr(int64(150))
			_, err := s.svc.ModificarProducto(conCaja(t), j.ID, d)
			return err
		}, 1},
		{"cambiar nombre", func(t *testing.T, s *tiendaPLU, j dominio.Producto) error {
			d := datosDe(j)
			d.Nombre = "Jamón Cocido Natural"
			_, err := s.svc.ModificarProducto(conCaja(t), j.ID, d)
			return err
		}, 1},
		{"baja", func(t *testing.T, s *tiendaPLU, j dominio.Producto) error {
			return s.svc.BajaProducto(conCaja(t), j.ID)
		}, 1},
		{"reactivar", func(t *testing.T, s *tiendaPLU, j dominio.Producto) error {
			return s.svc.ReactivarProducto(conCaja(t), j.ID)
		}, 1},
		{"importar actualiza el precio/kg", func(t *testing.T, s *tiendaPLU, _ dominio.Producto) error {
			_, err := s.svc.ImportarStarPOS(conCaja(t), []byte(csvPrecio), dominio.OpcionesImportacion{ActualizarExistentes: &actualizar})
			return err
		}, 1},
		{"cambiar categoría", func(t *testing.T, s *tiendaPLU, j dominio.Producto) error {
			d := datosDe(j)
			d.CategoriaID = s.categoria("Almacén", "General")
			_, err := s.svc.ModificarProducto(conCaja(t), j.ID, d)
			return err
		}, 0},
		{"cambiar costo", func(t *testing.T, s *tiendaPLU, j dominio.Producto) error {
			_, err := s.svc.CambiarPrecios(conCaja(t), j.ID, dominio.PreciosACambiar{CostoCentavos: centavos(700_000)}, dominio.OrigenManual)
			return err
		}, 0},
		{"crear NORMAL", func(t *testing.T, s *tiendaPLU, _ dominio.Producto) error {
			_, err := s.svc.CrearProducto(conCaja(t), dominio.DatosProducto{Nombre: "Alfajor", CategoriaID: s.categoria("Almacén", "General"),
				Tipo: dominio.TipoNormal, PrecioVentaCentavos: centavos(150_000)})
			return err
		}, 0},
		{"cambiar precio de un NORMAL", func(t *testing.T, s *tiendaPLU, _ dominio.Producto) error {
			n := s.crear(dominio.DatosProducto{Nombre: "Galletitas", CategoriaID: s.categoria("Almacén", "General"),
				Tipo: dominio.TipoNormal, PrecioVentaCentavos: centavos(80_000)})
			_, err := s.svc.CambiarPrecios(conCaja(t), n.ID, dominio.PreciosACambiar{PrecioVentaCentavos: centavos(90_000)}, dominio.OrigenManual)
			return err
		}, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := nuevaTiendaPLU(t)
			jamon := s.crear(dominio.DatosProducto{Referencia: ptr("5001"), Nombre: "Jamón Cocido", CategoriaID: s.categoria("Fiambrería", "Fiambrería"),
				Tipo: dominio.TipoPesable, PLU: ptr(int64(101)), PrecioKgCentavos: centavos(1_200_000), CostoCentavos: 500_000})
			if c.nombre == "reactivar" {
				if err := s.svc.BajaProducto(conCaja(t), jamon.ID); err != nil {
					t.Fatal(err)
				}
			}
			s.activar()
			if err := c.hacer(t, s, jamon); err != nil {
				t.Fatalf("operación: %v", err)
			}
			if n := s.eventosPLU("PENDIENTE"); n != c.quiero {
				t.Errorf("eventos PENDIENTE = %d; quiero %d", n, c.quiero)
			}
		})
	}

	t.Run("transacción con error no publica", func(t *testing.T) {
		s := nuevaTiendaPLU(t)
		s.crear(dominio.DatosProducto{Nombre: "Jamón Cocido", CategoriaID: s.categoria("Fiambrería", "Fiambrería"),
			Tipo: dominio.TipoPesable, PLU: ptr(int64(101)), PrecioKgCentavos: centavos(1_200_000)})
		s.activar()
		_, err := s.svc.CrearProducto(conCaja(t), dominio.DatosProducto{Nombre: "Otro con el mismo PLU", CategoriaID: s.categoria("Fiambrería", "Fiambrería"),
			Tipo: dominio.TipoPesable, PLU: ptr(int64(101)), PrecioKgCentavos: centavos(1_000_000)})
		if err == nil {
			t.Fatal("el PLU repetido debía fallar")
		}
		if n := s.eventosPLU("PENDIENTE"); n != 0 {
			t.Errorf("eventos = %d; quiero 0", n)
		}
	})
}

// Compatibilidad: sin FijarBalanza el catálogo no publica nada.
func TestSinPublicador_NoPublica(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.sembrarCuatroPesables()
	if n := e.contar("SELECT count(*) FROM outbox"); n != 0 {
		t.Errorf("outbox = %d; quiero 0 sin FijarBalanza", n)
	}
}

// El manejador de outbox entrega al menos una vez: reentrega, falla con espera
// y agrupado de ráfagas.
func TestOutbox_ExportarPLU_AlMenosUnaVez(t *testing.T) {
	const soloJamon = "PLU;NOMBRE;PRECIO_KG;TIPO\r\n101;Jamón Cocido;12000,00;PESABLE\r\n"
	nuevaConJamon := func(t *testing.T) (*tiendaPLU, dominio.Producto) {
		s := nuevaTiendaPLU(t)
		j := s.crear(dominio.DatosProducto{Nombre: "Jamón Cocido", CategoriaID: s.categoria("Fiambrería", "Fiambrería"),
			Tipo: dominio.TipoPesable, PLU: ptr(int64(101)), PrecioKgCentavos: centavos(1_200_000)})
		s.activar()
		return s, j
	}

	t.Run("reentrega", func(t *testing.T) {
		s, _ := nuevaConJamon(t)
		m := s.svc.ManejadorPLU()
		ev := outbox.Evento{ID: 1, Tipo: servicio.EventoPLUBalanzaExportacionPedida, Payload: []byte(`{}`), Intento: 1}
		for i := range 2 {
			if _, err := m.Manejar(conCaja(t), ev); err != nil {
				t.Fatalf("entrega %d: %v", i+1, err)
			}
		}
		if string(s.destino.Contenido()) != soloJamon || s.destino.Escrituras() != 1 {
			t.Errorf("contenido = %q, escrituras = %d; quiero el archivo del Jamón y 1 escritura", s.destino.Contenido(), s.destino.Escrituras())
		}
	})

	t.Run("falla del destino y reintento con espera", func(t *testing.T) {
		s := nuevaTiendaPLU(t)
		s.activar()
		s.crear(dominio.DatosProducto{Nombre: "Jamón Cocido", CategoriaID: s.categoria("Fiambrería", "Fiambrería"),
			Tipo: dominio.TipoPesable, PLU: ptr(int64(101)), PrecioKgCentavos: centavos(1_200_000)})
		s.destino.FallarCon(errors.New("carpeta sin permiso"))
		if hubo, err := s.ob.ProcesarUno(conCaja(t)); err != nil || !hubo {
			t.Fatalf("1.º ProcesarUno = %v, %v", hubo, err)
		}
		if n := s.eventosPLU("PENDIENTE"); n != 1 {
			t.Fatalf("tras la falla, PENDIENTE = %d; quiero 1 (reintento)", n)
		}
		s.destino.FallarCon(nil)
		if hubo, _ := s.ob.ProcesarUno(conCaja(t)); hubo {
			t.Error("reintentó antes de cumplir la espera")
		}
		s.reloj.Avanzar(outbox.Espera(1))
		if hubo, err := s.ob.ProcesarUno(conCaja(t)); err != nil || !hubo {
			t.Fatalf("2.º ProcesarUno = %v, %v", hubo, err)
		}
		if n := s.eventosPLU("PROCESADO"); n != 1 || string(s.destino.Contenido()) != soloJamon {
			t.Errorf("PROCESADO = %d, contenido = %q; quiero 1 y el archivo del Jamón", n, s.destino.Contenido())
		}
	})

	t.Run("ráfaga de cambios con uno pendiente", func(t *testing.T) {
		s, j := nuevaConJamon(t) // el alta fue antes de activar: no hay eventos todavía
		for i := range 5 {
			if _, err := s.svc.CambiarPrecios(conCaja(t), j.ID, dominio.PreciosACambiar{PrecioKgCentavos: centavos(int64(1_300_000 + i*10_000))}, dominio.OrigenManual); err != nil {
				t.Fatal(err)
			}
		}
		if n := s.eventosPLU("PENDIENTE"); n != 1 {
			t.Errorf("PENDIENTE = %d; quiero 1", n)
		}
	})
}

// destinoGancho corre un gancho la primera vez que se escribe (el evento está
// EN_PROCESO) y después delega en el falso.
type destinoGancho struct {
	*falso.DestinoPLU
	antes func()
}

func (d *destinoGancho) Escribir(ctx context.Context, ruta string, contenido []byte) (bool, error) {
	if f := d.antes; f != nil {
		d.antes = nil
		f()
	}
	return d.DestinoPLU.Escribir(ctx, ruta, contenido)
}

// Un cambio que llega mientras el evento está EN_PROCESO publica otro y el
// archivo final queda con el último precio.
func TestOutbox_CambioDuranteProceso_Publica(t *testing.T) {
	s := nuevaTiendaPLU(t)
	j := s.crear(dominio.DatosProducto{Nombre: "Jamón Cocido", CategoriaID: s.categoria("Fiambrería", "Fiambrería"),
		Tipo: dominio.TipoPesable, PLU: ptr(int64(101)), PrecioKgCentavos: centavos(1_200_000)})
	g := &destinoGancho{DestinoPLU: s.destino}
	g.antes = func() {
		if _, err := s.svc.CambiarPrecios(conCaja(t), j.ID, dominio.PreciosACambiar{PrecioKgCentavos: centavos(1_500_000)}, dominio.OrigenManual); err != nil {
			t.Errorf("cambio durante el proceso: %v", err)
		}
	}
	s.svc.FijarBalanza(g, s.ob, cfgPLU(s.ruta))
	if _, err := s.svc.CambiarPrecios(conCaja(t), j.ID, dominio.PreciosACambiar{PrecioKgCentavos: centavos(1_250_000)}, dominio.OrigenManual); err != nil {
		t.Fatal(err)
	}
	if hubo, err := s.ob.ProcesarUno(conCaja(t)); err != nil || !hubo {
		t.Fatalf("1.º ProcesarUno = %v, %v", hubo, err)
	}
	if n := s.eventosPLU("PENDIENTE"); n != 1 {
		t.Fatalf("PENDIENTE tras el cambio en proceso = %d; quiero 1", n)
	}
	if hubo, err := s.ob.ProcesarUno(conCaja(t)); err != nil || !hubo {
		t.Fatalf("2.º ProcesarUno = %v, %v", hubo, err)
	}
	if !strings.Contains(string(s.destino.Contenido()), "101;Jamón Cocido;15000,00;PESABLE") || s.eventosPLU("PROCESADO") != 2 {
		t.Errorf("contenido = %q, PROCESADO = %d; quiero $15.000 y 2 eventos", s.destino.Contenido(), s.eventosPLU("PROCESADO"))
	}
}

// espiaDespertar envuelve el outbox real y, en cada Despertar, anota cuántos
// eventos PLU pendientes ya se ven desde otra conexión (o sea, ya hay commit).
type espiaDespertar struct {
	*outbox.Outbox
	t        *testing.T
	e        *entorno
	llamadas int
	visibles []int
}

func (p *espiaDespertar) Despertar() {
	p.llamadas++
	p.visibles = append(p.visibles, p.e.eventosPLU("PENDIENTE"))
	p.Outbox.Despertar()
}

// 10.4 (T-PC4-01, revisión I4): el catálogo avisa al worker (Despertar) solo
// después del commit del cambio: al llamarlo el evento ya es visible.
func TestCambioPesable_DespiertaTrasCommit_I4(t *testing.T) {
	s := nuevaTiendaPLU(t)
	j := s.crear(dominio.DatosProducto{Nombre: "Jamón Cocido", CategoriaID: s.categoria("Fiambrería", "Fiambrería"),
		Tipo: dominio.TipoPesable, PLU: ptr(int64(101)), PrecioKgCentavos: centavos(1_200_000)})
	espia := &espiaDespertar{Outbox: s.ob, t: t, e: s.entorno}
	s.svc.FijarBalanza(s.destino, espia, cfgPLU(s.ruta))
	if _, err := s.svc.CambiarPrecios(conCaja(t), j.ID, dominio.PreciosACambiar{PrecioKgCentavos: centavos(1_300_000)}, dominio.OrigenManual); err != nil {
		t.Fatal(err)
	}
	if espia.llamadas < 1 {
		t.Fatal("Despertar no se llamó tras cambiar el precio")
	}
	for _, v := range espia.visibles {
		if v != 1 {
			t.Errorf("al despertar había %d eventos PENDIENTE visibles; quiero 1 (después del commit)", v)
		}
	}
}

// 10.4 RF-03: el estado sale del archivo que está en el disco; sin archivo (o si no es la lista) no hay fecha.
func TestEstadoPLU_SaleDelArchivo_10_4(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.sembrarCuatroPesables()
	ruta := filepath.Join(t.TempDir(), "balanza", "plu.csv")
	e.svc.FijarBalanza(balanza.NuevoArchivo(), nil, cfgPLU(ruta))

	estado := func() servicio.EstadoPLU {
		t.Helper()
		r, err := e.svc.EstadoPLU(conCaja(t))
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := estado(); r.Actualizada != nil || r.Productos != 0 || r.Archivo != "plu.csv" || r.Formato != "generico-1" {
		t.Fatalf("sin exportar = %+v", r)
	}
	if _, err := e.svc.ExportarPLU(conCaja(t)); err != nil {
		t.Fatal(err)
	}
	// 11:02 UTC = 08:02 en Argentina.
	if err := os.Chtimes(ruta, time.Time{}, time.Date(2026, 12, 20, 11, 2, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	r := estado()
	if r.Productos != 4 || r.Actualizada == nil || r.Actualizada.Format(time.RFC3339) != "2026-12-20T08:02:00-03:00" {
		t.Fatalf("exportada = %+v", r)
	}
	if err := os.WriteFile(ruta, []byte("otra cosa\n1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := estado(); r.Actualizada != nil || r.Productos != 0 {
		t.Fatalf("archivo ajeno = %+v", r)
	}
}
