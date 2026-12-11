package wsfe

import "testing"

// RN-10 @PC-3: el cliente guarda un solo http.Client y lo reusa; ConTimeout no lo reemplaza.
func TestCliente_UnSoloHTTPClient(t *testing.T) {
	c := NuevoCliente("http://127.0.0.1:1")
	h := c.http
	if h == nil || h.CheckRedirect == nil {
		t.Fatal("el cliente tiene que traer un http.Client propio sin redirecciones")
	}
	if c.ConTimeout(1); c.http != h {
		t.Error("ConTimeout no puede crear otro http.Client")
	}
}
