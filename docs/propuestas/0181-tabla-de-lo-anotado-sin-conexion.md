# Propuesta 0181 — La tabla de lo anotado sin conexión (7.2)

- Estado: aprobada por delegación del Dueño (2026-12-30); aplicada al maestro (v3.57)
- Detectada en: T-AND2-05 (análisis; ADR 0151)
- Sección del documento maestro: 7.2 (modelo de datos)

## Motivo

RN-29 pide que cada anotación lleve su clave única y suba una sola vez. La PC tiene que recordar qué claves ya aplicó, y el modelo no tiene dónde.

## Texto actual

7.2, después de `SOLICITUD_CELULAR`: nada.

## Texto propuesto

```text
    ANOTACION_CELULAR {
        int id PK
        string clave UK "evita aplicar dos veces lo anotado sin conexión (RN-29)"
        string tipo "FALTANTE | ETIQUETA | COSTO_VISTO | NOTA"
        string huella "SHA-256 de lo anotado; la misma clave con otros datos se rechaza"
        int usuario_id FK "quién la anotó, según el celular"
        int subida_por FK "quién estaba adentro cuando subió"
        int dispositivo_id FK
        datetime anotada_en
        datetime created_at
    }
```

Y su relación: `DISPOSITIVO ||--o{ ANOTACION_CELULAR : sube`.

## Impacto
- Requisitos / CP: ninguna regla cambia. Respalda RN-29, CP-114 y CP-115.
- Tareas del plan: T-AND2-05. T-AND2-03 y T-AND3-01 suman sus tipos.
- Código: migración `backend/migrations/0141_anotacion_celular.sql`.

## Alternativas
- Sumar tipos a `SOLICITUD_CELULAR`: descartada, guarda precios y su lista está cerrada.
