# Cierre — T-PC4-07 Antigüedad del fiado y saldo vencido

Modo backend: cerrada salvo [Frontend]. La pantalla queda anotada en `docs/tareas/FRONTEND-PENDIENTE.md`.

## Qué se hizo
- Migración `0036`: columna `cliente.plazo_dias` (NULL = usa el general).
- `fiado_plazo_dias` (30 por defecto, 1–365) en el catálogo de flags, en `config/features.json` y en Configuración (con PIN y auditoría, como ya existía).
- `CalcularAntiguedad` (RF-86): clasifica por signo, el ajuste de devolución baja primero su propio cargo, el resto va FIFO por `fecha_hora, id`, días de calendario de Buenos Aires, tramos 0–30 / 31–60 / más de 60, vencido si supera el plazo. Todo en centavos enteros; los tramos suman el saldo.
- API de cliente: `plazo_dias`, `plazo_efectivo_dias` y `antiguedad` en búsqueda, ficha, alta, edición, deudores y pagos (la antigüedad de después del cobro se lee dentro de la transacción).
- `GET /api/clientes/deudores?orden=saldo|antiguedad`; `min_dias` filtra por la deuda más vieja.
- Pruebas: tabla del cálculo (CP-62, bordes 30/31, día BA, signo, devolución, desempate, 500 casos de suma), migración, SQLite, servicio, HTTP, flags y `cmd/server`. `make test` y `make lint` en verde.

## Qué quedó fuera
- Pantalla (frontend, diferida): lista de deudores con columnas por tramo y «Vencido», botón `wa.me` (deshabilitado sin teléfono), aviso «Tiene $X vencidos» en `W`, campo de plazo en la ficha y etiqueta en Configuración. Ver `docs/tareas/FRONTEND-PENDIENTE.md`.
- Pruebas e2e de HU-07 y CP-63 de la pantalla: van con el frontend.
- Límites conocidos (documentados en el contrato): un `AJUSTE` positivo cuenta desde su propia fecha; `dias_deuda` (último movimiento) y `min_dias` (deuda más vieja) son datos distintos; las dos lecturas de cliente (saldo y movimientos) no son atómicas entre sí, pero el dato se corrige en la próxima lectura.
- Sin ADR ni propuesta: no hubo decisión técnica nueva ni cambio al documento maestro.

## Entrada de CHANGELOG
```markdown
- T-PC4-07: **antigüedad del fiado y saldo vencido** (solo por dentro; la pantalla llega después). Lo que ves hoy no cambia todavía.
  - Plazo de pago del fiado: 30 días por defecto, cambiable en Configuración (`fiado_plazo_dias`, 1 a 365). Cada cliente puede tener el suyo; vacío = general.
  - Deudas repartidas en tramos 0–30, 31–60 y más de 60 días, con el monto vencido. Sin internet.
  - Lista de deudores ordenable por la deuda más vieja. `Alt+W` sigue por saldo.
  - Aviso de vencido en la búsqueda de cliente (`W`) y en la ficha, sin bloquear y sin PIN nuevo.
  - Cambio: `min_dias` de deudores mira la deuda más vieja, no el último movimiento.
```

## Mensaje de commit propuesto
```text
T-PC4-07: antigüedad del fiado y saldo vencido (backend)
```

## Pasos [Persona]
- (ninguno en esta tarea; la pantalla va con el frontend, cuando el Dueño lo pida)

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente

## Pantalla (2026-12-17)
Cerrada. Lista de deudores con tramos 0–30 / 31–60 / más de 60, «Vencido», filtros y orden; plazo de pago en la ficha y en Opciones; insignia «! Tiene $X vencidos» en `W` y en la banda del cliente de la caja (RF-86, HU-07 @PC-4, CP-62, CP-63). Tildada en el plan.
Commit: `T-PC4-07: cierre de la pantalla de antigüedad del fiado`
