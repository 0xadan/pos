# Gestión: configuración, primeros pasos y visor

`#/configuracion` y las pantallas de puesta en marcha: emparejar, primeros pasos y la del cliente. Leelo para sumar una
llave, un dato del local o una sección. Qué opciones existen está en [configuracion.md](../generado/configuracion.md) y
cómo empiezan a regir, en [shared: lo base](../modulos/shared-base.md). El PIN, en [lo común](gestion-comun.md#el-pin).
Las rutas cortas cuelgan de `frontend/src/`; `cfg/` es `components/configuracion/`.

## Quién manda

`views/Configuracion.svelte` lee al entrar `config`, `cuits`, `cuentas` y `fiscal`, y los reparte (al Cajero no se le
piden los CUIT ni lo fiscal). Vuelve a leer `config` si cambia quién opera o su verificación, y las cuentas si cambia
quién opera. Los usuarios y la contraseña de las copias se piden al abrir su sección. Cada panel trabaja con una
copia de lo que se escribe, casi siempre `b`, y la compara con lo guardado.

El menú del Cajero no la muestra, pero la dirección le abre. No ve Usuarios ni Facturación, y cae en Comercio
(`seccionConfiguracionPermitida`, en `lib/gestion.ts`). El Dueño ve «Usuarios y PIN» en el menú aunque no esté
verificado; al entrar sin verificar, la pantalla le pide el PIN (`Configuracion.svelte`).

## Las secciones

| Sección | Componentes (`cfg/`) | Servidor | Lámina |
| :--- | :--- | :--- | :--- |
| `comercio` | `LocalYEquipos` | [shared: lo base](../modulos/shared-base.md), [hardware](../modulos/hardware.md) | H-Local-y-equipos |
| `caja-y-teclas` | `Atajos`, `FlagsCaja` | [shared: lo base](../modulos/shared-base.md) | H-Caja-y-teclas |
| `fiado` | `PreciosStock`, `Fiado` | [cuenta corriente](../modulos/contabilidad-cuenta-corriente.md) | H-Fiado-precios-y-stock |
| `cuentas-de-cobro` | `CuentasCobro`, `CuentaFicha`, `CuentaEditar`, `ConexionMP`, `ModalComisiones`; sus opciones: `FlagsCobros`, `ControlarLotes`, `RecargosCuotas`, `ConfigCobrosRecibidos` | [cuentas](../modulos/pagos-cuentas.md) | H-Cuentas-de-cobro, H-Conectar-Mercado-Pago |
| `facturacion` | `Cuits`, `CuitAlta`, `CuitFicha`, `DatosFiscalesCuit`, `TopesCategoria`, `FacturadoAfuera` | [fiscal](../modulos/fiscal.md) | H-Facturacion-y-tope, H-Certificado-estados |
| `usuarios` | `Usuarios`, `UsuarioAlta`, `UsuarioCambioPin`, `UsuarioBaja`, `PinDueno` | [seguridad](../modulos/shared-seguridad.md) | H-Usuarios-y-PIN |
| `dispositivos` | `Dispositivos` (lista, código con QR y baja) | [seguridad](../modulos/shared-seguridad.md); flujo [vincular un celular](../flujos/vincular-celular.md) | `H-Dispositivos*` (`propuestas-2026-12-29-dispositivos/`) |
| `backup` | `BackupDrive`, con `FraseBackup` adentro; `FraseModal` (la ventana), `RecuperarCopia` | [backups](../modulos/backups.md) | H-Copias-de-seguridad, H-Recuperar-copia |
| `asistente-e-ia` | `AsistenteIA`, `ClaveIA` (panel «Clave y modelos», con `ModelosIA` adentro: el modelo de texto y el de imágenes, con la lista de Gemini o a mano, «Probar y guardar» con PIN) | [compras_ia](../modulos/compras_ia.md) | H-Asistente-e-IA; lámina de la elección de modelo `propuestas-2026-12-31-modelo-ia` (aprobada 2026-12-31) |
| `diagnostico` | `Diagnostico` | [hardware](../modulos/hardware.md) | H-Diagnostico |

Tres subsecciones no están en el menú: `cobros-recibidos`, `tope-anual` y `pin`. Las direcciones viejas (`impresora`,
`balanza`, `opciones`…) se traducen, y `genericos` lleva a Productos.

## Cómo se guarda

**Tocar una llave no la guarda.** Cada panel pone un `GuardarPanel`, que no dibuja el «Guardar»: le dice a la sección
si cambió algo y cómo guardarlo. `SeccionConfig` dibuja un solo «Guardar», recorre los paneles cambiados en orden y
**para en el primero que falla**. Lo anterior ya quedó guardado.

`guardarSeccion`, en la vista, manda todos los valores de esa parte con su huella, un código que identifica lo que se
había leído. Si otra pantalla guardó en el medio, el servidor contesta `configuracion_cambiada`: se relee, la sección
se arma de nuevo y **se pierde lo que estaba escrito**.

Por fuera de ese botón va lo que tiene su propia ventana o su propio PIN. Por ejemplo: altas, bajas y cambios de PIN,
permisos de cada cajero, conectar Mercado Pago o Drive, el certificado, los topes por categoría, lo facturado afuera, la
ventana de comisiones, la clave de la IA, abrir el cajón y las copias. La comisión de tarjeta a mano, la caja del QR y la
terminal de una cuenta ya conectada están en la ficha y sí van con «Guardar».

### Sumar una llave

1. En el servidor: `config/features.json`, el campo en `Features` y el catálogo de llaves. **Tiene que quedar como
   opcional**: si no, una PC ya instalada no arranca. Los pasos están en [shared: lo base](../modulos/shared-base.md).
2. El panel que corresponda (`FlagsCaja`, `FlagsCobros`, `PreciosStock`…): el control, el valor en su copia inicial y en
   lo que manda `guardar('flags', …)`. Sin esto último se ve, pero no se guarda. Que se muestre solo si el servidor la
   declara editable lo pregunta cada panel, no sale solo. En `usuarios`, `facturacion` y `backup` ningún panel recibe las
   llaves: ahí la vista tiene que pasar `flags={config.flags}` y `guardar={guardarSeccion}`, y adentro va un panel con su
   `GuardarPanel`. El «Guardar» aparece solo, porque esas secciones ya usan `SeccionConfig`.
3. Si la caja la usa, el servidor la manda en `/api/caja/features` y la pantalla la lee en `lib/cobroQR.ts` o
   `lib/clientesApi.ts`.
4. Si otra pantalla la tiene leída, tiene que enterarse. Si el guardado cambió algo, llega un aviso que sube
   `avisos.configuracion` (`stores/conexion.svelte.ts`); la caja, Cobros y Facturas ya lo miran con un efecto. Copiá ese.

## Trampas

- **El botón «Guardar» se ubica contra el contenedor `relative` de la vista.** Si un elemento del medio también es
  `relative`, el botón aparece en otro lado.
- **La lista de paneles se guarda aparte** (`components/configuracion/guardado.svelte.ts`), porque Svelte devuelve un
  valor viejo mientras un panel se desmonta.
- **Algunos guardados son varios pedidos** (`CuentaFicha`, `CuitFicha`, `guardarVarias`). Recuerdan cuáles salieron bien
  para no repetirlos cuando vuelve la ventana del PIN. Un paso nuevo tiene que anotarse igual.
- **Al salir con cambios, la pregunta se cierra antes de guardar**, para que la ventana del PIN quede encima.
- **Elegir otra cuenta, otro CUIT u otro cajero no cambia la dirección.** Esas secciones preguntan por su cuenta.
- **`ModalComisiones` no reintenta a ciegas**: si se perdió la respuesta, mira la lista primero.
- **`RecuperarCopia` usa `fetch` directo** mientras el programa se reinicia. Ahí un 401 significa que ya se restauró.
- **`Diagnostico` se queda con casi todas las teclas**, incluida `Esc`, para poder probarlas.
- **El Cajero ve un campo que no puede guardar**: el límite de deuda para clientes nuevos
  ([HALLAZGOS.md](../HALLAZGOS.md)).

## Emparejar y primeros pasos

- **Emparejar** (`views/Emparejar.svelte`) aparece sin dirección propia cuando no hay sesión. Crea el primer PIN o pide
  el que ya existe. Láminas H-Emparejar y H-Primer-PIN. Está contado en [permisos y PIN](../flujos/permisos-y-pin.md).
- **Primeros pasos** (`#/primer-uso/1` a `4`, `components/primeruso/PrimerUso.svelte`) se ofrece una vez por arranque,
  solo desde la caja y nunca al Cajero. Reutiliza `CuentaEditar`, `ConexionMP` y `UsuarioAlta`: un cambio en esas
  ventanas se ve también acá. Lo que se saltea se recuerda recién al terminar. Lámina H-Primeros-pasos.

## El visor del cliente (`#/visor-cliente`)

Una segunda ventana, sin menú, que muestra el ticket al cliente. `views/VisorCliente.svelte` dibuja,
`stores/visor.svelte.ts` manda y `lib/visor.ts` arma los textos y los renglones. No cambia nada en el servidor. Láminas
C-Visor y C-Visor-factura.

- Viene apagado: `visor_cliente_enabled` está en `false` en `config/features.json` y ninguna pantalla lo prende. Si está
  apagado (404 `visor_apagado`) o sin conexión, el cliente ve solo «¡Bienvenido!» con el nombre del local: ningún texto del
  sistema. «¡Gracias por tu compra!» tampoco sale en esos casos.
- Lee el ticket del servidor al abrirse, al volver la conexión y al cambiar la configuración. Los cambios le llegan por
  WebSocket. Si llega un aviso mientras lee, gana el aviso.
- «¡Gracias!» sale cuando un cobro por Mercado Pago cubre todo el ticket, no con una parte. Dura hasta 5 segundos y
  sobrevive a que el ticket quede vacío.
- El QR de una factura le llega desde la caja por el navegador, y contesta que lo mostró. Sin esa respuesta la caja no
  anota la entrega.

## Pruebas que lo cuidan

- Vitest: los de `components/configuracion/`, `lib/gestion.configuracion.test.ts`, `lib/primerUso.test.ts`,
  `stores/visor.svelte.test.ts` y `lib/visor.test.ts`.
- `frontend/e2e/`: `configuracion*.spec.ts`, `usuarios.spec.ts`, `cuentas-mp.spec.ts`, `comisiones.spec.ts`,
  `fiscal-cuits.spec.ts`, `fiscal-tope.spec.ts`, `equipos-prueba-diagnostico.spec.ts`, `emparejar.spec.ts`, `dispositivos.spec.ts`,
  `pin-olvidado.spec.ts`, `visor-cliente.spec.ts` y `gestion-diseno-c.spec.ts`.

## Usuarios: Encargado y vista simple (T-AND1-04, ADR 0147)

- El alta tiene «Qué es»: Cajero (usa la caja y el celular) o Encargado (usa solo el celular).
- Cada persona tiene su llave de vista simple, que se cambia con PIN del Dueño. Los permisos de caja no aparecen para un encargado.
- La lista de Usuarios trae los encargados solo al pedir bajas (Configuración lo usa para el Dueño).
