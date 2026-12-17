"""Pruebas de specs_afectadas.calcular (decisión del Dueño, 2026-12-17: F5 de pantalla sin suite entera)."""
import unittest

import specs_afectadas as s

TODAS = [f"frontend/e2e/{n}.spec.ts" for n in (
    "caja-clientes", "clientes-vencido", "configuracion", "configuracion-backup-drive",
    "caja-modos", "salud", "salud-diseno", "gestion-marco")]


class Calcular(unittest.TestCase):
    def test_pantalla_de_gestion_corre_su_familia(self):
        r = s.calcular(["frontend/src/components/clientes/ListaDeudores.svelte"], TODAS, "")
        self.assertEqual(r, ["frontend/e2e/caja-clientes.spec.ts", "frontend/e2e/clientes-vencido.spec.ts"])

    def test_spec_cambiada_y_nombrada_en_el_plan(self):
        r = s.calcular(["frontend/e2e/salud.spec.ts", "docs/tareas/X/ESTADO.md"], TODAS,
                       "Specs: `e2e/configuracion.spec.ts` y e2e/no-existe.spec.ts")
        self.assertEqual(r, ["frontend/e2e/configuracion.spec.ts", "frontend/e2e/salud.spec.ts"])

    def test_nucleo_pide_todas(self):
        for a in ("frontend/src/teclado/modos.ts", "frontend/src/components/marco/Ventana.svelte",
                  "frontend/src/app.css", "backend/internal/pos/servicio/venta.go", "config/atajos.json",
                  "frontend/e2e/servidor.sh"):
            self.assertEqual(s.calcular([a], TODAS, ""), "TODAS", a)

    def test_ayuda_e2e_solo_agregada_no_pide_todas(self):
        a = "frontend/e2e/ayudas.ts"
        self.assertEqual(s.calcular([a], TODAS, ""), "TODAS")
        self.assertEqual(s.calcular([a], TODAS, "", solo_agrega={a}), [])

    def test_pruebas_unitarias_y_de_go_no_cuentan(self):
        r = s.calcular(["frontend/src/lib/whatsapp.test.ts", "backend/internal/x/y_test.go"], TODAS, "")
        self.assertEqual(r, [])

    def test_sin_familia_usa_la_de_quien_lo_importa(self):
        a = "frontend/src/lib/whatsapp.ts"
        self.assertEqual(s.calcular([a], TODAS, ""), "TODAS")
        r = s.calcular([a], TODAS, "", importadores=lambda _: ["frontend/src/components/salud/Banda.svelte"])
        self.assertEqual(r, ["frontend/e2e/salud-diseno.spec.ts", "frontend/e2e/salud.spec.ts"])
        r = s.calcular([a], TODAS, "", importadores=lambda _: ["frontend/src/App.svelte"])
        self.assertEqual(r, "TODAS")


if __name__ == "__main__":
    unittest.main()
