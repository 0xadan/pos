# Propuesta 0179 — Dos tablas más de las ventas sin sistema (7.2)

- Estado: aprobada por delegación del Dueño (2026-12-30); aplicada al maestro (v3.55)
- Detectada en: T-AND2-04 (revisión de pagos y seguridad; ADR 0149)
- Sección del documento maestro: 7.2 Modelo de Datos (`erDiagram`)

## Motivo

RN-28.5 dice que, con más de un cobro posible, elige quien pasa las ventas. Hacía falta guardar «no es ninguno» y «no eligió»: sin
eso la venta se podía unir sola después al cobro descartado. RF-95 dice que una venta marcada por error se ve al pasar las ventas:
hacía falta anotarla una sola vez, aunque se corte la conexión. No cambia ninguna regla.

## Texto actual

En 7.2 no figuran esas entidades.

## Texto propuesto

Después de `VENTAS_EN_CELULAR`:

```
    VENTA_CONTINGENCIA_ANULADA {
        string clave PK "la de la venta marcada por error en el celular (RF-95)"
        datetime hora
        int total_centavos
        int dispositivo_id FK
        int pasada_por FK "usuario que la informó"
        datetime registrada_en
    }
    PAGO_SIN_UNION {
        int pago_id PK "FK a PAGO; no se une solo a un cobro recibido, elige el Dueño (RN-28)"
        string motivo "NINGUNO | VARIOS | NO_DISPONIBLE"
        datetime created_at
    }
```

## Impacto
- Requisitos / CP: ninguno cambia. Respalda RF-95, RN-28.5 y RN-28.8.
- Tareas del plan: T-AND2-04.
- Código ya hecho: migración `backend/migrations/0139_ventas_sin_sistema_correcciones.sql`.
- Versión del maestro: pasa a 3.55 y el encabezado cita esta propuesta.

## Alternativas
- Usar `TRANSFERENCIA_A_ELEGIR.ninguna_en`: descartada; esa marca suelta la factura, y acá tiene que seguir esperando.
