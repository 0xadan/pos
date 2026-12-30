# Propuesta 0178 — Tablas de las ventas sin sistema (7.2)

- Estado: aprobada por delegación del Dueño (2026-12-30); aplicada al maestro (v3.54)
- Detectada en: T-AND2-04 (plan, datos; ADR 0149)
- Sección del documento maestro: 7.2 Modelo de Datos (`erDiagram`)

## Motivo

7.2 ya lista `VENTA.origen` y `VENTA.clave_contingencia`. Faltan dos tablas que pide RN-28: quién pasó cada venta y con qué datos
(puntos 2 y 8), y lo que cada celular avisa que le falta pasar (puntos 7 y 9). No cambia ninguna regla.

## Texto actual

En 7.2 no figuran esas entidades.

## Texto propuesto

Antes de `COMISION_COBRO`:

```
    VENTA_CONTINGENCIA {
        int venta_id PK "FK a VENTA de origen CONTINGENCIA (RN-28)"
        string huella "SHA-256 de lo vendido; la misma clave con otros datos se rechaza"
        boolean sin_comprobar "el nombre de quien vendió se eligió sin PIN"
        int pasada_por FK "usuario que la pasó a la caja"
        int autorizado_por FK "Dueño que puso el PIN; null si la pasó él"
        datetime pasada_en
    }
    VENTAS_EN_CELULAR {
        string celular PK "lo genera la app; no cambia al vincular de nuevo"
        int dispositivo_id FK
        json ventas_json "clave, hora, total y cuenta de cada venta sin pasar; cada aviso pisa al anterior"
        datetime avisado_en
    }
```

## Impacto
- Requisitos / CP: ninguno cambia. Respalda RN-28 y CP-109, CP-120 y CP-121.
- Tareas del plan: T-AND2-04.
- Código ya hecho: migración `backend/migrations/0138_ventas_sin_sistema.sql`.
- Versión del maestro: pasa a 3.54 y el encabezado cita esta propuesta.

## Alternativas
- Sumar las columnas a `VENTA`: descartada; quedarían vacías en casi todas las ventas.
