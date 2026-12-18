# Verificación — T-PC6-21

Commit base: `96f3c720` · Verificado sobre: HEAD `a0f3c8f1` (árbol limpio) · Fecha: 2026-12-18

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go 104 paquetes ok · Vitest 248 archivos, 5725 pruebas · kit 77 OK · 0 fallas |
| `make lint` | ✅ vet, staticcheck, build CGO=0, eslint, svelte-check 1334 archivos, 0 errores |
| `specs_afectadas.py 96f3c720 T-PC6-21` | `TODAS` (toca Alt+E de la caja) |
| `make test-e2e` (entera, 3 partes) | ✅ 280 + 266 + 271 = 817 pasadas, 0 fallas, 787 s |
| `guardarrailes.py --base 96f3c720` | ✅ 0 errores, 1 aviso |
| `trazabilidad.py --tarea T-PC6-21` | ✅ 2/2 (RF-15, CP-76) |

Aviso: `frontend/src/lib/etiquetaModeloRaster.ts:34`, `parseFloat` sobre atributos geométricos del SVG; no es dinero.
Contrato: las 11 rutas de `02-plan.md` coinciden con `backend/internal/catalogo/adaptadores/http/rutas.go`.

## Definición de terminado
- [x] *Acepta* y pruebas de tabla: `dominio/svg_modelo_test.go`, `servicio/modelos_etiqueta_test.go`.
- [x] RF/CP con prueba que los cita: trazabilidad 2/2.
- [x] Adaptador falso de impresora con golden (`testdata/escpos/`); ninguna prueba usa la real.
- [x] **Revisor-pruebas sin mutaciones vivas (riesgo alto)**: 9 mutaciones, 5 vivas en la ronda 1; las pruebas de `63ecf5bb` matan 4 y la 5.ª es un mutante equivalente documentado (ver `04-revision.md`, ronda 2).
- [x] `make test`, `make lint` y `make test-e2e` (entera) en verde.
- [x] Sin ARCA de producción, MP real ni impresora real (revisado en el diff).
- [x] Sin `float` para importes; sin cambios de bind (`127.0.0.1`); sin secretos en el diff.
- [x] Sin PIN ni auditoría en subir, predeterminar y dar de baja: desvío D4 aceptado por el Dueño delegado, en ADR 0077.
- [x] Sin teclas nuevas (`config/atajos.json` sin cambios).
- [x] `CHANGELOG.md` con la entrada; ADR 0077 aceptada; `CLAUDE.md` (Hardware) actualizado.
- [x] Documento maestro sin cambios.
- [x] Registro `docs/tareas/T-PC6-21/` (01, 02, 03, ESTADO).
- [x] `FRONTEND-PENDIENTE.md`: no aplica, la pantalla se hizo en esta tarea (modo frontend).

## Criterio *Acepta* — prueba manual para el Dueño
1. `make dev`, entrar como Dueño, `Alt+E`. El selector «Modelo» muestra «Clásica» y el botón «Modelos».
2. «Modelos», subir un SVG de 576 de ancho. Debe mostrar «Qué trae» y la vista previa con un producto real.
3. Subir un SVG con `<image href>` o `<script>`. Debe rechazarlo con el mensaje del contrato.
4. «Imprimir una de prueba» con el modelo válido. Sale la etiqueta (en desarrollo, bytes `GS v 0` en `<POS_DIR_DATOS>/impresora-falsa.bin`).
5. «Usar siempre este modelo», cerrar y reabrir `Alt+E`: queda como predeterminado.
6. Entrar como Cajero: ve el selector e imprime, pero no ve «Modelos» ni puede subir, predeterminar o eliminar.
7. Con un fiambre tildado y un modelo sin precio por kilo: la lista vuelve a la clásica con aviso.

Debería ver: los mensajes del contrato de `02-plan.md`, sin errores en consola.

## [Persona] pendiente
- Primera impresión real en papel con un modelo SVG (no marcada en el plan; avisar).
- Rasterización en Tauri (Mint) distinta a la de la prueba: confirmar en la PC del local.

## Veredicto
**LISTO PARA CERRAR** salvo el [Persona] de papel (primera impresión real de un modelo y rasterizado en Tauri/Mint). Mutaciones registradas en `04-revision.md`.
