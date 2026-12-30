#!/usr/bin/env python3
"""Pruebas de suite.py: salida entera en un archivo, resumen y fallas en pantalla, código de salida igual."""
from __future__ import annotations

import os
import re
import stat
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

AQUI = Path(__file__).resolve().parent


class Suite(unittest.TestCase):
    def setUp(self):
        self._d = tempfile.TemporaryDirectory()

    def tearDown(self):
        self._d.cleanup()

    def correr(self, *cmd):
        env = dict(os.environ, TMPDIR=self._d.name)
        return subprocess.run([sys.executable, "-B", str(AQUI / "suite.py"), *cmd], env=env, capture_output=True, text=True)

    def imprime(self, texto, codigo=0):
        entrada = Path(self._d.name) / "entrada.txt"
        entrada.write_text(texto, encoding="utf-8")
        return self.correr("bash", "-c", f'cat "{entrada}"; exit {codigo}')

    def archivo(self, r):
        return Path(re.search(r"Salida completa: (\S+)", r.stdout).group(1))

    def test_guarda_todo_y_muestra_poco(self):
        r = self.imprime("".join(f"ok  \tpos/paquete{i}\t0.1s\n" for i in range(200)))
        self.assertEqual(r.returncode, 0)
        self.assertIn("OK", r.stdout)
        self.assertIn("200 paquetes de Go", r.stdout)
        self.assertLess(len(r.stdout.splitlines()), 10)
        self.assertEqual(len(self.archivo(r).read_text().splitlines()), 200)
        self.assertEqual(stat.S_IMODE(self.archivo(r).stat().st_mode), 0o600)

    def test_conserva_el_codigo_y_guarda_stderr(self):
        r = self.correr("bash", "-c", "echo por-error >&2; exit 7")
        self.assertEqual(r.returncode, 7)
        self.assertIn("FALLÓ (código 7)", r.stdout)
        self.assertIn("por-error", self.archivo(r).read_text())

    def test_falla_de_go_con_su_detalle(self):
        r = self.imprime("ok  \tpos/a\t0.1s\n--- FAIL: TestCobro (0.00s)\n    cobro_test.go:12: quería 100, dio 99\nFAIL\nFAIL\tpos/b\t0.2s\n", 1)
        self.assertEqual(r.returncode, 1)
        for t in ("--- FAIL: TestCobro", "quería 100, dio 99", "FAIL\tpos/b"):
            self.assertIn(t, r.stdout)
        self.assertNotIn("pos/a", r.stdout)

    def test_fallas_de_vitest_playwright_lint_y_python(self):
        casos = {
            "\x1b[31m FAIL \x1b[39m src/lib/a.test.ts > suma\nAssertionError: 1 != 2\n": "AssertionError: 1 != 2",
            "  1) [chromium] › e2e/caja.spec.ts:10:5 › cobra\n    Error: no apareció\n  1 failed\n": "Error: no apareció",
            "/x/a.ts\n  3:7  error  'b' is never used  no-unused-vars\n": "'b' is never used",
            "ERROR: test_x (m.T)\nTraceback\nValueError: roto\n": "ValueError: roto",
            "a.go:3:2: undefined: x\nmake: *** [Makefile:84: test] Error 1\n": "undefined: x",
        }
        for texto, esperado in casos.items():
            r = self.imprime(texto, 1)
            self.assertIn(esperado, r.stdout, texto)
            self.assertNotIn("\x1b", r.stdout)

    def test_make_no_tapa_una_falla_que_no_se_reconoce(self):
        r = self.imprime("".join(f"renglon {i}\n" for i in range(60)) + "algo raro se rompió\nmake: *** [Makefile:9: lint] Error 1\n", 2)
        self.assertIn("algo raro se rompió", r.stdout)

    def test_formatos_de_este_repo(self):
        relleno = "".join(f"renglon {i}\n" for i in range(60))
        for falla in ("FALLA instalar: sin permiso", "Archivos sin gofmt:\ninternal/pos/a.go", '123 WARNING "src/a.svelte" 1:2 "sin uso"', "/x/a.svelte:10:5\nWarn: sin uso"):
            r = self.imprime(falla + "\n" + relleno + "make: *** [Makefile:9: lint] Error 1\n", 2)
            for renglon in falla.splitlines():
                self.assertIn(renglon, r.stdout)

    def test_dice_en_que_archivo_esta_el_error_de_eslint(self):
        r = self.imprime("/x/src/a.ts\n  1:1  warning  algo\n  3:7  error  'b' is never used\n\n/x/src/c.ts\n  4:4  error  otro\n", 1)
        self.assertIn("/x/src/a.ts", r.stdout)
        self.assertEqual(r.stdout.count("/x/src/c.ts"), 1)

    def test_sin_falla_reconocida_muestra_el_final(self):
        r = self.imprime("".join(f"renglon {i}\n" for i in range(500)), 2)
        self.assertEqual(r.returncode, 2)
        self.assertIn("renglon 499", r.stdout)
        self.assertNotIn("renglon 100\n", r.stdout)

    def test_muchas_fallas_se_cortan_y_se_avisa(self):
        r = self.imprime("".join(f"--- FAIL: Test{i} (0.00s)\n    a_test.go:1: mal\n" for i in range(500)), 1)
        self.assertLess(len(r.stdout.splitlines()), 140)
        self.assertIn("renglones más", r.stdout)

    def test_si_pasa_no_llama_falla_a_un_nombre(self):
        r = self.imprime("--- FAIL: esto lo imprime una prueba que pasó\n      Tests  12 passed (12)\n")
        self.assertEqual(r.returncode, 0)
        self.assertNotIn("--- FAIL", r.stdout)
        self.assertIn("Tests  12 passed", r.stdout)

    def test_comando_que_no_existe_y_sin_comando(self):
        self.assertEqual(self.correr("no-existe-este-comando").returncode, 127)
        self.assertEqual(self.correr().returncode, 2)

    def test_muerto_por_una_senal(self):
        r = self.correr("bash", "-c", "kill -TERM $$")
        self.assertEqual(r.returncode, 143)


if __name__ == "__main__":
    unittest.main()
