# 0082 — Modelos del sistema que se eliminan y se vuelven a poner, y el cartel que se usa siempre

- Estado: aceptada (Dueño, 2026-12-22: «lo que me recomiendes pero hace los 6 puntos»). El texto del maestro espera la propuesta 0068.
- Tarea: T-PC6-21 (continuación)
- Requisitos: RF-15, RF-16. Extiende ADR 0068, 0077 y 0078; cambia D9 del plan de T-PC6-21.

## Contexto
El Dueño quiere eliminar modelos, también los que trae el sistema. Los de etiqueta del sistema son filas de `modelo_etiqueta` con `fabrica` (migración 0064); los de cartel son moldes dibujados en la pantalla, sin fila en la base.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Borrarlos para siempre | Más simple | Un toque de más deja al local sin un modelo que solo vuelve reinstalando |
| B. Baja que se puede deshacer, guardada en la base | Se recupera desde la pantalla | Tabla nueva para los de cartel |

## Decisión
Opción B.
1. **Etiquetas:** `activo` de una fila con `fabrica` va y viene. La clásica no se da de baja; la baja de un subido sigue siendo final. Si se elimina el que se usa siempre, vuelve la clásica.
2. **Carteles:** `modelo_cartel_fijo` guarda qué claves están activas. El dominio (`ofertas/dominio/modelos_fijos.go`) saca las eliminadas de `Partes.modelos`; la versión de la oferta no cambia, así que un cartel ya encolado sigue valiendo.
3. **Los que hacen falta:** no se eliminan `verduleria`, `dos_por_uno`, `combo`, `precio` ni `condicion`, y queda al menos uno entre `precio_gigante` y `semana` (409 `modelo_necesario`). Así ninguna oferta se queda sin cartel.
4. **El que se usa siempre:** `modelo_cartel_predeterminado` (una fila). `Partes.modelo_predeterminado` lleva la clave, `subido:<id>` o null. En la pantalla manda sobre el último usado, solo donde sirve.
5. **Cambia D9 de T-PC6-21:** con un pesable tildado el selector ya no vuelve a la clásica. La pantalla imprime con el modelo elegido los que le sirven (de a 20) y el resto con la clásica, con aviso antes de imprimir. El backend sigue rechazando un pesable con un modelo que no sirve (409).

## Consecuencias
- Rutas nuevas, solo del Dueño: `GET /api/carteles/modelos-fijos`, `POST …/{clave}/baja`, `POST …/{clave}/restaurar`, `POST …/prueba`, `POST /api/carteles/modelo-predeterminado` y `POST /api/etiquetas/modelos/{id}/restaurar`.
- Un modelo de cartel nuevo del sistema necesita su clave en el dominio y en una migración (el `CHECK` de la tabla).

## Actualización
ADR 0119 (2026-12-25): en el punto 3, `estante` reemplaza a `verduleria`, que ahora se puede eliminar.
