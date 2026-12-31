# compras_ia

Todo lo que usa inteligencia artificial: el asistente, la lectura de boletas y listas, las categorías sugeridas, los
textos de ofertas y el «Quitar fondo» de las fotos. Leelo primero si vas a tocar cualquiera de esas cosas. Es el índice:
lo común está acá y lo propio, en las partes. Qué se guarda está en [Datos](../datos/ia.md).

## Para qué está

| Quiero cambiar | Documento |
| :--- | :--- |
| El asistente: qué puede consultar, los borradores, el corte a los 90 segundos | [El asistente](compras_ia-asistente.md) |
| Leer una boleta o la lista de un corredor | [Las lecturas](compras_ia-lecturas.md) |
| La clave, los topes diarios, quitar fondo, categorías, textos de ofertas | Este |

La IA es Gemini, de Google. La idea que manda en todo el módulo: **la IA propone y una persona confirma**. Nada de lo que
devuelve cambia un precio, un costo o el stock por sí solo. Y nada de esto hace falta para vender: sin IA, la caja, las
compras a mano y las ofertas andan igual.

El nombre del módulo es viejo: empezó con las compras y hoy junta toda la IA.

## Servicios principales

Las rutas cortas cuelgan de `backend/internal/`.

- **`Servicio`** (`compras_ia/servicio/servicio.go`): la clave, el estado y las acciones de un solo pedido. Se reparte en
  `boleta.go`, `lista.go`, `categorizacion.go` y `fondo.go`.
- **`Asistente`** (`compras_ia/servicio/asistente.go`): las conversaciones. También escribe los textos cortos de ofertas
  (`texto_oferta.go` y `texto_combo.go`), porque comparten su cupo.

### Qué sale y qué no

El detalle de qué dato se manda en cada acción está en `.claude/rules/consultas-externas.md`. Lo que hay que saber antes
de tocar algo:

- **Solo sale con un toque del Dueño.** No hay ninguna tarea de fondo que consulte a la IA.
- **El sistema nunca agrega** datos de clientes, quién pagó un cobro ni el efectivo que se espera en la caja. Una foto o
  un PDF, en cambio, sale entero, con todo lo que tenga escrito.
- **Los costos y márgenes sí salen**, pero solo en las respuestas del asistente al Dueño. Un texto o título de oferta va
  sin costos.
- Todo pedido pide que Google no lo guarde (`store:false`).
- **La lista de modelos** (la que ofrece Gemini con la clave) y **la prueba de un modelo nuevo** salen a Gemini sin datos del
  local: la prueba es un pedido de juguete. Volver al de fábrica no sale a la red.

### Los topes diarios

Están en `config/ia.json`. El día es el de Buenos Aires.

| Acción | Tope por defecto |
| :--- | :--- |
| Preguntas al asistente, «Proponer con IA» y título de un combo, todo junto | 30 |
| Boletas, a mano o por el asistente | 30 |
| Listas de corredores | 30 |
| Quitar fondo | 30 |
| Sugerir categorías | Sin tope |

**El pedido se cuenta antes de llamar a la IA**, así que uno que falla o se cancela también gasta. Es a propósito:
Google puede cobrarlo igual, y así reintentar no sale gratis.

No hay reintentos automáticos en ningún lado. Cada acción va de a una por vez; «Quitar fondo», de a una por producto.

### Sin clave, sin llaves o sin internet

Antes de consultar se mira, en cada pedido y sin gastar cupo, si la IA está prendida (`ia_module_enabled`, y además
`asistente_enabled` para el asistente) y si hay clave. La primera viene prendida y la del asistente,
apagada (`config/features.json`).

| Qué pasa | Qué hace |
| :--- | :--- |
| Llave apagada o sin clave | Dice qué falta. No sale nada a la red |
| La clave guardada no se puede descifrar | Hay que cargarla otra vez |
| Google rechaza la clave | Se anota (`anotarClave`) y Configuración la muestra rechazada, hasta que una respuesta sea buena o se cargue otra |
| Sin internet, o Google no contesta | Un mensaje para probar de nuevo. Queda anotado que falló, sin contenido. Las categorías no guardan nada, y «Quitar fondo» lo deja solo en el registro del servidor |

La clave se carga desde Configuración o por terminal, con el PIN del Dueño. Está cifrada en la base y ninguna ruta la
devuelve.

### Las acciones chicas

- **Categorías** (`categorizacion.go`): manda nombre y marca y devuelve sugerencias. No guarda nada; el cambio lo hace el
  Dueño después. Sirve también para las filas del importador.
- **Quitar fondo** (`fondo.go`): reemplaza la foto solo si nadie la cambió mientras tanto.
- **Textos de ofertas:** se rechaza un texto con un número que no estaba en los datos, para que no invente un precio.
  Si falla el título de un combo, queda la frase de la idea («A + B: llevá los dos y ahorrá»).

## Puertos y adaptadores

| Puerto | Para qué | Adaptador real | Falso |
| :--- | :--- | :--- | :--- |
| `LLM` y `Conversador` | Hablar con Gemini | `compras_ia/adaptadores/gemini/` | `compras_ia/adaptadores/falso/`, con `POS_LLM=falso`; en `make dev` ya viene así |
| `AlmacenClave`, `RepoAsistente` y los registros de uso | La base | `compras_ia/adaptadores/sqlite/` | En las pruebas |
| `ArchivoBoletas`, `ArchivoListas` | Las fotos y los PDF en el disco | `compras_ia/adaptadores/boletas/` | En las pruebas |
| `CatalogoBoleta`, `CatalogoLista`, `LectorCatalogo`, `FotosCatalogo` | Cruzar productos, guardar la compra o la lista, leer fotos | `compras_ia/adaptadores/catalogo/` | En las pruebas |
| `OfertasParaTexto` | Qué ofertas anunciar | `compras_ia/adaptadores/ofertas/` | En las pruebas |
| Las funciones del asistente | Leer y dejar borradores | `compras_ia/adaptadores/herramientas/` | En las pruebas |

Todo sale por `enviar` (`compras_ia/adaptadores/gemini/gemini.go`): un pedido, sin reintento y sin seguir redirecciones.
Los errores no llevan ni la dirección ni la respuesta, para que no terminen en un log. Una acción nueva tiene que pasar
por ahí.

## Tablas propias

`grep '| compras_ia |' docs/sistema/generado/tablas.md`. La clave está en `secreto`, que es común.

## Rutas

`grep '| compras_ia |' docs/sistema/generado/rutas.md`. Las de modelos: `GET /api/ia/modelos` (lo vigente y lo de fábrica) y `PUT` (con PIN del Dueño) van con las de clave, sin salir a la red; `GET /api/ia/modelos/disponibles` sí sale a Gemini y es solo del Dueño. Todas son solo del Dueño, menos las tres de estado y clave: esas
las puede abrir un Cajero, y las que cambian la clave piden el PIN del Dueño.

## Eventos

Ninguno. La pantalla del asistente pregunta cada 2 segundos en qué paso va.

## Quién depende de él

Solo `ofertas`, para el título de un combo, y puede faltar. Él sí depende de `catalogo`, `ofertas`, `pos`, `pagos` y
`contabilidad`, a través de interfaces chicas: solo ven lo que necesitan.

## Reglas que no se rompen

`.claude/rules/consultas-externas.md` y `.claude/rules/seguridad.md` (secretos). Las pruebas nunca usan Gemini real.

## Trampas

- **Un uso nuevo de la IA que no deje fila es un uso sin tope.** El cupo se cuenta sobre las tablas.
- **Un `config/ia.json` inválido no deja arrancar el servidor**, a diferencia de `combos.json`.
- **Lo que devuelve la IA es texto ajeno**, y una boleta puede traer cualquier cosa escrita. Se valida campo por campo
  antes de usarlo, y la pantalla lo muestra como texto, nunca como HTML.
- **El plazo de la lectura es del servidor.** Cerrar la pantalla no corta una boleta, una lista ni «Quitar
  fondo». Lo demás también tiene su plazo, pero además se cancela si se corta la conexión con la pantalla.

## Pruebas que lo cuidan

Las propias de cada parte están en su documento. Lo común, en `backend/internal/compras_ia/`:
`compras_ia/servicio/clave_test.go`, `clave_rechazo_test.go`, `uso_test.go`, `config_test.go`, `fondo_test.go`,
`fondo_tope_test.go`, `categorizacion_test.go`, `texto_oferta_test.go` y `sesion_test.go`;
`compras_ia/adaptadores/gemini/enviar_test.go`, `red_test.go` y `hostiles_test.go`. En `backend/cmd/server/`:
`ia_test.go`, `llmclave_test.go`, `categorizacion_test.go` y `fondo_tope_test.go`. En la pantalla,
`frontend/e2e/configuracion-asistente.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un tope diario o un plazo de categorías | `config/ia.json`; los límites aceptados, en `compras_ia/servicio/config.go` |
| El modelo de texto o de imágenes | El de fábrica, en `config/ia.json`. Lo que elige el Dueño va a `ia_modelo.json` (en `POS_DIR_CONFIG`, entra en el backup): `compras_ia/servicio/modelos.go`, la lista y la prueba en `compras_ia/adaptadores/gemini/modelos.go` |
| Una acción nueva con IA | El puerto en `compras_ia/dominio/`, el pedido en `compras_ia/adaptadores/gemini/`, un registro que cuente para el tope, su ruta, y **la regla de `consultas-externas.md`** |
| La carga de la clave | `GuardarClave` (`servicio.go`), `runLLMClave` (`backend/cmd/server/llmclave.go`) y Configuración › Asistente e IA |
| La elección de modelos en pantalla | `frontend/src/components/configuracion/ModelosIA.svelte`, dentro del panel «Clave y modelos» (`ClaveIA.svelte`) |
| Los textos de las ofertas | `compras_ia/servicio/texto_oferta.go` y `texto_combo.go` |
| Por qué se decidió así | `docs/decisiones/0009-ia-categorizacion-clave.md`, `0053-fotos-producto.md`, `0079-clave-ia-por-pantalla.md`, `0089-difundir-ofertas-y-texto-ia.md` y `0108-titulo-combo-ia.md` |
