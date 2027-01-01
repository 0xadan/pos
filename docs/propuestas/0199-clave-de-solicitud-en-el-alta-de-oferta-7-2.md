# Propuesta 0199 — Clave de solicitud en el alta de oferta desde la PC (7.2)

- Estado: aprobada (2027-01-01, por delegación del Dueño) y aplicada en v3.67
- Detectada en: FIX-20270101-clave-oferta (auditoría 2026-12-26, F-045)
- Sección del documento maestro: 7.2 (`OFERTA`)

## Resolución (2027-01-01)
El texto propuesto coincide con el código (`alta_clave.go`) y se aplicó tal cual.

## Motivo
El alta de oferta desde la PC ahora lleva la misma clave única que ya llevaba el borrador del celular. El modelo de datos dice que esa columna queda vacía salvo en las del celular.

## Texto actual
> `string clave_solicitud UK "NULL salvo ofertas armadas en el celular; evita repetir un alta tras un corte (ADR 0147)"`

## Texto propuesto
> `string clave_solicitud UK "evita repetir un alta tras un corte, desde el celular o la PC; NULL en las anteriores y en las que arma el sistema (ADR 0147)"`

## Impacto
- Requisitos / CP: RF-14, sin cambios para quien lo usa bien.
- Tareas del plan: ninguna.
- Código ya hecho: `backend/internal/ofertas/servicio/alta_clave.go`. Sin migración: las columnas existen desde la 0137.

## Alternativas
- Dejar el texto como está: el documento queda desactualizado en una línea.
