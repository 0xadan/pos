# Implementación — T-PC4-08 (parte b, pantalla)

La parte a (backend) quedó registrada en `ESTADO.md`, `04-revision.md` y `05-verificacion.md` del cierre del 2026-12-15. Esta parte sigue `02b-plan-pantalla.md`. Las pruebas citan `RF-91 CP-72 HU-06 @PC-4`.

## Tanda 1 — lógica, API y store (043a0b13)
- `lib/notasTurnoApi.ts`: `listarNotas`, `crearNota`, `marcarHecha`; `NotaTurno` en camelCase.
- `lib/notasTurno.ts`: `cuandoNota` (hoy/ayer/D/M/D/M/AAAA en Buenos Aires), `pieNota`, `largoNota` (code points), `recortarAlTope`, `puedeDejar`, `unaLinea` (saltos → espacios), `notasDeLaBanda` (creadas antes de la apertura), `presentacion` (banda, botón o nada; nunca los dos), textos en singular y plural, `claveCierre`.
- `stores/notasTurno.svelte.ts`: pendientes y hechas, `marcar` (409 `nota_ya_hecha` y 404 `no_existe` se toman como hecha y recargan), `crear`, ✕ por turno en `localStorage`.
- `lib/avisosCaja.ts` (`nota`, último), `lib/modalesCaja.ts` (bandera `notas`, `ignorar`), `lib/turno.ts` (`abrir` → `{turno, notasPendientes}`), `operacionesCaja.confirmarFondo` pasa las notas al store.

## Tanda 2 — caja y modales (5825060e)
- `AvisoNota.svelte` (banda), `BotonNotas.svelte` (cabecera), `ModalNotas.svelte` (lista y alta encima) y `ModalNotaNueva.svelte`; `CajaAvisos`, `CajaCabecera` y `CajaPC` (menú Turno → «Notas», carga, Esc y Enter).
- e2e `notas-turno.spec.ts` 14/14; specs vecinas `caja-cierre`, `operador`, `caja-clientes`, `facturacion-pendiente` 25/25; capturas de los 16 estados con `notas-diseno.spec.ts`.

### Desvíos del plan
1. Las pendientes se piden al montar la caja aunque no haya turno, para que el contador del menú sea correcto sin turno. La banda sigue dependiendo del turno.
2. Botones de la banda de 44 px (mínimo táctil, igual que los avisos existentes) contra ~38 px del dibujo.
3. Si «Hecha» falla desde el modal, el aviso rojo «No se pudo marcar la nota.» se ve también ahí (sin dibujo).
4. «Hechas» sin notas: «No hay notas hechas.» (texto propio, sin dibujo).
5. Una nota tapada por otro aviso suma al «+N aviso» como los demás avisos ocultos.
6. Correcciones a la spec (la pantalla no cambió): «Justo» antes de confirmar el efectivo; `pin` al crear el cliente con límite como Cajero; el paso 8 controla que el ticket no tenga ítems; el 409 llega de verdad al backend.
