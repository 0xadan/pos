# 0075 — Un archivo de configuración de informes inválido no deja la caja cerrada

- Estado: aceptada (2026-12-16, Dueño)
- Tarea: FIX-20261216-config-informes
- Requisitos: RF-22, RF-75, RF-85, RNF de offline primero (la caja tiene que abrir)
- Cambia: ADR 0055 (umbrales del mapa) y ADR 0060 (decisión 6), en «uno inválido corta el arranque»

## Contexto
Los 11 archivos de `config/` se leen al arrancar y cualquiera inválido cortaba el arranque. Un error en los umbrales de un informe dejaba al local sin poder cobrar.

## Decisión
1. `rentabilidad.json`, `combos.json` y `salud.json` inválidos no cortan: rigen los valores por defecto y queda un error en el registro con el archivo y el motivo. El archivo no se toca; al corregirlo y reiniciar vuelve a regir.
2. Siguen estrictos los demás, porque un valor supuesto haría daño: `features`, `atajos`, `impresora`, `comercio` y `cobros_recibidos` (caja y plata), `ia` (topes de gasto), `importador_starpos` (escribe el catálogo) y `balanza` (rutas prohibidas).

## Alternativas
- **Tolerar todo:** un tope de gasto o una regla de importación caería a un valor que el Dueño no eligió. Descartada.
- **Completar o reescribir el archivo:** borra la evidencia del error. Descartada.

## Consecuencias
- El aviso queda en el registro, no en pantalla. Mostrarlo en los avisos de salud queda para cuando se haga esa pantalla.

## Cómo se revierte
Volver a devolver el error en los tres usos de `oPorDefecto` de `cmd/server/main.go`.
