// RF-12, revisión T-PC1-20 ronda 1 (3, 4, 9): los campos de OFF se recortan
// a 100 runas y se limpian (controles C0/DEL/C1, UTF-8 inválido) para que la
// fila de CACHE_EAN (≤16 KiB) siempre se pueda guardar; las redirecciones
// solo se siguen por https al mismo host.
package openfoodfacts_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"pos/backend/internal/catalogo/adaptadores/openfoodfacts"
	"pos/backend/internal/catalogo/adaptadores/sqlite"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/reloj"
	"pos/backend/migrations"
)

// RF-12: un campo de 200 KiB (la respuesta entra en 256 KiB) queda en 100
// runas y la fila cacheada mide ≤16 KiB y se guarda.
func TestClienteOFF_CampoGrandeSeRecortaYSeCachea(t *testing.T) {
	largo := strings.Repeat("ñ", 100*1024) // 200 KiB
	cuerpo := `{"code":"7790000000010","product":{"product_name":"` + largo +
		`","product_name_es":"` + largo[:40*1024] + `","brands":"<&>` + strings.Repeat("m", 2*1024) +
		`","quantity":"` + strings.Repeat("q", 2*1024) + `"},"status":1}`
	if len(cuerpo) > openfoodfacts.MaxRespuesta {
		t.Fatalf("el cuerpo de prueba mide %d bytes; tiene que entrar en 256 KiB", len(cuerpo))
	}
	srv := nuevoServidor(t, responder(200, []byte(cuerpo)))
	got, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), eanGalletitas)
	if err != nil {
		t.Fatalf("Consultar: %v", err)
	}
	for nombre, v := range map[string]string{"Nombre": got.Nombre, "NombreES": got.NombreES, "Marca": got.Marca, "Cantidad": got.Cantidad} {
		if n := utf8.RuneCountInString(v); n != 100 {
			t.Errorf("%s: %d runas; quiero 100", nombre, n)
		}
	}

	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	repo := sqlite.NuevoRepositorio(b)
	// T-DIS-22 (ADR 0080): la fila lleva una entrada por fuente; con las dos al tope y las direcciones más
	// largas que se guardan sigue entrando en 16 KiB.
	got.FotoURL, got.FichaURL = strings.Repeat("f", dominio.MaxURLFotoEAN), strings.Repeat("e", dominio.MaxURLFotoEAN)
	entrada := servicio.EntradaCacheEAN{Encontrado: true, Resultado: got, ConsultadoEn: inicio}
	fila := servicio.FilaCacheEAN{Codigo: eanGalletitas, ConsultadoEn: inicio, Entradas: map[string]servicio.EntradaCacheEAN{
		dominio.FuenteOpenFoodFacts: entrada, dominio.FuentePreciosClaros: entrada}}
	if err := b.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		return repo.GuardarCacheEAN(t.Context(), tx, fila)
	}); err != nil {
		t.Fatalf("GuardarCacheEAN: %v", err)
	}
	var tam int
	if err := b.Lector().QueryRowContext(t.Context(),
		"SELECT length(CAST(respuesta_json AS BLOB)) FROM cache_ean WHERE codigo = ?", eanGalletitas).Scan(&tam); err != nil {
		t.Fatal(err)
	}
	if tam > 16*1024 {
		t.Errorf("respuesta_json mide %d bytes; quiero ≤16 KiB", tam)
	}
}

// RF-12: controles C0, DEL, C1 y UTF-8 inválido no llegan al alta.
func TestClienteOFF_LimpiaControlesYUTF8Invalido(t *testing.T) {
	nombre := "Galle\x00ti\ttas\x1b[31m de\x7f agua\u0085\u009b"
	crudo, _ := json.Marshal(map[string]any{
		"code":   eanGalletitas,
		"status": 1,
		"product": map[string]string{
			"product_name": nombre, "brands": "\u202eMar\u200bca\u0007\u2066\u2069\ufeff\u00ad\u200d",
			"quantity": "300\u2028g\u2029\u202a\u202c\r\n",
		},
	})
	// UTF-8 inválido a mano dentro del nombre en español.
	cuerpo := strings.Replace(string(crudo), `"product_name"`, "\"product_name_es\":\"Agua\xff\xfe sal\",\"product_name\"", 1)
	srv := nuevoServidor(t, responder(200, []byte(cuerpo)))
	got, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), eanGalletitas)
	if err != nil {
		t.Fatalf("Consultar: %v", err)
	}
	for campo, v := range map[string]string{"Nombre": got.Nombre, "NombreES": got.NombreES, "Marca": got.Marca, "Cantidad": got.Cantidad} {
		if !utf8.ValidString(v) || strings.ContainsRune(v, utf8.RuneError) {
			t.Errorf("%s = %q: UTF-8 inválido", campo, v)
		}
		for _, r := range v {
			if r < 0x20 || (r >= 0x7f && r <= 0x9f) || unicode.Is(unicode.Cf, r) || r == 0x2028 || r == 0x2029 {
				t.Errorf("%s = %q: tiene el control %U", campo, v, r)
			}
		}
	}
	if !strings.HasPrefix(got.Nombre, "Galle") || !strings.Contains(got.Nombre, "agua") {
		t.Errorf("Nombre = %q; quiero el texto sin los controles", got.Nombre)
	}
	// Revisión T-PC1-20 (15): formato Unicode (Cf: bidi, ancho cero, BOM)
	// fuera; U+2028/U+2029 pasan a espacio.
	if got.Marca != "Marca" {
		t.Errorf("Marca = %q; quiero %q", got.Marca, "Marca")
	}
	if got.Cantidad != "300 g" {
		t.Errorf("Cantidad = %q; quiero %q", got.Cantidad, "300 g")
	}
	if got.NombreES != "Agua sal" && got.NombreES != "Agua  sal" {
		t.Errorf("NombreES = %q; quiero el texto sin los bytes inválidos", got.NombreES)
	}
}

// RF-12: una redirección a otro host o por http no se sigue: sin conexión,
// y el otro host no recibe el pedido.
func TestClienteOFF_RedireccionSoloHTTPSMismoHost(t *testing.T) {
	otro := nuevoServidor(t, responder(200, fixture(t, "producto-encontrado.json")))
	casos := map[string]func(base string) string{
		"otro host":            func(string) string { return otro.URL + "/api/v2/product/" + eanGalletitas + ".json" },
		"mismo host sin https": func(base string) string { return base + "/otra" },
	}
	for nombre, destino := range casos {
		t.Run(nombre, func(t *testing.T) {
			antes := otro.cantidad()
			var srv *servidorOFF
			srv = nuevoServidor(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/otra" {
					responder(200, fixture(t, "producto-encontrado.json"))(w, r)
					return
				}
				http.Redirect(w, r, destino(srv.URL), http.StatusFound)
			})
			_, err := cliente(srv.URL, reloj.NuevoFalso(inicio)).Consultar(t.Context(), eanGalletitas)
			if !errors.Is(err, dominio.ErrEANSinConexion) {
				t.Errorf("err = %v; quiero ErrEANSinConexion", err)
			}
			if otro.cantidad() != antes || srv.cantidad() != 1 {
				t.Errorf("se siguió la redirección (otro %d, mismo %d pedidos)", otro.cantidad()-antes, srv.cantidad())
			}
		})
	}
}
