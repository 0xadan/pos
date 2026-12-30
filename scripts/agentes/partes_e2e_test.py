#!/usr/bin/env python3
"""partes_e2e.py: ninguna spec se pierde ni se repite, y las partes tardan parecido."""
import json
import tempfile
import unittest
from pathlib import Path

import partes_e2e as p


class Repartir(unittest.TestCase):
    def test_todas_las_specs_del_repo_una_sola_vez_y_en_orden(self):
        todas, d = p.specs(), json.loads(p.DURACIONES.read_text(encoding="utf-8"))
        self.assertGreater(len(todas), 100)
        for n in (1, 2, 3, 4, 7):
            partes = p.repartir(todas, d, n)
            self.assertEqual(len(partes), n)
            self.assertEqual([s for parte in partes for s in parte], todas)

    def test_corta_por_duracion_y_no_por_cantidad(self):
        d = {"a": 1, "b": 1, "c": 1, "d": 1, "e": 4}
        self.assertEqual(p.repartir(list("abcde"), d, 2), [["a", "b", "c", "d"], ["e"]])

    def test_una_spec_sin_medir_entra_con_la_duracion_del_medio(self):
        self.assertEqual(p.repartir(list("abc"), {"a": 2, "c": 2}, 3), [["a"], ["b"], ["c"]])
        self.assertEqual(p.repartir(list("ab"), {}, 1), [["a", "b"]])

    def test_ninguna_parte_vacia(self):
        self.assertEqual(p.repartir(list("abc"), {"a": 100, "b": 0, "c": 0}, 3), [["a"], ["b"], ["c"]])
        with self.assertRaises(ValueError):
            p.repartir(["a"], {}, 2)

    def test_una_spec_que_quedaria_sin_correr_frena(self):
        for nombre in ("x.test.ts", "x.spec.js", "caja(2).spec.ts", "dos nombres.spec.ts"):
            with tempfile.TemporaryDirectory() as d:
                (Path(d) / "ayudas.ts").touch()
                (Path(d) / "bien.spec.ts").touch()
                self.assertEqual(p.specs(Path(d)), ["e2e/bien.spec.ts"])
                (Path(d) / nombre).touch()
                with self.assertRaises(ValueError, msg=nombre):
                    p.specs(Path(d))

    def test_medir_suma_las_pruebas_de_cada_spec(self):
        salida = (
            "  ✓    1 [chromium] › e2e/caja.spec.ts:19:1 › abre (caja) (4.2s)\n"
            "  ✘    2 [chromium] › e2e/caja.spec.ts:28:3 › grupo › cierra (800ms)\n"
            "  -    3 [chromium] › e2e/caja.spec.ts:40:1 › salteada\n"
            "  ✓    4 [chromium] › e2e/salud.spec.ts:9:1 › larga (1.1m)\n"
            "  2 passed (13.3m)\n")
        self.assertEqual(p.medir([salida]), {"e2e/caja.spec.ts": 5.0, "e2e/salud.spec.ts": 66.0})


if __name__ == "__main__":
    unittest.main()
