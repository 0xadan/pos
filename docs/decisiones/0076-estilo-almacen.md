# 0076 — Estilo «Almacén» y letra Inter incluida en la app

> **Reemplazado (2026-12-23):** el diseño vigente es el lienzo «POS desde cero» (`../pos-rediseno/desde-cero/`). De este ADR sigue valiendo la letra Inter incluida en la app. Las guías que nombra se borraron el 2026-12-27; están en el historial de git.

- Estado: aceptada (Dueño, 2026-12-16)
- Requisitos: RF-68, RF-80, RNF de offline primero
- Cambia: los colores, la letra y el armado de la caja de «Mostrador» (ADR 0028 sigue vigente)

## Contexto
El Dueño comparó dos variantes sobre cuatro pantallas, eligió la B y la pidió en todas.

## Decisión
1. El estilo de la interfaz es «Almacén» (`docs/diseno/GUIA-ALMACEN.md`). Donde no dice nada, vale `GUIA-MOSTRADOR.md`.
2. La letra es Inter (licencia OFL) como archivo `woff2` dentro del frontend, servido por el binario. No se baja nada de internet. La versión exacta se anota en `CLAUDE.md` al incorporarla.
3. Se cambian los valores de los tokens, no sus nombres: los componentes existentes toman los colores sin reescribirse.
4. La caja no muestra un aviso flotante de cobros recibidos; el botón al pie se ilumina y suena.

## Consecuencias
- Cambian las capturas de referencia y las pruebas e2e que miran el orden de la caja.
- El archivo de la letra suma peso al binario: se mide al incorporarlo, junto con la memoria.
- Los impresos no cambian.
