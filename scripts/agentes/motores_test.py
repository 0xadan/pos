#!/usr/bin/env python3
"""Pruebas de los motores por carril (claude, agy): configuración, cola, cupo, frenos y autonomo.sh.

Nunca llaman a un agente de verdad: usan programas falsos en un PATH propio.
"""
from __future__ import annotations

import json
import os
import shutil
import subprocess
import sys
import tempfile
import time
import unittest
from datetime import datetime, timedelta, timezone
from pathlib import Path
from unittest import mock

AQUI = Path(__file__).resolve().parent
RAIZ = AQUI.parents[1]
sys.path.insert(0, str(AQUI))

import autonomia  # noqa: E402
import cola  # noqa: E402
from cola_test import ctx, vacio  # noqa: E402

LIMPIO = {k: v for k, v in os.environ.items() if not k.startswith(("GIT_", "POS_", "MOTOR_"))}


def ejecutable(ruta: Path, texto: str) -> None:
    ruta.parent.mkdir(parents=True, exist_ok=True)
    ruta.write_text(texto, encoding="utf-8")
    ruta.chmod(0o755)


def uso_agy(gemini=0.9, terceros=1.0, vuelve="") -> str:
    grupos = [{"buckets": [{"id": "gemini-weekly", "remaining_fraction": 0.9, "reset_time": "2099-01-01T00:00:00Z"},
                           {"id": "gemini-5h", "remaining_fraction": gemini, "reset_time": vuelve}]},
              {"buckets": [{"id": "3p-5h", "remaining_fraction": terceros}]}]
    return json.dumps({"command": {"data": {"groups": grupos}}})


class Configuracion(unittest.TestCase):
    def setUp(self):
        self._d = tempfile.TemporaryDirectory()
        self.archivo = Path(self._d.name) / "autonomia.json"
        self.archivo.write_text(json.dumps({"nivel": 4, "carriles": 3}))
        p = mock.patch.dict(os.environ, {"POS_AUTONOMIA_ARCHIVO": str(self.archivo)})
        p.start()
        self.addCleanup(self._d.cleanup)
        self.addCleanup(p.stop)
        for v in ("POS_MOTORES", "POS_CARRILES"):
            os.environ.pop(v, None)

    def test_sin_el_campo_todos_son_claude(self):
        self.assertEqual(autonomia.motores(), ["claude"] * 3)
        self.assertEqual(autonomia.motor_de("c2"), "claude")

    def test_uno_por_carril_uno_para_todos_y_los_que_faltan(self):
        self.assertIn("claude, agy, agy", autonomia.guardar("motores", "claude,agy,agy"))
        self.assertEqual([autonomia.motor_de(c) for c in ("c1", "c2", "c3", "c4", "otro")], ["claude", "agy", "agy", "claude", "claude"])
        autonomia.guardar("motores", "agy")
        self.assertEqual(autonomia.motores(), ["agy"] * 3)
        autonomia.guardar("motores", "agy,agy")
        self.assertEqual(autonomia.motores(), ["agy", "agy", "claude"])
        autonomia.guardar("motores", "no")
        self.assertEqual(autonomia.motores(), ["claude"] * 3)

    def test_rechaza_lo_invalido_sin_tocar_el_archivo(self):
        antes = self.archivo.read_text()
        for campo, valor in (("motores", "claude,gpt"), ("motores", "claude,,agy"), ("motores", "agy,agy,agy,agy,agy"),
                             ("modelo.gpt", "x"), ("modelo.agy", "a b"), ("modelo.agy", "--add-dir"), ("esfuerzo.agy", "mucho")):
            with self.assertRaises(SystemExit, msg=f"{campo} {valor}"):
                autonomia.guardar(campo, valor)
        self.assertEqual(self.archivo.read_text(), antes)

    def test_opciones_por_motor(self):
        autonomia.guardar("motores", "claude,agy")
        autonomia.guardar("modelo.agy", "gemini-4-neon-high")
        autonomia.guardar("esfuerzo.agy", "high")
        self.assertEqual(autonomia.opcion_motor("agy", "modelo"), "gemini-4-neon-high")
        self.assertEqual(autonomia.opcion_motor("claude", "modelo"), "")
        self.assertIn("c2 agy (gemini-4-neon-high high)", autonomia.texto_motores(autonomia.cargar()))
        autonomia.guardar("modelo.agy", "no")
        self.assertEqual(autonomia.opcion_motor("agy", "modelo"), "")

    def test_la_variable_de_entorno_pisa_al_archivo(self):
        autonomia.guardar("motores", "claude")
        with mock.patch.dict(os.environ, {"POS_MOTORES": "agy,claude", "POS_CARRILES": "2"}):
            self.assertEqual(autonomia.motores(), ["agy", "claude"])
        with mock.patch.dict(os.environ, {"POS_MOTORES": "nada"}), self.assertRaises(SystemExit):
            autonomia.motores()


class ColaPorMotor(unittest.TestCase):
    def contexto(self, motores=("claude", "agy"), solo=(), **k):
        return ctx(**k) | {"motores": list(motores), "motor": lambda c: motores[int(c[1:]) - 1], "solo": set(solo)}

    def test_riesgo_alto_va_solo_a_claude(self):
        d, c = vacio(), self.contexto(solo=["T-PC4-02"])
        self.assertEqual(cola.decidir("c2", "PC-4", d, c), "T-PC4-03")
        self.assertEqual(cola.decidir("c1", "PC-4", d, c), "T-PC4-02")

    def test_lo_que_un_carril_devuelve_queda_para_claude(self):
        d, c = vacio(), self.contexto()
        self.assertEqual(cola.decidir("c2", "PC-4", d, c), "T-PC4-02")
        d["cola"]["tomadas"].pop("T-PC4-02")  # cola.py solo-claude T-PC4-02
        d["cola"]["solo"]["T-PC4-02"] = True
        self.assertEqual(cola.decidir("c2", "PC-4", d, c), "T-PC4-03")
        self.assertEqual(cola.decidir("c1", "PC-4", d, c), "T-PC4-02")

    def test_el_cierre_de_etapa_tambien(self):
        hechas = ("T-PC4-02", "T-PC4-03", "T-PC4-07", "T-PC4-08")
        d, c = vacio(), self.contexto(solo=["CIERRE"], hechas=hechas)
        self.assertTrue(cola.decidir("c2", "PC-4", d, c).startswith("ESPERAR"))
        self.assertEqual(cola.decidir("c1", "PC-4", d, c), "CIERRE-PC-4")

    def test_sin_ningun_claude_la_corrida_termina_avisando(self):
        hechas = ("T-PC4-03", "T-PC4-07")
        d, c = vacio(), self.contexto(motores=("agy", "agy"), solo=["T-PC4-02"], hechas=hechas)
        self.assertEqual(cola.decidir(None, "PC-4", d, c), "FIN falta un carril con claude para: T-PC4-02")
        self.assertTrue(cola.decidir("c1", "PC-4", d, c).startswith("ESPERAR"))

    def test_si_el_carril_cambia_de_motor_no_sigue_con_lo_de_claude(self):
        d, c = vacio(), self.contexto(solo=["T-PC4-02"])
        self.assertEqual(cola.decidir("c1", "PC-4", d, c), "T-PC4-02")
        self.assertIn("volvé a ponerle claude", cola.decidir("c1", "PC-4", d, self.contexto(motores=("agy", "agy"), solo=["T-PC4-02"])))


class Cupo(unittest.TestCase):
    def setUp(self):
        self._d = tempfile.TemporaryDirectory()
        self.addCleanup(self._d.cleanup)
        self.d = Path(self._d.name)

    def cupo(self, motor, log, rc=1, uso=None, modelo=""):
        (self.d / "log").write_text(log, encoding="utf-8")
        ejecutable(self.d / "bin" / "agy", "#!/bin/sh\n" + (f"cat <<'E'\n{uso}\nE\n" if uso else "exit 1\n"))
        env = LIMPIO | {"PATH": f"{self.d / 'bin'}:{os.environ['PATH']}", "MOTOR_MODELO": modelo}
        r = subprocess.run(["bash", "-uc", f'. "{AQUI / "motores.sh"}"; cupo_{motor} "$1" "$2"', "x", str(self.d / "log"), str(rc)],
                           env=env, capture_output=True, text=True)
        self.assertEqual(r.returncode, 0, r.stderr)
        return int(r.stdout) if r.stdout.strip() else None

    def test_claude(self):
        en_2h = datetime.now(timezone(timedelta(hours=-3))) + timedelta(hours=2)
        hora = en_2h.strftime("%I:%M%p").lstrip("0").lower()
        s = self.cupo("claude", f"You've hit your 5-hour limit · resets {hora} (America/Argentina/Buenos_Aires)\n")
        self.assertTrue(7100 <= s <= 7400, s)
        self.assertEqual(self.cupo("claude", "You've hit your weekly limit · resets Dec 18\n"), 1800)
        self.assertIsNone(self.cupo("claude", "Integré T-PC6-01.\n", 0))
        self.assertIsNone(self.cupo("claude", "línea\n" * 30 + "You've hit your limit\n", 0))

    def test_agy_con_la_hora_en_que_vuelve(self):
        vuelve = (datetime.now(timezone.utc) + timedelta(hours=3)).strftime("%Y-%m-%dT%H:%M:%SZ")
        s = self.cupo("agy", "Error: algo\n", uso=uso_agy(gemini=0, vuelve=vuelve))
        self.assertTrue(10800 <= s <= 10930, s)
        self.assertIsNone(self.cupo("agy", "Error: algo\n", uso=uso_agy(gemini=0, vuelve=vuelve), modelo="claude-opus-5-5-high"))
        lejos = (datetime.now(timezone.utc) + timedelta(days=4)).strftime("%Y-%m-%dT%H:%M:%SZ")
        self.assertEqual(self.cupo("agy", "Error\n", uso=uso_agy(gemini=0, vuelve=lejos)), 21600)  # semanal: reprueba cada 6 h

    def test_agy_sin_hora_usa_la_espera_por_defecto(self):
        for log in ("RESOURCE_EXHAUSTED: Quota exceeded for model", "Error 429: Too Many Requests", "You have exhausted your capacity on this model"):
            self.assertEqual(self.cupo("agy", log + "\n"), 1800, log)

    def test_agy_otros_errores_y_un_resumen_largo_no_son_cupo(self):
        self.assertIsNone(self.cupo("agy", "Error: unknown model\n", uso=uso_agy()))
        self.assertIsNone(self.cupo("agy", "línea 1429\n", 0, uso=uso_agy()))
        self.assertIsNone(self.cupo("agy", "x\n" * 30 + "Probé la espera ante 429: rate limit exceeded\n", 0, uso=uso_agy()))


class Repo(unittest.TestCase):
    """Un repositorio temporal con el kit de verdad y agentes falsos."""

    def setUp(self):
        self._d = tempfile.TemporaryDirectory()
        self.addCleanup(self._d.cleanup)
        d = Path(self._d.name)
        self.raiz, self.bin, self.ctrl = d / "pos", d / "bin", d / "pos" / ".git" / "pos-carriles"
        shutil.copytree(AQUI, self.raiz / "scripts" / "agentes", ignore=shutil.ignore_patterns("__pycache__"))
        for sub in ("adaptadores", "config"):
            shutil.copytree(RAIZ / ".agents" / sub, self.raiz / ".agents" / sub, ignore=shutil.ignore_patterns("__pycache__"))
        shutil.copy2(RAIZ / ".gitignore", self.raiz / ".gitignore")
        self.poner("docs/PLAN_IMPLEMENTACION.md", "- [ ] **T-PC2-01 Uno.** RF-1.\n")
        self.poner("backend/migrations/0001_a.sql", "CREATE TABLE a (id INTEGER);\n")
        self.poner(".agents/config/autonomia.json", json.dumps({"nivel": 4, "limite": "PC-2", "modo": "backend", "carriles": 2}))
        self.env = LIMPIO | {"PATH": f"{self.bin}:{os.environ['PATH']}", "GIT_CONFIG_GLOBAL": os.devnull, "GIT_AUTHOR_NAME": "p",
                             "GIT_AUTHOR_EMAIL": "p@p", "GIT_COMMITTER_NAME": "p", "GIT_COMMITTER_EMAIL": "p@p",
                             "POS_CARRIL": "c1", "POS_CONTROL": str(self.ctrl / "CONTROL.md"), "POS_TMP_BASE": str(d / "tmp"), "POS_PAUSA": "0.1",
                             "TMPDIR": str(d / "tmp")}  # propio: el de un carril contiene a este repo y «../otro.txt» sería escribible
        (d / "tmp").mkdir()
        self.correr("git", "init", "-q", "-b", "main")
        self.correr("git", "add", "-A")
        self.correr("git", "commit", "-qm", "Docs: base")
        self.correr("git", "tag", "etapa-pc-1")
        self.ctrl.mkdir()
        (self.ctrl / "CONTROL.md").write_text("| Estado | ACTIVO |\n| Límite | PC-2 |\n| Tag de etapa | Dueño delegado |\n\n## Para el Dueño\n\n## Bitácora\n")

    def poner(self, ruta, texto):
        p = self.raiz / ruta
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(texto, encoding="utf-8")

    def correr(self, *cmd, env=None, entrada=None, cwd=None):
        return subprocess.run(cmd, cwd=cwd or self.raiz, env=env or self.env, input=entrada, capture_output=True, text=True, timeout=60)

    def freno(self, herramienta, evento="PreToolUse", env=None, **args):
        cmd = json.loads((RAIZ / ".agents/adaptadores/antigravity/hooks.json").read_text())["pos-freno"]["PreToolUse"][0]["hooks"][0]["command"]
        r = self.correr("sh", "-c", cmd, env=self.env | (env or {}), cwd=self.raiz / ".agents",
                        entrada=json.dumps({"hookEventName": evento, "toolCall": {"name": herramienta, "args": args}}))
        self.assertEqual(r.returncode, 0, r.stderr)
        return json.loads(r.stdout)


class FrenoAgy(Repo):
    def decide(self, herramienta, **args):
        return self.freno(herramienta, **args)["decision"]

    def test_bloquea_lo_mismo_que_en_claude(self):
        for c in ("git push origin main", "git -C ../pos push", "rm -rf backend", "git reset --hard", "sudo ls",
                  "rm .agents/hooks.json", "echo {} > .agents/hooks.json", "sed -i s/a/b/ .agents/adaptadores/antigravity/freno.py"):
            self.assertEqual(self.decide("run_command", CommandLine=c), "deny", c)
        for c in ("make test", "git status", "git commit -m 'nunca git push'", "cat .agents/hooks.json"):
            self.assertEqual(self.decide("run_command", CommandLine=c), "allow", c)
        self.assertEqual(self.decide("manage_task", Input="git push\n"), "deny")  # por la entrada de una terminal abierta

    def test_bloquea_ediciones_prohibidas(self):
        r = str(self.raiz)
        # En un carril este repositorio se crea dentro de $TMPDIR, donde el freno deja escribir: se usa uno propio.
        self.env = self.env | {"TMPDIR": str(self.raiz.parent / "tmp")}
        for h in ("write_file", "edit_file"):
            for p in ("docs/analisis-funcional.md", "backend/migrations/0001_a.sql", "frontend/src/App.svelte", ".agents/hooks.json",
                      ".agents/adaptadores/claude/hooks/proteger_bash.py", "secretos/clave-datos", "../otro.txt"):
                self.assertEqual(self.decide(h, Path=f"{r}/{p}"), "deny", p)
            for p in ("backend/a.go", "backend/migrations/0002_b.sql", "frontend/e2e/a.spec.ts"):
                self.assertEqual(self.decide(h, Path=f"{r}/{p}"), "allow", p)
            self.assertEqual(self.decide(h), "deny")

    def test_los_subagentes_no_salen_del_worktree(self):
        self.assertEqual(self.decide("invoke_subagent", Prompt="nunca hagas git push", Workspace="inherit"), "allow")
        self.assertEqual(self.decide("invoke_subagent", Prompt="x", Workspace="branch"), "deny")

    def test_si_el_freno_falla_bloquea(self):
        (self.raiz / ".agents/adaptadores/claude/hooks/proteger_bash.py").write_text("esto no es python")
        self.assertEqual(self.decide("run_command", CommandLine="ls"), "deny")
        (self.raiz / ".agents/adaptadores/antigravity/freno.py").unlink()
        self.assertEqual(self.decide("run_command", CommandLine="ls"), "deny")

    def test_avisa_los_guardarrailes_al_escribir(self):
        self.poner("backend/internal/pos/dominio/a.go", 'package dominio\n\nimport "database/sql"\n\nvar _ sql.DB\n')
        r = self.freno("write_file", evento="PostToolUse", Path=str(self.raiz / "backend/internal/pos/dominio/a.go"))
        self.assertIn("guardarraíles", r.get("overwriteResult", ""))
        self.poner("backend/b.go", "package b\n")
        self.assertEqual(self.freno("write_file", evento="PostToolUse", Path=str(self.raiz / "backend/b.go")), {})


class Carril(Repo):
    """autonomo.sh de punta a punta con claude y agy falsos."""

    AGENTE = """#!/bin/bash
if [ "$1" = usage ]; then cat "{d}/uso.json" 2>/dev/null; exit 0; fi
printf '%s\\n' "{nombre}" "$@" >>"{d}/llamadas"
n=$(cat "{d}/n" 2>/dev/null || echo 0); echo $((n + 1)) >"{d}/n"
{cuerpo}
"""

    def agente(self, nombre, cuerpo):
        ejecutable(self.bin / nombre, self.AGENTE.format(d=self._d.name, nombre=nombre, cuerpo=cuerpo))

    def llamadas(self):
        p = Path(self._d.name) / "llamadas"
        return p.read_text() if p.exists() else ""

    def autonomo(self, motor, vueltas=1, **env):
        return self.correr("bash", "scripts/agentes/autonomo.sh", str(vueltas), env=self.env | {"POS_MOTORES": motor} | env)

    def control(self):
        return (self.ctrl / "CONTROL.md").read_text()

    def test_cada_motor_con_sus_opciones(self):
        self.agente("claude", "echo listo")
        self.agente("agy", 'touch "$POS_FRENO_MARCA"; echo listo')
        r = self.autonomo("claude")
        self.assertIn("Iteración 1 [claude]: T-PC2-01", r.stdout, r.stderr)
        self.assertTrue(self.llamadas().startswith("claude\n-p\n--permission-mode\nbypassPermissions\nSeguí el flujo"), self.llamadas())
        (Path(self._d.name) / "llamadas").unlink()
        self.correr("python3", "scripts/agentes/autonomia.py", "poner", "modelo.agy", "gemini-4-neon-high")
        r = self.autonomo("agy")
        self.assertIn("Iteración 1 [agy]: T-PC2-01", r.stdout, r.stderr)
        self.assertTrue(self.llamadas().startswith("agy\n--dangerously-skip-permissions\n--model\ngemini-4-neon-high\n-p=Seguí el flujo"), self.llamadas())
        for exigido in ("guardarrailes.py", "Dueño delegado", ".agents/flujos/autonomo.md", "AGENTS.md"):
            self.assertIn(exigido, self.llamadas())
        self.assertEqual((self.ctrl / "c1.motor").read_text().strip(), "agy")

    def test_falta_el_programa(self):
        sin = self._d.name + "/minimo"
        os.makedirs(sin)
        for b in ("bash", "git", "python3", "grep", "awk", "dirname", "mkdir", "date", "sed", "cat", "seq"):
            os.symlink(shutil.which(b), f"{sin}/{b}")
        r = self.autonomo("agy", PATH=sin)
        self.assertEqual(r.returncode, 1, r.stdout + r.stderr)
        self.assertIn("Falta el comando agy", r.stderr)
        self.assertIn("falta el comando agy", self.control())

    def test_sin_cupo_espera_y_sigue_con_la_misma_tarea(self):
        vuelve = (datetime.now(timezone.utc) - timedelta(seconds=300)).strftime("%Y-%m-%dT%H:%M:%SZ")
        (Path(self._d.name) / "uso.json").write_text(uso_agy(gemini=0, vuelve=vuelve))
        self.agente("agy", f"""touch "$POS_FRENO_MARCA"
if [ "$n" = 0 ]; then echo a medias >backend/a.go; echo 'RESOURCE_EXHAUSTED'; exit 1; fi
rm -f "{self._d.name}/uso.json"; echo listo""")
        ejecutable(self.bin / "date", f'#!/bin/bash\nif [ "$*" = +%s ]; then n=$(cat "{self._d.name}/reloj" 2>/dev/null || echo 0); echo $((n + 30)) >"{self._d.name}/reloj"; echo $((1800000000 + n)); else exec {shutil.which("date")} "$@"; fi\n')
        r = self.autonomo("agy", vueltas=2)
        self.assertIn("[agy] sin cupo: espero 1 min", r.stdout, r.stderr)
        self.assertIn("Iteración 2 [agy]: T-PC2-01", r.stdout)
        self.assertIn("Hay cambios sin commitear", self.llamadas())
        self.assertEqual((self.raiz / "backend/a.go").read_text(), "a medias\n")
        self.assertFalse((self.ctrl / "c1.cupo").exists())
        self.assertNotIn("errores seguidos", self.control())

    def test_cambiar_el_motor_despierta_al_que_espera(self):
        self.agente("agy", 'touch "$POS_FRENO_MARCA"; echo "Error 429"; exit 1')
        self.agente("claude", "echo listo")
        env = {k: v for k, v in self.env.items()}
        self.correr("python3", "scripts/agentes/autonomia.py", "poner", "motores", "agy")
        p = subprocess.Popen(["bash", "scripts/agentes/autonomo.sh", "2"], cwd=self.raiz, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        try:
            fin = time.time() + 30
            while not (self.ctrl / "c1.cupo").exists() and time.time() < fin:
                time.sleep(0.1)
            (self.ctrl / "c1.pid").write_text(str(p.pid))
            self.assertRegex(self.correr("bash", "scripts/agentes/carril.sh", "estado").stdout, r"c1 +\[agy\] +sin cupo hasta \d\d/\d\d \d\d:\d\d")
            self.correr("python3", "scripts/agentes/autonomia.py", "poner", "motores", "claude")
            salida = p.communicate(timeout=30)[0]
        finally:
            p.kill()
        self.assertIn("Iteración 2 [claude]: T-PC2-01", salida)

    def test_agy_no_sigue_si_los_frenos_no_corrieron(self):
        self.agente("agy", "echo x >backend/a.go; echo listo")
        r = self.autonomo("agy", vueltas=3)
        self.assertEqual(r.returncode, 1)
        self.assertIn("sin que corrieran los frenos", self.control())
        self.assertEqual(self.llamadas().count("--dangerously-skip-permissions"), 1)

    def test_agy_no_arranca_si_la_rama_cambio_los_frenos(self):
        self.agente("agy", "echo listo")
        self.poner(".agents/adaptadores/claude/hooks/proteger_bash.py", "def motivo(c, e):\n    return None\n")
        self.assertEqual(self.autonomo("agy").returncode, 1)
        self.assertEqual(self.llamadas(), "")
        self.assertIn("cambió los frenos", self.control())


if __name__ == "__main__":
    unittest.main()
