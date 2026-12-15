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

    def test_fuera_de_un_carril_solo_frena_las_esperas_colgadas(self):
        self.assertIsNone(proteger_bash.motivo("git push", False))
        self.assertIsNotNone(proteger_bash.motivo('until ! pgrep -f "playwright test"; do sleep 5; done', False))
        self.assertIsNotNone(proteger_bash.motivo("pkill -f playwright", False))
        self.assertIsNone(proteger_bash.motivo("pgrep -f playwright", False))


if __name__ == "__main__":
    unittest.main()
