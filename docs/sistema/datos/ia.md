# Datos: IA

Lo que se guarda del asistente y de las lecturas de boletas, listas y fotos. Leelo si vas a tocar el cupo
diario, el historial del asistente o una lectura. Qué dato puede salir hacia Gemini (el servicio de IA de
Google) está en `.claude/rules/consultas-externas.md`. Una boleta leída termina en una compra, y una lista, en
`lista_proveedor_carga` ([Stock y compras](stock-y-compras.md)), recién cuando una persona la confirma.

```mermaid
erDiagram
  asistente_conversacion ||--o{ asistente_mensaje : tiene
  asistente_mensaje ||--o{ asistente_paso : "consultó con"
  asistente_mensaje ||--o| asistente_adjunto : "trae una boleta"
  asistente_adjunto |o--o{ lectura_boleta : "se leyó en"
  lectura_boleta ||--o| lectura_boleta_resultado : "terminó en"
  lectura_boleta ||--o| lectura_boleta_revision : "lo leído"
  lectura_lista ||--o| lectura_lista_resultado : "terminó en"
```

## La idea que se repite

**El pedido se guarda antes de llamar a Gemini, y el resultado después, en otra fila.** Así un pedido cuenta
para el tope del día aunque se corte la luz en el medio, y nadie puede gastar de más reintentando. Un pedido sin
resultado está en curso, se cortó o no se pudo guardar cómo terminó.

Por eso los pedidos y los resultados son dos tablas y no una columna de estado: las dos son de solo agregado.

No siempre es así: `asistente_texto_pedido` usa una sola fila, `foto_quitar_fondo_uso` no guarda resultado, y
las sugerencias de categoría no dejan ninguna fila ni tienen tope diario.

## Qué es cada tabla

- **`asistente_conversacion`** y **`asistente_mensaje`**: lo que preguntó el Dueño y lo que se contestó. El
  `estado` de la respuesta dice si terminó bien o se cortó, y por qué.
- **`asistente_paso`**: cada función que el asistente usó para contestar, con sus argumentos y lo que devolvió.
  Cuelga del mensaje **del Dueño**, no de la respuesta. Un borrador que arma el asistente (oferta o etiqueta)
  apunta al paso que lo creó.
- **`asistente_adjunto`**: la foto de boleta que se le adjuntó. Guarda la huella y el tipo, no la imagen.
- **`asistente_texto_pedido`**: los textos cortos pedidos a la IA. Es la excepción: la misma fila nace `PEDIDO`
  y se cierra una sola vez.
- **`lectura_boleta`** y **`lectura_lista`**: cada lectura pedida. El token une la lectura con lo que se guarda
  después.
- **`lectura_boleta_revision`**: los renglones leídos de una boleta, para poder revisarlos más tarde sin pagar
  otra lectura. Si no se puede guardar, la lectura manual sigue; la del asistente falla.
- **`foto_quitar_fondo_uso`**: una fila por cada «Quitar fondo». Existe solo para contar el tope diario.
- **`llm_clave_rechazo`**: una fila que avisa que Gemini rechazó la clave cargada. Se borra con la primera
  respuesta buena.

## Copias y cuál manda

Una lectura es una propuesta. Los costos que valen son los de la `compra` que confirmó una persona. Los archivos
están en carpetas de `POS_DIR_DATOS` (`boletas/`, `listas/`, `fotos/`) y no entran en la copia de seguridad:
después de restaurar puede haber una lectura sin su foto.

## Trampas

- **El tope del día se cuenta sobre estas tablas**, con el día de Buenos Aires y no el UTC. El del asistente
  suma los mensajes del Dueño y los textos pedidos (`ContarPedidos`). Agregar un uso de la IA que no deje fila
  es un uso sin tope.
- La clave de Gemini no está acá: está cifrada en `secreto`, ver
  [Usuarios y auditoría](usuarios-y-auditoria.md).
- `llm_clave_rechazo` vale solo si su fecha coincide con la de la clave cargada. Al cambiar la clave deja de
  valer sola.
- Los argumentos y resultados de `asistente_paso` tienen tope de tamaño. Una función nueva que devuelva mucho se
  recorta y marca `recortado`.
- No hay limpieza de conversaciones viejas: no se pueden borrar.

## Dónde se escribe

`backend/internal/compras_ia/adaptadores/sqlite/`: `asistente.go`, `lecturas.go`, `usos_fondo.go`,
`usos_del_dia.go` (los conteos) y `clave.go`.
