// RF-62 y HU-05 @PC-1 "Categorización asistida":
//
//	Dado que todos los artículos llegan en la categoría "General"
//	Cuando solicito "Sugerir categorías"
//	Entonces la IA propone rubro, categoría y marca por artículo y nada se
//	guarda sin mi confirmación
//
// Sugerir (plan T-PC1-07, "Reglas de diseño"): flag → clave → lote (vacío:
// no llama) → rubros → LLM con timeout → validar. No escribe nada ni guarda
// estado. RNF-06: el LLM se llama solo a pedido, con plazo. RNF-04: la
// clave nunca en el registro. SQLite en t.TempDir(), LLM falso y el lector
// real del catálogo. T-PC1-07 (b).
package servicio_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catservicio "pos/backend/internal/catalogo/servicio"
	lectorcat "pos/backend/internal/compras_ia/adaptadores/catalogo"
	"pos/backend/internal/compras_ia/adaptadores/sqlite"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

const fechaDatos = "2026-12-01T12:00:00.000Z"

// nuevoEntornoCat arma el entorno de la parte (a) con el lector del
// catálogo; ajustar cambia las dependencias antes de armar el servicio.
func nuevoEntornoCat(t *testing.T, ajustar func(*servicio.Deps)) *entorno {
	t.Helper()
	e := nuevoEntorno(t)
	catSvc := catservicio.Nuevo(e.base, catsqlite.NuevoRepositorio(e.base), e.reloj,
		auditoria.NuevoServicio(e.reloj, e.base, catservicio.Acciones()...))
	d := servicio.Deps{
		Base:         e.base,
		Reloj:        e.reloj,
		Auditoria:    auditoria.NuevoServicio(e.reloj, e.base, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...),
		Almacen:      sqlite.NuevoAlmacenClave(e.cifrador),
		Catalogo:     lectorcat.NuevoLector(catSvc),
		LLM:          e.llm,
		Autorizador:  e.aut,
		Config:       servicio.ConfigPorDefecto(),
		IAHabilitada: true,
		DuenoID:      e.dueno,
		Logger:       slog.New(slog.NewTextHandler(e.log, &slog.HandlerOptions{Level: slog.LevelDebug})),
	}
	if ajustar != nil {
		ajustar(&d)
	}
	e.svc = servicio.Nuevo(d)
	return e
}

func (e *entorno) cargarClave() {
	e.t.Helper()
	if err := e.svc.GuardarClave(conCaja(e.t), pinBueno, centinela, servicio.OrigenAPI); err != nil {
		e.t.Fatalf("GuardarClave = %v", err)
	}
}

func (e *entorno) exec(q string, args ...any) int64 {
	e.t.Helper()
	res, err := e.base.Escritor().ExecContext(e.t.Context(), q, args...)
	if err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	id, _ := res.LastInsertId()
	return id
}

func (e *entorno) idDe(q string, args ...any) int64 {
	e.t.Helper()
	var id int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), q, args...).Scan(&id); err != nil {
		e.t.Fatalf("%s %v: %v", q, args, err)
	}
	return id
}

func (e *entorno) rubroID(nombre string) int64 {
	return e.idDe("SELECT id FROM rubro WHERE nombre = ? AND deleted_at IS NULL", nombre)
}

func (e *entorno) categoriaID(rubro, nombre string) int64 {
	return e.idDe(`SELECT c.id FROM categoria c JOIN rubro r ON r.id = c.rubro_id
		WHERE r.nombre = ? AND c.nombre = ? AND c.deleted_at IS NULL`, rubro, nombre)
}

// producto inserta un NORMAL activo a $1.000 (marca "" = NULL).
func (e *entorno) producto(nombre, marca string, categoriaID int64) int64 {
	var m any
	if marca != "" {
		m = marca
	}
	return e.exec(`INSERT INTO producto (nombre, marca, categoria_id, tipo, precio_venta_centavos,
		precio_actualizado_en, activo, created_at, updated_at)
		VALUES (?, ?, ?, 'NORMAL', 100000, ?, 1, ?, ?)`, nombre, m, categoriaID, fechaDatos, fechaDatos, fechaDatos)
}

// foto vuelca todas las filas de las tablas del catálogo, de registro y de
// configuración: dos fotos iguales = nada se escribió.
func (e *entorno) foto() string {
	e.t.Helper()
	var b strings.Builder
	for _, tabla := range []string{"rubro", "categoria", "producto", "codigo_barra", "historial_precio",
		"log_auditoria", "outbox", "secreto", "usuario", "importacion_mapeo"} {
		filas, err := e.base.Lector().QueryContext(e.t.Context(), "SELECT * FROM "+tabla+" ORDER BY rowid")
		if err != nil {
			e.t.Fatalf("foto de %s: %v", tabla, err)
		}
		cols, _ := filas.Columns()
		fmt.Fprintf(&b, "[%s %v]\n", tabla, cols)
		for filas.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := filas.Scan(ptrs...); err != nil {
				e.t.Fatal(err)
			}
			fmt.Fprintf(&b, "%v\n", vals)
		}
		if err := filas.Err(); err != nil {
			e.t.Fatal(err)
		}
		_ = filas.Close()
	}
	return b.String()
}

// mismaFoto exige que la base no haya cambiado.
func (e *entorno) mismaFoto(antes string) {
	e.t.Helper()
	if despues := e.foto(); despues != antes {
		e.t.Errorf("la base cambió (HU-05: nada se guarda sin confirmar)\nantes:\n%s\ndespués:\n%s", antes, despues)
	}
}

// RF-62 HU-05 RNF-06: sugerir manda el lote de "General" al LLM con la
// clave, devuelve sugerencias validadas y no escribe nada.
func TestSugerir_NoEscribe_HU05(t *testing.T) {
	e := nuevoEntornoCat(t, nil)
	e.cargarClave()
	general := e.categoriaID("Almacén", "General")
	catAlmacen := e.categoriaID("Almacén", "Almacén")
	almacen := e.rubroID("Almacén")
	yerba := e.producto("Yerba Playadito 1kg", "", general)
	leche := e.producto("Leche entera 1L", "La Serenísima", general)
	e.producto("Arroz Gallo 1kg", "Gallo", catAlmacen) // no está en General
	e.exec(`INSERT INTO producto (nombre, categoria_id, tipo, codigo_generico, margen_estimado_pb,
		precio_actualizado_en, activo, created_at, updated_at)
		VALUES ('Genérico 07', ?, 'PRECIO_LIBRE', '07', 3000, ?, 1, ?, ?)`, general, fechaDatos, fechaDatos, fechaDatos)
	antes := e.foto()

	// Sin Responder: el falso propone Almacén / "Almacén" (primera ≠ General), sin marca, 50 %.
	res, err := e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{})
	if err != nil {
		t.Fatalf("SugerirCategorias = %v", err)
	}
	ls := e.llm.Llamadas()
	if len(ls) != 1 {
		t.Fatalf("el LLM se llamó %d veces; quiero 1", len(ls))
	}
	if ls[0].Clave != centinela {
		t.Error("el LLM no recibió la clave guardada")
	}
	quieroProd := []dominio.ProductoACategorizar{
		{ID: yerba, Nombre: "Yerba Playadito 1kg", Marca: "", Categoria: "General"},
		{ID: leche, Nombre: "Leche entera 1L", Marca: "La Serenísima", Categoria: "General"},
	}
	if fmt.Sprint(ls[0].Pedido.Productos) != fmt.Sprint(quieroProd) {
		t.Errorf("productos enviados = %+v; quiero %+v (solo General, sin genéricos)", ls[0].Pedido.Productos, quieroProd)
	}
	var nombres []string
	for _, r := range ls[0].Pedido.Rubros {
		nombres = append(nombres, fmt.Sprintf("%d:%s%v", r.ID, r.Nombre, r.Categorias))
	}
	if len(ls[0].Pedido.Rubros) != 4 || ls[0].Pedido.Rubros[0].ID != almacen ||
		fmt.Sprint(ls[0].Pedido.Rubros[0].Categorias) != "[General Almacén]" {
		t.Errorf("rubros enviados = %v; quiero los 4 activos, Almacén primero con [General Almacén]", nombres)
	}

	if len(res.Sugerencias) != 2 || len(res.SinSugerencia) != 0 || res.SiguienteDesdeID != nil {
		t.Fatalf("resultado = %+v; quiero 2 sugerencias, ninguna sin sugerencia y sin siguiente", res)
	}
	for i, id := range []int64{yerba, leche} {
		s := res.Sugerencias[i]
		if s.Producto.ID != id || s.Producto.CategoriaID != general || s.RubroID != almacen || s.Rubro != "Almacén" ||
			s.CategoriaID != catAlmacen || s.Categoria != "Almacén" || s.Marca != "" || s.ConfianzaPB != 5000 ||
			!s.AplicarCategoria || s.AplicarMarca {
			t.Errorf("sugerencia %d = %+v", i, s)
		}
	}
	if res.Sugerencias[1].Producto.Marca != "La Serenísima" {
		t.Errorf("marca actual de la leche = %q", res.Sugerencias[1].Producto.Marca)
	}
	e.mismaFoto(antes)

	t.Run("categoría nueva no se crea al sugerir", func(t *testing.T) {
		e.llm.Responder = func(_ context.Context, _ registro.Secreto, p dominio.PedidoCategorizacion) ([]dominio.SugerenciaCruda, error) {
			var out []dominio.SugerenciaCruda
			for _, prod := range p.Productos {
				out = append(out, dominio.SugerenciaCruda{ProductoID: prod.ID, RubroID: almacen, Categoria: "Yerbas", Marca: "Playadito", ConfianzaPct: 90})
			}
			return out, nil
		}
		res, err := e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{})
		if err != nil {
			t.Fatalf("SugerirCategorias = %v", err)
		}
		if len(res.Sugerencias) != 2 || res.Sugerencias[0].CategoriaID != 0 || res.Sugerencias[0].Categoria != "Yerbas" ||
			!res.Sugerencias[0].AplicarMarca || res.Sugerencias[1].AplicarMarca {
			t.Errorf("resultado = %+v; quiero «Yerbas» nueva, marca tildada solo en la yerba", res)
		}
		e.mismaFoto(antes)
	})
	e.sinFuga()
}

// RF-62: el lote toma el tamaño de la configuración (o el pedido), el
// filtro de categoría y pagina con siguiente_desde_id.
func TestSugerir_Paginacion(t *testing.T) {
	e := nuevoEntornoCat(t, func(d *servicio.Deps) { d.Config.Lote = 2 })
	e.cargarClave()
	general := e.categoriaID("Almacén", "General")
	catAlmacen := e.categoriaID("Almacén", "Almacén")
	a := e.producto("Yerba Playadito 1kg", "", general)
	b := e.producto("Leche entera 1L", "", general)
	c := e.producto("Galletitas Criollitas", "", general)
	arroz := e.producto("Arroz Gallo 1kg", "Gallo", catAlmacen)

	res, err := e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Sugerencias) != 2 || res.Sugerencias[0].Producto.ID != a || res.Sugerencias[1].Producto.ID != b {
		t.Fatalf("primer lote = %+v; quiero %d y %d (lote de la configuración = 2)", res.Sugerencias, a, b)
	}
	if res.SiguienteDesdeID == nil || *res.SiguienteDesdeID < b {
		t.Fatalf("siguiente = %v; quiero ≥ %d", res.SiguienteDesdeID, b)
	}
	res, err = e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{DesdeID: *res.SiguienteDesdeID})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Sugerencias) != 1 || res.Sugerencias[0].Producto.ID != c {
		t.Errorf("segundo lote = %+v; quiero solo %d", res.Sugerencias, c)
	}

	res, err = e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{Limite: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Sugerencias) != 1 || res.Sugerencias[0].Producto.ID != a || res.SiguienteDesdeID == nil {
		t.Errorf("con límite 1 = %+v; quiero solo %d y siguiente", res, a)
	}

	// Otra categoría: no es General, así que la categoría viene destildada.
	// (Límite 2: en Almacén/Almacén están antes los genéricos 05 y 06 del
	// inicio, que no se mandan; un lote puede venir vacío con siguiente.)
	res, err = e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{CategoriaID: &catAlmacen, Limite: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Sugerencias) != 0 || res.SiguienteDesdeID == nil {
		t.Errorf("primer lote de Almacén = %+v; quiero vacío (solo genéricos) y con siguiente", res)
	}
	res, err = e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{CategoriaID: &catAlmacen, Limite: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Sugerencias) != 1 || res.Sugerencias[0].Producto.ID != arroz || res.Sugerencias[0].AplicarCategoria {
		t.Errorf("categoría Almacén = %+v; quiero solo el arroz, destildado", res.Sugerencias)
	}
	for _, l := range e.llm.Llamadas() {
		if len(l.Pedido.Productos) > 2 {
			t.Errorf("un lote de %d productos; el máximo es 2", len(l.Pedido.Productos))
		}
	}
}

// RNF-10 10.5: con ia_module_enabled apagado no se llama al LLM.
func TestSugerir_FlagApagado(t *testing.T) {
	e := nuevoEntornoCat(t, func(d *servicio.Deps) { d.IAHabilitada = false })
	e.cargarClave()
	e.producto("Yerba Playadito 1kg", "", e.categoriaID("Almacén", "General"))
	antes := e.foto()
	_, err := e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{})
	if !errors.Is(err, dominio.ErrIADesactivada) {
		t.Fatalf("SugerirCategorias = %v; quiero ErrIADesactivada", err)
	}
	if n := len(e.llm.Llamadas()); n != 0 {
		t.Errorf("el LLM se llamó %d veces con la IA desactivada", n)
	}
	e.mismaFoto(antes)
}

// RNF-04: sin clave no se llama al LLM.
func TestSugerir_SinClave(t *testing.T) {
	e := nuevoEntornoCat(t, nil)
	e.producto("Yerba Playadito 1kg", "", e.categoriaID("Almacén", "General"))
	antes := e.foto()
	_, err := e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{})
	if !errors.Is(err, dominio.ErrSinClave) {
		t.Fatalf("SugerirCategorias = %v; quiero ErrSinClave", err)
	}
	if n := len(e.llm.Llamadas()); n != 0 {
		t.Errorf("el LLM se llamó %d veces sin clave", n)
	}
	e.mismaFoto(antes)
}

// RNF-04 ("Ajustes": clave dañada): no se llama al LLM, se avisa en el
// registro (Warn) sin la clave.
func TestSugerir_ClaveDanada(t *testing.T) {
	e := nuevoEntornoCat(t, nil)
	e.cargarClave()
	e.producto("Yerba Playadito 1kg", "", e.categoriaID("Almacén", "General"))
	v, err := e.cifrador.Cifrar([]byte(centinela), "otro.proposito")
	if err != nil {
		t.Fatal(err)
	}
	e.exec("UPDATE secreto SET valor_cifrado = ? WHERE proposito = ?", v, proposito)
	antes := e.foto()
	e.log.Reset()

	_, err = e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{})
	if !errors.Is(err, cifrado.ErrSecretoDanado) {
		t.Fatalf("SugerirCategorias = %v; quiero ErrSecretoDanado", err)
	}
	if n := len(e.llm.Llamadas()); n != 0 {
		t.Errorf("el LLM se llamó %d veces con la clave dañada", n)
	}
	if !strings.Contains(e.log.String(), "level=WARN") {
		t.Errorf("no quedó un aviso (Warn) en el registro:\n%s", e.log.String())
	}
	e.mismaFoto(antes)
	e.sinFuga()
}

// RNF-06: sin productos para categorizar no se gasta una llamada.
func TestSugerir_LoteVacio_NoLlama(t *testing.T) {
	e := nuevoEntornoCat(t, nil)
	e.cargarClave()
	// Solo el arroz, fuera de General; en General solo hay genéricos del inicio o nada.
	e.producto("Arroz Gallo 1kg", "Gallo", e.categoriaID("Almacén", "Almacén"))
	antes := e.foto()
	res, err := e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{})
	if err != nil {
		t.Fatalf("SugerirCategorias = %v", err)
	}
	if len(res.Sugerencias) != 0 || len(res.SinSugerencia) != 0 || res.SiguienteDesdeID != nil {
		t.Errorf("resultado = %+v; quiero vacío", res)
	}
	if n := len(e.llm.Llamadas()); n != 0 {
		t.Errorf("el LLM se llamó %d veces con el lote vacío", n)
	}
	e.mismaFoto(antes)
}

// RNF-06: el LLM recibe un contexto con el plazo de timeout_segundos, y una
// cancelación termina en "no disponible" sin escribir. Sin time.Sleep: el
// falso mira el plazo y espera la cancelación.
func TestSugerir_Timeout(t *testing.T) {
	e := nuevoEntornoCat(t, func(d *servicio.Deps) { d.Config.TimeoutSegundos = 5 })
	e.cargarClave()
	e.producto("Yerba Playadito 1kg", "", e.categoriaID("Almacén", "General"))
	antes := e.foto()

	t.Run("plazo", func(t *testing.T) {
		var plazo time.Time
		var tiene bool
		e.llm.Responder = func(ctx context.Context, _ registro.Secreto, _ dominio.PedidoCategorizacion) ([]dominio.SugerenciaCruda, error) {
			plazo, tiene = ctx.Deadline()
			return nil, nil
		}
		desde := time.Now()
		res, err := e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{})
		if err != nil {
			t.Fatal(err)
		}
		if !tiene {
			t.Fatal("el contexto del LLM no tiene plazo")
		}
		if d := plazo.Sub(desde); d < 4*time.Second || d > 5*time.Second+500*time.Millisecond {
			t.Errorf("plazo = %v desde el pedido; quiero ~5 s (timeout_segundos)", d)
		}
		if len(res.SinSugerencia) != 1 || res.SinSugerencia[0].Motivo != dominio.MotivoSinRespuesta {
			t.Errorf("sin filas = %+v; quiero sin_respuesta", res.SinSugerencia)
		}
	})

	t.Run("cancelado", func(t *testing.T) {
		ctx, cancelar := context.WithCancel(t.Context())
		defer cancelar()
		e.llm.Responder = func(ctx context.Context, _ registro.Secreto, _ dominio.PedidoCategorizacion) ([]dominio.SugerenciaCruda, error) {
			cancelar()
			<-ctx.Done()
			return nil, dominio.ErrLLMNoDisponible // como el adaptador real con un plazo vencido
		}
		_, err := e.svc.SugerirCategorias(ctx, servicio.PedidoSugerencia{})
		if !errors.Is(err, dominio.ErrLLMNoDisponible) {
			t.Fatalf("SugerirCategorias = %v; quiero ErrLLMNoDisponible", err)
		}
	})
	e.mismaFoto(antes)
}

// RF-62 RNF-04: los errores del LLM llegan tal cual (errors.Is), sin la
// clave, y no se escribe nada.
func TestSugerir_ErroresLLM(t *testing.T) {
	for _, errLLM := range []error{dominio.ErrLLMClaveRechazada, dominio.ErrLLMNoDisponible, dominio.ErrLLMRespuestaInvalida} {
		t.Run(errLLM.Error(), func(t *testing.T) {
			e := nuevoEntornoCat(t, nil)
			e.cargarClave()
			e.producto("Yerba Playadito 1kg", "", e.categoriaID("Almacén", "General"))
			e.llm.Responder = func(context.Context, registro.Secreto, dominio.PedidoCategorizacion) ([]dominio.SugerenciaCruda, error) {
				return []dominio.SugerenciaCruda{{ProductoID: 1, RubroID: 1, Categoria: "x"}}, errLLM
			}
			antes := e.foto()
			res, err := e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{})
			if !errors.Is(err, errLLM) {
				t.Fatalf("SugerirCategorias = %v; quiero %v", err, errLLM)
			}
			if len(res.Sugerencias) != 0 {
				t.Errorf("con error devolvió sugerencias: %+v", res.Sugerencias)
			}
			if strings.Contains(err.Error(), string(centinela)) {
				t.Error("el error lleva la clave")
			}
			if n := len(e.llm.Llamadas()); n != 1 {
				t.Errorf("el LLM se llamó %d veces; quiero 1 (sin reintentos)", n)
			}
			e.mismaFoto(antes)
			e.sinFuga()
		})
	}
}

// RF-62 RNF-06: límite de 1 a 100 (0 = el lote de la configuración), desde y
// categoría no negativos; fuera de rango no se llama al LLM.
func TestSugerir_PedidoInvalido(t *testing.T) {
	e := nuevoEntornoCat(t, nil)
	e.cargarClave()
	e.producto("Yerba Playadito 1kg", "", e.categoriaID("Almacén", "General"))
	cero := int64(0)
	for nombre, p := range map[string]servicio.PedidoSugerencia{
		"límite negativo": {Limite: -1},
		"límite 101":      {Limite: servicio.MaxLimite + 1},
		"desde negativo":  {DesdeID: -1},
		"categoría 0":     {CategoriaID: &cero},
	} {
		t.Run(nombre, func(t *testing.T) {
			if _, err := e.svc.SugerirCategorias(conCaja(t), p); !errors.Is(err, dominio.ErrPedidoInvalido) {
				t.Errorf("SugerirCategorias = %v; quiero ErrPedidoInvalido", err)
			}
		})
	}
	if n := len(e.llm.Llamadas()); n != 0 {
		t.Errorf("el LLM se llamó %d veces", n)
	}
	if _, err := e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{Limite: servicio.MaxLimite}); err != nil {
		t.Errorf("límite %d = %v; quiero sin error", servicio.MaxLimite, err)
	}
}

// B17: un segundo pedido de sugerencias mientras hay uno en curso no vuelve a llamar (ni pagar) a la IA.
func TestSugerir_UnoALaVez(t *testing.T) {
	e := nuevoEntornoCat(t, nil)
	e.cargarClave()
	e.producto("Yerba Playadito 1kg", "", e.categoriaID("Almacén", "General"))
	var segundo error
	e.llm.Responder = func(context.Context, registro.Secreto, dominio.PedidoCategorizacion) ([]dominio.SugerenciaCruda, error) {
		if len(e.llm.Llamadas()) == 1 {
			_, segundo = e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{})
		}
		return nil, nil
	}
	if _, err := e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{}); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(segundo, dominio.ErrSugiriendo) || len(e.llm.Llamadas()) != 1 {
		t.Errorf("segundo pedido = %v, llamadas %d; quiero ErrSugiriendo y 1", segundo, len(e.llm.Llamadas()))
	}
	// Terminado el primero, se puede pedir de nuevo.
	if _, err := e.svc.SugerirCategorias(conCaja(t), servicio.PedidoSugerencia{}); err != nil {
		t.Errorf("después = %v", err)
	}
}
