# Receta: agregar una tabla o una columna

Para cambiar la forma de la base con una **migración**: un archivo `.sql` numerado que el programa aplica solo al
arrancar, una única vez. No sirve para corregir datos cargados: eso se hace desde el programa, con su movimiento o su
ajuste. Las trampas de fondo están en [Datos](../datos.md#agregar-una-migración); acá va qué hacer con cada una.

## Antes de empezar

- [Datos](../datos.md): convenciones y los tres tipos de tabla.
- El archivo de `docs/sistema/datos/` que cubre esa tabla: ahí dice qué manda y qué se escribe solo.
- La skill `.agents/skills/sqlite-migraciones/SKILL.md` y la regla `.claude/rules/base-de-datos.md`.
- `grep '<tabla>' docs/sistema/generado/tablas.md`: quién es el dueño, si se puede borrar y qué triggers tiene. Un
  **trigger** es una regla que la base corre sola al insertar, cambiar o borrar.

## Pasos

1. **El archivo**, en `backend/migrations/`, con el número siguiente al último: cuatro cifras, guion bajo, minúsculas.
   Arriba, un comentario con el requisito y el motivo.
2. **Una tabla nueva** termina en `STRICT`. Lleva `CHECK` en lo que tiene límites y `REFERENCES` en lo que apunta a
   otra. Si es un registro (ventas, pagos, movimientos), también triggers que prohíban cambiar y borrar.
3. **Una columna nueva** se suma con `ALTER TABLE … ADD COLUMN`. O admite `NULL`, o trae un valor por defecto: la
   tabla ya tiene filas.
4. **Su prueba**, en `backend/migrations/<tema>_test.go`: qué acepta, qué rechaza y que lo de solo agregado no se deje
   cambiar.
5. **El dueño de la tabla**, en `duenoDeTabla` (`backend/internal/cruces_tablas_test.go`).
6. **Las listas a mano de las pruebas**, que están abajo.
7. **El código que la lee y la escribe**, en `adaptadores/sqlite/` del módulo dueño.
8. **Regenerar las listas** y sumar la tabla o la columna a su archivo de `docs/sistema/datos/`.

## Ejemplo para imitar

- **Una columna simple:** `backend/migrations/0127_producto_vence_el.sql` con `vence_el_test.go`, commit `3c271a92`.
- **Una tabla de solo agregado:** `backend/migrations/0124_control_lote.sql` con `control_lote_test.go`, commit
  `b433f276` (ahí tenía el número 0122). La prueba intenta cambiar, borrar y pisar con `INSERT OR REPLACE`, y exige
  que las tres fallen.
- **Rehacer una tabla** porque cambió un `CHECK` o un `UNIQUE`: el apartado que sigue.

## Rehacer una tabla

SQLite no deja cambiar un `CHECK` ni sacar un `UNIQUE`: hay que crear la tabla de nuevo. El orden, dentro del mismo
archivo:

1. Si otras tablas la apuntan y no las vas a rehacer también, `PRAGMA defer_foreign_keys = ON;` al principio. Sin eso
   el `DROP` falla; con eso, las referencias se controlan recién al terminar.
2. Copiar las filas a una tabla auxiliar, borrar la original, **crearla con el mismo nombre**, volver a insertar
   nombrando las columnas y borrar la auxiliar.
3. Volver a crear **todos** sus índices y triggers: se fueron con la tabla, y nada avisa si falta uno. Los triggers y
   los índices únicos salen de `grep '| <tabla> |' docs/sistema/generado/tablas.md`. **Los demás índices no están ahí**:
   `grep -n 'INDEX .* ON <tabla> ' backend/migrations/*.sql`. De cada uno vale la última versión, y no se repone lo que
   una migración posterior sacó.

**No la armes con otro nombre para renombrarla después** si la nombra un trigger o una vista de otra tabla: el
`RENAME` falla. Sirve solo si nadie la nombra, como en `0113_modelo_cartel_estante.sql`. Con las hijas y las vistas
rehechas en el mismo archivo, el modelo es `0119_anulacion_cobro_cc.sql`.

Se probó en una copia con `pago`, que apuntan ocho tablas: con estos pasos los pagos quedaron, las referencias
siguieron enteras y los triggers volvieron a cuidar. Su prueba tiene que arrancar de una base **con filas** en la
versión anterior; el modelo es `TestMigracion0119_AnulacionCobroCC`.

La **0137** (`usuario`, con 45 referencias) es la primera que usa `defer_foreign_keys`. Se rehizo con el mismo nombre, sin
`RENAME`, y las claves de las hijas se controlan al COMMIT. Como sumó columnas en `usuario`, `esquema_test.go` fija el orden de
las 14 columnas viejas y la prueba de migración corre desde una base con filas ([ADR 0147](../../decisiones/0147-encargado-y-vista-simple.md)).

## Lo que piden las pruebas

Se agregó una migración de prueba con una tabla, una columna en `cliente` y otra en `pago`:

| Prueba | Qué pidió |
| :--- | :--- |
| `TestCrucesDeTablasEntreModulos` (`backend/internal/cruces_tablas_test.go`) | El dueño de la tabla nueva |
| `TestEsquema_TablasStrict` (`backend/migrations/esquema_test.go`) | La tabla, en la lista escrita a mano de todas las tablas |
| `TestClientes0007_ColumnasIndicesYCheck` (`clientes_cc_pagos_test.go`) | La columna nueva de `cliente` y la de `pago` |

Con una columna en `producto` falló `TestCatalogo_Columnas` (`catalogo_test.go`), por lo mismo. Otras tablas tienen su
lista en su propia prueba; para encontrarla, `grep -rln "pragma_table_info\|columnasDe(" backend/migrations`. **Muchas
no tienen ninguna**: ahí la columna entra sin que nadie pregunte.

`TestEmbebidas_Integridad` controla el nombre del archivo y que no falte ningún número.

## Qué se olvida siempre

- **El número, si se trabaja en dos ramas a la vez.** Las dos usan el siguiente y chocan al juntarse. Se renumera la
  que entra después, antes de que se aplique en alguna PC (pasó en los commits `e5633a02` y `ae17b76c`).
- **La base de desarrollo ya la aplicó.** Si editás el archivo después de levantar `make dev`, ese programa no arranca
  más: guarda la huella de cada migración. Antes de integrarla podés empezar con datos de desarrollo nuevos; una vez
  integrada, va otra migración.
- **Los triggers que nombran columnas.** En un registro que cambia de estado, la columna nueva queda sin protección si
  no se rehace el trigger ([Datos](../datos.md#agregar-una-migración)).
- **Leer la tabla desde otro módulo.** Solo se puede si está en `lecturasPermitidas` del mismo archivo que
  `duenoDeTabla`. Antes de sumarla ahí, mirá si no corresponde pedírsela al módulo dueño
  ([Entre módulos](../arquitectura/entre-modulos.md)).
- **No hay vuelta atrás.** Las migraciones van solo hacia adelante. Volver a la versión anterior es recuperar la copia
  previa, así que se pierde lo cargado después.
- **Las copias viejas también pasan por acá.** Al recuperar una, el programa le aplica las migraciones que le faltan:
  tiene que andar sobre una base con datos, no solo sobre una vacía.

## Cómo comprobarlo

Desde `backend/`. El segundo comando tarda unos minutos:

```bash
go test ./internal
go test ./migrations
```

Después, las pruebas de `adaptadores/sqlite/` del módulo dueño y `python3 scripts/documentacion/generar.py --check`.
