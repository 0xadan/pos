#!/usr/bin/env python3
"""Pruebas del kit de agentes: frenos de comandos y de ediciones, temporales en memoria y plugin al día.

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
RAIZ = AQUI.parents[1]
HOOKS = RAIZ / ".agents" / "adaptadores" / "claude" / "hooks"
sys.path.insert(0, str(HOOKS))

import proteger_bash  # noqa: E402


class FrenoDeComandos(unittest.TestCase):
    def test_frena_las_esperas_colgadas(self):
        self.assertIsNotNone(proteger_bash.motivo('until ! pgrep -f "playwright test"; do sleep 5; done'))
        self.assertIsNotNone(proteger_bash.motivo("pkill -f playwright"))

    def test_deja_pasar_lo_normal(self):
        for c in ("pgrep -f playwright", "make test", "git commit -m 'nunca pkill -f'", "cat <<'EOT' > a.md\npkill -f x\nEOT"):
            self.assertIsNone(proteger_bash.motivo(c), c)


class FrenoDeEdiciones(unittest.TestCase):
    """proteger.py contra este repositorio: solo pregunta, no escribe nada."""

    def salida(self, ruta):
        entrada = json.dumps({"cwd": str(RAIZ), "tool_input": {"file_path": str(RAIZ / ruta)}})
        env = {k: v for k, v in os.environ.items() if k not in ("POS_DOC_APROBADO", "POS_REPO")} | {"CLAUDE_PROJECT_DIR": str(RAIZ)}
        return subprocess.run([sys.executable, "-B", str(HOOKS / "proteger.py")], input=entrada, env=env, capture_output=True, text=True).returncode

    def test_bloquea_lo_que_no_se_edita(self):
        migracion = sorted((RAIZ / "backend" / "migrations").glob("0001_*.sql"))[0].relative_to(RAIZ).as_posix()
        for ruta in ("docs/analisis-funcional.md", migracion, "secretos/clave-datos", "AGENTS.md", "plugins/pos/hooks/proteger.py"):
            self.assertEqual(self.salida(ruta), 2, ruta)

    def test_deja_editar_lo_demas(self):
        for ruta in ("backend/internal/pos/nuevo.go", "backend/migrations/9999_nueva.sql", "frontend/src/App.svelte", ".agents/ORQUESTADOR.md"):
            self.assertEqual(self.salida(ruta), 0, ruta)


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
