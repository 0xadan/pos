// RF-83, RN-24, CP-54, CP-56, HU-23 @PC-6 (T-PC6-09, tanda 2): POST /api/asistente/mensajes
// con foto adjunta (multipart) y GET /api/compras/boleta/lecturas/{id}. Mux real, SQLite temporal,
// modelo y lector de boletas falsos, catálogo real. El 403 del Cajero lo da shared/permisos en el
// servidor real: está en cmd/server/asistente_test.go (TestAPI_Asistente_ConFotoCajero403).
//
// Contrato asumido (plan 02-plan.md): multipart con texto, conversacion_id?, proveedor_id y foto;
// la respuesta suma adjunto {id, proveedor_id, bytes} | null y borradores [] (siempre arreglo).
package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strconv"
	"strings"
	"testing"
	"time"

	catdominio "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/compras_ia/adaptadores/boletas"
	lectorcat "pos/backend/internal/compras_ia/adaptadores/catalogo"
	"pos/backend/internal/compras_ia/adaptadores/falso"
	"pos/backend/internal/compras_ia/adaptadores/herramientas"
	iahttp "pos/backend/internal/compras_ia/adaptadores/http"
	"pos/backend/internal/compras_ia/adaptadores/sqlite"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

var jpegChico = append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{0x01}, 64)...)

type verificador struct{ ok bool }

func (v *verificador) Exento(context.Context) bool { return v.ok }

type apiBorr struct {
	*apiCat
	conv   *falso.Conversador
	ver    *verificador
	reloj  *reloj.Falso
	svc    *servicio.Servicio
	prov   int64
	yerba  int64
	nombre string
}

func nuevaAPIBorradores(t *testing.T) *apiBorr {
	t.Helper()
	c := nuevaAPICat(t, true)
	r := reloj.NuevoFalso(inicio)
	aud := auditoria.NuevoServicio(r, c.base, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...)
	duenoID := c.idDe("SELECT id FROM usuario WHERE rol = 'DUENO'")
	// Confirmar una compra exige un Dueño con PIN configurado (como en nuevoEntornoBoleta del servicio).
	if _, err := c.base.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", duenoID); err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(c.log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	svc := servicio.Nuevo(servicio.Deps{
		Base: c.base, Reloj: r, Auditoria: aud, Almacen: sqlite.NuevoAlmacenClave(c.cifrador),
		Catalogo: lectorcat.NuevoLector(c.cat), Boletas: lectorcat.NuevoBoleta(c.cat),
		ArchivoBoletas: boletas.ParaServicio(boletas.Nuevo(t.TempDir())), Lecturas: sqlite.NuevoLecturas(c.base),
		LLM: c.llm, Autorizador: c.aut, Config: servicio.ConfigPorDefecto(), IAHabilitada: true,
		DuenoID: duenoID, Logger: logger, UsosFondo: sqlite.NuevoUsosFondo(c.base),
	})
	a := &apiBorr{apiCat: c, conv: falso.NuevoConversador(), ver: &verificador{ok: true}, reloj: r, svc: svc}
	hs := herramientas.Todas(herramientas.Dependencias{Reloj: r, Etiquetas: c.cat, Reposiciones: c.cat, Boletas: svc})
	catalogo, err := dominio.NuevoCatalogoAsistente(hs...)
	if err != nil {
		t.Fatal(err)
	}
	asis := servicio.NuevoAsistente(servicio.DepsAsistente{
		Base: c.base, Reloj: r, Repo: sqlite.NuevoRepoAsistente(), Almacen: sqlite.NuevoAlmacenClave(c.cifrador),
		Conversador: a.conv, Catalogo: catalogo, Verificador: a.ver, AsistenteHabilitado: true, IAHabilitada: true,
		Config: servicio.ConfigPorDefecto(), DuenoID: duenoID, Plazo: dominio.Plazo, Boletas: svc, Logger: logger,
	})
	mux := http.NewServeMux()
	iahttp.Rutas(svc, logger)(mux)
	iahttp.RutasAsistente(asis, logger)(mux)
	a.mux = conCaja(mux)
	a.cargarClave()
	p, err := c.cat.CrearProveedor(contextoCaja(t), catdominio.DatosProveedor{Nombre: "Distribuidora Sur"})
	if err != nil {
		t.Fatal(err)
	}
	a.prov = p.ID
	a.nombre = "Yerba Playadito 1 kg"
	a.yerba = c.producto(a.nombre, "", c.categoriaID("Almacén", "General"))
	return a
}

func contextoCaja(t *testing.T) context.Context {
	return sesion.ConDispositivo(t.Context(), cajaPC)
}

// foto arma el multipart del contrato; los campos vacíos no se mandan.
func (a *apiBorr) multipart(campos map[string]string, foto []byte) (int, []byte) {
	a.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range campos {
		if v != "" {
			if err := mw.WriteField(k, v); err != nil {
				a.t.Fatal(err)
			}
		}
	}
	if foto != nil {
		h := textproto.MIMEHeader{}
		h.Set("Content-Disposition", `form-data; name="foto"; filename="boleta.jpg"`)
		h.Set("Content-Type", "image/jpeg")
		fw, err := mw.CreatePart(h)
		if err != nil {
			a.t.Fatal(err)
		}
		_, _ = fw.Write(foto)
	}
	_ = mw.Close()
	r := httptest.NewRequestWithContext(a.t.Context(), "POST", "/api/asistente/mensajes", &buf)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	a.mux.ServeHTTP(w, r)
	return w.Code, w.Body.Bytes()
}

func (a *apiBorr) campos(texto string) map[string]string {
	return map[string]string{"texto": texto, "proveedor_id": strconv.FormatInt(a.prov, 10)}
}

func (a *apiBorr) cuenta(tabla string) int64 { return a.idDe("SELECT count(*) FROM " + tabla) }

// CP-56, RF-83: los errores del contrato, cada uno sin registrar nada ni llamar a la IA.
func TestHTTP_MensajesConFoto(t *testing.T) {
	t.Run("Dueño sin verificar 403", func(t *testing.T) {
		a := nuevaAPIBorradores(t)
		a.ver.ok = false
		s, b := a.multipart(a.campos("Cargá esta boleta"), jpegChico)
		if cod, _ := codigoError(t, b); s != http.StatusForbidden || cod != "dueno_sin_verificar" {
			t.Errorf("= %d %s; quiero 403 dueno_sin_verificar", s, b)
		}
		if a.conv.Cuenta() != 0 || a.cuenta("asistente_mensaje") != 0 || a.cuenta("asistente_adjunto") != 0 {
			t.Error("sin verificar no se llama a la IA ni se registra nada")
		}
	})
	casos := []struct {
		nombre, codigo, mensaje string
		estado                  int
		campos                  func(a *apiBorr) map[string]string
		foto                    []byte
		antes                   func(a *apiBorr)
	}{
		{"imagen que no es JPG ni PNG", "boleta_invalida", "Esa imagen no se puede leer. Subí una foto JPG o PNG.", 400,
			func(a *apiBorr) map[string]string { return a.campos("Cargá") }, []byte("esto no es una imagen"), nil},
		{"foto de más de 10 MiB", "boleta_muy_grande", "La foto es muy pesada (hasta 10 MB).", 413,
			func(a *apiBorr) map[string]string { return a.campos("Cargá") },
			append(append([]byte(nil), jpegChico...), bytes.Repeat([]byte{7}, 10<<20)...), nil},
		{"sin proveedor", "datos_invalidos", "Elegí el proveedor.", 400,
			func(a *apiBorr) map[string]string { return map[string]string{"texto": "Cargá"} }, jpegChico, nil},
		{"proveedor dado de baja", "padre_inactivo", "El proveedor está dado de baja.", 409,
			func(a *apiBorr) map[string]string { return a.campos("Cargá") }, jpegChico,
			func(a *apiBorr) {
				if _, err := a.base.Escritor().ExecContext(a.t.Context(),
					"UPDATE proveedor SET activo = 0, deleted_at = ? WHERE id = ?", fechaDatos, a.prov); err != nil {
					a.t.Fatal(err)
				}
			}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			a := nuevaAPIBorradores(t)
			if c.antes != nil {
				c.antes(a)
			}
			s, b := a.multipart(c.campos(a), c.foto)
			cod, msj := codigoError(t, b)
			if s != c.estado || cod != c.codigo || msj != c.mensaje {
				t.Errorf("= %d %s %q; quiero %d %s %q", s, cod, msj, c.estado, c.codigo, c.mensaje)
			}
			if a.conv.Cuenta() != 0 || a.cuenta("asistente_mensaje") != 0 || a.cuenta("asistente_adjunto") != 0 || a.cuenta("lectura_boleta") != 0 {
				t.Error("un pedido inválido no se registra ni llama a la IA")
			}
		})
	}

	t.Run("200 con adjunto y borradores", func(t *testing.T) {
		a := nuevaAPIBorradores(t)
		a.conv.Guion = []dominio.RespuestaTurno{
			{Llamadas: []dominio.LlamadaHerramienta{{ID: "c1", Nombre: dominio.FuncEncolarEtiquetas,
				Argumentos: map[string]any{"producto_ids": []any{a.yerba}}}}, Crudo: []byte(`[{"type":"function_call"}]`)},
			{Texto: "Dejé la etiqueta."},
		}
		s, b := a.multipart(a.campos("Dejame una etiqueta de la yerba"), jpegChico)
		if s != http.StatusOK {
			t.Fatalf("= %d %s", s, b)
		}
		var r struct {
			Respuesta struct{ Estado string } `json:"respuesta"`
			Adjunto   *struct {
				ID          int64 `json:"id"`
				ProveedorID int64 `json:"proveedor_id"`
				Bytes       int   `json:"bytes"`
			} `json:"adjunto"`
			Borradores []struct {
				PasoID      int64   `json:"paso_id"`
				Tipo        string  `json:"tipo"`
				EtiquetaIDs []int64 `json:"etiqueta_ids"`
			} `json:"borradores"`
		}
		if err := json.Unmarshal(b, &r); err != nil {
			t.Fatal(err)
		}
		if r.Adjunto == nil || r.Adjunto.ProveedorID != a.prov || r.Adjunto.Bytes != len(jpegChico) || r.Adjunto.ID == 0 {
			t.Errorf("adjunto = %+v; quiero el del proveedor y %d bytes", r.Adjunto, len(jpegChico))
		}
		if len(r.Borradores) != 1 || r.Borradores[0].Tipo != "ETIQUETAS" || len(r.Borradores[0].EtiquetaIDs) != 1 || r.Borradores[0].PasoID == 0 {
			t.Errorf("borradores = %+v", r.Borradores)
		}
		// CP-54: al modelo solo le llega la marca de texto, nunca la imagen.
		visto := ""
		for _, p := range a.conv.Pedidos() {
			for _, e := range p.Historial {
				visto += e.Texto
			}
		}
		if !strings.Contains(visto, "[Adjunto: foto de una boleta de proveedor.]") || strings.Contains(visto, string(jpegChico[:8])) {
			t.Errorf("lo que vio el modelo = %q", visto)
		}
		if a.cuenta("asistente_adjunto") != 1 || len(a.llm.LlamadasBoleta()) != 0 {
			t.Error("un adjunto queda registrado y no se lee si el modelo no pide cargar_boleta")
		}
	})

	t.Run("sin foto (JSON de siempre) devuelve adjunto null y borradores vacío", func(t *testing.T) {
		a := nuevaAPIBorradores(t)
		a.conv.Guion = []dominio.RespuestaTurno{{Texto: "Hola."}}
		s, b := a.pedir("POST", "/api/asistente/mensajes", a.json(map[string]any{"conversacion_id": nil, "texto": "hola"}))
		if s != http.StatusOK || !strings.Contains(string(b), `"adjunto":null`) || !strings.Contains(string(b), `"borradores":[]`) {
			t.Errorf("= %d %s; quiero adjunto null y borradores []", s, b)
		}
	})
}

// leerPorAsistente deja una lectura pendiente pidiendo cargar_boleta con foto y devuelve su id.
func (a *apiBorr) leerPorAsistente() int64 {
	a.t.Helper()
	a.llm.ResponderBoleta = func(context.Context, registro.Secreto, dominio.ImagenEntrada) ([]dominio.LineaBoletaCruda, error) {
		n := 95
		return []dominio.LineaBoletaCruda{{Descripcion: a.nombre, PrecioTexto: "1.150,00", CantidadTexto: "24", Confianza: &n}}, nil
	}
	a.conv.Guion = []dominio.RespuestaTurno{
		{Llamadas: []dominio.LlamadaHerramienta{{ID: "c1", Nombre: dominio.FuncCargarBoleta, Argumentos: map[string]any{}}}, Crudo: []byte(`[{"type":"function_call"}]`)},
		{Texto: "Dejé la compra para revisar."},
	}
	s, b := a.multipart(a.campos("Cargá esta boleta"), jpegChico)
	if s != http.StatusOK {
		a.t.Fatalf("cargar boleta = %d %s", s, b)
	}
	var r struct {
		Borradores []struct {
			Tipo      string `json:"tipo"`
			LecturaID int64  `json:"lectura_id"`
			VenceEn   string `json:"vence_en"`
		} `json:"borradores"`
	}
	if err := json.Unmarshal(b, &r); err != nil || len(r.Borradores) != 1 || r.Borradores[0].Tipo != "COMPRA_A_REVISAR" ||
		r.Borradores[0].LecturaID == 0 || r.Borradores[0].VenceEn == "" {
		a.t.Fatalf("respuesta = %s (%v); quiero una COMPRA_A_REVISAR con lectura_id y vence_en", b, err)
	}
	return r.Borradores[0].LecturaID
}

// RF-83, HU-23 @PC-6: la compra a revisar se reabre por id (200), con 404, 410 y 409 como pide el contrato.
func TestHTTP_LecturaBoleta(t *testing.T) {
	ruta := func(id int64) string { return "/api/compras/boleta/lecturas/" + strconv.FormatInt(id, 10) }
	t.Run("200 con la lectura y vence_en", func(t *testing.T) {
		a := nuevaAPIBorradores(t)
		id := a.leerPorAsistente()
		s, b := a.pedir("GET", ruta(id), "")
		if s != http.StatusOK {
			t.Fatalf("GET = %d %s", s, b)
		}
		var r struct {
			LecturaID   int64             `json:"lectura_id"`
			Token       string            `json:"boleta_token"`
			ProveedorID int64             `json:"proveedor_id"`
			Lineas      []json.RawMessage `json:"lineas"`
			Descartadas *int              `json:"descartadas"`
			YaCargada   any               `json:"ya_cargada"`
			LeidaEn     string            `json:"leida_en"`
			VenceEn     string            `json:"vence_en"`
		}
		if err := json.Unmarshal(b, &r); err != nil {
			t.Fatal(err)
		}
		leida, e1 := time.Parse(time.RFC3339Nano, r.LeidaEn)
		vence, e2 := time.Parse(time.RFC3339Nano, r.VenceEn)
		if r.LecturaID != id || r.Token == "" || r.ProveedorID != a.prov || len(r.Lineas) != 1 || r.Descartadas == nil || r.YaCargada != nil ||
			e1 != nil || e2 != nil || vence.Sub(leida) != 24*time.Hour {
			t.Errorf("lectura = %s; quiero token, proveedor, 1 línea, ya_cargada null y vence 24 h después de leida", b)
		}
	})
	t.Run("404 si no existe", func(t *testing.T) {
		a := nuevaAPIBorradores(t)
		s, b := a.pedir("GET", ruta(9999), "")
		if cod, msj := codigoError(t, b); s != http.StatusNotFound || cod != "boleta_no_existe" || msj != "Esa boleta no existe. Leela de nuevo." {
			t.Errorf("= %d %s", s, b)
		}
	})
	t.Run("410 pasadas las 24 horas", func(t *testing.T) {
		a := nuevaAPIBorradores(t)
		id := a.leerPorAsistente()
		a.reloj.Avanzar(25 * time.Hour)
		s, b := a.pedir("GET", ruta(id), "")
		if cod, msj := codigoError(t, b); s != http.StatusGone || cod != "boleta_vencida" ||
			msj != "Pasaron más de 24 horas desde que leíste la boleta. Leela de nuevo." {
			t.Errorf("= %d %s", s, b)
		}
	})
	t.Run("409 si ya se cargó como compra", func(t *testing.T) {
		a := nuevaAPIBorradores(t)
		id := a.leerPorAsistente()
		_, b := a.pedir("GET", ruta(id), "")
		var l struct {
			Token string `json:"boleta_token"`
		}
		if err := json.Unmarshal(b, &l); err != nil || l.Token == "" {
			t.Fatalf("lectura = %s (%v)", b, err)
		}
		res, err := a.svc.ConfirmarBoleta(contextoCaja(t), servicio.PedidoConfirmacion{ClaveSolicitud: "k-lectura", BoletaToken: l.Token,
			ProveedorID: a.prov, Fecha: "2026-12-01", Lineas: []servicio.LineaConfirmada{{ProductoID: a.yerba, Modo: "UNIDAD", CantidadMilesimas: 24000, CostoUnitario: 115000}}})
		if err != nil || !res.Nueva {
			t.Fatalf("ConfirmarBoleta = %+v, %v", res, err)
		}
		s, b := a.pedir("GET", ruta(id), "")
		if cod, _ := codigoError(t, b); s != http.StatusConflict || cod != "boleta_ya_cargada" ||
			!strings.Contains(string(b), `"compra_id":`+strconv.FormatInt(res.Compra.ID, 10)) {
			t.Errorf("= %d %s; quiero 409 boleta_ya_cargada con compra_id %d", s, b, res.Compra.ID)
		}
	})
	t.Run("id que no es número", func(t *testing.T) {
		a := nuevaAPIBorradores(t)
		if s, b := a.pedir("GET", "/api/compras/boleta/lecturas/abc", ""); s != http.StatusNotFound && s != http.StatusBadRequest {
			t.Errorf("= %d %s; quiero 400 o 404", s, b)
		}
	})
}

// RF-83, T-PC6-09: reabrir la conversación (GET) devuelve adjunto y borradores idénticos a los del POST.
func TestHTTP_ConversacionTraeAdjuntoYBorradores(t *testing.T) {
	a := nuevaAPIBorradores(t)
	a.conv.Guion = []dominio.RespuestaTurno{
		{Llamadas: []dominio.LlamadaHerramienta{{ID: "c1", Nombre: dominio.FuncEncolarEtiquetas,
			Argumentos: map[string]any{"producto_ids": []any{a.yerba}}}}, Crudo: []byte(`[{"type":"function_call"}]`)},
		{Texto: "Dejé la etiqueta."},
	}
	s, b := a.multipart(a.campos("Dejame una etiqueta de la yerba"), jpegChico)
	if s != http.StatusOK {
		t.Fatalf("POST = %d %s", s, b)
	}
	var post struct {
		ConversacionID int64           `json:"conversacion_id"`
		Adjunto        json.RawMessage `json:"adjunto"`
		Borradores     json.RawMessage `json:"borradores"`
	}
	if err := json.Unmarshal(b, &post); err != nil {
		t.Fatal(err)
	}
	s, b = a.pedir("GET", "/api/asistente/conversaciones/"+strconv.FormatInt(post.ConversacionID, 10), "")
	if s != http.StatusOK {
		t.Fatalf("GET = %d %s", s, b)
	}
	var get struct {
		Mensajes []struct {
			Rol        string          `json:"rol"`
			Adjunto    json.RawMessage `json:"adjunto"`
			Borradores json.RawMessage `json:"borradores"`
		} `json:"mensajes"`
	}
	if err := json.Unmarshal(b, &get); err != nil || len(get.Mensajes) != 2 {
		t.Fatalf("GET = %s (%v); quiero 2 mensajes", b, err)
	}
	ped, resp := get.Mensajes[0], get.Mensajes[1]
	if string(resp.Adjunto) != string(post.Adjunto) || string(resp.Borradores) != string(post.Borradores) {
		t.Errorf("respuesta: adjunto %s borradores %s; quiero %s y %s", resp.Adjunto, resp.Borradores, post.Adjunto, post.Borradores)
	}
	if string(ped.Adjunto) != string(post.Adjunto) || string(ped.Borradores) != "[]" {
		t.Errorf("pedido: adjunto %s borradores %s; quiero %s y []", ped.Adjunto, ped.Borradores, post.Adjunto)
	}
	if strings.Contains(string(resp.Borradores), "[]") && string(resp.Borradores) == "[]" {
		t.Error("el borrador de etiquetas tenía que volver")
	}
}
