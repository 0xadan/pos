// RF-17 RN-24 RNF-04 T-PC6-01: las listas de corredores en disco. El archivo leído espera en
// <dir>/listas/pendientes/<lista_token>.<ext> (0600, carpetas 0700); al confirmar pasa a
// <dir>/listas/<lista_token>.<ext>. Extensiones jpg, png y pdf; los pendientes de más de 24 h se
// purgan. Boletas y listas no se pisan. Todo en t.TempDir().
package boletas_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/compras_ia/adaptadores/boletas"
)

func TestDiscoListas_PendientesPermisosYPurga24h(t *testing.T) {
	dir := t.TempDir()
	d := boletas.NuevoListas(dir)
	dia := 24 * time.Hour

	for tok, ext := range map[string]string{tokA: "pdf", tokB: "jpg", tokC: "png"} {
		if err := d.GuardarPendiente(tok, ext, []byte("datos-"+ext)); err != nil {
			t.Fatalf("GuardarPendiente(%s) = %v", ext, err)
		}
	}
	if err := d.GuardarPendiente(tokA, "gif", []byte("x")); err == nil {
		t.Error("una extensión fuera de jpg/png/pdf no se guarda")
	}
	pend := func(tok, ext string) string { return filepath.Join(dir, "listas", "pendientes", tok+"."+ext) }
	info, err := os.Stat(pend(tokA, "pdf"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("pendiente pdf = %v, %v; quiero 0600", info, err)
	}
	for _, c := range []string{"listas", "listas/pendientes"} {
		st, err := os.Stat(filepath.Join(dir, c))
		if err != nil || st.Mode().Perm() != 0o700 {
			t.Errorf("carpeta %s = %v, %v; quiero 0700", c, st, err)
		}
	}
	if existe(filepath.Join(dir, "boletas")) {
		t.Error("guardar una lista creó la carpeta de boletas")
	}

	u, rel, err := d.Ubicar(tokA)
	if err != nil || u != boletas.EnPendientes || rel != "listas/pendientes/"+tokA+".pdf" {
		t.Errorf("Ubicar = %v %q %v; quiero pendiente listas/pendientes/%s.pdf", u, rel, err, tokA)
	}

	// Confirmar: se mueve a listas/<token>.<ext>, idempotente, 0600.
	rel, err = d.Mover(tokA)
	if err != nil || rel != "listas/"+tokA+".pdf" {
		t.Fatalf("Mover = %q, %v", rel, err)
	}
	if rel2, err := d.Mover(tokA); err != nil || rel2 != rel {
		t.Errorf("Mover repetido = %q, %v; quiero idempotente", rel2, err)
	}
	if st, err := os.Stat(filepath.Join(dir, rel)); err != nil || st.Mode().Perm() != 0o600 {
		t.Errorf("archivado = %v, %v; quiero 0600", st, err)
	}
	if existe(pend(tokA, "pdf")) {
		t.Error("el pendiente sigue después de mover")
	}

	// Purga: B (viejo, sin confirmar) se borra; C (viejo y confirmado) se mueve; un archivo ajeno no se toca.
	if err := d.GuardarPendiente(tokB, "jpg", []byte("x")); err != nil {
		t.Fatal(err)
	}
	ajeno := filepath.Join(dir, "listas", "pendientes", "notas.txt")
	if err := os.WriteFile(ajeno, []byte("no tocar"), 0o600); err != nil {
		t.Fatal(err)
	}
	envejecer(t, pend(tokB, "jpg"), dia+time.Minute)
	envejecer(t, pend(tokC, "png"), dia+time.Minute)
	// Uno justo de 24 h no se borra (estricto).
	const tokD = "3f1c9b5e-0000-4000-8000-000000000004"
	if err := d.GuardarPendiente(tokD, "pdf", []byte("d")); err != nil {
		t.Fatal(err)
	}
	envejecer(t, pend(tokD, "pdf"), dia)
	borradas, movidas, err := d.Purgar(ahora, dia, func(tok string) (bool, error) { return tok == tokC, nil })
	if err != nil || borradas != 1 || movidas != 1 {
		t.Fatalf("Purgar = %d borradas, %d movidas, %v; quiero 1, 1", borradas, movidas, err)
	}
	if existe(pend(tokB, "jpg")) || !existe(filepath.Join(dir, "listas", tokC+".png")) || !existe(pend(tokD, "pdf")) || !existe(ajeno) {
		t.Error("la purga dejó mal los archivos")
	}

	// Las boletas no aceptan pdf.
	if err := boletas.Nuevo(dir).GuardarPendiente(tokA, "pdf", []byte("x")); err == nil {
		t.Error("el disco de boletas aceptó un pdf")
	}
}
