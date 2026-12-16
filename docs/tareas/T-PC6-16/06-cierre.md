# Cierre — T-PC6-16

Mensaje de commit: `T-PC6-16: homologación separada de producción`

Cuerpo sugerido:
```
La base guarda con qué POS_ARCA emitió y no arranca si no coincide (ADR 0066).
Tabla entorno_arca (0046, provisoria), base virgen, coincidencia exacta y freno
al arrancar. Cierra el riesgo abierto del ADR 0049.
```

## Resumen
- Tabla `entorno_arca` de una fila: el arranque la fija mientras la base es virgen y la compara con `POS_ARCA` después. No toca `comprobante_fiscal` ni `outbox`.
- Base virgen (ronda 1 de revisión): sin comprobantes, sin eventos de facturación sin procesar (los cinco), sin cobro recibido en `Recibido` o `ARevisar` y sin intento de cobro abierto.
- Coincidencia exacta: `homologacion` y `falso` no se toleran entre sí.
- Base vieja sin registro: en `produccion` no arranca y no tiene salida (hoy no hay bases de producción). En `homologacion` o `falso` arranca y adopta ese modo.
- Límites documentados (ADR 0066 y `docs/ideas.md`): ventas de prueba en efectivo o fiado sin facturar no frenan el paso a producción.
- Sin pantalla, sin API, sin dependencias nuevas.

## Entrada de CHANGELOG
- T-PC6-16: **la base recuerda con qué ARCA emitió sus facturas y no mezcla pruebas con producción** (sin pantalla; se ve al arrancar). Puede ser homologación, producción o falso.
  - Si la base tiene facturas de prueba o facturación pendiente, el programa no arranca en producción y te dice qué hacer. Al revés, una base de producción no arranca en modo prueba.
  - Una base sin facturas arranca con cualquier modo; cuando sale la primera factura, queda marcada con ese modo.
  - Ojo: las ventas de prueba en efectivo o fiado que no se facturaron no lo frenan. Para pasar a producción, usá una instalación nueva (`docs/runbooks/produccion-arca.md`, paso 1).
  - Ver `docs/decisiones/0066-entorno-arca-en-la-base.md`.

## Pasos [Persona]
Ninguno. Lo que hace el Dueño con el runbook (paso 1, chequeo previo) ya está escrito en `docs/runbooks/produccion-arca.md`.

## Pantalla
Sin pantalla: no va a `docs/tareas/FRONTEND-PENDIENTE.md`.

## Cómo probar a mano el Acepta
Todo sobre una copia en una carpeta temporal, nunca sobre `/var/lib/pos/pos.db`:
1. `T=$(mktemp -d)`.
2. Arrancar una vez desde `backend/` con `POS_DIR_DATOS=$T POS_ARCA=falso` y las mismas `POS_*=falso` que `make dev` (ver el Makefile). Apagarlo: la base queda con `falso`.
3. Sembrar un comprobante en `$T/pos.db` (con `sqlite3`), igual que la prueba de `backend/cmd/server/entorno_arca_test.go`.
4. Arrancar con `POS_ARCA=produccion`: tiene que decir `no arranca`, dar el motivo y citar `docs/runbooks/produccion-arca.md`, y no escuchar el puerto (A1).
5. Arrancar con `POS_ARCA=falso`: arranca (coincide).
6. Sin el comprobante, con `POS_ARCA=produccion` sobre una base nueva: arranca y la base queda con `produccion` (A2).
7. Al terminar, `rm -rf "$T"`.

Las pruebas automáticas cubren los mismos casos (`go test ./backend/cmd/server -run EntornoARCA`); este paso es solo para verlo a mano.

## Estado de la ronda 1
Esta versión del cierre describe la regla ampliada de la ronda 1 (cobro recibido e intento de cobro abierto). Si la ronda cambia algo, se revisa este archivo antes de commitear.
