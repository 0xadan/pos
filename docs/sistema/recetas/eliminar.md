# Receta: eliminar algo

Para sacar una función, una ruta, una pantalla, una tecla o una opción. Borrar el código es la parte fácil. Lo difícil
es que las PC instaladas ya tienen datos y archivos de configuración que lo nombran. Para dar de baja un producto o un
cliente no hace falta programar: es una acción del sistema.

## Antes de empezar

- **Que lo haya pedido el Dueño**, y que el documento maestro ya no lo pida. Si lo pide, primero va la propuesta.
- **Quién lo usa**: `grep` del nombre en `backend/`, `frontend/`, `scripts/`, `config/`, `docs/` y `.claude/rules/`.
  Buscá también el texto que ve la persona y el nombre en la base.
- **Si alcanza con esconderlo.** Una llave apagada se vuelve a prender; lo borrado hay que rehacerlo.

## Qué no se toca nunca

| Qué | Por qué | Qué se hace |
| :--- | :--- | :--- |
| **Una migración ya aplicada** | El programa guarda su huella. Si cambia o falta, no arranca | Otra migración |
| **Una tabla de registro**: ventas, pagos, comprobantes, movimientos, auditoría, outbox | Es la historia, y la base no deja borrar | Se deja de escribir |
| **Los datos de una columna que ya no se usa** | No hay vuelta atrás | La columna queda, sin usar |
| **La frase de una acción auditada** (`backend/internal/shared/auditoria/resumen.go` y `frontend/src/lib/auditoriaVista.ts`) y su lugar en `Acciones()` | Los renglones viejos se siguen mostrando | Se deja de anotar, no de mostrar |

## Pasos

Al revés que para agregar: de la pantalla hacia la base.

1. **La pantalla**: el botón, la vista, el cliente de `lib/`, el estado y sus pruebas. Si tenía dirección propia,
   sacala de `lib/gestion.ts` y de `App.svelte`. Un acceso guardado a esa dirección cae en la caja; si se mudó, se
   redirige como hace `hashControlRedirigido`.
2. **La tecla y la opción**: leé primero el apartado de abajo.
3. **La ruta**: el manejador, su línea en `rutas.go` y **su permiso** en `backend/internal/shared/permisos/rutas.go`.
   Si era crítica, también en `TestVedadas_ListaFijaDeRutasCriticas`.
4. **El evento**: primero se deja de publicar. **El manejador queda** hasta que no pueda haber pendientes: sin él,
   quedan en la cola para siempre. Después se saca de `contratos_test.go` y `contratos_campos_test.go`.
5. **El servicio, el dominio y las consultas**, con sus pruebas y lo que solo usaban ellas.
6. **La base**: casi siempre, nada.
7. **Lo que queda alrededor**: `frontend/e2e/`, `testdata/`, `Makefile`, `scripts/`, `.github/workflows/`,
   `.claude/rules/`, `docs/sistema/` y las listas generadas.
8. **El `CHANGELOG.md`**, si el Dueño lo usaba: qué se sacó y qué hacer en su lugar.

## Una llave, una variable o una tecla: la trampa grande

`features.json`, `atajos.json` y otros archivos de configuración se leen de forma estricta: **un nombre desconocido no
deja arrancar el programa**, también adentro de un grupo como `fuentes_codigos`. Si sacás una llave del código, la PC
instalada la sigue teniendo en su archivo, y actualizar no toca esos archivos. Con una copia vieja recuperada pasa lo
mismo.

Por eso, en orden:

1. **Preferí no sacarla.** Una acción puede cambiar de sentido sin cambiar de nombre: `justo` quedó así cuando pasó a
   ser «Agregar pago».
2. **Si hay que sacarla, la lectura tiene que aceptar el nombre viejo y descartarlo**, en la misma versión. Hoy no hay
   nada hecho para eso: hay que programarlo y probarlo con un archivo viejo.
3. **Una variable `POS_*` que nadie lee no molesta**, pero se saca de `scripts/mint/pos.service`, del instalador, del
   `Makefile`, de `servidor.sh` y del CI.

Sale de leer `Decodificar` (`backend/internal/shared/flags/flags.go`) y `decodificar`
(`backend/internal/shared/atajos/atajos.go`). Todavía no se sacó ninguna con el sistema instalado, así que no hay un
ejemplo.

## Ejemplo para imitar

- **Una función reemplazada por otra:** la nota de vencimiento, en el commit `3c271a92`. Se fueron la ruta, el
  componente, su lógica y sus pruebas; la columna `nota_vencimiento` sigue en la base. El commit trae otras cosas:
  buscá `nota_vencimiento`.
- **Piezas de pantalla viejas:** `b6140421`. Muestra también cómo achicar las excepciones de
  `frontend/diseno/consistencia.test.ts`.
- **Código sin uso, nada más:** `9bc66e4f`. Un solo tema por commit.

## Qué piden las pruebas

- `TestPermisos_TodosLosPatronesClasificados`: falla si queda clasificada una ruta que ya no existe.
- `consistencia.test.ts`: falla si una excepción anotada ya no hace falta.
- `generar.py --check`: listas viejas, y archivos o enlaces que `docs/sistema/` nombra y ya no están.
- `make lint` encuentra funciones **privadas** de Go (las que empiezan en minúscula) que nadie usa. **No encuentra**
  nada público ni un componente de Svelte huérfano: para eso, `grep`.

## Qué se olvida siempre

- **La versión anterior, si hay que volver.** Se recupera la copia previa a la actualización: el código viejo tiene
  que encontrar lo suyo. Otra razón para no borrar columnas.
- **Los datos a medio hacer.** Un ticket en espera, un cobro abierto o una factura pendiente que usaban lo que
  sacaste.
- **Un código compartido.** Que parezca de una sola pantalla no alcanza: buscá quién más lo importa.
- **Las decisiones no se borran.** El ADR viejo se marca como reemplazado y se enlaza el nuevo.
- **La prueba que se saca con la función.** Mirá si además cuidaba otra cosa que sigue viva; si es así, se reescribe.

## Cómo comprobarlo

`grep` del nombre en todo el repo: lo que quede tiene que tener un motivo (migraciones, ADR, `CHANGELOG.md`,
historia). Después, `make test`, `make lint`, `python3 scripts/documentacion/generar.py --check` y, si tocaba la caja,
`make test-e2e`. Por último, **arrancá la versión nueva con una base y una configuración de la versión anterior**, de
desarrollo: es lo que va a pasar en el local.
