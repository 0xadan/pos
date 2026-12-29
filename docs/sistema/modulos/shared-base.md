# shared: base y piezas comunes

Dinero, base de datos, configuración, servidor web, diagnóstico y las ayudas para archivos e impresos. Leelo para saber
qué pieza usar y qué cuidado pide. La lista completa está en [el índice de shared](shared.md), y lo de PIN y secretos, en
[seguridad](shared-seguridad.md). El outbox, el recorrido de un pedido y el arranque ya están explicados en
[arquitectura](../arquitectura.md): acá solo se enlazan.

## Para qué está

Son las piezas que evitan resolver dos veces lo mismo, y en especial lo que sale mal si cada uno lo hace a su manera: un
redondeo, una fecha, un archivo a medio escribir.

## Servicios principales

Las rutas cortas (`shared/…`) cuelgan de `backend/internal/`.

### Dinero: `dinero/`

Tres tipos, todos enteros: `Centavos`, `Milesimas` (cantidades) y `PuntosBasicos` (porcentajes; 100 son el 1 %). Nada de
decimales, porque una suma con decimales pierde centavos. Una prueba busca decimales en el paquete.

| Para | Usar |
| :--- | :--- |
| Precio por cantidad | `ImporteLinea` |
| Un porcentaje de algo | `AplicarPorcentaje` |
| Un precio calculado, al múltiplo elegido | `RedondearPrecio`; en una suba, `RedondearPrecioDeSuba` |
| Que el redondeo no baje del costo | `RespetarCosto`, después de redondear |
| Repartir un descuento entre renglones sin perder un centavo | `Prorratear` |
| Costo con IVA y otros impuestos | `CostoConImpuestos` |
| Leer lo que escribió una persona | `ParsearImporteAR` y `ParsearCantidadAR` |
| Mostrar | `FormatearPantalla`, `FormatearImpreso` o `FormatearCSV`, según adónde va |

Las reglas de redondeo están en `.claude/rules/dinero.md`. La pantalla tiene su propia versión de algunas cuentas, solo
para mostrar: el que decide es el servidor.

### Base: `db/`

- **Una conexión escribe y cuatro leen.** Quien escribe espera su turno. Por eso una transacción tiene que ser corta: sin
  red, sin impresora y sin calcular la huella de un PIN adentro.
- `EnTransaccion` guarda todo o nada. `EnLectura` hace varias consultas sobre la misma foto de la base. `EnSavepoint`
  permite deshacer una parte sin perder el resto.
- `Fecha` y `LeerFecha` son la única forma de guardar y leer una fecha: siempre en UTC y con el mismo largo, para que
  ordenar por texto ordene por hora.
- `EsUnico` y `EsRegla` reconocen el error de un índice único o de una regla de la base, para contestar algo entendible.
- `Migrar` aplica las migraciones al abrir, cada una en su transacción. No sigue si una ya aplicada cambió
  (`ErrMigracionAlterada`) o si la base es más nueva que el programa (`ErrBaseMasNueva`).
- `AbrirExistenteSinMigrar` abre sin tocar la estructura. La usan los comandos que miran una base que puede ser de otra
  versión, como restaurar.

### Cola: `outbox/`

Cómo trabaja y cómo se agrega un evento: [Trabajo en segundo plano](../arquitectura/segundo-plano.md).

### Hora y claves: `reloj/`, `solicitud/`, `cuit/`

- `reloj.Reloj` se recibe como parámetro, así una prueba puede adelantar la hora con `reloj.Falso`. `ZonaAR` es la hora
  argentina, para mostrar y para cortar los días.
- `solicitud.ClaveValida` revisa la clave que manda la pantalla en una operación de plata, la que permite repetir el
  pedido sin cobrar dos veces. Solo mira la forma; que sea única lo cuida un índice de cada tabla.

### Configuración

Son cuatro paquetes y conviene no confundirlos:

| Paquete | Qué lee | Si está mal |
| :--- | :--- | :--- |
| `config/` | Las variables `POS_*` de carpetas, dirección e impresora. `POS_ARCA` no: la lee `backend/cmd/server/arca.go` | No arranca |
| `flags/` | `features.json`, las llaves | No arranca |
| `atajos/` | `atajos.json`, las teclas | No arranca; si solo falta una acción, la completa |
| `configuracion/` | Los archivos que se editan desde la pantalla | Rechaza el cambio y queda lo anterior |

**Cómo se guarda un cambio** (`Guardar`, `shared/configuracion/servicio.go`). Cada archivo editable es una `Seccion`,
con su forma de validar y de aplicar. La pantalla manda la huella de lo que leyó; si el archivo cambió en el medio, se
rechaza para no pisar a otro. Después pide el PIN. Recién ahí abre la transacción, donde anota en la auditoría una fila
por cada valor que cambió y reemplaza el archivo. Si no cambió nada, no pide el PIN ni guarda. Si la base no confirma,
vuelve el archivo anterior. Al final lo aplica sin reiniciar; si eso falla, el cambio ya está guardado y la pantalla
dice que hay que reiniciar.

Las secciones de `features.json` y `atajos.json` están en `shared/configuracion/secciones.go`. Las demás dependen de un
módulo y están en `backend/cmd/server/configuracion.go`.

`flags.Vigente` tiene las llaves en uso. Un servicio que quiera enterarse de un cambio sin reiniciar le pregunta cada
vez, en lugar de guardarse una copia.

El **primer uso** (la guía de la primera vez) también está en `configuracion/`: `primeruso.go` y `primeruso_datos.go`.

### Servidor: `servidor/`, `tiemporeal/`, `web/`

Explicados en [Un pedido HTTP](../arquitectura/pedido-http.md). Lo que se usa todos los días es `servidor.LeerJSON`,
`ResponderJSON` y `ResponderError`; para un cuerpo de más de 64 KiB, `LeerJSONHasta` con su tope.

### Diagnóstico y armado: `diagnostico/`, `cableado/`

`diagnostico` revisa la PC en 14 controles (el 14, «Celulares», solo lee lo que dice Tailscale, nunca da FALLA, y en la pantalla aparece solo si los celulares están configurados o caídos): impresora, carpetas, reloj, disco, memoria, última copia y otros. El comando
de terminal corre todos, con una prueba de velocidad sobre una base temporal. La pantalla muestra los de solo lectura y
suma lo que el servidor ya sabe de Mercado Pago, ARCA y Drive, sin consultar a nadie.

`cableado.SinConectar` busca en un servicio lo que quedó sin conectar al arrancar.

### Archivos e impresos

- **`archivo.EscribirAtomico`** escribe en un temporal y recién al final lo pone en su lugar. Un corte deja el archivo
  viejo o el nuevo, nunca uno cortado. Lo deja legible para todos: no sirve para secretos.
- **`csvseguro.Celda`** va en cada celda con texto. Un producto llamado `=1+1` se abriría como fórmula en la planilla.
- **`imagen.Adquirir`** da el turno para decodificar una foto. La PC tiene 4 GB: dos fotos grandes a la vez pesan.
- **`raster`** pasa un PNG a puntos blancos y negros para la Epson o para un PDF. Revisa el tamaño antes de abrirlo.
- **`pdf`** escribe el PDF a mano, con la letra Helvetica que ya trae todo lector. Con los mismos datos da los mismos
  bytes, y así las pruebas comparan archivos.
- **`whatsapp.Enlace`** arma la dirección con el teléfono y el texto. Con un teléfono que no entiende, devuelve vacío y
  la pantalla no ofrece mandarlo.

## Puertos y adaptadores

`reloj.Reloj` (`Sistema` y `Falso`), y `Sistema` y `Carga` en `shared/diagnostico/puertos.go`, con adaptador `falso`
para los dos. El real de `Carga` está en `backend/cmd/server/diagnostico.go`. El de `Sistema` es `linux`, que solo puede
correr tres comandos de Linux, con un tope de 5 segundos.

## Tablas propias

`outbox`, `ajuste_sistema`, `primer_uso_dato` y `schema_migraciones`, en
[Copias, outbox y ajustes](../datos/copias-y-ajustes.md).

## Rutas

`GET /api/configuracion` y `PUT /api/configuracion/{seccion}`, `/api/primer-uso`, `/api/caja/teclado`,
`/api/caja/features`, `/salud` y `/ws`. Con su permiso: `grep '| shared |' docs/sistema/generado/rutas.md`. Las del
diagnóstico están en `backend/cmd/server/`.

## Eventos

No publica en el outbox. Después de guardar una sección, el servidor manda el aviso `configuracion_cambiada` por
WebSocket y cada pantalla vuelve a pedirla.

## Quién depende de él

Todos los módulos. `dinero` y `db` son los más usados: cambiar una función ahí se siente en todo el sistema.

## Reglas que no se rompen

`.claude/rules/dinero.md`, `.claude/rules/base-de-datos.md` y, para el diagnóstico, `.claude/rules/instalacion.md`.

## Trampas

- **Una llave nueva en `features.json` puede dejar sin arrancar a una PC ya instalada.** Su archivo no la tiene, y la
  lectura es estricta. Hay que marcarla como opcional en `exigirCampos` y darle un valor en `Decodificar`
  (`shared/flags/flags.go`).
- **Agregar una migración nunca es editar una anterior.** Cambia la huella y el programa no arranca.
- **Llamar a `EnTransaccion` desde adentro de otra se traba** para siempre: esperan la misma conexión.
- **`atajos.json` se completa solo, `features.json` no.** Una acción nueva toma su tecla por defecto; si está ocupada, la
  primera libre.
- **Un cambio a mano en un archivo de `config/`** no se ve hasta reiniciar.
- **`raster` y las fotos** tienen límites de tamaño: sin ellos, una imagen chica en bytes puede ocupar toda la memoria.
- **Compilar el servidor sin compilar antes la pantalla** da un programa que responde 503 en la página principal.

## Pruebas que lo cuidan

En `backend/internal/`:

- `shared/dinero/dinero_test.go`, `precio_test.go`, `prorrateo_test.go` y `sinfloat_test.go`.
- `shared/db/migrar_test.go`, `transaccion_test.go` y `base_test.go`.
- `shared/flags/flags_test.go`, `shared/atajos/atajos_test.go`, `shared/configuracion/servicio_test.go` y
  `shared/config/config_test.go`.
- `shared/diagnostico/chequeos_test.go`, `shared/pdf/documento_test.go`, `shared/raster/raster_test.go` y
  `shared/whatsapp/whatsapp_test.go`.

`redpruebas` no prueba nada: es la ayuda que corta cualquier salida a internet durante las pruebas.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Una llave nueva | El campo en `Features` y su valor por defecto (`shared/flags/flags.go`), el renglón en `shared/flags/catalogo.go`, `config/features.json` y su control en el panel que corresponda de `frontend/src/components/configuracion/`. Paso a paso, en [la receta](../recetas/opcion-de-configuracion.md). Antes, la primera trampa de arriba. El recorrido completo: la receta [Opción de configuración](../recetas/opcion-de-configuracion.md) |
| Que un archivo de `config/` se edite desde la pantalla | Una `Seccion` en `backend/cmd/server/configuracion.go` |
| Una acción nueva con tecla | La receta [Atajo](../recetas/atajo.md) |
| Un control nuevo de la PC | La función en `shared/diagnostico/chequeos.go` y su lugar en la lista de `Diagnosticar` (`shared/diagnostico/informe.go`); si se ve en la pantalla, también `shared/diagnostico/pantalla.go` |
| Una variable `POS_*` de carpetas o dirección | `shared/config/config.go`, `scripts/mint/pos.service`, `scripts/instalar.sh` y `scripts/mint/comun.sh`. En una PC ya instalada hay que reinstalar |
| Una regla de redondeo | `shared/dinero/precio.go` (es una decisión del Dueño: ver los ADR que cita la regla) |
