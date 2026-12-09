# Cierre — T-PC2-01

## Qué se hizo
- Prueba de concepto real (`[Persona]`) de `GET /v1/payments/search`: 2 transferencias al CVU (billetera externa `$12,34` y banco `$10`) aparecieron en segundos (`account_fund` / `bank_transfer` / `cvu`).
- Redactada y aceptada la ADR `docs/decisiones/0002-deteccion-transferencias.md` (Opción A: `T-PC2-05` continúa) con filtros, centavos exactos, UTC y clave única `mp:<id>`.
- Documentada la guía `docs/tareas/T-PC2-01/persona.md` (sin tokens ni PII) para consulta de pagos y alta de sucursal y caja v2 en MP.
- **Evidencia F5 (`05-verificacion.md`):** `make test` ✅ (55 paq. Go, 44/1454 Vitest, 9/9 `medir-ram`, 4/4 `instalacion_test.sh`), `make lint` ✅ (0 err/warn), `make test-e2e` N/A, `guardarrailes.py` ✅ (7 archivos, 0 errores), `trazabilidad.py` ✅ (0/0).

## Qué quedó fuera
- Código de producción y pruebas automatizadas de MP (empiezan en `T-PC2-02` y `T-PC2-05`).
- Paso 3 de `persona.md` (alta de sucursal y caja v2 en las cuentas MP definitivas), diferido a `T-PC2-02`.
- Chequeo rápido con 1 transferencia MP→MP previo a `T-PC2-05` (nota en ADR `0002`).

## Entrada de CHANGELOG
```markdown
- T-PC2-01: se confirmó con una prueba real que las transferencias al CVU aparecen en segundos en Mercado Pago, así que la detección automática en caja sigue en pie (con el modo Manual de respaldo si no hay internet). Quedó lista la guía para dar de alta las sucursales y cajas de tus cuentas cuando las cargues en la próxima etapa (`T-PC2-02`).
```

## Mensaje de commit propuesto
```text
T-PC2-01: valida PoC de transferencias al CVU y guía de cuentas MP
```

## Pasos [Persona]
- **Hecho (2026-12-08):** Paso 2 de `persona.md` (2 transferencias al CVU y filtro `status=approved` HTTP 200).
- **Diferido a `T-PC2-02`:** Paso 3 de `persona.md` (alta de sucursal y caja v2 con `operating_mode: "pdv"` y `external_id` alfanumérico en las cuentas definitivas del local).
- **Previo a `T-PC2-05`:** 1 transferencia rápida MP→MP con el script saneado de `persona.md` para confirmar `payment_type_id`.

## Aprobación
- Dueño aprobó: <pendiente> · Commit: `<pendiente>`
