"""Pruebas de trazabilidad.indexar_pruebas."""
import tempfile
import unittest
from pathlib import Path

import trazabilidad as t


class Indexar(unittest.TestCase):
    def test_no_cuenta_las_copias_de_claude(self):  # B-071
        with tempfile.TemporaryDirectory() as d:
            # La raíz puede estar ella misma dentro de .claude/worktrees: se mira la ruta relativa.
            raiz = Path(d) / ".claude" / "worktrees" / "carril"
            for rel in ("backend/a_test.go", ".claude/worktrees/vieja/backend/b_test.go"):
                p = raiz / rel
                p.parent.mkdir(parents=True)
                p.write_text("// RF-63\n", encoding="utf-8")
            self.assertEqual(t.indexar_pruebas(raiz).get("RF-63"), ["backend/a_test.go"])


if __name__ == "__main__":
    unittest.main()
