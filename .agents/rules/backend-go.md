---
trigger: glob
description: Reglas al editar código Go del backend del POS
globs: "backend/**/*.go"
---

# Al editar Go en `backend/`

- Dinero: `Centavos`/`Milesimas`/`PuntosBasicos` (`int64`). Nada de `float` para importes. Redondeo solo en `backend/internal/shared/dinero` (skill `dinero-centavos`).
- El paquete `dominio` de cada módulo no importa `net/http`, `database/sql`, SQLite, WebSocket ni adaptadores (skill `hexagonal-puertos`).
- Nunca llamar a ARCA, Mercado Pago o la impresora dentro de una transacción: evento en el outbox (skill `outbox-idempotente`).
- Secretos con el tipo que se redacta; nunca en logs ni en la API (skill `seguridad-secretos`).
- El servidor escucha en `127.0.0.1`.
- Hora por el puerto `Reloj`; fechas en UTC.
- Nombres de dominio en español, iguales al documento maestro.
- Antes de terminar: `make test` y `make lint`.
