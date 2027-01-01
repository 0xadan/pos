# Propuesta 0198 — Clave de solicitud en la baja de mercadería y el alta de producto (7.2)

- Estado: aprobada (2027-01-01, por delegación del Dueño: «lo que vos recomiendes»); aplicada al maestro en v3.66
- Detectada en: FIX-20270101-avisos-y-tope (auditoría 2026-12-26, F-043 y F-044)
- Sección del documento maestro: 7.2 (`MERMA_CONSUMO` y `SOLICITUD_CELULAR`)

## Motivo
Si se perdía la respuesta al crear un producto o al dar de baja mercadería, tocar de nuevo podía repetirlo. Ahora los dos pedidos llevan una clave única, y el modelo de datos no lo refleja.

## Texto actual
> `MERMA_CONSUMO`: termina en `datetime fecha_hora`.
>
> `SOLICITUD_CELULAR`: `string clave_solicitud UK "evita repetir un cambio de precio o un alta tras un corte"`

## Texto propuesto
> `MERMA_CONSUMO`: se agrega `string clave_solicitud UK "evita anotar dos veces la misma baja; vacía en las anteriores"`.
>
> `SOLICITUD_CELULAR`: `string clave_solicitud UK "evita repetir un cambio de precio o un alta tras un corte; también el alta de producto desde la PC"`

## Impacto
- Requisitos / CP: RF-12 y RF-51, sin cambios de comportamiento para quien los usa bien.
- Tareas del plan: ninguna.
- Código ya hecho: migración 0152, `CrearProductoUnaVez` y `RegistrarMerma`.

## Alternativas
- Una tabla propia para el alta desde la PC: duplica `SOLICITUD_CELULAR`, que ya guarda clave, huella, producto, usuario y dispositivo.
