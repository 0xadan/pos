#!/usr/bin/env python3
"""Pruebas de estado.py: el tablero corto (--completo), la lista entera (--todas) y las propuestas sin resolver."""
from __future__ import annotations

import json
import os
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

AQUI = Path(__file__).resolve().parent
sys.path.insert(0, str(AQUI))

from _comun import sin_resolver  # noqa: E402

PLAN = """# Plan
- [x] **T-PC1-01 Esqueleto.** Lista.
- [x] **T-PC2-01 Cuentas.** Lista.
- [ ] **T-PC2-02 Terminal.** Falta. [Persona]
  *Acepta:* CP-01.
- [ ] **T-PC3-01 Facturas.** Falta.
- [x] **T-NUE-01 Suelta hecha.** Lista.
- [ ] **T-NUE-155 Suelta que falta.** La espera el Dueño.
"""


class TableroCorto(unittest.TestCase):
    def setUp(self):
        self._d = tempfile.TemporaryDirectory()
        self.raiz = Path(self._d.name)
        rutas = {"plan": "plan.md", "documento_maestro": "maestro.md", "registro_tareas": "tareas", "propuestas": "propuestas", "decisiones": "decisiones"}
        self.escribir(".agents/config/agentes.json", json.dumps({"rutas": rutas}))
        self.escribir("plan.md", PLAN)
        self.escribir("tareas/T-PC2-02/ESTADO.md", "Fase actual: F3\n- Próximo paso: probar\n")
        self.escribir("tareas/T-PC1-01/ESTADO.md", "Fase actual: cerrada\n")
        self.escribir("propuestas/0001-vieja.md", "# 0001. Vieja\n\n- Estado: aprobada\n")
        self.escribir("propuestas/0002-nueva.md", "# 0002. Nueva\n\n- Estado: pendiente (espera al Dueño)\n")
        self.escribir("decisiones/0003-duda.md", "# 0003. Duda\n\nFecha: hoy. Estado: propuesta.\n")

    def tearDown(self):
        self._d.cleanup()

    def escribir(self, ruta, texto):
        p = self.raiz / ruta
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(texto, encoding="utf-8")

    def correr(self, *args):
        r = subprocess.run([sys.executable, "-B", str(AQUI / "estado.py"), *args], env=dict(os.environ, POS_REPO=str(self.raiz)), capture_output=True, text=True)
        self.assertEqual(r.returncode, 0, r.stderr)
        return r.stdout

    def test_completo_muestra_solo_lo_que_falta(self):
        s = self.correr("--completo")
        self.assertNotIn("## PC-1", s)
        self.assertNotIn("T-PC1-01", s)
        self.assertNotIn("T-PC2-01", s)
        self.assertIn("## PC-2: 1/2", s)
        self.assertIn("→ [ ] T-PC2-02 Terminal [Persona]", s)
        self.assertIn("## PC-3: 0/1", s)
        self.assertIn("T-PC2-02: F3 — próximo: probar", s)
        self.assertIn("Próxima: T-PC2-02", s)
        self.assertIn("0002-nueva.md: pendiente (espera al Dueño)", s)
        self.assertIn("0003-duda.md: propuesta", s)
        self.assertNotIn("0001-vieja", s)
        self.assertIn("--todas", s)
        self.assertIn("[ ] T-NUE-155 Suelta que falta", s)
        self.assertNotIn("T-NUE-01", s)

    def test_todas_muestra_la_lista_entera(self):
        s = self.correr("--todas")
        for t in ("## PC-1: 1/1", "[x] T-PC1-01", "[x] T-PC2-01", "[ ] T-PC2-02", "[ ] T-PC3-01", "[x] T-NUE-01", "[ ] T-NUE-155"):
            self.assertIn(t, s)


class SinResolver(unittest.TestCase):
    def test_estados(self):
        with tempfile.TemporaryDirectory() as d:
            casos = {
                "0001-a.md": ("- Estado: **aprobada y aplicada** (hoy)", False),
                "0002-b.md": ("**Estado:** aceptada", False),
                "0003-c.md": ("- Estado: reemplazada por 0002", False),
                "0004-d.md": ("- Estado: pedida por el Dueño; programada", False),
                "0005-e.md": ("- Estado: esperando la aprobación del Dueño", True),
                "0006-f.md": ("Fecha: 2026-12-23. Estado: aceptada (delegación).", False),
                "0007-g.md": ("Sin renglón de estado", True),
                "0008-h.md": ("- Estado: propuesta", True),
                "README.md": ("- Estado: pendiente", False),
            }
            for n, (texto, _) in casos.items():
                (Path(d) / n).write_text(f"# {n}\n\n{texto}\n", encoding="utf-8")
            vistas = [n for n, _ in sin_resolver(Path(d))]
            self.assertEqual(vistas, [n for n, (_, falta) in sorted(casos.items()) if falta])


if __name__ == "__main__":
    unittest.main()
