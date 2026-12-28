# Propuesta 0163 — Redondeo de precios por defecto: $50 en la instalación, no «sin redondeo»

- Estado: aprobada por el Dueño (2026-12-27) y aplicada al documento maestro (v3.41)
- Detectada en: auditoría del 2026-12-26, B-068 (DOC-07); tarea de cierre T-NUE-153
- Sección del documento maestro: 10.5 (Feature Flags); la RF-40 y el CP-43 ya suponen múltiplo de $50

## Motivo

La sección 10.5 dice que `redondeo_precio_multiplo_centavos` vale 0 (sin redondeo). El archivo `config/features.json`, que es el valor por defecto del repositorio (CLAUDE.md, «Configuración»), trae 5000 (= $50,00). El cambio lo hizo el Dueño el 2026-12-08 (commit `e8082161`, «redondeo de precios de a $50»), y el resto del maestro ya lo supone: la RF-40 habla del múltiplo más cercano y el CP-43 usa «Múltiplo $50».

Solo la tabla de 10.5 quedó con el valor viejo.

No se toca el código ni el archivo: lo que está mal es el texto del maestro.

## Texto actual

> ```json
> "redondeo_precio_multiplo_centavos": 0,
> ```
>
> … `redondeo_precio_multiplo_centavos` va en centavos (5000 = $50, 10000 = $100); 0 = sin redondeo.

## Texto propuesto

> ```json
> "redondeo_precio_multiplo_centavos": 5000,
> ```
>
> … `redondeo_precio_multiplo_centavos` va en centavos (5000 = $50, 10000 = $100); 0 = sin redondeo. El valor de la instalación es 5000 (`config/features.json`); el Dueño lo cambia en Configuración.

## Impacto

- Requisitos / CP: ninguno cambia. RF-40 y CP-43 ya describen el múltiplo de $50 como caso de prueba.
- Tareas del plan: ninguna.
- Código ya hecho: nada que cambiar. `config/features.json` ya trae 5000 (commit `e8082161`).

## Alternativas

- Cambiar `config/features.json` a 0 para que coincida con el maestro. Se descarta: revierte una decisión del Dueño tomada el 2026-12-08 y cambia el precio de todos los productos calculados de la instalación. Sería una decisión aparte.
- Dejar el maestro como está. Se descarta: la tabla de 10.5 sigue diciendo lo que el sistema no hace.
