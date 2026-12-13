# Revisión — T-DIS-03 (ronda 1, diff 8cbe312..b28b77f)

Revisores: caja, alcance, pruebas, rendimiento. Sin BLOQUEANTES.

## IMPORTANTES (a corregir en la ronda 1)
1. **Caja:** la lista de medios queda activa en el detalle; en un cobro mixto (≥ 2 tramos) tocar otro medio llama a `volverASelector()` y borra los tramos cargados sin aviso (`ModalCobro.svelte` `tocarMedio`, `CobroSelector.svelte`).
2. **Caja:** en el paso PIN la lista sigue habilitada; tocar un medio sale del PIN y deja `tramosPendientes`/`imprimirPendiente` colgados. La única salida del PIN debe ser «Volver».
3. **Pruebas:** sobrevive la mutación que saca `c.medio !== 'TRANSFERENCIA'` del caso `Rechazado` en `lib/estadoVisualEspera.ts:26` (falta el caso de transferencia rechazada).
4. **Pruebas:** `e2e/cobro-cc-diseno.spec.ts` no verifica valores exactos (`cc-cliente-debe`, `cobro-cc-total`, vuelto, resultado).
5. **Alcance:** faltaban en `docs/ideas.md` el teclado numérico y las píldoras de cuenta (corregido por el orquestador) y la entrada de `CHANGELOG` (F6).

## MENORES
- Pruebas: la guarda `paso === 'selector' ? []` de `listaMedios.ts:44` no tiene caso; `cobro-diseno.spec.ts:148` tiene un `test.skip` condicional que depende del estado de otras specs; esperas fijas de 150 ms para separar Espacio de una ráfaga.
- Caja: imports de `ModalCobro.svelte` compactados en líneas largas (formato); nota de la lista de medios a 0,75 em (chica para táctil); texto del botón punteado a 0,875 em.
- Alcance: se quitó el párrafo «Saldo pendiente» de `ModalCobroCC` (duplicado con «Debe $…»); la decisión 6 pedía conservar todo: se restituye.
- Rendimiento: el `setInterval` de 500 ms de las esperas podría ser de 1000 ms; sombra del modal aceptable. JS gzip 201.396 B (+1,7 % sobre la base 198.042), CSS 9.333 B.

## Ronda 1: corrección (dev-frontend + orquestador)
- 1 y 2: `lib/listaMedios.ts` bloquea la lista con ≥ 2 tramos fuera del selector y en el paso PIN (con 1 tramo sigue siendo «Cambiar medio»). Vitest y e2e nuevos.
- 3: caso de transferencia rechazada en `estadoVisualEspera.test.ts`; el orquestador comprobó que mata la mutación (13 → 1 falla).
- 4: `cobro-cc-diseno.spec.ts` con valores exactos ($1.234,50, vuelto $765,50, saldo $0).
- Menores: «Saldo pendiente» restituido; nota a 0,8125 em; `test.skip` aislado con `page.route`. El intervalo de las esperas se dejó en 500 ms (a 1000 ms podía saltar un segundo). Los imports de `ModalCobro` no se reformatearon: el script pasaría de 573 a 622 líneas (tope 574).

## Ronda 2 (revisor-caja, solo el diff de la corrección)
Sin BLOQUEANTES ni IMPORTANTES. Menores atendidos: medios bloqueados con borde punteado (no solo color) y aserción de «Saldo pendiente». Quedan como menores abiertos: el caso de transferencia rechazada cubre código previo (sirve de cobertura) y la ruta interceptada de `cuentas-cobro` en `cobro-diseno.spec.ts:146`.
