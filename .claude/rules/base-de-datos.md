---
paths:
  - "backend/migrations/**"
  - "backend/internal/**/adaptadores/sqlite/**"
  - "backend/internal/shared/{db,outbox}/**"
  - "backend/internal/**/dominio/*estado*"
  - "backend/internal/**/servicio/manejador*.go"
  - "backend/internal/pagos/dominio/{intento,cobro_recibido}.go"
  - "backend/internal/fiscal/dominio/comprobante.go"
---
# Base de datos, outbox y estados

Se carga sola al leer o editar un archivo de este tema: SQLite, migraciones, identificadores, fechas, outbox y máquinas de estados. Índice de reglas: `docs/sistema/README.md`.

## SQLite y migraciones

- SQLite: `modernc.org/sqlite` v1.63.0 (sin CGO), con `modernc.org/libc` v1.80.1 fijada (es la que exige sqlite v1.63.0). WAL, una conexión de escritura y un pool de lectura (`docs/decisiones/0005-base-outbox-auditoria.md`).
- Migraciones: SQL numeradas en `backend/migrations/`, embebidas con `embed` y aplicadas por un runner propio al arrancar.

## Convenciones

- Migraciones SQL numeradas en `backend/migrations/`; nunca editar una migración ya aplicada; solo hacia adelante (la vuelta atrás de una actualización restaura el backup previo, RF-74).
- IDs: enteros autoincrementales en SQLite; los UUID solo para claves idempotentes y tokens.
- Fechas: se guardan en UTC; se muestran y se informan a ARCA en America/Argentina/Buenos_Aires.

## Outbox y estados

- Los efectos posteriores a confirmar una venta (facturar, imprimir, auditar) van por el **outbox**: el evento se guarda en la misma transacción que la venta y lo procesan dos workers, uno por carril (ADR 0074): `CarrilCaja` (por defecto: cajón, impresos y lo que no sale a la red) y `CarrilFiscal` (emisión en ARCA); de a uno dentro de cada carril. El outbox entrega **al menos una vez**: cada manejador tiene que ser idempotente. Nunca llamar a ARCA o a la impresora dentro de la transacción de la venta.
- Hay cuatro máquinas de estados explícitas (documento maestro 7.4): **venta**, **intento de cobro**, **comprobante fiscal** y **cobro recibido** (RN-23, propuesta 0017). El estado fiscal vive en cada comprobante, no en la venta. No agregar estados sin actualizar el diagrama (con aprobación).

## Migraciones que tocan plata

Si la migración toca pagos, comprobantes o precios, leé también `cobros.md`, `arca.md` o `dinero.md`: no se cargan solas desde `backend/migrations/`.
