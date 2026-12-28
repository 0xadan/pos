"""Pruebas de generar.py. Se corren con: python3 -B -m unittest discover -s scripts/documentacion -p '*_test.py'"""
import subprocess
import tempfile
import unittest
from pathlib import Path

import generar as g

RAIZ = Path(__file__).resolve().parents[2]

SESION = '''package sesion
const (
	rutaSesion = "/api/sesion"
)
func protegida(r *http.Request) bool {
	if r.Method == http.MethodGet && p == rutaSesion {
		return false
	}
	return true
}
func Rutas() {
	mux.HandleFunc("GET "+rutaSesion, m.estado)
}
func (m *manejador) estado(w http.ResponseWriter) {
}
'''
PERMISOS = '''package permisos
var Vedadas = map[string]bool{
	"PUT /api/cosas/{id}": true, // comentario
}
var Permitidas = map[string]bool{
	"GET /api/cosas":  true,
	"GET /api/sesion": true,
}
'''
RUTAS = '''package http
func Rutas(s *Servicio) {
	mux.HandleFunc("GET /api/cosas", func(w http.ResponseWriter) {
	})
	mux.HandleFunc("PUT /api/cosas/{id}", m.cambiar(dominio.Algo))
	// mux.HandleFunc("GET /api/vieja", m.vieja)
}
'''


class ConRepo(unittest.TestCase):
    def repo(self, archivos: dict) -> g.Repo:
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        raiz = Path(tmp.name)
        subprocess.run(["git", "init", "-q"], cwd=raiz, check=True)
        for ruta, texto in archivos.items():
            (raiz / ruta).parent.mkdir(parents=True, exist_ok=True)
            (raiz / ruta).write_text(texto, encoding="utf-8")
        return g.Repo.de_git(raiz)


class Rutas(ConRepo):
    BASE = {g.SESION: SESION, g.PERMISOS: PERMISOS,
            "backend/internal/cosas/adaptadores/http/rutas.go": RUTAS,
            "backend/internal/cosas/adaptadores/http/cambiar.go": "package http\nfunc (m *manejador) cambiar(a int) http.HandlerFunc {\n}\n"}

    def test_permiso_manejador_y_ruta_sin_sesion(self):
        filas = g.lista_rutas(self.repo(self.BASE)).splitlines()
        base = "backend/internal/cosas/adaptadores/http"
        self.assertIn(f"| /api/cosas | GET | Cajero y Dueño | cosas | {base}/rutas.go Rutas (en el registro) |", filas)
        self.assertIn(f"| /api/cosas/{{id}} | PUT | solo Dueño | cosas | {base}/cambiar.go cambiar |", filas)
        self.assertIn(f"| /api/sesion | GET | sin sesión | shared | {g.SESION} estado |", filas)
        self.assertFalse([f for f in filas if "vieja" in f])

    def test_ruta_nueva_sin_clasificar_se_ve(self):
        rutas = RUTAS.replace("GET /api/cosas\"", "GET /api/nueva\"")
        permisos = PERMISOS.replace('	"GET /api/cosas":  true,\n', "")
        r = self.repo({**self.BASE, "backend/internal/cosas/adaptadores/http/rutas.go": rutas, g.PERMISOS: permisos})
        self.assertIn("| /api/nueva | GET | SIN CLASIFICAR |", g.lista_rutas(r))

    def test_permiso_de_una_ruta_que_no_existe_corta(self):
        permisos = PERMISOS.replace('	"GET /api/cosas":  true,', '	"GET /api/cosas":  true,\n	"GET /api/no-esta": true,')
        with self.assertRaisesRegex(g.ErrorLectura, "no-esta"):
            g.lista_rutas(self.repo({**self.BASE, g.PERMISOS: permisos}))


class Esquema(ConRepo):
    DUENOS = 'package x\nvar duenoDeTabla = map[string][]string{\n	"pos": {"venta", "registro"},\n	// comentario "nada": {"otra"}\n}\n'
    M1 = """CREATE TABLE venta (id INTEGER PRIMARY KEY, total INTEGER NOT NULL DEFAULT 0, clave TEXT) STRICT;
CREATE TABLE registro (id INTEGER PRIMARY KEY, venta_id INTEGER NOT NULL REFERENCES venta(id)) STRICT;
CREATE TRIGGER registro_sin_update BEFORE UPDATE ON registro BEGIN SELECT RAISE(ABORT, 'solo agregado'); END;
CREATE TRIGGER registro_sin_delete BEFORE DELETE ON registro
BEGIN -- nunca se borra
  SELECT RAISE(ABORT, 'solo agregado'); END;
CREATE TRIGGER venta_final BEFORE UPDATE ON venta WHEN OLD.total > 0 BEGIN SELECT RAISE(ABORT, 'final'); END;"""
    M2 = """ALTER TABLE venta ADD COLUMN nota TEXT;
CREATE UNIQUE INDEX venta_clave ON venta(clave) WHERE clave IS NOT NULL;
CREATE TRIGGER registro_suma AFTER INSERT ON registro BEGIN UPDATE venta SET nota = 'x' WHERE id = NEW.venta_id; END;"""

    def listas(self, **extra):
        return g.listas_esquema(self.repo({g.DUENOS: self.DUENOS, "backend/migrations/0001_a.sql": self.M1,
                                           "backend/migrations/0002_b.sql": self.M2, **extra}))

    def test_esquema_final_reglas_y_triggers(self):
        tablas, columnas = self.listas()
        self.assertIn("| registro | pos | solo agregado | nunca | nunca | 0001 | 0001 | 3 |", tablas)
        self.assertIn("| venta | pos | - | con límites | sí | 0001 | 0002 | 1 |", tablas)
        self.assertIn("| registro | registro_suma | AFTER INSERT | escribe en venta |", tablas)
        self.assertIn("| venta | venta_final | BEFORE UPDATE | impide a veces: final |", tablas)
        self.assertIn("| venta | clave | clave IS NOT NULL | venta_clave |", tablas)
        self.assertIn("| venta.total | INTEGER | obligatoria, por defecto 0 | - |", columnas)
        self.assertIn("| venta.nota | TEXT | - | - |", columnas)
        self.assertIn("| registro.venta_id | INTEGER | obligatoria | venta.id |", columnas)

    def test_tabla_sin_dueno_y_migracion_rota_cortan(self):
        with self.assertRaisesRegex(g.ErrorLectura, "nueva"):
            self.listas(**{"backend/migrations/0003_c.sql": "CREATE TABLE nueva (id INTEGER PRIMARY KEY);"})
        with self.assertRaisesRegex(g.ErrorLectura, "0003_c.sql"):
            self.listas(**{"backend/migrations/0003_c.sql": "CREATE TABLA x;"})


class Eventos(ConRepo):
    PUBLICA = '''package servicio
const EventoA = "A"
func (s *S) Cobrar() {
	s.publicarA(ctx, tx)
}
func (s *S) publicarA() {
	s.pub.Publicar(ctx, tx, EventoA, x)
}
'''
    MANEJA = '''package servicio
const EventoA = "A"
func (m *ManejadorA) Registrar(o *outbox.Outbox) {
	o.Registrar(EventoA, m, outbox.Politica{MaxIntentos: outbox.SinTope, Carril: outbox.CarrilFiscal})
}
func (m *ManejadorA) Manejar(ctx context.Context) {
}
'''

    def test_quien_publica_quien_maneja_y_carril(self):
        r = self.repo({"backend/internal/pos/servicio/a.go": self.PUBLICA, "backend/internal/fiscal/servicio/m.go": self.MANEJA})
        lista = g.lista_eventos(r)
        self.assertIn("| A | backend/internal/fiscal/servicio/m.go ManejadorA | fiscal | SinTope |", lista)
        self.assertIn("| A | pos | backend/internal/pos/servicio/a.go Cobrar |", lista)

    AVISOS = '''package servicio
const AvisoCambio = "cambio"
const eventoNuevos = "nuevos"
func (s *S) avisar(tipo string, datos any) {
	_ = s.avisador.Publicar(tipo, datos)
}
func (s *S) Nuevos() {
	s.avisar(eventoNuevos, nil)
}
func (s *S) Cambiar() {
	_ = s.avisador.Publicar(AvisoCambio, struct{}{})
}
'''

    def test_avisos_directos_y_reenviados(self):
        archivo = "backend/internal/pagos/servicio/c.go"
        r = self.repo({"backend/internal/pos/servicio/a.go": self.PUBLICA, "backend/internal/fiscal/servicio/m.go": self.MANEJA,
                       archivo: self.AVISOS})
        lista = g.lista_eventos(r)
        self.assertIn(f"| cambio | pagos | {archivo} Cambiar |", lista)
        self.assertIn(f"| nuevos | pagos | {archivo} Nuevos |", lista)

    def test_aviso_que_no_se_entiende_corta(self):
        r = self.repo({"backend/internal/pagos/servicio/c.go": self.AVISOS.replace('AvisoCambio = "cambio"', "AvisoCambio = otra")})
        with self.assertRaisesRegex(g.ErrorLectura, "AvisoCambio"):
            g.lista_avisos(r, r.go("backend/internal/"))

    def test_evento_sin_manejador_corta(self):
        with self.assertRaisesRegex(g.ErrorLectura, "A"):
            g.lista_eventos(self.repo({"backend/internal/pos/servicio/a.go": self.PUBLICA}))


class Configuracion(ConRepo):
    def test_variables_archivos_y_claves(self):
        r = self.repo({
            g.CONFIG_GO: 'package config\nconst MPReal = "real"\nfunc Cargar() {\n	x := leer("POS_DIR_DATOS", "/datos")\n'
                         '	c := Config{\n		DirDatos: leer("POS_DIR_DATOS", "/datos"),\n	}\n'
                         '	c.B = leer("POS_B", filepath.Join(c.DirDatos, "b"))\n	c.MP = leer("POS_MP", MPReal)\n'
                         '	return fmt.Errorf("POS_MP desconocido: %q (real o falso)", c.MP)\n}\n',
            "backend/cmd/server/main.go": 'package main\nvar a, b = "comercio.json", "otra.json"\n',
            "config/comercio.json": '{"nombre": "Un local"}',
            "config/salud.json": '{"disco": {"minimo": 10}, "lista": [1, 2]}',
            "scripts/a.sh": '# POS_COMENTADA=1\nX="${POS_DIR:-/opt}"\nPOS_MP=falso correr\n'})
        lista = g.lista_configuracion(r)
        self.assertIn(f"| POS_MP | real | real o falso | {g.CONFIG_GO} |", lista)
        self.assertIn(f"| POS_B | $POS_DIR_DATOS/b | - | {g.CONFIG_GO} |", lista)
        self.assertIn("| POS_DIR | scripts/a.sh | la lee | /opt |", lista)
        self.assertIn("| POS_MP | scripts/a.sh | la fija | - |", lista)
        self.assertIn("| salud.json | disco.minimo | 10 |", lista)
        self.assertIn("| otra.json | no está en el repo", lista)
        self.assertNotIn("Un local", lista)
        self.assertNotIn("COMENTADA", lista)


class Documentos(ConRepo):
    BASE = {"backend/internal/pos/servicio/cobro.go": "package servicio\n", "docs/decisiones/0001-a.md": "# A\n",
            ".gitignore": "backend/salida/\n"}

    def errores(self, texto, archivo="docs/sistema/x.md", **mas):
        c = g.Control(self.repo({**self.BASE, archivo: texto, **mas}))
        return c.revisar_documento(archivo)

    def test_ruta_que_no_existe(self):
        for ruta in ("backend/internal/pos/servicio/vieja.go", "pos/servicio/vieja.go", "pos/servicio/viej*.go", "docs/no/",
                     "modulo_renombrado/servicio/cobro.go"):
            with self.subTest(ruta):
                self.assertEqual(len(self.errores(f"# X\n\nVer `{ruta}`.\n")), 1)
        self.assertIn("docs/sistema/x.md:3", self.errores("# X\n\nCorré `python3 backend/no.py`.\n")[0])

    def test_lo_que_no_es_una_ruta_del_repo_no_molesta(self):
        for texto in ("pos/servicio/cobro.go", "backend/internal/pos/", "pos/servicio/cob*.go", "pos/servicio.CobrarTicket",
                      "/var/lib/pos/config/x.json", "<POS_DIR_DATOS>/fotos/", "docs/<tema>.md", "/api/ventas/{id}", "net/http",
                      "main.go", "application/json", "~/.config/pos", "backend/salida/x", "golang.org/x/term"):
            with self.subTest(texto):
                self.assertEqual(self.errores(f"# X\n\n`{texto}`\n"), [])

    def test_lo_que_esta_en_un_bloque_no_se_mira(self):
        self.assertEqual(self.errores("# X\n\n```mermaid\n`backend/no.go` [a](no.md)\n```\n"), [])

    def test_enlaces(self):
        self.assertEqual(self.errores("# X\n\n[a](../decisiones/0001-a.md) [b](https://x.com/no) [c](#x) [d](../decisiones/)\n"), [])
        for malo in ("no.md", "../decisiones/0001-b.md", "#otra", "../decisiones/0001-a.md#b"):
            with self.subTest(malo):
                self.assertEqual(len(self.errores(f"# X\n\n[a]({malo})\n")), 1)

    def test_ancla_como_github(self):
        self.assertEqual(g.ancla("Qué pasa en el arranque, y `run`"), "qué-pasa-en-el-arranque-y-run")

    def test_tamanos(self):
        def largo(archivo, lineas, ancho=1):
            return len(self.errores(("x" * ancho + "\n") * lineas, archivo))
        self.assertEqual([largo("docs/sistema/README.md", n) for n in (100, 101)], [0, 1])
        self.assertEqual([largo("docs/sistema/modulos/pos.md", n) for n in (200, 201)], [0, 1])
        self.assertEqual([largo("CLAUDE.md", n) for n in (200, 201)], [0, 1])
        self.assertEqual([largo("CLAUDE.md", 128, n) for n in (95, 96)], [0, 1])
        for exento in ("HALLAZGOS.md", "AVANCE.md", "generado/rutas.md"):
            self.assertEqual(largo(f"docs/sistema/{exento}", 500), 0, exento)
        self.assertEqual(largo(".claude/rules/arca.md", 500), 0)

    def test_lista_vieja_que_falta_o_que_sobra(self):
        r = self.repo({"docs/sistema/generado/a.md": "vieja\n", "docs/sistema/generado/b.md": "igual\n",
                       "docs/sistema/generado/c.md": "x\n"})
        errores = g.controlar(r, {"a.md": "nueva\n", "b.md": "igual\n", "d.md": "x\n"})
        self.assertEqual([e.split(":")[0].split("/")[-1] for e in errores], ["a.md", "d.md", "c.md"])


class RepoReal(unittest.TestCase):
    """El lector entiende el código de hoy. No compara cantidades exactas: para eso está --check."""

    def test_genera_todas_las_listas(self):
        listas = g.generar(g.Repo.de_git(RAIZ))
        self.assertEqual(sorted(listas), ["columnas.md", "configuracion.md", "eventos.md", "rutas.md", "tablas.md"])
        self.assertGreater(listas["rutas.md"].count("| /api/"), 300)
        self.assertNotIn("SIN CLASIFICAR", listas["rutas.md"])
        self.assertRegex(listas["tablas.md"], r"\| log_auditoria \| shared \| solo agregado \|")
        self.assertRegex(listas["eventos.md"], r"\| ComprobanteEmisionPedida \| \S+ \w+ \| fiscal \|")
        self.assertRegex(listas["configuracion.md"], r"\| POS_ARCA \| homologacion \|")


if __name__ == "__main__":
    unittest.main()
