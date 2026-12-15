#!/usr/bin/env python3
"""Pruebas de la cola compartida, de la autonomía y del freno de comandos de los carriles.

Correr: make test-agentes  (python3 -B -m unittest discover -s scripts/agentes -p '*_test.py')
"""
from __future__ import annotations

import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

AQUI = Path(__file__).resolve().parent
sys.path.insert(0, str(AQUI))
sys.path.insert(0, str(AQUI.parents[1] / ".agents" / "adaptadores" / "claude" / "hooks"))

import autonomia  # noqa: E402
import cola  # noqa: E402
import proteger_bash  # noqa: E402
import revision  # noqa: E402

PLAN = """
- [x] **T-PC3-10 Homologación.** Hecha.
- [ ] **T-PC4-02 Usuarios Cajero.** Permisos (RF-26).
- [ ] **T-PC4-03 Backup a Google Drive.** RF-25.
- [ ] **T-PC4-07 Antigüedad del fiado.** RF-86.
- [ ] **T-PC4-08 Notas para el turno.** RF-91. Depende de T-PC4-02 (usuarios Cajero).
- [ ] **T-PC4-06 Dos semanas sin StarPOS.** Apagar StarPOS.
- [ ] **T-PC5-01 Ofertas en caja.** RF-14.
- [ ] **T-PC5-06 Ranking.** RF-22.
- [ ] **T-PC5-12 Combos sugeridos.** Depende de T-PC5-06: usa su rentabilidad.
- [ ] **T-AND1-01 PWA instalable.** RNF-04.
"""


def ctx(nivel=3, modo="backend", tags=("etapa-pc-2", "etapa-pc-3"), salvo=None, hechas=(), diseno=None):
    tareas = cola.leer_plan(PLAN)
    for t in tareas:
        t["hecha"] = t["hecha"] or t["id"] in hechas
    datos = dict(autonomia.DEFECTO, nivel=nivel, modo=modo)
    return {"tareas": tareas, "tags": set(tags), "salvo": lambda i: (salvo or {}).get(i), "diseno": lambda i: (diseno or {}).get(i, ""), "reglas": autonomia.reglas(datos), "fuera": {"T-PC4-06", "T-PC6-08"}}


def vacio():
    return {"zonas": {}, "cola": {"tomadas": {}, "bloqueadas": {}, "cierres": {}}}


PC4 = ("T-PC4-02", "T-PC4-07", "T-PC4-08")


class Cola(unittest.TestCase):
    def test_reparte_sin_repetir_y_respeta_dependencias(self):
        d = vacio()
        c = ctx(salvo={"T-PC4-03": "frontend"})
        self.assertEqual(cola.decidir("c1", "PC-4", d, c), "T-PC4-02")
        self.assertEqual(cola.decidir("c2", "PC-4", d, c), "T-PC4-07")
        # T-PC4-08 depende de T-PC4-02 (en curso) y T-PC4-06 queda fuera del modo backend.
        self.assertTrue(cola.decidir("c3", "PC-4", d, c).startswith("ESPERAR"))
        # El mismo carril recibe la misma tarea hasta que la termina.
        self.assertEqual(cola.decidir("c1", "PC-4", d, c), "T-PC4-02")

    def test_cerrada_salvo_frontend_cuenta_solo_en_modo_backend(self):
        salvo = {"T-PC4-02": "frontend"}
        self.assertEqual(cola.decidir(None, "PC-4", vacio(), ctx(salvo=salvo)), "T-PC4-03")
        self.assertEqual(cola.decidir(None, "PC-4", vacio(), ctx(modo="completo", salvo=salvo, diseno={"T-PC4-02": "aprobado"})), "T-PC4-02")

    def test_cerrada_salvo_persona_cuenta_siempre(self):
        self.assertEqual(cola.decidir(None, "PC-4", vacio(), ctx(modo="completo", salvo={"T-PC4-02": "persona"})), "T-PC4-03")

    def test_fuera_de_backend_y_android_no_se_ofrecen(self):
        c = ctx(hechas=PC4 + ("T-PC4-03",))
        self.assertEqual(cola.decidir(None, "PC-4", vacio(), c), "CIERRE-PC-4")
        todo = ctx(nivel=4, hechas=PC4 + ("T-PC4-03", "T-PC5-01", "T-PC5-06", "T-PC5-12"), tags=("etapa-pc-2", "etapa-pc-3", "backend-pc-4", "backend-pc-5"))
        self.assertEqual(cola.decidir(None, "T-AND1-01", vacio(), todo), "FIN límite alcanzado")

    def test_modo_completo_ofrece_la_tarea_de_persona(self):
        c = ctx(modo="completo", hechas=PC4 + ("T-PC4-03",))
        self.assertEqual(cola.decidir(None, "PC-4", vacio(), c), "T-PC4-06")

    def test_nivel_3_frena_al_terminar_la_etapa_hasta_el_tag(self):
        d = vacio()
        c = ctx(nivel=3, hechas=PC4 + ("T-PC4-03",))
        self.assertEqual(cola.decidir("c1", "PC-5", d, c), "CIERRE-PC-4")
        self.assertTrue(cola.decidir("c2", "PC-5", d, c).startswith("ESPERAR"))  # PC-5 no se adelanta
        d["cola"]["cierres"]["PC-4"]["estado"] = "hecho"
        self.assertEqual(cola.decidir("c2", "PC-5", d, c), "FIN falta tu tag backend-pc-4")
        con_tag = ctx(nivel=3, hechas=PC4 + ("T-PC4-03",), tags=("etapa-pc-2", "etapa-pc-3", "backend-pc-4"))
        self.assertEqual(cola.decidir("c2", "PC-5", d, con_tag), "T-PC5-01")

    def test_tag_backend_no_alcanza_en_modo_completo(self):
        c = ctx(modo="completo", hechas=PC4 + ("T-PC4-03", "T-PC4-06"), tags=("etapa-pc-2", "etapa-pc-3", "backend-pc-4"))
        self.assertEqual(cola.decidir(None, "PC-5", vacio(), c), "CIERRE-PC-4")

    def test_nivel_4_adelanta_la_etapa_siguiente_mientras_se_audita(self):
        d = vacio()
        c = ctx(nivel=4, hechas=PC4 + ("T-PC4-03",))
        self.assertEqual(cola.decidir("c1", "PC-5", d, c), "CIERRE-PC-4")
        self.assertEqual(cola.decidir("c2", "PC-5", d, c), "T-PC5-01")
        self.assertEqual(cola.decidir("c3", "PC-5", d, c), "T-PC5-06")
        self.assertTrue(cola.decidir("c4", "PC-5", d, c).startswith("ESPERAR"))  # T-PC5-12 depende de T-PC5-06

    def test_nivel_4_no_adelanta_si_falta_una_tarea_de_la_etapa_anterior(self):
        d = vacio()
        c = ctx(nivel=4, hechas=("T-PC4-02", "T-PC4-03", "T-PC4-08"))
        self.assertEqual(cola.decidir("c1", "PC-5", d, c), "T-PC4-07")
        self.assertTrue(cola.decidir("c2", "PC-5", d, c).startswith("ESPERAR"))

    def test_planes_para_aprobar_terminan_la_corrida_con_su_aviso(self):
        d = vacio()
        d["cola"]["bloqueadas"] = {"T-PC4-02": "plan para aprobar", "T-PC4-07": "plan para aprobar"}
        c = ctx(nivel=2, salvo={"T-PC4-03": "frontend"})
        self.assertEqual(cola.decidir("c1", "PC-4", d, c), "FIN planes para aprobar (/pos:aprobar): T-PC4-02, T-PC4-07")
        d["cola"]["bloqueadas"]["T-PC4-07"] = "motivo D: make test en rojo"
        self.assertTrue(cola.decidir("c1", "PC-4", d, c).startswith("FIN bloqueadas para el Dueño"))

    def test_limite_por_tarea(self):
        d = vacio()
        c = ctx(salvo={"T-PC4-03": "frontend"}, hechas=("T-PC4-02",))
        self.assertEqual(cola.decidir(None, "T-PC4-02", d, c), "FIN límite alcanzado")

    def test_integrada_en_main_cuenta_como_hecha_en_modo_backend(self):
        # T-PC4-02 (2026-12-15): el merge estaba en main pero su ESTADO.md decía «F7 — integrando»;
        # la cola la volvía a ofrecer y la corrida se trababa.
        c = ctx(salvo={"T-PC4-03": "frontend"})
        c["integradas"] = {"T-PC4-02"}
        self.assertEqual(cola.decidir("c1", "PC-4", vacio(), c), "T-PC4-07")
        # En modo completo el merge del backend no alcanza: falta la pantalla.
        comp = ctx(modo="completo", salvo={"T-PC4-03": "persona"}, diseno={"T-PC4-02": "aprobado"})
        comp["integradas"] = {"T-PC4-02"}
        self.assertEqual(cola.decidir(None, "PC-4", vacio(), comp), "T-PC4-02")

    def test_espera_por_migracion_se_destraba_sola(self):
        # T-PC4-08 (2026-12-15) esperaba la 0036 de T-PC4-07; sin el desbloqueo la cola decía «FIN bloqueadas para el Dueño».
        for motivo in ("espera la migración 0036 de T-PC4-07 (el runner no admite huecos); integrar después",
                       "espera migración 0036 de T-PC4-07 (runner exige contiguas)"):
            d = vacio()
            d["cola"]["bloqueadas"] = {"T-PC4-08": motivo}
            c = ctx(hechas=("T-PC4-02", "T-PC4-07"), salvo={"T-PC4-03": "frontend"})
            self.assertTrue(cola.decidir(None, "PC-4", d, c).startswith("FIN bloqueadas"), motivo)
            c["migraciones"] = {"0035", "0036"}
            self.assertEqual(cola.decidir("c1", "PC-4", d, c), "T-PC4-08", motivo)
            self.assertNotIn("T-PC4-08", d["cola"]["bloqueadas"])
        # Una pregunta para el Dueño no se destraba por una migración.
        d = vacio()
        d["cola"]["bloqueadas"] = {"T-PC4-08": "motivo D: ¿la nota la ve el Cajero? (cita la migración 0036)"}
        c = ctx(hechas=("T-PC4-02", "T-PC4-07"), salvo={"T-PC4-03": "frontend"})
        c["migraciones"] = {"0036"}
        cola.decidir(None, "PC-4", d, c)
        self.assertIn("T-PC4-08", d["cola"]["bloqueadas"])

    def test_espera_por_otra_tarea_se_destraba_sola(self):
        # T-PC5-02/03 (2026-12-15): bloqueadas «motivo B … de T-PC5-01»; T-PC5-01 entró a main a las 07:14
        # y la corrida terminó a las 10:44 con «FIN bloqueadas para el Dueño».
        for motivo in ("motivo B: necesita la tabla de ofertas de T-PC5-01 (desbloquear cuando T-PC5-01 esté en main)",
                       "B: necesita el dominio de T-PC5-01",
                       "espera T-PC5-01: usa su tabla oferta"):
            d = vacio()
            d["cola"]["bloqueadas"] = {"T-PC5-12": motivo}
            c = ctx(nivel=4, hechas=PC4 + ("T-PC4-03", "T-PC5-06"), tags=("etapa-pc-2", "etapa-pc-3", "backend-pc-4"))
            d["cola"]["tomadas"]["T-PC5-01"] = {"carril": "c2", "estado": "activa", "fecha": ""}
            self.assertTrue(cola.decidir("c1", "PC-5", d, c).startswith("ESPERAR"), motivo)
            self.assertIn("T-PC5-12", d["cola"]["bloqueadas"], motivo)
            c["integradas"] = {"T-PC5-01"}  # su merge llegó a main
            self.assertEqual(cola.decidir("c1", "PC-5", d, c), "T-PC5-12", motivo)
            self.assertNotIn("T-PC5-12", d["cola"]["bloqueadas"], motivo)
        # Las preguntas al Dueño no se destraban aunque nombren una tarea ya hecha.
        for motivo in ("motivo G: propuesta 0038 al maestro (ver T-PC5-01)", "plan para aprobar", "motivo D: ¿como en T-PC5-01?"):
            d = vacio()
            d["cola"]["bloqueadas"] = {"T-PC5-12": motivo}
            c = ctx(nivel=4, hechas=PC4 + ("T-PC4-03", "T-PC5-01", "T-PC5-06"), tags=("etapa-pc-2", "etapa-pc-3", "backend-pc-4"))
            cola.decidir(None, "PC-5", d, c)
            self.assertIn("T-PC5-12", d["cola"]["bloqueadas"], motivo)
        # Un motivo B sin tarea nombrada sigue esperando al Dueño.
        d = vacio()
        d["cola"]["bloqueadas"] = {"T-PC5-12": "motivo B: falta código de otra tarea"}
        c = ctx(nivel=4, hechas=PC4 + ("T-PC4-03", "T-PC5-01", "T-PC5-06"), tags=("etapa-pc-2", "etapa-pc-3", "backend-pc-4"))
        self.assertTrue(cola.decidir(None, "PC-5", d, c).startswith("FIN bloqueadas para el Dueño"))

    def test_cierre_de_etapa_esperando_migracion_no_se_repite(self):
        # CIERRE-PC-4 (2026-12-15): esperaba la 0039 de T-PC5-01 y la cola se lo daba a c1 una y otra vez.
        d = vacio()
        c = ctx(nivel=4, hechas=PC4 + ("T-PC4-03",))
        self.assertEqual(cola.decidir("c1", "PC-5", d, c), "CIERRE-PC-4")
        self.assertEqual(cola.decidir("c2", "PC-5", d, c), "T-PC5-01")
        d["cola"]["bloqueadas"]["CIERRE-PC-4"] = "espera la migración 0039 de T-PC5-01"
        self.assertEqual(cola.decidir("c1", "PC-5", d, c), "T-PC5-06")  # c1 hace otra cosa mientras
        self.assertTrue(cola.decidir("c3", "PC-5", d, c).startswith("ESPERAR"))
        c["migraciones"] = {"0039"}
        self.assertEqual(cola.decidir("c3", "PC-5", d, c), "ESPERAR otras tareas o un cierre en curso")
        self.assertNotIn("CIERRE-PC-4", d["cola"]["bloqueadas"])
        # El cierre sigue siendo de c1: se lo devuelve cuando termina lo que tiene.
        del d["cola"]["tomadas"]["T-PC5-06"]
        self.assertEqual(cola.decidir("c1", "PC-5", d, c), "CIERRE-PC-4")

    def test_cierre_bloqueado_por_el_dueno_termina_la_corrida_con_aviso(self):
        d = vacio()
        c = ctx(nivel=3, hechas=PC4 + ("T-PC4-03",))
        self.assertEqual(cola.decidir("c1", "PC-5", d, c), "CIERRE-PC-4")
        d["cola"]["bloqueadas"]["CIERRE-PC-4"] = "motivo D: ¿apagar StarPOS?"
        self.assertEqual(cola.decidir(None, "PC-5", d, c), "FIN bloqueadas para el Dueño: CIERRE-PC-4")

    def test_dependencias_del_plan_real(self):
        deps = {t["id"]: t["deps"] for t in cola.leer_plan(PLAN)}
        self.assertEqual(deps["T-PC4-08"], {"T-PC4-02"})
        self.assertEqual(deps["T-PC5-12"], {"T-PC5-06"})


class Diseno(unittest.TestCase):
    PANTALLAS = {"T-PC4-02": "frontend", "T-PC4-03": "frontend", "T-PC4-07": "frontend", "T-PC4-08": "frontend"}

    def test_modo_diseno_reparte_las_pantallas_sin_diseno(self):
        d = vacio()
        c = ctx(modo="diseno", salvo=self.PANTALLAS, diseno={"T-PC4-02": "aprobado", "T-PC4-03": "para aprobar"})
        self.assertEqual(cola.decidir("c1", "PC-5", d, c), "T-PC4-07")
        self.assertEqual(cola.decidir("c2", "PC-5", d, c), "T-PC4-08")  # sin orden de etapas ni dependencias
        self.assertTrue(cola.decidir("c3", "PC-5", d, c).startswith("ESPERAR"))

    def test_modo_diseno_termina_avisando_lo_que_espera_al_dueno(self):
        todo = {i: "para aprobar" for i in self.PANTALLAS}
        self.assertEqual(cola.decidir(None, "PC-5", vacio(), ctx(modo="diseno", salvo=self.PANTALLAS, diseno=todo)),
                         "FIN diseños para aprobar (/pos:disenar): T-PC4-02, T-PC4-03, T-PC4-07, T-PC4-08")
        self.assertEqual(cola.decidir(None, "PC-5", vacio(), ctx(modo="diseno")), "FIN no hay pantallas sin diseño")

    def test_modo_frontend_solo_programa_lo_aprobado_por_el_dueno(self):
        d = vacio()
        c = ctx(modo="frontend", salvo=self.PANTALLAS, hechas=("T-PC4-06",), diseno={"T-PC4-03": "aprobado", "T-PC4-02": "para aprobar"})
        self.assertEqual(cola.decidir("c1", "PC-4", d, c), "T-PC4-03")
        self.assertTrue(cola.decidir("c2", "PC-4", d, c).startswith("ESPERAR"))
        d2 = vacio()
        nada = ctx(modo="frontend", salvo=self.PANTALLAS, hechas=("T-PC4-06",), diseno={"T-PC4-02": "para aprobar"})
        self.assertTrue(cola.decidir("c1", "PC-4", d2, nada).startswith("FIN pantallas sin diseño aprobado"))


    def test_tildada_por_error_con_pantalla_pendiente_se_ofrece_igual(self):
        # H2 de PC-5: T-PC5-09 quedó [x] con «cerrada salvo [Frontend]» y la cola nunca ofrecía su pantalla.
        c = ctx(modo="diseno", salvo={"T-PC4-07": "frontend"}, hechas=("T-PC4-07",))
        self.assertEqual(cola.decidir("c1", "PC-5", vacio(), c), "T-PC4-07")
        # en modo backend sigue contando como hecha
        b = ctx(salvo={"T-PC4-07": "frontend"}, hechas=("T-PC4-02", "T-PC4-07"))
        self.assertNotEqual(cola.decidir("c1", "PC-4", vacio(), b), "T-PC4-07")


class Notas(unittest.TestCase):
    CONTROL = "# Control\n\n## Para el Dueño\n\n## Bitácora\n"

    def test_no_repite_y_se_marcan_hechas(self):
        txt = cola.agregar_nota(self.CONTROL, "Para el Dueño", "Borrar a mano /tmp/mut-pc3-11-r2 (4,3 GB).", "2026-12-15 00:30")
        txt = cola.agregar_nota(txt, "Para el Dueño", "Borrar a mano /tmp/mut-pc3-11-r2 (4,3 GB).", "2026-12-15 00:44")
        self.assertEqual(txt.count("mut-pc3-11-r2"), 1)
        txt = cola.agregar_nota(txt, "Para el Dueño", "T-PC4-05: el motivo sale vacío.", "2026-12-15 00:50")
        txt, n = cola.nota_hecha(txt, "mut-pc3-11-r2", "2026-12-15 01:00")
        self.assertEqual(n, 1)
        dueno = txt.split("## Para el Dueño")[1].split("## Bitácora")[0]
        self.assertNotIn("mut-pc3-11-r2", dueno)
        self.assertIn("T-PC4-05", dueno)
        self.assertIn("(resuelta 2026-12-15 01:00)", txt.split("## Bitácora")[1])


class Autonomia(unittest.TestCase):
    def test_reglas_por_nivel(self):
        r = {n: autonomia.reglas(dict(autonomia.DEFECTO, nivel=n)) for n in (1, 2, 3, 4)}
        self.assertEqual([r[n]["corrida"] for n in (1, 2, 3, 4)], [False, True, True, True])
        self.assertEqual([r[n]["plan"] for n in (1, 2, 3, 4)], ["dueno", "dueno", "delegado", "delegado"])
        self.assertEqual([r[n]["tag_etapa"] for n in (1, 2, 3, 4)], ["dueno", "dueno", "dueno", "delegado"])
        self.assertEqual([r[n]["adelanta_etapa"] for n in (1, 2, 3, 4)], [False, False, False, True])

    def test_poner_valida_y_guarda(self):
        with tempfile.TemporaryDirectory() as tmp:
            os.environ["POS_AUTONOMIA_ARCHIVO"] = str(Path(tmp) / "autonomia.json")
            try:
                autonomia.guardar("nivel", "4")
                autonomia.guardar("limite", "pc-6")
                autonomia.guardar("hora_corte", "07:30")
                d = autonomia.cargar()
                self.assertEqual((d["nivel"], d["limite"], d["hora_corte"], d["modo"]), (4, "PC-6", "07:30", "backend"))
                autonomia.guardar("hora_corte", "no")
                self.assertEqual(autonomia.cargar()["hora_corte"], "")
                for campo, valor in (("nivel", "5"), ("limite", "PC-9"), ("modo", "todo"), ("hora_corte", "25:00")):
                    with self.assertRaises(SystemExit):
                        autonomia.guardar(campo, valor)
                self.assertEqual(json.loads(Path(os.environ["POS_AUTONOMIA_ARCHIVO"]).read_text())["nivel"], 4)
            finally:
                del os.environ["POS_AUTONOMIA_ARCHIVO"]


class FrenoDeComandos(unittest.TestCase):
    def test_en_un_carril_bloquea_lo_destructivo(self):
        for c in ("git push", "git -C ../pos push origin main", "git reset --hard HEAD~1", "git clean -fd", "git rebase main",
                  "git branch -D tarea/T-PC4-02", "git checkout -- a.go", "git restore a.go", "git switch main",
                  "rm -rf dist", "rm -fr dist", "cd x && sudo apt install y"):
            self.assertIsNotNone(proteger_bash.motivo(c, True), c)

    def test_en_un_carril_deja_pasar_lo_normal(self):
        for c in ("git commit -m 'no hago git push'", "git stash push", "git switch --detach main", "git switch -c tarea/T-PC4-02 main",
                  "git -C ../pos merge --no-ff tarea/T-PC4-02 -m 'Merge'", "rm -f a.log", "git branch -d tarea/T-PC4-02",
                  "cat <<'EOT' > a.md\nnunca git push ni rm -rf\nEOT", "make test"):
            self.assertIsNone(proteger_bash.motivo(c, True), c)

    def test_en_un_carril_nada_en_rutas_fijas_de_tmp(self):
        # /tmp/mut-pc3-11-r2 (4,3 GB) y /tmp/auditpc5b quedaron para siempre fuera de la carpeta de la iteración.
        for c in ("cp -r backend /tmp/mutdir", "go test ./... > /tmp/maketest-pc5.log", "mkdir -p /tmp/auditpc5b", "cd /tmp/x && ls"):
            self.assertIsNotNone(proteger_bash.motivo(c, True), c)
        for c in ('cp -r backend "$TMPDIR/mutdir"', "go test ./... > $TMPDIR/test.log", "ls /tmp", "df -h /tmp",
                  "cat /tmp/claude-1000/x", "cola.py nota Bitácora 'borrar /tmp/x a mano'",
                  'scripts/agentes/borrar-tmp.sh "$TMPDIR/mut"'):
            self.assertIsNone(proteger_bash.motivo(c, True), c)
        self.assertIsNone(proteger_bash.motivo("cp a /tmp/x", False))  # con el Dueño no se frena


class BorrarTmp(unittest.TestCase):
    """scripts/agentes/borrar-tmp.sh: lo único que borra recursivo en un carril, y solo adentro de $TMPDIR."""

    def setUp(self):
        self.raiz = Path(tempfile.mkdtemp())
        self.base = self.raiz / "pos-tmp"
        self.tmp = self.base / "c2" / "20261215-iter-4"
        (self.tmp / "mut" / "sub").mkdir(parents=True)
        (self.tmp / "mut" / "sub" / "a.go").write_text("x")
        (self.tmp / "mut" / "sub").chmod(0o555)  # como el caché de módulos de Go
        self.afuera = self.raiz / "afuera"
        self.afuera.mkdir()
        (self.tmp / "enlace").symlink_to(self.afuera)

    def tearDown(self):
        import shutil
        for p in self.raiz.rglob("*"):
            if p.is_dir() and not p.is_symlink():
                p.chmod(0o755)
        shutil.rmtree(self.raiz)

    def correr(self, *rutas, tmpdir=None):
        import subprocess
        env = dict(os.environ, POS_TMP_BASE=str(self.base), TMPDIR=str(tmpdir or self.tmp))
        return subprocess.run(["bash", str(AQUI / "borrar-tmp.sh"), *rutas], env=env, capture_output=True, text=True).returncode

    def test_borra_adentro_aunque_sea_de_solo_lectura(self):
        self.assertEqual(self.correr(str(self.tmp / "mut")), 0)
        self.assertFalse((self.tmp / "mut").exists())

    def test_rechaza_lo_de_afuera_sin_borrar_nada(self):
        for rutas in ([str(self.afuera)], [str(self.tmp)], [str(self.tmp) + "/"], [str(self.tmp / "..")],
                      [str(self.tmp / "enlace")], [str(self.tmp / "mut"), str(self.afuera)], []):
            self.assertEqual(self.correr(*rutas), 2, rutas)
            self.assertTrue((self.tmp / "mut").exists(), rutas)
            self.assertTrue(self.afuera.exists(), rutas)

    def test_rechaza_un_tmpdir_que_no_es_de_una_iteracion(self):
        self.assertEqual(self.correr(str(self.afuera / "x"), tmpdir=self.afuera), 2)
        self.assertEqual(self.correr(str(self.base / "c2" / "x"), tmpdir=self.base / "c2"), 2)

    def test_fuera_de_un_carril_solo_frena_las_esperas_colgadas(self):
        self.assertIsNone(proteger_bash.motivo("git push", False))
        self.assertIsNotNone(proteger_bash.motivo('until ! pgrep -f "playwright test"; do sleep 5; done', False))
        self.assertIsNotNone(proteger_bash.motivo("pkill -f playwright", False))
        self.assertIsNone(proteger_bash.motivo("pgrep -f playwright", False))


class Revision(unittest.TestCase):
    """revision.py: una tarea con código no entra a main sin F4 (T-PC5-05, 07, 08 y 11, 2026-12-15)."""

    def test_pide_alcance_y_datos_segun_lo_que_cambia(self):
        go, mig = ["backend/internal/pos/a.go"], ["backend/internal/pos/a.go", "backend/migrations/0046_x.sql"]
        self.assertEqual(revision.faltan(go, ""), {"alcance"})
        self.assertEqual(revision.faltan(go, "Revisores: ninguno (solo el carril)"), {"alcance"})
        self.assertEqual(revision.faltan(go, "Sin revisión de alcance; pruebas en verde"), {"alcance"})
        self.assertEqual(revision.faltan(go, "# Revisión\n\nRevisores: alcance, dinero\n"), set())
        self.assertEqual(revision.faltan(go, "- **Revisores (ronda 1):** `revisor-alcance`, `revisor-pruebas`"), set())
        self.assertEqual(revision.faltan(mig, "Revisores: alcance"), {"datos"})
        self.assertEqual(revision.faltan(mig, "Revisores: alcance, datos"), set())

    def test_dinero_pagos_fiscal_y_permisos_piden_su_especialista(self):
        for ruta, roles in (("shared/dinero/a.go", {"dinero", "pruebas"}), ("pagos/servicio/a.go", {"pagos", "pruebas"}),
                            ("fiscal/wsfe/a.go", {"fiscal", "pruebas"}), ("shared/permisos/a.go", {"seguridad"})):
            self.assertEqual(revision.faltan([f"backend/internal/{ruta}"], "Revisores: alcance"), roles)
        self.assertEqual(revision.faltan(["backend/internal/pagos/a_test.go"], "Revisores: alcance"), set())

    def test_sin_codigo_no_hace_falta(self):
        self.assertIsNone(revision.faltan(["docs/tareas/T-PC6-01/ESTADO.md", "CHANGELOG.md"], ""))


class Integrar(unittest.TestCase):
    """carril.sh integrar en un repositorio temporal, con los scripts y el hook de pre-commit de verdad."""

    def setUp(self):
        self._d = tempfile.TemporaryDirectory()
        self.raiz = Path(self._d.name) / "pos"
        self.carril = Path(self._d.name) / "pos-c1"
        self.raiz.mkdir()
        # Dentro de un hook de git, GIT_DIR e índice apuntan al repositorio real: nunca heredarlos.
        self.env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
        self.env.update(GIT_AUTHOR_NAME="p", GIT_AUTHOR_EMAIL="p@p", GIT_COMMITTER_NAME="p", GIT_COMMITTER_EMAIL="p@p",
                        GIT_CONFIG_GLOBAL=os.devnull, POS_INTEGRAR_PRUEBA="true")
        self.git("init", "-q", "-b", "main")
        agentes = self.raiz / "scripts" / "agentes"
        agentes.mkdir(parents=True)
        for f in AQUI.glob("*.*"):
            if f.suffix in (".py", ".sh"):
                shutil.copy2(f, agentes / f.name)
        shutil.copytree(AQUI.parents[1] / ".agents" / "config", self.raiz / ".agents" / "config")
        self.poner("docs/PLAN_IMPLEMENTACION.md", "- [ ] **T-PC5-07 Mermas.** RF-51.\n")
        self.poner("docs/notas.md", "De main: la migración 0002 va a ser otra.\n")
        self.poner("backend/migrations/0001_inicial.sql", "CREATE TABLE a (id INTEGER);\n")
        self.commit("Docs: base")
        # Solo los guardarraíles: la copia no tiene adaptadores generados que comparar.
        hook = self.raiz / ".git" / "hooks" / "pre-commit"
        hook.parent.mkdir(exist_ok=True)
        hook.write_text("#!/bin/sh\nexec python3 -B scripts/agentes/guardarrailes.py --staged\n")
        hook.chmod(0o755)
        self.git("worktree", "add", "-q", "-b", "tarea/T-PC5-07", str(self.carril), "main")

    def tearDown(self):
        self._d.cleanup()

    def correr(self, *cmd, cwd=None):
        return subprocess.run(cmd, cwd=cwd or self.raiz, env=self.env, capture_output=True, text=True)

    def git(self, *args, cwd=None):
        r = self.correr("git", *args, cwd=cwd)
        self.assertEqual(r.returncode, 0, r.stdout + r.stderr)
        return r.stdout

    def poner(self, ruta, texto, base=None):
        p = (base or self.raiz) / ruta
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(texto, encoding="utf-8")

    def commit(self, msj, cwd=None):
        self.git("add", "-A", cwd=cwd)
        self.git("commit", "-q", "-m", msj, cwd=cwd)

    def integrar(self):
        return self.correr("bash", "scripts/agentes/carril.sh", "integrar", "tarea/T-PC5-07", "Merge T-PC5-07: mermas", cwd=self.carril)

    def tarea(self, revisores="alcance, datos"):
        """Dos migraciones en la rama (0002 y 0003) con citas, más la revisión."""
        self.poner("backend/migrations/0002_merma.sql", "-- migración 0002 (ADR 0002)\nCREATE TABLE merma (id INTEGER);\n", self.carril)
        self.poner("backend/migrations/0003_consumo.sql", "CREATE TABLE consumo (id INTEGER);\n", self.carril)
        self.poner("backend/migrations/merma_test.go", "// 0002_merma.sql y 0003_consumo.sql\n"
                   "q := \"version = 2 AND nombre = '0002_merma.sql'\"\nif n >= \"0003\" {}\n", self.carril)
        self.poner("backend/internal/pos/cupon_test.go", "Cupon: \"0002\"\n", self.carril)
        self.poner("docs/tareas/T-PC5-07/02-plan.md", "Migración 0002 y migración 0003; ver ADR 0003.\n", self.carril)
        self.poner("docs/notas.md", "De main: la migración 0002 va a ser otra.\nDe la rama: migración 0002.\n", self.carril)
        if revisores:
            self.poner("docs/tareas/T-PC5-07/04-revision.md", f"# Revisión\n\nRevisores: {revisores}\n", self.carril)
        self.commit("T-PC5-07: mermas", self.carril)

    def leer(self, ruta):
        return self.git("show", f"main:{ruta}")

    def test_dos_tareas_con_el_mismo_numero_entran_sin_esperarse(self):
        self.tarea()
        self.poner("backend/migrations/0002_sinonimo.sql", "CREATE TABLE sinonimo (id INTEGER);\n")
        self.poner("docs/otra.md", "La migración 0002 es la de sinónimos.\n")
        self.commit("T-PC5-11: sinónimos")
        r = self.integrar()
        self.assertEqual(r.returncode, 0, r.stdout + r.stderr)
        self.assertIn("0002 → 0003, 0003 → 0004", r.stdout)
        sql = [l for l in self.git("ls-tree", "--name-only", "main", "backend/migrations/").split() if l.endswith(".sql")]
        self.assertEqual([Path(l).name for l in sql], ["0001_inicial.sql", "0002_sinonimo.sql", "0003_merma.sql", "0004_consumo.sql"])
        self.assertIn("-- migración 0003 (ADR 0002)\n", self.leer("backend/migrations/0003_merma.sql"))
        self.assertEqual(self.leer("backend/migrations/merma_test.go"), "// 0003_merma.sql y 0004_consumo.sql\n"
                         "q := \"version = 3 AND nombre = '0003_merma.sql'\"\nif n >= \"0004\" {}\n")
        self.assertEqual(self.leer("docs/tareas/T-PC5-07/02-plan.md"), "Migración 0003 y migración 0004; ver ADR 0003.\n")
        # Lo que no es de la rama o no es una migración queda igual.
        self.assertEqual(self.leer("docs/notas.md"), "De main: la migración 0002 va a ser otra.\nDe la rama: migración 0003.\n")
        self.assertEqual(self.leer("docs/otra.md"), "La migración 0002 es la de sinónimos.\n")
        self.assertEqual(self.leer("backend/internal/pos/cupon_test.go"), "Cupon: \"0002\"\n")

    def test_sin_choque_no_renumera(self):
        self.tarea()
        r = self.integrar()
        self.assertEqual(r.returncode, 0, r.stdout + r.stderr)
        self.assertNotIn("renumeradas", r.stdout)
        self.leer("backend/migrations/0003_consumo.sql")

    def test_si_renumera_y_make_test_falla_no_integra(self):
        self.tarea()
        self.poner("backend/migrations/0002_sinonimo.sql", "CREATE TABLE sinonimo (id INTEGER);\n")
        self.commit("T-PC5-11: sinónimos")
        antes = self.git("rev-parse", "main")
        self.env["POS_INTEGRAR_PRUEBA"] = "false"
        self.assertEqual(self.integrar().returncode, 5)
        self.assertEqual(self.git("rev-parse", "main"), antes)

    def test_cierra_huecos_aunque_se_repita_la_descripcion_y_vuelve_a_probar(self):
        for n in (3, 4):
            self.poner(f"backend/migrations/000{n}_x.sql", f"CREATE TABLE x{n} (id INTEGER);\n", self.carril)
        self.poner("docs/tareas/T-PC5-07/04-revision.md", "Revisores: alcance, datos\n", self.carril)
        self.commit("T-PC5-07: mermas", self.carril)
        self.env["POS_INTEGRAR_PRUEBA"] = "false"  # main no se movió, pero cambió un número: se prueba igual
        self.assertEqual(self.integrar().returncode, 5)
        self.env["POS_INTEGRAR_PRUEBA"] = "true"
        self.assertEqual(self.integrar().returncode, 0)
        self.assertEqual(self.leer("backend/migrations/0002_x.sql"), "CREATE TABLE x3 (id INTEGER);\n")
        self.assertEqual(self.leer("backend/migrations/0003_x.sql"), "CREATE TABLE x4 (id INTEGER);\n")

    def test_sube_main_al_integrar(self):
        remoto = Path(self._d.name) / "remoto.git"
        self.git("init", "-q", "--bare", "-b", "main", str(remoto))
        self.git("remote", "add", "origin", str(remoto))
        self.tarea()
        r = self.integrar()
        self.assertEqual(r.returncode, 0, r.stdout + r.stderr)
        self.assertEqual(self.git("rev-parse", "main", cwd=remoto), self.git("rev-parse", "main"))
        self.assertEqual(self.git("branch", "--format=%(refname:short)", cwd=remoto).split(), ["main"])

    def test_si_no_puede_subir_main_integra_igual(self):
        self.git("remote", "add", "origin", str(Path(self._d.name) / "no-existe.git"))
        self.tarea()
        r = self.integrar()
        self.assertEqual(r.returncode, 0, r.stdout + r.stderr)
        self.assertIn("No se pudo subir main", r.stderr)
        self.leer("backend/migrations/0002_merma.sql")

    def test_sin_revision_no_integra(self):
        self.tarea(revisores="")
        antes = self.git("rev-parse", "main")
        r = self.integrar()
        self.assertEqual(r.returncode, 7, r.stdout + r.stderr)
        self.assertIn("alcance, datos", r.stderr)
        self.assertEqual(self.git("rev-parse", "main"), antes)

    def test_una_migracion_de_main_sigue_sin_poder_renombrarse(self):
        self.env["POS_RENUMERAR"] = "1"
        self.git("mv", "backend/migrations/0001_inicial.sql", "backend/migrations/0009_inicial.sql", cwd=self.carril)
        self.assertNotEqual(self.correr("git", "commit", "-q", "-m", "x", cwd=self.carril).returncode, 0)


class TemporalesEnMemoria(unittest.TestCase):
    def test_usa_la_memoria_limpia_al_salir_y_conserva_el_codigo(self):
        with tempfile.TemporaryDirectory() as base:
            env = {k: v for k, v in os.environ.items() if k not in ("CI", "POS_TMP_DISCO")} | {"POS_TMP_MEMORIA": base}
            cmd = ["bash", str(AQUI / "tmp-rapido.sh"), "bash", "-c", 'echo "$TMPDIR $GOTMPDIR"; touch "$TMPDIR/x"; exit 3']
            r = subprocess.run(cmd, env=env, capture_output=True, text=True)
            self.assertEqual(r.returncode, 3)
            if shutil.disk_usage(base).free > 3 * 2**30:
                tmp, gotmp = r.stdout.split()
                self.assertTrue(tmp.startswith(base + "/pos-test."), r.stdout)
                self.assertEqual(gotmp, tmp)  # t.TempDir() de Go sale de GOTMPDIR
            self.assertEqual(os.listdir(base), [])


class PluginAlDia(unittest.TestCase):
    """plugin-al-dia.sh con un «claude» falso: compara contenido, no versión."""

    def setUp(self):
        self._d = tempfile.TemporaryDirectory()
        d = Path(self._d.name)
        self.copia, self.fuente = d / "cache", AQUI.parents[1] / "plugins" / "pos"
        shutil.copytree(self.fuente, self.copia)
        (d / "cfg" / "plugins").mkdir(parents=True)
        (d / "cfg" / "plugins" / "installed_plugins.json").write_text(
            json.dumps({"plugins": {"pos@pos-local": [{"scope": "user", "installPath": str(self.copia)}]}}))
        self.llamadas = d / "llamadas"
        (d / "bin").mkdir()
        self.claude = d / "bin" / "claude"
        self.env = dict(os.environ, CLAUDE_CONFIG_DIR=str(d / "cfg"), PATH=f"{d / 'bin'}:{os.environ['PATH']}")

    def tearDown(self):
        self._d.cleanup()

    def correr(self, instala=True):
        copiar = f'[ "$2" = install ] && cp -r "{self.fuente}/." "{self.copia}/"' if instala else "true"
        self.claude.write_text(f'#!/bin/sh\necho "$*" >> "{self.llamadas}"\n{copiar}\nexit 0\n')
        self.claude.chmod(0o755)
        return subprocess.run(["bash", str(AQUI / "plugin-al-dia.sh")], env=self.env, capture_output=True, text=True).returncode

    def test_igual_no_toca_nada(self):
        self.assertEqual(self.correr(), 0)
        self.assertFalse(self.llamadas.exists())

    def test_distinto_reinstala(self):
        (self.copia / "hooks" / "proteger_bash.py").unlink()
        self.assertEqual(self.correr(), 0)
        self.assertIn("plugin install pos@pos-local", self.llamadas.read_text())
        self.assertTrue((self.copia / "hooks" / "proteger_bash.py").exists())

    def test_si_no_puede_avisa_con_error(self):
        (self.copia / "hooks" / "proteger_bash.py").unlink()
        self.assertEqual(self.correr(instala=False), 1)


if __name__ == "__main__":
    unittest.main()
