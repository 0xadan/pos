#!/usr/bin/env python3
"""pruebas-go.sh reparte cmd/server sin perder ni repetir pruebas y falla si falla cualquier parte."""
import os
import re
import subprocess
import tempfile
import unittest
from pathlib import Path

GUION = Path(__file__).with_name("pruebas-go.sh")
PRUEBAS = [f"Test{l}" for l in "ABCDEFG"] + ["ExampleX", "FuzzY"]

# go de mentira: lista las pruebas, anota con qué se lo llamó y falla si le toca la prueba (o el paquete) de FALLA.
GO = r"""#!/usr/bin/env bash
case "$1 $2" in
  "list ./...") printf 'pos/backend/cmd/server\npos/backend/cmd/server/otro\npos/backend/internal/pos\n'; exit ;;
esac
case " $* " in
  *" -list . ./cmd/server "*) [[ -z "${LISTA_CON:-}" || "$*" == *"$LISTA_CON"* ]] || exit 9
    printf '%s\n' $PRUEBAS BenchmarkZ 'ok   pos/backend/cmd/server 0.1s'; exit "${FALLA_LISTA:-0}" ;;
esac
echo "$TMPDIR,$GOTMPDIR $*" >"$REGISTRO/$$"
echo "salida de $*"
[[ -n "${FALLA:-}" && "$*" =~ $FALLA ]] && exit 1
exit 0
"""


class PruebasGo(unittest.TestCase):
    def correr(self, *args, **entorno):
        with tempfile.TemporaryDirectory() as d:
            registro = Path(d) / "registro"
            registro.mkdir()
            go = Path(d) / "go"
            go.write_text(GO)
            go.chmod(0o755)
            env = dict(os.environ, PATH=f"{d}:{os.environ['PATH']}", REGISTRO=str(registro), TMPDIR=d,
                       PRUEBAS=" ".join(PRUEBAS), **entorno)
            r = subprocess.run(["bash", str(GUION), *args], env=env, capture_output=True, text=True)
            llamadas = [f.read_text().strip() for f in registro.iterdir()]
            self.assertEqual([p for p in Path(d).glob("pos-go-partes.*")], [], "quedó la carpeta temporal")
            return r, llamadas

    def test_cada_prueba_corre_una_sola_vez(self):
        r, llamadas = self.correr("4", "-timeout", "20m", LISTA_CON="-timeout 20m")  # la lista usa las mismas opciones
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertEqual(len(llamadas), 5)
        servidor = [l for l in llamadas if l.endswith(" ./cmd/server")]
        self.assertEqual(len(servidor), 4)
        corridas = [n for l in servidor for n in re.search(r"-run \^\((.*)\)\$ ", l)[1].split("|")]
        self.assertEqual(sorted(corridas), sorted(PRUEBAS))
        self.assertEqual(len({l.split()[0] for l in servidor}), 4, "cada parte tiene su carpeta temporal")
        for l in servidor:
            tmp, gotmp = l.split()[0].split(",")
            self.assertEqual(tmp, gotmp, "t.TempDir() usa GOTMPDIR")
        resto = next(l for l in llamadas if l not in servidor)
        self.assertTrue(resto.endswith("test -timeout 20m pos/backend/cmd/server/otro pos/backend/internal/pos"), resto)

    def test_falla_si_falla_cualquier_parte(self):
        for falla in ("TestA[|)]", "TestG[|)]", "internal/pos"):
            r, _ = self.correr("4", FALLA=falla)
            self.assertEqual(r.returncode, 1, falla)
            self.assertEqual(r.stdout.count("salida de"), 5, "se muestra la salida de todas las partes")

    def test_no_sigue_sin_la_lista(self):
        r, llamadas = self.correr("4", FALLA_LISTA="1")
        self.assertEqual((r.returncode, llamadas), (1, []))
        r, llamadas = self.correr("10")  # más partes que pruebas: una quedaría con una regla vacía
        self.assertEqual((r.returncode, llamadas), (1, []))
        self.assertEqual(self.correr("cero")[0].returncode, 2)


if __name__ == "__main__":
    unittest.main()
