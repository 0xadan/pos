#!/usr/bin/env python3
"""Pruebas de la cola compartida, de la autonomía y del freno de comandos de los carriles.

Correr: make test-agentes  (python3 -B -m unittest discover -s scripts/agentes -p '*_test.py')
"""
from __future__ import annotations

import json
import os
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


if __name__ == "__main__":
    unittest.main()
