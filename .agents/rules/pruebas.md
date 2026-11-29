---
trigger: glob
description: Reglas al escribir pruebas automáticas
globs: "**/*_test.go, **/*.test.ts, **/*.spec.ts, testdata/**"
---

# Pruebas

- Cada prueba cita sus IDs: `// RF-63 CP-40 @PC-1 HU-02 "…"` (skill `trazabilidad-gherkin`).
- Prohibido: ARCA producción, credenciales reales de Mercado Pago, la impresora real (`/dev/epson-pos`, `/dev/usb/lp0`), rutas de `/var/lib/pos`.
- SQLite en archivo temporal; adaptadores falsos; puerto `Reloj` falso; sin `time.Sleep` para sincronizar.
- Números del documento maestro en los casos (el Dueño los reconoce).
- Nunca debilitar una prueba para que pase.
