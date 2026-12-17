# Verificación — T-DIS-07
Commit base: `74af3394` · Verificado sobre: `4746dd9c` + working tree (`.agents/config/autonomia.json` y `ESTADO.md` modificados, fuera del alcance) · Fecha: 2026-12-16
## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 105 paquetes ok, 0 fallas · Vitest: 127 archivos, 3722 pruebas, 0 fallas (9,5 s) · kit de agentes ok |
| `make lint` | ✅ exit 0 (28 s): go vet, staticcheck (con y sin tag e2e), go build, eslint, svelte-check 941 archivos, 0 errores, 0 avisos |
| `make test-e2e` | ✅ 479 pasan: parte 1 195 (5,7 min), parte 2 126 (8,0 min), parte 3 158 (7,3 min); 481 s en total |
| `guardarrailes.py --base 74af3394` | ✅ 76 archivos, 0 errores, 2 avisos (pruebas sin IDs: `frontend/diseno/capturas.spec.ts`, `frontend/src/lib/rubros.test.ts`) |
| `trazabilidad.py --tarea T-DIS-07` | ✅ 0/0: la tarea no tiene RF/CP propios (visual, sin Gherkin) |
## Build (`make build`, gzip -9 por archivo)
| Medida | Medido | Tope del plan |
| :--- | :--- | :--- |
| JS `index-D7XDv8lC.js` | 252.409 B (base 250.586) | ≤ 263.115 ✅ |
| CSS `index-DUJlClyu.css` | 13.953 B (base 13.457) | ≤ 16.000 ✅ |
| Letra `inter-latin-wght-normal-*.woff2` | 48.368 B | 48.368 ✅ |
RAM (`prueba-ram`) y latencia (`caracterizacion-latencia`, p95 < 300 ms y ≤ base × margen) pasaron dentro del e2e; el número no sale del log. Aviso de Vite: chunk > 500 kB sin comprimir (875 KB); no comparado con la base.
## Definición de terminado (`terminado.md` + maestro §12)
Requisitos
- [ ] Acepta: parcial. Pruebas y peso ✅; controles ≥ 44 px ✅ (`caja-diseno-armado`, `marco-modal`, `validacion-cobro` afirman ≥ 44); comparación lado a lado ❌ (ver Veredicto).
- [N/A] Gherkin de etapa y RF/CP con ID: tarea visual sin escenarios propios (trazabilidad 0/0).
Pruebas
- [N/A] Dominio de tabla y adaptadores falsos: sin cambios en Go (`git diff 74af3394 -- backend` vacío).
- [✅] `make test`, `make lint`, `make test-e2e` en verde (ver Comandos).
- [N/A] Riesgo alto: no aplica (riesgo normal, ESTADO).
- [✅] Sin ARCA, Mercado Pago, impresora ni Open Food Facts: diff solo de frontend y docs.
Reglas
- [N/A] Dinero, idempotencia, outbox, RN-21/PIN, secretos, tablas de registro, 127.0.0.1: sin cambios en backend.
- [✅] Offline: la letra va en el build (`@font-face` local en `frontend/src/app.css`, sin URLs externas); `caja-diseno.spec.ts` (l. 227–239) verifica `fonts.check('700 16px Inter')` y que nada sale de 127.0.0.1.
- [✅] Guardarraíles sin errores.
Documentación
- [N/A] Atajos y `H`: sin teclas nuevas (`config/atajos.json` sin cambios). El plan menciona el rótulo del pie en la ayuda, y `ModalAyuda.svelte` no lo tiene: decidir si hace falta.
- [✅] CHANGELOG: entradas de tandas 0–4 y correcciones (`CHANGELOG.md`, l. 7–12).
- [✅] ADR 0076 (`docs/decisiones/0076-estilo-almacen.md`); dependencia en `CLAUDE.md` l. 42; licencia en `docs/licencias/inter-OFL.txt`.
- [ ] Skills y roles sin contradicción con el ADR: no revisado en esta corrida.
- [✅] Maestro sin cambios: `git diff 74af3394 -- docs/analisis-funcional.md` vacío.
- [ ] Registro completo: 01–04 y ESTADO presentes; falta la comparación final.
## Criterio *Acepta* — prueba manual para el Dueño
1. Corré `make dev` y abrí `http://127.0.0.1:5173/`, pantalla Caja.
2. Compará con `/home/arod/Projects/pos-rediseno/almacen/render/Main.png` a 1366×768: cabecera verde, filtros a la izquierda, ticket a la derecha, Total en tarjeta, Cobrar verde abajo.
3. Agregá un producto, tocá «−» y «+» en el renglón elegido (con 1, «−» lo quita) y mirá que el último ítem vaya en negrita.
4. Abrí «Cobrar» y revisá que el botón final diga «Cobrar $X ✓» en verde.
Debería ver: la misma disposición y colores del dibujo, y ninguna diferencia de comportamiento. Las diferencias aceptadas están en `ESTADO.md`.
## [Persona] pendiente
- Ninguno en el plan.
## Veredicto
**NO LISTO**: falta la comparación final lado a lado (Acepta).
1. `04-comparacion.md` termina en «CAMBIOS REQUERIDOS» sobre la tanda 4. No hay una comparación posterior a las correcciones (`../pos-rediseno/t-dis-07/t5/`). Hace falta que el diseñador la rehaga y anote el veredicto.
2. El registro no documenta el cierre de M3–M6, E1, B1, T1–T3 y C1–C3 (4746dd9c dice que se aplicaron, sin verificación). Sin decidir: C5 (notas de medios). El chip «2 sin facturar» del dibujo no aparece en `t5` ni figura como diferencia: confirmar si es condicional.

## Segunda vuelta (2026-12-17)
- Comparación final sobre t5 (`04-comparacion.md`, «Segunda vuelta»): cerrados G1, G2, M3–M5, E1, B1, T2, T3, C1–C3. Detalles finales (t6): N1 al ancho del dibujo, T1 medido igual al dibujo, M6 sin diferencia real (el render del dibujo usa Adwaita Sans), capturas 06c–06f rehechas, chip de facturación pendiente y pesable en `04-caja-main`.
- C5: «Sin cliente» y «Sin cuenta», decisión del Dueño. Chip: texto «N sin facturar» como el dibujo (`IndicadorFacturacion.svelte`; `facturacion-pendiente.spec.ts` con el texto exacto).
- Ayuda `H`: no nombra los cobros recibidos; no hay rótulo que cambiar (N/A).
- `make test-e2e` completo verde tras las correcciones (195 + 126 + 158); después, solo cambios de texto y medidas: `make test-e2e SPEC="facturacion-pendiente caja-diseno-almacen-estados panel-teclas"` 9/9 verde. `make lint` verde. `make test`: ver abajo.

## Veredicto final
LISTO si `make test` queda en verde (se anota abajo).
- `make test` (2026-12-17, sobre los detalles finales): exit 0 — Go 105 paquetes ok, Vitest 127 archivos / 3722 pruebas, kit 71 pruebas OK. **LISTO.**
