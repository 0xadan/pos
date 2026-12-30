# shared

Las piezas comunes que usan todos los módulos: dinero, base, cola, sesión, PIN, auditoría. Este archivo es el índice:
dice qué hay y cuándo usarlo. Leelo antes de escribir una ayuda nueva, porque es probable que ya exista. El detalle está
en [seguridad](shared-seguridad.md) y en [base y piezas comunes](shared-base.md). Si el cambio es de ventas, cobros o
productos, no es acá.

## Para qué está

Son 30 paquetes en `backend/internal/shared/`. Tienen una sola regla: **`shared` no importa a ningún módulo**, así
cualquiera lo puede importar sin armar un círculo. Hoy se cumple, pero la única prueba que lo mira es para `compras_ia`
(`backend/internal/modulos_test.go`): con los demás hay que fijarse al agregar un import. Lo que necesite saber de
ventas, productos o facturas va en un módulo, aunque lo usen varios.

## Servicios principales

### Seguridad: [shared-seguridad.md](shared-seguridad.md)

| Paquete | Para qué | Cuándo usarlo |
| :--- | :--- | :--- |
| `usuarios` | El Dueño, los cajeros, el PIN, los bloqueos y los permisos por cajero | Una acción que pide PIN o un permiso nuevo |
| `sesion` | Qué dispositivo pide: emparejar, cookie | Casi nunca; para saber el dispositivo, `sesion.DispositivoDe` |
| `operador` | Quién está usando la caja, viajando en el contexto del pedido | `operador.ID` y `operador.De`, para auditar o distinguir al Cajero |
| `permisos` | Qué rutas puede usar un Cajero y qué costos se le tapan | Siempre que se agrega una ruta |
| `auditoria` | El registro de acciones delicadas y su consulta | Una acción nueva que tiene que dejar rastro |
| `cifrado` | Clave de datos, cifrado de secretos y clave de las copias | Guardar una credencial |
| `registro` | El registro del servidor (log), con filtro de secretos, y el tipo `Secreto` | Todo lo que llega con un PIN, un token o una clave |
| `firma` | Firmar y comprobar los paquetes de actualización | Solo desde los comandos de firma |

### Datos y plata: [shared-base.md](shared-base.md)

| Paquete | Para qué | Cuándo usarlo |
| :--- | :--- | :--- |
| `dinero` | Centavos, milésimas, porcentajes, redondeos y prorrateo | Toda cuenta con plata o cantidades |
| `db` | Abrir la base, transacciones, migraciones, fechas | Todo lo que lee o escribe la base |
| `outbox` | La cola de lo que se hace después de guardar | Un efecto posterior a una operación |
| `reloj` | La hora, y una falsa para las pruebas | En vez de `time.Now` en un servicio |
| `solicitud` | Validar la clave contra pedidos repetidos | Una operación de plata que se puede reintentar |
| `cuit` | Validar y normalizar un CUIT | Al recibir uno |

### Configuración: [shared-base.md](shared-base.md)

| Paquete | Para qué | Cuándo usarlo |
| :--- | :--- | :--- |
| `config` | Las variables `POS_*` de carpetas, dirección e impresora | Una carpeta o dirección nueva |
| `flags` | Las llaves de `features.json` | Prender o apagar una función |
| `atajos` | El mapa de teclas de `atajos.json` | Una acción nueva con tecla |
| `configuracion` | Cambiar esos archivos desde la pantalla, y el primer uso | Que un archivo de `config/` se pueda editar |

### Servidor: [shared-base.md](shared-base.md)

| Paquete | Para qué | Cuándo usarlo |
| :--- | :--- | :--- |
| `servidor` | Leer y responder JSON, controlar el origen, armar las rutas | Toda ruta |
| `tiemporeal` | Los avisos por WebSocket | Avisar algo a la pantalla en el momento |
| `web` | La interfaz compilada, adentro del programa | No se usa desde los módulos |
| `diagnostico` | Los 14 controles de la PC | Un control nuevo |
| `cableado` | Nombrar lo que `run` olvidó conectar | Un método `SinConectar` |

### Archivos e impresos: [shared-base.md](shared-base.md)

| Paquete | Para qué | Cuándo usarlo |
| :--- | :--- | :--- |
| `archivo` | Escribir un archivo sin dejarlo a medias | Exportar a una carpeta |
| `csvseguro` | Que una celda no se ejecute como fórmula en la planilla | Todo CSV |
| `imagen` | Decodificar una foto por vez, para no llenar la memoria | Procesar una foto |
| `raster` | Pasar un PNG a puntos blancos y negros | Imprimir una imagen |
| `pdf` | Escribir un PDF sin bibliotecas | Los carteles |
| `whatsapp` | Armar el enlace para mandar un mensaje | Un botón de WhatsApp |
| `redpruebas` | Impedir que una prueba salga a internet | Solo en pruebas |

## Puertos y adaptadores

Casi todo es código directo, sin puertos. Las excepciones que hablan con el mundo de afuera son `reloj` (`Sistema` y
`Falso`) y `diagnostico` (`adaptadores/linux` y `adaptadores/falso`).

## Tablas propias

`usuario`, `dispositivo`, `log_auditoria` y `secreto` están explicadas en
[Usuarios y auditoría](../datos/usuarios-y-auditoria.md); `outbox`, `ajuste_sistema`, `primer_uso_dato` y
`schema_migraciones`, en [Copias, outbox y ajustes](../datos/copias-y-ajustes.md). El dueño exacto de cada una:
`grep '| shared |' docs/sistema/generado/tablas.md` (`schema_migraciones` no figura: la crea `Migrar`).

## Rutas

`grep '| shared |' docs/sistema/generado/rutas.md`. Son las de sesión, operador, usuarios, auditoría, teclado, llaves,
configuración, primer uso, `/salud`, `/ws` y la interfaz. Las del diagnóstico figuran como `cmd`, porque están en
`backend/cmd/server/`.

## Eventos

No publica ninguno. `outbox` y `tiemporeal` son los medios por los que los publican los demás. Los de cada módulo están
en [eventos.md](../generado/eventos.md).

## Quién depende de él

Todos los módulos y `backend/cmd/server`. Un cambio en `dinero`, `db`, `registro` o `usuarios` alcanza a medio sistema:
hay que correr `make test` completo, no solo la prueba del paquete.

## Reglas que no se rompen

- `.claude/rules/seguridad.md`: secretos, PIN y auditoría.
- `.claude/rules/dinero.md`: tipos y redondeos.
- `.claude/rules/base-de-datos.md`: transacciones, migraciones y outbox.
- [Entre módulos](../arquitectura/entre-modulos.md): qué puede importar a qué.

## Trampas

- **`shared` lee tablas ajenas por SQL en pocos casos** (la auditoría y el primer uso). Están en una lista y no se suman
  más.
- **Varias reglas viven dos veces**, en Go y en la pantalla: el formato del dinero, el enlace de WhatsApp y el catálogo
  de acciones con tecla. Si cambia una, cambia la otra.
- **`config`, `configuracion` y `flags` no son lo mismo.** `config` lee las variables del arranque; `flags`, las llaves
  de `features.json`; `configuracion` es lo que permite editar los archivos desde la pantalla.
- **`sesion` y `operador` tampoco.** La sesión es del aparato; el operador es la persona.

## Pruebas que lo cuidan

Casi todos los paquetes tienen las suyas al lado. Las que miran al conjunto son `backend/internal/cruces_tablas_test.go`
(quién lee la tabla de quién) y, en `backend/cmd/server/`, `permisos_test.go` (toda ruta clasificada) y
`tareas_arranque_test.go` (nada sin conectar). Hay dos ayudas para escribir pruebas: `db/dbtest` da una
base ya migrada (`dbtest.Abrir`: la copia de una sola, en vez de aplicar todas las migraciones en cada prueba) y controla
que una consulta use un índice, y `pdf/pdfprueba` lee un PDF.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| PIN, permisos, sesión, auditoría, secretos | [shared-seguridad.md](shared-seguridad.md) |
| Dinero, base, configuración, servidor, impresos | [shared-base.md](shared-base.md) |
| Una ruta nueva | [Un pedido HTTP](../arquitectura/pedido-http.md) |
| Un evento nuevo | [Trabajo en segundo plano](../arquitectura/segundo-plano.md) |
| Un paquete nuevo | Una carpeta acá, sin importar módulos, y su renglón en este índice |
