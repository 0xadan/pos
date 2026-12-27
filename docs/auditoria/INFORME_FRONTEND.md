# Auditoría del frontend — 2026-12-26

- **Base:** rama `frontend/desde-cero`, commit `ecad1889`, más 147 archivos sin commitear. La rama está 435 commits adelante de `main`.
- **Alcance:** `frontend/src/` (733 archivos de código, unas 105.000 líneas), `frontend/src-tauri/`, `frontend/e2e/` y el contrato con el backend. Este informe es sobre **errores y código**. La evaluación de experiencia de uso va aparte, en `docs/auditoria/INFORME_UX.md`.
- **Método:** 12 agentes leyeron el código por tema; uno recorrió los 22 flujos en la aplicación levantada y otro **verificó en pantalla** las 18 afirmaciones más importantes (backend propio, todo falso, Playwright a 1366×768, lector simulado). Donde dos agentes no coinciden, gana la verificación.
- **Punto de partida:** los agentes no corrieron las suites completas. Una corrida puntual de Vitest dio `Tests 3 failed | 10 passed (13)`. El resultado completo va en la sección 6, «Suites».
- **No se probó nada** contra ARCA real, Mercado Pago real, Drive, Gemini ni la impresora. Tampoco en la ventana Tauri.
- **Cómo leer «cómo se comprobó»:** *reproducido* = se vio en la aplicación; *prueba* = una prueba o una mutación lo muestra; *lectura* = se siguió el código, sin ejecutarlo.

## 1. Veredicto

1. Nadie encontró forma de cobrar dos veces, de mostrar cobrado un pago digital que no se aprobó, ni de perder un ticket. No hay hallazgos críticos.
2. Hay **dos altos**, los dos fiscales. Uno es una decisión de regla: el cobro deja cargar un CUIT y la factura sale a Consumidor Final (F-001). El otro necesita una respuesta perdida: salen dos Notas de Crédito con CAE (F-002).
3. Los **medios** son 15. Casi todos son mensajes que dicen algo distinto de lo que pasa («cobrada» en un fiado, «Todas las facturas salieron», «Conectado con ARCA») o teclas que no hacen lo que anuncian.
4. La caja queda **trabada sin salida** si una respuesta no vuelve: los pedidos no tienen plazo (F-006). No cobra dos veces, pero hay que recargar.
5. Configuración **pierde lo cargado sin avisar** en tres secciones y en Usuarios (F-009).
6. Una lectura del lector puede mandarse como PIN del Dueño en una ventana de Hoy (F-011); cinco lecturas bloquean el PIN cinco minutos.
7. La plata está bien: todo en centavos enteros, un solo formateador, mismo redondeo que el backend. El contrato con la API está sano: ninguna ruta inexistente, ningún estado desconocido.
8. La base del código es prolija (sin `any`, sin `{@html}`, sin timers sin limpiar). El costo está en lo repetido: mensajes de error, fechas, PIN y validadores copiados archivo por archivo, con copias que ya se separaron entre sí.
9. `CajaPC.svelte` (1.902 líneas) y `ModalCobro.svelte` (1.667) son los nudos. Sumar una ventana a la caja toca 6 a 8 archivos. Las pantallas de Gestión se pueden cambiar sin romper otras.
10. Vitest está en rojo por pruebas viejas, no por código roto. El cobro con tarjeta a mano tal como viene configurado el local no tiene ninguna prueba (F-017).

### Conteo por gravedad

| Gravedad | Cantidad | ID |
|---|---|---|
| Crítico | 0 | — |
| Alto | 2 | F-001, F-002 |
| Medio | 15 | F-003 a F-017 |
| Bajo | 35 | F-019 a F-053 |
| Cambio ya decidido por el Dueño | 1 | F-018 |

Las mejoras de estructura (F-101 a F-125) no son errores y no entran en este conteo.

### Estado por pantalla

| Pantalla | Estado | Hallazgos |
|---|---|---|
| Caja (venta, espera, movimientos) | Bien, con detalles | F-004, F-006, F-019, F-020 |
| Cobro (efectivo, QR, Point, transferencia, tarjeta) | Bien, con detalles | F-001, F-003, F-005, F-021, F-022 |
| Consultar ventas, devoluciones y Nota de Crédito | Un alto | F-002, F-027 |
| Facturas | Mensajes que confunden | F-007, F-010, F-014, F-024 |
| Cobros recibidos, Conciliación, Lotes | Bien | F-018 |
| Hoy | Un medio | F-011, F-013, F-037 |
| Productos | Bien, con bajos | F-012, F-015, F-030 a F-033, F-043 |
| Ofertas, Etiquetas y carteles | Bien, con bajos | F-034, F-035, F-045 |
| Clientes | Bien, con un bajo | F-028 |
| Compras | Bien, con un medio | F-012, F-042 |
| Informes | Bien, con bajos | F-023, F-029, F-044 |
| Configuración | Pierde cambios | F-008, F-009, F-025, F-026, F-036, F-038, F-039 |
| Asistente, Visor del cliente, Emparejar | Bien en lo revisado | — |

## 2. Mapa: cómo está armado el frontend

**Entrada.** `main.ts` monta `App.svelte`, que resuelve la sesión del dispositivo, la conexión y la ruta. Las rutas van por hash (`stores/ruta.svelte.ts`). La caja (`#/`) se carga de entrada; cada pantalla de Gestión se baja aparte (`App.svelte:31-45`).

**Vistas** (`views/`, 20). Una por pantalla. Solo `App.svelte` las conoce y ninguna importa a otra (salvo Informes, que incluye el Panel de control como pestaña).

**Componentes** (`components/`, 392 `.svelte`). `components/base/` tiene las piezas comunes: `Boton` (219 archivos), `Aviso` (159), `Ventana` (103), `Campo` (80). El resto va en una carpeta por pantalla. En la raíz quedan unos 45 archivos sueltos, casi todos ventanas de la caja.

**Stores** (`stores/`, 50). Estado con runas. `stores/sesion.svelte.ts` exporta el `api` único; lo importan 117 archivos. Los de la caja (`modalesCaja`, `entradaCaja`, `operacionesCaja`, `cobroCaja`) se crean una sola vez **dentro** de `CajaPC`.

**Lógica** (`lib/`, 251 archivos, sin subcarpetas). 53 clientes de la API (`*Api.ts`), lógica pura de pantalla (`*Vista.ts`), dinero (`lib/dinero.ts`, 209 importadores) y fechas.

**Teclado y lector** (`teclado/`, 16). Modos Escaneo, Búsqueda y Modal; detección del lector por velocidad; el mapa sale de `config/atajos.json`. El despacho de la caja es una tabla que falla al arrancar si falta un manejador (`teclado/despachoCaja.ts:28-30`).

**API y WebSocket.** Todo pedido pasa por `lib/api.ts` (`crearApi`, línea 72), que traduce 401, 403 y 429. `/ws` lo maneja `stores/conexion.svelte.ts`: reparte 13 tipos de mensaje a 6 stores. Al reconectar, `App.svelte:69-113` y `CajaPC.svelte:646-661` vuelven a pedir el estado completo.

**Dónde vive la lógica de la caja.** Ticket: `stores/ticket.svelte.ts` y `lib/ticket.ts`. Cobro: `stores/cobroCaja.svelte.ts`, `stores/cobroQR.svelte.ts`, `lib/cobro.ts`, `lib/tramosCobro.ts`, `lib/cobroQR.ts`. Qué ventana está abierta: `lib/modalesCaja.ts` y `stores/modalesCaja.svelte.ts`. Qué hace cada tecla: `teclado/caja.ts`.

**Nudos** (tocarlos arrastra a muchos):

| Archivo | Tamaño | Por qué es nudo |
|---|---|---|
| `views/CajaPC.svelte` | 1.902 líneas, 117 a 120 imports, 27 a 30 `$effect` | Conoce cada ventana de la caja y sus métodos internos |
| `components/ModalCobro.svelte` | 1.667 líneas, 55 funciones | Mezcla tramos, receptor fiscal, elección de cuenta, PIN y envío |
| `components/ModalCobroCC.svelte` | 1.052 líneas | Lo mismo para el cobro de cuenta |
| `lib/api.ts` y `stores/sesion.svelte.ts` | 214 y 117 importadores | Todo pedido pasa por acá |
| `lib/dinero.ts` | 209 importadores | Formato y redondeo |
| `stores/conexion.svelte.ts` | llama a 6 stores | Reparto del WebSocket armado a mano |

```mermaid
flowchart TD
  main[main.ts] --> App[App.svelte<br/>sesión, conexión, ruta]
  App --> Caja[views/CajaPC.svelte<br/>NUDO]
  App -. se baja aparte .-> Gestion[views/ de Gestión<br/>Hoy, Productos, Compras, Cobros...]
  Caja --> Modales[components/ raíz<br/>ModalCobro, ModalCobroCC...]
  Caja --> CompCaja[components/caja, cobro, cierre]
  Gestion --> CompGes[components/ por pantalla]
  Modales --> Base[components/base<br/>Boton, Ventana, Campo, Aviso]
  CompCaja --> Base
  CompGes --> Base
  Caja --> StoresCaja[stores de la caja<br/>ticket, cobroCaja, cobroQR, modalesCaja]
  Gestion --> StoresDatos[stores de datos<br/>operador, turno, cobrosRecibidos...]
  Caja --> Teclado[teclado/<br/>modos, lector, despacho]
  Teclado --> Atajos[(config/atajos.json)]
  StoresCaja --> Lib[lib/<br/>*Api.ts, *Vista.ts, dinero, fecha]
  StoresDatos --> Lib
  CompGes --> Lib
  Lib --> Api[lib/api.ts<br/>HTTP JSON]
  Conexion[stores/conexion.svelte.ts<br/>/ws] --> StoresCaja
  Conexion --> StoresDatos
  Api --> Backend[(backend 127.0.0.1)]
  Conexion --> Backend
```

## 3. Parte 1 — Errores

### 3.1 Altos

#### F-001 — El cobro muestra «Cliente: CUIT…» y la factura sale a Consumidor Final
- **Gravedad:** Alto. **Origen:** ARCA-01, verificación punto 1.
- **Quién lo ve:** el cajero al cobrar; el Dueño al mirar la venta.
- **Dónde:** ventana de cobro, «Identificar cliente»; `Alt+T`, detalle de la venta.
- **Qué pasa:** venta de $5.000 por transferencia, por debajo del tope de RN-09. Se carga CUIT 20123456786 y Responsable Inscripto. La ventana dice «Se factura sola: Factura C por $5.000.» y «Cliente: CUIT 20123456786». El pedido lleva el receptor y el backend contesta 200. La factura sale con documento tipo 99 y número 0. Consultar ventas dice «Consumidor final», sin señal de que el dato se descartó.
- **Qué pierde la persona:** un cliente que pidió la factura a su nombre se la lleva a Consumidor Final. La pantalla dice lo contrario.
- **Es una decisión de regla, no un error de programación:** el backend hace lo que dice ADR 0041, punto 14. Lo que está mal es que la pantalla ofrece cargar el dato.
- **Cómo se comprobó:** reproducido (capturas `p01-d-cliente-cuit.png`, `p01-g-detalle.png`).
- **Arreglo:** decidir una de dos: que el receptor cargado se use siempre, o que la ventana no lo ofrezca bajo el tope. Ver sección 7.
- **Esfuerzo:** S en pantalla; M si cambia la regla.

#### F-002 — Nota de Crédito parcial: si se pierde la respuesta y se reabre la ventana, salen dos con CAE
- **Gravedad:** Alto (la verificación la puso Medio, casi Alto; sube por ser un comprobante fiscal de más). **Necesita una respuesta perdida.**
- **Origen:** verificación punto 7; sospecha de `consistencia-api.md`; nota de FCAJA.
- **Quién lo ve:** nadie en el momento. Es de los que «no se ven pero pueden fallar».
- **Dónde:** `components/consultar/VentanaNotaCreditoVenta.svelte:67` (la clave se crea al abrir la ventana).
- **Qué pasa:** venta de $5.000 facturada. «Una parte», $1.000, confirmar; la respuesta se corta después de que el backend la procesa. La ventana dice «Sin conexión con el sistema.» Se cierra con `Esc`, se vuelve a abrir con los mismos datos y se confirma. Resultado: **dos NC de $1.000, las dos con CAE**. Cada apertura mandó una clave distinta.
- **Agravante:** al volver a Ventas después del corte, el detalle seguía diciendo «NC con CAE: $0 · Saldo: $5.000». Nada avisa que la primera ya salió.
- **Lo que anda bien:** reintentar sin cerrar la ventana repite la clave y queda una sola.
- **Cómo se comprobó:** reproducido, cortando la respuesta con Playwright (capturas `p07-cerrar-y-reabrir-*.png`). En la PC del local el corte es raro; el backend está en la misma máquina.
- **Arreglo:** guardar la clave fuera de la ventana, por venta y datos, como ya hacen las devoluciones (`lib/devolucionesApi.ts:231`); y releer el detalle de la venta al volver.
- **Esfuerzo:** S.

### 3.2 Medios

#### Lo que ve el cajero

**F-003 — En el cobro, la tecla `C` aparece dibujada y no hace nada**
- Origen: FCAJA-01, verificación 9a. Dónde: `components/cobro/FacturaCobro.svelte:25-26`, `teclado/caja.ts:462`.
- Qué pasa: con `Alt` apretado, la casilla «Hacer factura por esta venta» muestra `C`. Al apretar `C` no se marca, no suena y no sale ningún pedido. Con el mouse sí.
- Qué pierde: el cajero cree que marcó la factura y cobra sin ella.
- Cómo se comprobó: reproducido. Además `teclado/facturaC.test.ts:59` fija como decisión que `C` no alterna con el cobro abierto.
- Arreglo: que `C` alterne la casilla dentro del cobro, o no mostrar la tecla ahí. Esfuerzo: S.

**F-004 — Una venta fiada se anuncia como «Venta N cobrada»**
- Origen: FLU-01, verificación 9b. Dónde: `lib/ultimaVenta.ts:35-36`.
- Qué pasa: ticket de $5.000, cliente elegido, Fiado, «Cobrar». La tarjeta dice «Venta 8 cobrada · $5.000». No nombra el fiado ni al cliente.
- Qué pierde: no se distingue plata que entró de plata que quedó en la cuenta.
- Cómo se comprobó: reproducido tres veces (ventas 8, 11 y 20).
- Arreglo: un rótulo propio para el fiado, con el nombre del cliente. Esfuerzo: S.

**F-005 — «Cobrar de nuevo» falla después de un «Cobrar igual»**
- Origen: FCOB-01, verificación 2. Dónde: `stores/cobroCaja.svelte.ts:352-376`.
- Qué pasa: cuenta cuyo CUIT no tiene un rubro del ticket. Sale el aviso, se toca «Cobrar igual» y se cobra con QR. La orden vence. «Cobrar de nuevo con QR» manda el pedido sin la confirmación del rubro y el backend contesta 409. Queda «Esa cuenta no puede facturar algún rubro del ticket. Elegí otra cuenta.», sin forma de confirmar desde ahí.
- Qué pierde: hay que volver al ticket y abrir el cobro de nuevo, con el cliente esperando.
- Cómo se comprobó: reproducido con QR. Point y transferencia usan el mismo camino; no se probaron.
- Arreglo: guardar en el store los rubros confirmados y el receptor del último pedido y repetirlos. Esfuerzo: S.

#### Lo que ve el Dueño

**F-007 — Facturas dice «Todas las facturas salieron.» con ventas sin factura debajo**
- Origen: FARCA-01, verificación 3a. Dónde: `views/FacturacionPendiente.svelte:370-378`.
- Qué pasa: venta de $5.000 con una cuenta de un CUIT sin punto de venta. La pantalla muestra el título «Todas las facturas salieron.» y, abajo, «Ventas sin factura · 1».
- Cómo se comprobó: reproducido. La rama que arma ese título no mira la lista de ventas sin factura.
- Arreglo: otro texto cuando hay ventas sin factura. Esfuerzo: S.
- De paso: con esa misma cuenta el cobro decía «Se factura sola: Factura C por $5.000.» y el CUIT no tenía certificado ni punto de venta.

**F-008 — «Conectado con ARCA» aunque nunca se probó la conexión**
- Origen: FARCA-02, verificación 3b. Dónde: `components/configuracion/CuitFicha.svelte:108`, `:306-310`.
- Qué pasa: con certificado vigente y punto de venta cargados, sin tocar «Probar la conexión», el panel dice «Conectado con ARCA en Modo prueba.» En Producción diría «Conectado con ARCA, en Producción.» y debajo «Todavía no se probó».
- Cómo se comprobó: reproducido en Modo prueba; el texto de Producción, solo por lectura.
- Arreglo: decir «Conectado» solo con una prueba exitosa. Esfuerzo: S.

**F-009 — Configuración pierde lo cargado sin avisar**
- Origen: FGES-01, FGES2-05, verificación 4a y 4b. Dónde: `views/Configuracion.svelte:385-463`, `stores/sinGuardar.svelte.ts:48-58`, `components/configuracion/Usuarios.svelte:85-100`.
- Qué pasa: en «Local y equipos», «Caja y teclas» y «Fiado, precios y stock», cambiar algo y salir (a otra sección o a otra pantalla) lo pierde. No sale la ventana «Tenés cambios sin guardar» que sí tienen las fichas de producto, oferta, proveedor, CUIT y cuenta. En Usuarios, tildar permisos de un cajero y hacer clic en otro los borra.
- Qué pierde: el editor de teclas es el que más duele; se cambian varias antes de guardar.
- Cómo se comprobó: reproducido en las cuatro (capturas `p04-*.png`). «Asistente e IA» y «Diagnóstico» tienen el mismo armado; por lectura.
- Arreglo: que cada sección se anote con `anotarSinGuardar` usando el cambio que ya calcula para prender el botón. Esfuerzo: S.

**F-010 — «Corregir y reenviar» le pide el PIN del Dueño dos veces a un Cajero**
- Origen: FUX-01, verificación 5b. Dónde: `views/FacturacionPendiente.svelte:214-218`, `:502-533`; `components/pendientes/ModalReceptorReenvio.svelte:129`.
- Qué pasa: operando un Cajero, sale la ventana «PIN del Dueño · Para ver los datos del cliente». Al ponerlo se abre «Corregir y reenviar», que abajo pide el PIN otra vez.
- Por qué está: el documento del cliente no se muestra sin PIN y el PIN nunca se guarda entre pedidos. Es una decisión de seguridad que choca con «PIN una vez» (ADR 0133).
- Cómo se comprobó: reproducido.
- Arreglo: que el PIN del primer paso viaje en memoria hasta el envío de esa ventana, o abrir con el documento tapado y destaparlo con el único PIN de adentro. Esfuerzo: M.

**F-011 — En Hoy › «Efectivo en el cajón», una lectura del lector se manda como PIN**
- Origen: verificación 6 bis (dato nuevo). Dónde: `components/base/PinEnVentana.svelte:66-72`, `views/Hoy.svelte:492`.
- Qué pasa: con el Dueño sin verificar, «Ver» en la tarjeta del cajón. Con el foco en el PIN, se lee un código. La guarda del lector borra el campo, pero el `Enter` de la ráfaga igual confirma: sale `POST /api/caja/turno/efectivo-en-cajon` con los primeros 8 dígitos del código, respuesta «PIN incorrecto.», sin sonido.
- Qué pierde: cada lectura cuenta como PIN malo. A las 5, el PIN queda bloqueado 5 minutos.
- Cómo se comprobó: reproducido 2 veces de 2.
- Mismo camino, **no reproducido:** `components/cobros/VentanaConPin.svelte:130` también pasa `onEnter`. La usan 4 archivos, 7 veces (`FacturadoAfuera.svelte`, `FacturarCobro.svelte`, `CobrosRecibidos.svelte`, `Hoy.svelte`). El encargo decía 15 usos; el recuento sobre el código da 7.
- Arreglo: en `PinEnVentana`, no llamar a `onEnter` cuando la guarda frenó la tecla. Un solo cambio cubre los dos. Esfuerzo: S.

**F-012 — En dos ventanas de Gestión, Enter no confirma**
- Origen: FCON-01, verificación 10a. Dónde: `components/compras/agenda/ModalPagoNuevo.svelte:120-149`, `components/productos/ModalImpuestosCosto.svelte:65-98`.
- Qué pasa: en «Anotar un pago» y en «Impuestos del costo», con todo cargado, Enter no hace nada. Hay que ir al botón.
- Cómo se comprobó: reproducido en las dos.
- Arreglo: que `Ventana` acepte un `onConfirmar` y resuelva Enter en un solo lugar (ver F-113). Esfuerzo: S.

**F-013 — Avisa «factura trabada hace más de 24 h» por una Nota de Crédito rechazada hace minutos**
- Origen: FLU-02. El origen está en el backend; se ve en Hoy. Dónde: `backend/internal/fiscal/servicio/contingencia.go:296`, `backend/internal/fiscal/servicio/salud.go:16-25`.
- Qué pasa: con una NC rechazada tres minutos antes, Hoy muestra «1 factura rechazada por ARCA» y además «Hay 1 factura trabada hace más de 24 h.» Aparece dos veces en «Hay que resolver».
- Cómo se comprobó: reproducido (captura `flu-trabada-24h.png`) y respuesta de `GET /api/salud/avisos`.
- Arreglo: contar para ese aviso solo lo que lleva 24 h sin CAE. Esfuerzo: S (backend).

**F-014 — «Elegir el cobro» dice «Todavía sin factura» de un cobro con la factura ya pedida**
- Origen: FDIS-01, API-01. Dónde: `lib/transferenciasAElegir.ts:40`, `:50`; `backend/internal/pagos/adaptadores/http/transferencia_a_elegir.go:20`.
- Qué pasa: la pantalla lee `factura_pedida` de cada candidato. El backend no manda ese campo en ningún lado. Si el Cierre Z pidió la factura y todavía no salió, el cobro figura «Todavía sin factura».
- Qué pierde: el Dueño puede elegir ese cobro creyendo que nadie pidió la factura.
- Cómo se comprobó: lectura de los dos lados. Está anotado como pendiente en `docs/tareas/BACKEND-PENDIENTE.md:955-956`.
- Arreglo: sumar el campo a la salida del backend. La pantalla ya está lista. Esfuerzo: S (backend).

**F-015 — La ventana de la caja no abre la ficha de las fotos de Carrefour y Jumbo**
- Origen: FSEG-001, verificación 11. Dónde: `frontend/src-tauri/src/enlaces.rs:14-21`, `components/productos/FotoProducto.svelte:286`, `components/AvisoEnlace.svelte:19`.
- Qué pasa: la lista cerrada de Tauri admite WhatsApp y las cuatro bases de Open Food Facts. `www.carrefour.com.ar` y `www.jumbo.com.ar` no están. Al tocar el nombre de la fuente sale «No se pudo abrir el enlace. Fijate que la PC tenga un navegador.», que además culpa a otra cosa.
- Cómo se comprobó: lectura. No se puede probar sin la ventana Tauri.
- Arreglo: sumar los dos hosts a la lista y a su prueba, o mostrar la fuente sin enlace. Esfuerzo: S.

#### Lo que no se ve pero puede fallar

**F-006 — Los pedidos no tienen plazo: si una respuesta no vuelve, la caja queda trabada**
- Origen: verificación 12; sospecha 1 de FCAJA. Dónde: `lib/api.ts:148`.
- Qué pasa: cobro en efectivo de $5.000 con la respuesta retenida 60 segundos. El cajero ve «Registrando el cobro… Lleva N segundos», con el contador subiendo. `Esc` no cierra, la X está apagada y el menú no se puede tocar. Al llegar la respuesta, cierra bien.
- **No hay doble cobro:** hubo un solo pedido y una sola venta.
- Si la respuesta no llega nunca, la única salida es recargar. Después de recargar, la venta existe, el ticket está en $0 y **no** aparece el cartel de la última venta: el cajero no sabe si cobró hasta abrir `Alt+T`.
- Cómo se comprobó: reproducido (capturas `p12-*.png`). No se probó el caso en que el pedido no llega al backend.
- Arreglo: un plazo en `lib/api.ts` y, vencido, un mensaje que mande a mirar `Alt+T` antes de cobrar de nuevo; mostrar la última venta también después de recargar. Esfuerzo: M.

Los dos medios de pruebas (F-016 y F-017) están en la sección 6.

### 3.3 Cambio ya decidido

**F-018 — Elegir a qué cobro corresponde una transferencia tiene que ser solo del Dueño**
- Decidido por el Dueño el 2026-12-26. Hoy `POST /api/transferencias-a-elegir/{pago}` lo puede llamar un Cajero sin PIN. Queda auditado (`TRANSFERENCIA_ELEGIDA`), pero decide si un pago anotado a mano se factura.
- Origen: `seguridad-transversal.md`, punto 1. Cómo se comprobó: lectura de permisos.
- Cambio: vedar la ruta al Cajero (o pedir PIN del Dueño) y ocultar o explicar el control en la pantalla. Esfuerzo: S.

### 3.4 Bajos

**Lo que ve el cajero**

| ID | Qué pasa y dónde | Origen | Cómo se comprobó | Arreglo | Esf. |
|---|---|---|---|---|---|
| F-019 | «Descartaste el ticket… Deshacer» sigue después de un Cierre Z o de 10 minutos; al tocar dice que no se puede recuperar. `views/CajaPC.svelte:815-822` | FCAJA-02 | Lectura | Limpiar el aviso al cerrar el turno y al vencer | S |
| F-020 | En un cobro mixto, el resumen solo nombra el efectivo: «Total $5.700 · pagó $2.000 en efectivo». Parece que faltara plata. `lib/ultimaVenta.ts:43-47` | FLU-03 | Reproducido 2 veces | Nombrar cada medio con su monto | S |
| F-021 | «Sin conexión con el sistema.» queda en el cobro después de volver la conexión. `components/ModalCobro.svelte:1552` | FLU-04 | Reproducido 2 veces | Borrar el cartel al reconectar | S |
| F-022 | Espera de transferencia vencida: «La ventana de búsqueda terminó…». Es jerga. `components/EsperaTransferencia.svelte:112-116` | FDIS-02 (el agente le puso Medio por diferir del lienzo; sin esa comparación queda como texto) | Lectura | Un mensaje corto: «No apareció» y qué hacer | S |
| F-023 | «Movimientos» quiere decir dos cosas: en la caja, retiros e ingresos; en Informes, cajón, cancelaciones y descuentos. `views/CajaPC.svelte:1088`, `components/gestion/InformesTabs.svelte:16` | FUX-03 | Lectura | Renombrar la pestaña de Informes | S |

**Lo que ve el Dueño**

| ID | Qué pasa y dónde | Origen | Cómo se comprobó | Arreglo | Esf. |
|---|---|---|---|---|---|
| F-024 | Facturas muestra «DNI 0 · Consumidor final»; «Copiar los datos» arma el mismo texto. `lib/pendientes.ts:256-257` | FLU-05 | Reproducido | Tipo 99: solo «Consumidor final» | S |
| F-025 | En «Facturado afuera» el punto es decimal: `1.50` entra como $1,50 y `150.000` se rechaza. En el resto, el punto son miles. `components/configuracion/FacturadoAfuera.svelte:41` | FARCA-03 | Lectura | Usar `entradaDesdeTexto` | S |
| F-026 | En la ficha del CUIT no se ve si es prueba o producción cuando falta el certificado, está por vencer o falta el punto de venta. `components/configuracion/CuitFicha.svelte:267` | FARCA-04, FLU-06 | Reproducido con certificado por vencer | Etiqueta de entorno siempre visible | S |
| F-027 | El detalle de la venta no dice qué CUIT emitió cada factura. `components/ComprobantesVenta.svelte:108-121` | FARCA-05 | Lectura | Razón social cuando hay más de un CUIT | S |
| F-028 | En la cuenta del cliente, «−$5.500» y «-$500» en el mismo renglón. Hay cuatro formas de escribir plata negativa; «Ganás -$50» en el simulador. `lib/dinero.ts:62-70`, `components/clientes/CuentaClientePanel.svelte:351-352` | FCON-02, verificación 10b | Reproducido | Un solo signo en el formateador; revisar antes los vectores compartidos con Go | S |
| F-029 | «Precios sin cambiar»: si falla al cambiar el plazo no avisa, y una carrera mezcla filas de dos plazos. `views/PanelControl.svelte:47-88`, `:117` | FGES-04 | Lectura | Mostrar el error con tabla cargada | S |
| F-030 | Subidas sin control de tamaño ni tipo en pantalla (importador, foto, modelos de etiqueta y cartel). El backend sí corta. `components/productos/FotoProducto.svelte:131-139`, `components/etiquetas/ZonaArchivo.svelte:32` | FGES-05 | Lectura | El mismo control que boleta y lista, antes de leer | S |
| F-031 | El margen negativo de un grupo dice «−1,2 %» en la ficha y «−1,3 %» en la lista. `components/productos/FichaGrupoPrecio.svelte:103` | FGES-06, FARQ-09 | Lectura | Usar `textoGanancia` en los dos | S |
| F-032 | El título del historial de precios puede quedar con el nombre de otro producto. `views/Productos.svelte:124-132` | FGES-07 | Lectura | Descartar la respuesta vieja | S |
| F-033 | Aumento masivo con respuesta perdida: no se aplica dos veces, pero el aviso lleva a aplicarlo de nuevo sobre los precios ya aumentados. `components/productos/AumentoMasivo.svelte:204-223` | FGES2-02 | Lectura | Decir que el aumento pudo haber entrado | S |
| F-034 | Ficha de oferta: un guardado que contesta después de «Salir sin guardar» vuelve a esa oferta y la deja guardada. `components/ofertas/FichaOferta.svelte:470-494` | FGES2-03 | Lectura | Ignorar la respuesta si la ficha cambió | S |
| F-035 | Carteles: si un lote se corta por un error, «Imprimir» otra vez saca los que ya salieron. `components/carteles/PanelCartel.svelte:206-226` | FGES2-04 | Lectura | Destildar los que ya salieron | S |
| F-036 | El código de Google a medio autorizar se le muestra a quien entre, también a un Cajero; desde ahí puede cancelar sin PIN. `components/configuracion/BackupDrive.svelte:70-82` | FGES2-06 | Lectura | No reabrir la ventana sin el Dueño verificado; el backend no debería devolverlo a un Cajero | S |
| F-037 | En Hoy, la tarjeta del cajón tiene dos botones que empiezan con «Ver». `views/Hoy.svelte:473`, `:485` | FUX-02 | Lectura | «Ver cuánto hay» | S |
| F-038 | «Tamaño de las cosas» existe y no tiene control. Un valor viejo guardado en la PC sigue cambiando la letra de Gestión. `lib/densidad.ts:56`, `app.css:163-185` | FDIS-07, FCON-07 | Lectura | Borrar la función o poner el selector | S |
| F-039 | Prueba de teclas y prueba de memoria solo se abren escribiendo la dirección. `App.svelte:151-153` | FDIS-08 | Lectura | Dos enlaces en Diagnóstico | S |
| F-040 | Acciones que el backend tiene y ninguna pantalla ofrece: restaurar el último renglón quitado (T-NUE-03) y dar de baja o reactivar una categoría. | API-02 | Cruce de 430 rutas | Sumar el control o sacar la ruta | S c/u |
| F-041 | «Nota de crédito» sobre una factura de cobro de cuenta ya anulada y «Facturar de nuevo» con el saldo ya usado: el botón aparece y termina en error. | API-05 | Lectura | Los dos campos que faltan en el backend | S c/u |
| F-042 | Compra por pack: 3 packs de 12 a $1.000 dan $2.999,88. Es la regla (ADR 0022); falta avisarlo en pantalla. | FGES, «Para otros» | Lectura | Una línea que explique la diferencia | S |

**Lo que no se ve pero puede fallar**

| ID | Qué pasa y dónde | Origen | Cómo se comprobó | Arreglo | Esf. |
|---|---|---|---|---|---|
| F-043 | Alta de producto con respuesta perdida: el segundo «Guardar» crea otro igual; uno queda sin código. `lib/altaProducto.ts:30-38` | FGES2-01, verificación 8a | Reproducido | Clave de solicitud, o producto y código en un solo pedido | M |
| F-044 | Baja de merma con respuesta perdida: quedan dos bajas. `components/mermas/ModalMermaBaja.svelte:239` | FGES-03, verificación 8b | Reproducido (el stock no se pudo ver: control apagado) | Clave de solicitud, como el ajuste de stock | M |
| F-045 | Oferta nueva con respuesta perdida: el reintento puede pisar otra oferta con el mismo título y tipo. `components/ofertas/FichaOferta.svelte:501-512` | FGES-02 | Lectura | Comparar productos y fecha, o clave en el alta | S/M |
| F-046 | La pantalla reconoce un Point vencido comparando el texto «El cobro venció.». Si el backend corrige ese texto, deja de mostrarlo. `lib/cobroQR.ts:156` | API-03 | Lectura | Un dato propio del backend | S |
| F-047 | Cualquier 429 con `Retry-After` bloquea el teclado de PIN. Hoy solo lo manda el PIN bloqueado. `lib/api.ts:120-121` | API-04 | Lectura | Mirar el código del error | S |
| F-048 | El backend avisa cuando una operación fue repetida y varias pantallas muestran «hecho» como si fuera nueva (anulación de cobro, deuda inicial). | API-06 | Lectura | Mostrar «ya estaba registrada» | S |
| F-049 | La búsqueda de Productos y de Clientes hace hasta 4 pedidos por cada letra. `components/productos/ListaProductos.svelte:201-215` | FREN-001 | Lectura; sin medir | Esperar 250 ms como los demás | S |
| F-050 | La caja carga de entrada pantallas que no usa (primer uso, pruebas). El archivo principal pesa 1,07 MB. `App.svelte:11-22` | FREN-002 | Lectura | Cargarlas aparte | S |

Los bajos de pruebas (F-051 a F-053) están en la sección 6.

### 3.5 Revisado y bien (lo que más importa)

- **Doble envío:** doble `Enter` y doble clic en efectivo, QR, Point, transferencia, retiro, cobro de cuenta, devolución y cierre: un solo pedido. Reproducido.
- **Respuestas viejas:** ticket, turno, panel, búsqueda, clientes, cobros recibidos y cobro QR descartan la respuesta atrasada.
- **Idempotencia:** las 15 entradas del backend que piden `clave_solicitud` la reciben, y la clave se conserva cuando la respuesta se pierde. Las excepciones son F-002, F-043, F-044 y F-045.
- **Lector:** con el cobro, el pesable o una cancelación abiertos no agrega nada; con el foco en un botón o en el menú, agrega al ticket.
- **Plata:** centavos enteros, redondeo con `BigInt` mitad lejos de cero, ningún `parseFloat` ni `toFixed` sobre importes.
- **Teclas:** todas las de `config/atajos.json` tienen acción y control visible en lo revisado (33 de 49 miradas una por una).

## 4. Mercado Pago y ARCA vistos desde la pantalla

### 4.1 Mercado Pago

El frontend nunca llama a Mercado Pago: habla con el backend. Todo con el adaptador falso.

| Punto | Resultado |
|---|---|
| Un cobro abierto bloquea agregar ítems | Bien. Con la espera abierta el teclado solo deja cancelar, volver o atender a otro (`teclado/caja.ts:297-300`) |
| Cancelar espera al backend antes de dejar cobrar de nuevo | Bien. Botones y cierre apagados mientras envía |
| Un pago que llega justo al cancelar | Bien por lectura: el backend consulta después de cancelar y la pantalla toma ese resultado. «Cargar a mano» solo abre si no quedó aprobado |
| El token no vuelve a la pantalla | Bien. Campo de contraseña, se limpia; la API devuelve solo si hay token |
| Nombre de quien pagó | Bien. Solo en candidatos de transferencia y en cobros recibidos |
| 429 y demoras | Bien. «Mercado Pago pide esperar un momento» y «Mercado Pago no responde», con qué hacer |
| Estados de QR y Point | Reproducidos: esperando, vencido, sin respuesta, cargar a mano, recarga a mitad; Point aprobado, rechazado y sin respuesta que termina aprobado |
| Cupón repetido en tarjeta a mano | Bien: «Ese cupón ya se usó en la venta 10» |

**Qué puede confundir:**
- Reintentar una orden vencida después de «Cobrar igual» falla sin salida (F-005).
- «Sin conexión con el sistema.» queda pegado aunque ya volvió (F-021).
- «La ventana de búsqueda terminó» en la espera de transferencia (F-022).
- El Point vencido se detecta por un texto (F-046).
- «Elegir el cobro» no marca los que ya tienen la factura pedida (F-014), y hoy lo puede hacer un Cajero (F-018).
- `Esc` durante la espera del QR cancela el cobro con una sola tecla, y `Esc` en el cobro descarta el efectivo parcial sin avisar. Son observaciones del recorrido, sin regla escrita.
- Para el backend: con un cobro sin resolver, quitar Mercado Pago de la cuenta da 409, pero dar de baja la misma cuenta dio 200. Visto una vez. Bajo.

**Sin probar:** dos transferencias iguales, 429 real, cuotas 3 y 6, mixto de tres medios, Point y transferencia en F-005.

### 4.2 ARCA, los 11 puntos

| # | Punto | Resultado |
|---|---|---|
| 1 | Validaciones al abrir el cobro (tope igual o superior, documento, condición IVA, rubro) | Bien justo en el tope y con documento malo (reproducido). Un peso antes y después, solo por lectura. Fallan F-001 y F-005 |
| 2 | Una factura por cada pago digital | Se listan todas. No se ve el CUIT emisor de cada una (F-027) |
| 3 | `C` para efectivo y fiado | Una sola en vuelo; dos toques prenden y apagan. Dentro del cobro la tecla no anda (F-003) |
| 4 | Estados que ve el cajero | Cada estado tiene texto y acción. Fallan F-007 («Todas las facturas salieron») y F-013 (aviso de 24 h) |
| 5 | Destrabar, reenviar y descartar piden PIN | Bien. La NC no ofrece «descartar». A un Cajero le pide el PIN dos veces (F-010). «Reintentar ahora» va sin PIN, por diseño |
| 6 | Nota de Crédito | Tope, motivo obligatorio y aviso si no se podrá rehacer: bien. Falla F-002. No se revisó la NC dentro de la devolución |
| 7 | Cobros recibidos: «Facturar» a mano | Pide PIN; el 409 muestra motivos y candidatos; «Facturar igual» vuelve a pedir PIN |
| 8 | Tope del Monotributo | Avisos en el cobro y carga con PIN: bien. Falla F-025 (punto decimal) |
| 9 | Configuración de un CUIT | Certificado y clave no vuelven a la pantalla. Fallan F-008 y F-026 |
| 10 | Reimpresión y entrega | Bien por lectura y por `Alt+P` y `Alt+T` en el recorrido |
| 11 | Sin internet | El cobro sigue y «Las facturas esperan». Solo se probó con el backend caído; los falsos no usan red |

**Qué puede confundir:** el cobro dice «Se factura sola» aunque el CUIT no tenga certificado ni punto de venta (visto en F-007); «DNI 0 · Consumidor final» (F-024); los botones de Nota de Crédito y «Facturar de nuevo» que terminan en error (F-041).

## 5. Parte 2 — Mejoras de estructura

No son errores. Ninguna es un rediseño: son cambios chicos, uno por vez. Gravedad de los agentes: FARQ, 6 medios y 9 bajos; FRED, 5 medios y 16 bajos; FCON, 3 medios y 13 bajos (dos ya están en la Parte 1 como F-012 y F-028). Acá van ordenadas por lo que rinden contra lo que arriesgan.

### 5.1 ¿Se puede agregar o quitar algo sin romper otra cosa?

- **Pantallas de Gestión: sí.** Cada una se baja aparte y ninguna importa a otra. El costo: una pantalla nueva se anota a mano en 5 o 6 listas (`stores/ruta.svelte.ts:8-10`, `lib/gestion.ts:7`, `:34-50`, `:213`, `App.svelte:31-44`). Si falta en el mapa de vistas no da error: abre «Facturas» (`App.svelte:136`).
- **La caja: cuesta.** Una ventana nueva con su tecla toca `config/atajos.json`, `teclado/acciones.ts`, `teclado/caja.ts`, `teclado/despachoCaja.ts`, `lib/modalesCaja.ts`, `stores/modalesCaja.svelte.ts` y `views/CajaPC.svelte`. Olvidarse de un paso se nota enseguida (falla al arrancar), pero `CajaPC` conoce 14 métodos internos del modal de cobro (`CajaPC.svelte:198-215`): rediseñar el cobro obliga a tocar la caja.
- **Se puede quitar sin riesgo:** 164 funciones exportadas que nadie usa (47 sin pruebas, 117 que solo usan sus propias pruebas), `base/CampoCodigo.svelte` y `base/Contador.svelte` (solo los usa la muestra de desarrollo), la propiedad muerta `totalCentavos` de las esperas, `lib/cierre.ts:9` y las clases viejas de `components/configuracion/comun.ts:41-49`.
- **Trampas silenciosas:** siete lugares buscan un elemento por `data-testid` para darle foco (renombrarlo deja el foco perdido sin error); nueve lugares le preguntan al DOM si hay una ventana abierta; el estado de la venta es `string` suelto (`lib/ticket.ts:51`), así que un error de tipeo compila.

### 5.2 Lista ordenada

Las cinco primeras están marcadas con ★. Del 1 al 13 se hacen sin tocar la caja ni el cobro.

| # | ID | Qué | Origen | Beneficio | Esf. | Riesgo |
|---|---|---|---|---|---|---|
| 1 ★ | F-101 | **Un solo «mensaje del error».** Hoy está escrito 34 veces; la línea de `sin_conexion`, idéntica en 28 archivos. Hay tres versiones compartidas que nadie usa fuera de su carpeta | FRED-02, FARQ-08 | Unas 150 líneas en 67 archivos; un lugar para cambiar un texto | S | Bajo |
| 2 ★ | F-102 | **Validadores de la API en un módulo.** 156 copias en 31 archivos, y ya no son iguales: `invalido()` usa estado 200 en 27 y 0 en 4 (0 se lee como «sin conexión»); `enteroONulo` acepta `undefined` en 7 y no en 3 | FRED-01 | Unas 600 líneas; el mismo dato se valida igual en todos lados | M | Bajo |
| 3 ★ | F-103 | **Borrar el código sin uso.** 164 exportados sin uso (lista en el anexo de `redundancia-componentes.md`) | FRED-19 | Unas 900 líneas; menos pruebas que no cubren nada | S-M | Bajo |
| 4 ★ | F-104 | **Que `stores/` y `lib/` no importen de `components/`.** Ocho casos (`stores/cobroCaja.svelte.ts:15`, `components/compras/fecha.ts` usado por tres stores…). Sumar una regla de eslint | FARQ-05, FARQ-13 | Se puede reemplazar un modal sin romper los stores | S | Bajo |
| 5 ★ | F-105 | **Una sola tabla de pantallas.** De ahí salen el tipo, el menú, el mapa de vistas y los permisos. Mínimo: tipar el mapa y sacar el «si no está, Facturas» | FARQ-02 | Una pantalla nueva se anota en un lugar; el compilador avisa | S / M | Bajo |
| 6 | F-106 | **Fechas en `lib/fecha.ts`.** 64 a 90 formateadores sueltos; la zona escrita 67 veces; `fechaCorta` existe 6 veces con 4 resultados; «hoy» en minúscula y en mayúscula | FRED-03, FARQ-14, FCON-05 | Unas 200 líneas; la misma fecha se lee igual. Hay que decidir si el año va con 2 o 4 cifras | M | Bajo-medio |
| 7 | F-107 | **Miles, porcentajes y cantidades en `lib/dinero.ts`.** Miles a mano en 16 lugares; puntos básicos a «31,6 %» de cinco maneras con redondeos distintos; «1,500 kg» o «1,5 kg» según la pantalla | FRED-04, FARQ-09, FCON-14 | Cierra F-031; unas 120 líneas | S-M | Bajo |
| 8 | F-108 | **Estados de las cuatro máquinas en `lib/estados.ts`.** Tipar el estado de la venta; «intento pendiente» está escrito tres veces; tipos de la API con dos y tres nombres | FARQ-06 | El compilador encuentra comparaciones mal escritas | M | Bajo |
| 9 | F-109 | **Foco sin `data-testid`.** Siete lugares | FARQ-04 | Renombrar un testid deja de romper el foco | S | Bajo |
| 10 | F-110 | **Confirmaciones en `ModalConfirmarSimple`.** Seis archivos hacen lo mismo con su propio modal | FRED-13 | Unas 110 líneas y 6 archivos | S | Bajo |
| 11 | F-111 | **Tonos de estado.** El mismo tipo definido cinco veces y traducido a mano | FRED-17 | Cinco tipos menos | S | Bajo |
| 12 | F-112 | **Sueltos:** descargas por `lib/api.ts` (4 `fetch` directos que no avisan de sesión vencida), una `copiar()`, una `claveNueva()`, clientes de la API ya armados (124 se crean dentro de componentes) | FARQ-15, FARQ-10, FRED-21 | Unas 80 líneas; mismo manejo de 401 y 403 | S-M | Bajo |
| 13 | F-113 | **Enter en `Ventana`.** Un `onConfirmar` que resuelva Enter en un solo lugar | FCON-01 | Cierra F-012 y evita que se repita | S | Bajo |
| 14 | F-114 | **«Cargar, cargando, error»** y la guarda de respuesta vieja, a mano en 20 componentes; la demora del buscador, en 7. Sumar la pieza «Cargando» (unos 45 párrafos distintos) y pasar `caja/ErrorCarga` a `Aviso` | FRED-08, FCON-03, FCON-04 | Unas 250 líneas; cierra F-029 y F-032 como clase de error | M | Bajo-medio |
| 15 | F-115 | **«¿Hay una ventana abierta?» en un store**, no preguntándole al DOM en 9 lugares | FARQ-03 | La regla del lector deja de depender de un atributo | M | Medio |
| 16 | F-116 | **Un camino para el PIN.** Hoy hay entre tres y cinco según cómo se cuente, y diez ventanas lo resuelven a mano. `crearPinInline` es la pieza correcta y la usan 5 | FRED-05, FARQ-11, FCON-06 | Unas 250 líneas; F-011 pasa a ser un arreglo en un lugar | M-L | Medio-alto: de a una ventana, cada una con su e2e |
| 17 | F-117 | **Lector en Gestión.** El mismo bloque de instalación en 13 vistas; una cadena de 4 niveles para llevar la lectura al campo | FRED-07 | Unas 180 líneas | S + M | Bajo y medio |
| 18 | F-118 | **Tablas.** `base/Tabla` en 16 a 25 archivos, 37 o 38 `<table>` a mano y una segunda grilla; cinco estilos de encabezado; `th` sin `scope` en 85 de 142 | FRED-12, FCON-08 | Unas 400 líneas | L, de a una carpeta | Medio |
| 19 | F-119 | **Renglón «rótulo — valor» y error bajo el campo** (tres formas; «✕» en 23 sitios) | FRED-16, FCON-09 | Unas 150 líneas | M | Bajo |
| 20 | F-120 | **Buscador de producto único.** Siete distintos, con dos motores: el mismo producto mal tipeado aparece en uno y no en otro | FRED-09 | Unas 300 líneas | M | Medio |
| 21 | F-121 | **Boleta y lista de corredor; modelos de etiqueta y de cartel.** Dos familias paralelas cada una | FRED-10, FRED-11 | Unas 550 líneas | L y M | Medio |
| 22 | F-122 | **`EsperaQR` y `EsperaPoint` son el mismo componente** (79 % igual); un reloj compartido | FRED-14 | Unas 110 líneas | S | Medio: es el cobro |
| 23 | F-123 | **Reparto del WebSocket.** Que cada store se anote solo, con su «al reconectar» | FARQ-07 | No se olvida la recarga de un store nuevo | M | Medio |
| 24 | F-124 | **Campo de importe único.** Tres maneras; el manejador copiado en 17 archivos | FRED-06 | Unas 300 líneas | L | Alto: cursor, coma y lector. Empezar por retiro, ingreso, seña y pago |
| 25 | F-125 | **`CajaPC`, `ModalCobro` y los stores de espera, por bloques.** Sacar venta cruzada, cobros de cuenta con QR y devoluciones sin resolver de `CajaPC`; de `ModalCobro`, elegir cuenta y receptor | FARQ-01, FRED-20, FRED-18 | Es donde más cuesta cambiar | L | Alto. Solo cuando haya que tocarlos por otra cosa, con la e2e de caja entre cada bloque |

### 5.3 Buenas prácticas de Svelte 5 y TypeScript

**Bien:** ningún `any`, ningún `@ts-ignore`, 5 `as unknown as` en bordes justificados; 1.242 `$derived` contra 206 `$effect`; ningún efecto en bucle en lo leído; 20 `setInterval`, todos con su limpieza; ningún oyente sin quitar; solo dos ciclos de imports, los dos de tipos.

**Para mejorar, sin apuro:**
- `$effect` usados para derivar o para empujar un valor al padre (`components/configuracion/CuentaFicha.svelte:152`, `CuitFicha.svelte:93`); una regla de formulario copiada en dos efectos (`ModalEditarLineaBoleta.svelte:90`, `ModalEditarLineaLista.svelte:52`). FARQ-12. S.
- 25 props copiadas a estado al montar (`svelte-ignore state_referenced_locally`): si el padre cambia la prop sin desmontar, el componente no se entera. Sin caso armado.
- 45 `catch` vacíos; se leyeron tres y eran a propósito.
- Estado con runas fuera de `stores/` (10 archivos) y 24 `.ts` de lógica dentro de `components/`. Alcanza con escribir la convención y no sumar más (FARQ-11).
- `teclado/mapa.ts:10` dice `ETAPA_ACTUAL = 'PC-1'`: quedó viejo; hoy no se nota.

### 5.4 Consistencia entre pantallas (textos y piezas)

Cambios de texto, todos S y de riesgo bajo. El detalle está en `consistencia-interfaz.md`.

| Qué | Hoy | Origen |
|---|---|---|
| Salir de una ventana | «Volver» (58), «Cancelar» (16), «Cerrar» (10), sin criterio | FCON-10 |
| Reintentar | «Reintentar» (15) y «Probar de nuevo» (6) | tabla de patrones |
| Nombres de botones | «Producto nuevo» y «Nuevo producto» en el mismo archivo; con y sin artículo | FCON-11 |
| Sacar algo | «Borrar», «Eliminar», «Quitar», «Sacar» | FCON-12 |
| Mayúsculas y punto final | «Nota de Crédito» (10) y «Nota de crédito» (14); títulos con y sin punto | FCON-13 |
| Diferencia de caja o de lote | «-$200», «Faltante $200», «Faltan $200» | FCON-15 |
| «Dar de baja» | rojo lleno en dos lugares, de borde en otro | FCON-16 |
| Frase del PIN | «Ingresá», «Escribí», «Poné» | tabla de patrones |
| Letra de Gestión | el texto sin clase de tamaño usa la escala vieja `.caja` (35 elementos) | FCON-07 |

## 6. Seguridad, rendimiento y pruebas

### 6.1 Seguridad del frontend

**Bien:**
- Sin `console.*`, `{@html}`, `innerHTML` ni `eval` en producción.
- Ningún PIN, token ni clave en `localStorage`, en la URL ni en un store. El PIN vive en el componente y se vacía al usarlo. El pendiente de cobro de cuenta guarda nombre y documento del cliente (dato personal, no secreto).
- El SVG de los modelos de etiqueta nunca entra al DOM: se dibuja como imagen.
- Tauri: sin permisos de IPC, sin ventanas nuevas, lista cerrada de enlaces. El CSP lo manda el backend.
- El rol se resuelve en el servidor en cada pedido; la pantalla no lo manda.
- Los tres PIN armados a mano (`FichaGenerico`, `FichaOferta`, `ModalCliente`) frenan al lector. Reproducido.

**Para arreglar:** F-011 (lectura como PIN), F-015 (enlaces de Tauri), F-018 (elegir transferencia), F-036 (código de Google a la vista de un Cajero).

**Del informe de seguridad transversal, lo que toca a la pantalla** (el resto es del backend y va en su informe):
- «Dueño sin verificar»: después de prender la PC, quien esté en la caja puede sin PIN hacer un aumento masivo, cargar y anular compras y ver costos e informes. Todo queda auditado a nombre del Dueño. Es lo que dice ADR 0133. Ver sección 7.
- El bloqueo del PIN es siempre de 5 minutos y no crece (SEC-02, Medio, backend). No hay aviso en Hoy cuando hubo bloqueos.
- Falta un `on_navigation` en Tauri que impida que la ventana navegue a otra dirección. Hoy ningún enlace lo provoca.
- Plan B (Chromium en kiosco): la consola está disponible. No da más permisos, pero facilita probar PIN.
- Sospecha sin comprobar: `/ws` no pasa por el filtro de costos; no se leyó cada mensaje que recibe un Cajero.

### 6.2 Rendimiento

Nada medido: no hay tiempos de escaneo a ticket ni de memoria.
- Por lectura: lista de productos paginada de a 500, lecturas del lector en cola de a una, sondeos que se cortan solos.
- F-049 (búsqueda por tecla) y F-050 (carga inicial). Con 4.000 productos, F-049 podría notarse en la PC de 4 GB.
- `CajaPC` importa de entrada todas las ventanas de la caja. Varios `Intl.DateTimeFormat` se crean dentro de funciones que corren por fila (`lib/clientesVista.ts:325`, `:390`).
- Para el backend: `GET /api/compras` no tiene tope ni paginado.

### 6.3 Pruebas

**F-016 — Vitest está en rojo: 3 pruebas fallan** (Medio)
- Origen: FPRU-001. Dónde: `components/configuracion/FuentesCodigos.test.ts:40`, `:46`; `components/productos/FormProducto.test.ts:132`.
- Causa 1: se sumó la fuente `supermercados` (cambio sin commitear) y dos pruebas siguen esperando dos fuentes.
- Causa 2: el commit `3c271a92` cambió «Guardar la nota» por «Guardar la fecha» sin tocar la prueba. La línea 136 hoy pasa siempre: ya no controla nada.
- Es por pruebas sin actualizar, no por un error del código. Cómo se comprobó: prueba (`Tests 3 failed | 10 passed (13)`).
- Arreglo: actualizar las expectativas. Esfuerzo: S.

**F-017 — El cobro con tarjeta a mano, como viene el local, no tiene ninguna prueba** (Medio)
- Origen: FPRU-002. Dónde: `lib/tramosCobro.ts:200`, `frontend/e2e/servidor.sh`, `config/features.json:23`.
- Qué pasa: «controlar lotes» viene apagado (ADR 0132), pero toda la e2e corre con la llave prendida y ningún Vitest usa `controlarLotes: false`.
- Cómo se comprobó: mutación. Se cambió el código para mandar siempre lote y cupón y no falló ninguna prueba.
- Qué arriesga: romper el cobro con tarjeta de todos los días sin enterarse.
- Arreglo: una prueba de `armarTramo` con `false`, una del panel sin lote ni cupón y un flujo e2e con la llave apagada. Esfuerzo: S/M.

| ID | Qué | Origen | Cómo se comprobó | Esf. |
|---|---|---|---|---|
| F-051 | Ninguna prueba cubre el «sigue incierto» al reintentar un cobro de cuenta. `lib/cobroCuentaPendiente.ts` | FPRU-003 | Mutación que sobrevivió | S |
| F-052 | Prueba de impresora y «Cómo está todo» sin spec. `components/configuracion/LocalYEquipos.svelte:230`, `Diagnostico.svelte:157` | FPRU-004 | Búsqueda en `e2e/` | S |
| F-053 | Detalles de las specs: una espera 65 s de reloj real (`e2e/cobros-caja-facturar.spec.ts:93`); una «prueba» de limpieza sin ningún `expect` (`e2e/caja-diseno-ticket.spec.ts:448`); 220 `waitForTimeout`; 91 archivos en serie que dependen de la spec anterior; tres specs pueden fallar si la corrida cruza de mes | FPRU-005 | Lectura | M |

**Mutaciones:** 6 probadas, 4 detectadas, 2 sobrevivieron (F-017 y F-051).

**Huecos de e2e:**
- Ninguno de los 22 flujos está del todo sin cobertura. Parciales: tarjeta a mano sin lotes (F-017); sin conexión (`offline.spec.ts` no cierra una venta en efectivo o fiado ni un Z bajo ese nombre); prueba de hardware y diagnóstico (F-052).
- La triple pasada (solo teclado, solo mouse, mezclado con lector) no está como tal en ninguna spec.
- No hay ninguna prueba para F-002, F-005, F-006 ni F-011.
- No existe una prueba que compare las rutas del backend con las que llama la pantalla; ese cruce hoy es manual.
- 117 funciones sin uso en producción siguen teniendo pruebas que pasan (F-103).

### Suites

**Corrida final del 2026-12-26**, con la máquina libre, sobre la rama `frontend/desde-cero` con sus 146 archivos sin commitear. Todo con adaptadores falsos.

| Suite | Resultado | Detalle |
| :-- | :-- | :-- |
| `make lint` | **Pasa** | `go vet`, `staticcheck`, `eslint` y `svelte-check` sin observaciones |
| `make test` (Go) | **Falla** | 82 paquetes pasan, 10 fallan; 28 pruebas en rojo |
| Vitest (`make test-frontend`) | **Falla** | 3 pruebas en rojo de 6.833 (2 archivos de 362) |
| `make test-race` | **No concluyó** | 17 paquetes pasan; 4 paquetes grandes (`fiscal/servicio`, `pagos/servicio`, `pos/servicio`, `pos/adaptadores/http`) llegaron al tope de 45 min corriendo a la vez. En lo que corrió no apareció ninguna carrera de datos |
| `make test-e2e` | **Falla** | 783 pasan, 66 fallan en 51 specs, 185 no corrieron (quedan salteadas al fallar una anterior del mismo archivo), 3 salteadas |

**Las 28 pruebas de Go en rojo, por causa** (leído el mensaje de cada una):

| Causa | Pruebas | Paquetes |
| :-- | :-- | :-- |
| PIN del Dueño una sola vez (ADR 0133): la prueba pone el PIN bueno al prepararse y después espera que lo pidan de nuevo | 10 | `cmd/server` (asistente ×3, copia, frase, restaurar, tabla RN-21), `shared/usuarios` ×2, `ofertas/servicio` |
| Tarjeta a mano sin lote y llave `controlar_lotes` (ADR 0132) | 9 | `cmd/server` ×6, `shared/flags` ×2, `contabilidad/dominio` |
| Fotos de internet (ADR 0135): Carrefour y Jumbo prendidos por defecto y como salidas nuevas | 3 | `cmd/server`, `shared/flags`, `catalogo/adaptadores/http` |
| Texto nuevo de la tecla `J` del cobro | 3 | `shared/atajos` |
| Columna `vence_el` en `producto` (33 en vez de 32) | 1 | `migrations` |
| Formato del renglón de oferta en el ticket | 1 | `hardware/dominio` |
| **Sin atribuir: a revisar** | 1 | `shared/configuracion` (`aviso_retiro_test.go:150`: la huella que devuelve el guardado de un Cajero o un Dueño sin verificar no coincide con la de su lectura siguiente; puede ser un error real chico o la prueba) |

Las 27 primeras son pruebas sin actualizar tras cambios ya decididos, no errores del código. Ojo con una: `TestServidor_FuentesCodigos_SoloLoopback` es la guarda que avisa de salidas a internet nuevas; hay que sumarle Carrefour y Jumbo a conciencia, no solo ponerla en verde.

**Vitest:** `FuentesCodigos.test.ts` (2, por ADR 0135) y `FormProducto.test.ts:132` (1, cabecera del Cajero).

**e2e:** de las 66 fallas, unas 47 esperan una ventana o un campo de «PIN del Dueño» que ya no aparece porque el Dueño quedó verificado (ADR 0133). El resto son textos, botones o pantallas que cambiaron (cobro en una pantalla, Configuración, tarjeta sin lote). No se investigó cada una; ninguna de las revisadas mostró un error de la aplicación, pero con 185 pruebas sin correr la e2e hoy **no protege** esos flujos.

**Qué significa:** no hay una suite en verde contra la cual medir un cambio. Antes de arreglar los hallazgos conviene una tarea aparte para poner al día las pruebas (ADR 0132, 0133 y 0135 primero), commitear lo pendiente y volver a correr `make test-race` de a un paquete.




Lo que se sabe hoy, según los agentes: `make test` falla (14 pruebas de Go en 9 paquetes y al menos 3 de Vitest), por pruebas sin actualizar tras ADR 0132, ADR 0133 y otros cambios, no por errores del código. El CI de `main` lleva 5 corridas en rojo.

## 7. Decisiones que son del Dueño

| # | Decisión | Opciones | Hallazgo |
|---|---|---|---|
| 1 | Receptor cargado bajo el tope de RN-09 | (a) usarlo siempre en la factura; (b) no ofrecer cargarlo bajo el tope. Hoy se ofrece y se descarta (ADR 0041, punto 14) | F-001 |
| 2 | La tecla `C` dentro del cobro | (a) que ande; (b) no mostrarla. Una prueba fija hoy que no anda | F-003 |
| 3 | «Corregir y reenviar» operando un Cajero | (a) un PIN que sirva para ver y enviar; (b) documento tapado hasta el PIN. O que un Cajero no pueda: el encargo de auditoría decía «un Cajero no puede» y el backend lo permite con PIN del Dueño | F-010 |
| 4 | «Dueño sin verificar» al prender la PC | (a) dejarlo como está (ADR 0133); (b) que la caja arranque preguntando quién opera; (c) que la verificación venza a los N minutos | Sección 6.1 |
| 5 | Un Cajero en Configuración | Hoy entra a Copias de seguridad, Asistente e IA y el resto (menos Usuarios y Facturación); las acciones piden PIN | F-036 |
| 6 | Rutas hechas sin pantalla | Sumar el control o sacar la ruta: restaurar renglón, baja y reactivación de categoría, «más usados», diseños guardados de WhatsApp | F-040 |
| 7 | «Tamaño de las cosas» | Borrarlo o poner el selector | F-038 |
| 8 | Formatos | Año con 2 o 4 cifras; «1,500 kg» o «1,5 kg»; un solo signo menos | F-028, F-106, F-107 |
| 9 | Una sola palabra para cada cosa | «Volver» o «Cancelar»; «Borrar» o «Eliminar»; «Reintentar» o «Probar de nuevo» | 5.4 |
| 10 | «Marca» y «Últimos 4» en tarjeta a mano | Se ven siempre, aun con «controlar lotes» apagado. ¿Se usan? | FUX, sección 12 |
| 11 | Punto del teclado principal en importes | `1250.50` queda `$125.050` (el punto son miles, es la regla). El aviso solo salta con coma y tres dígitos. Probarlo | Sospecha de FCOB |
| 12 | Categoría con margen vacío | Hoy se guarda como 30 % (`components/productos/RubrosCategorias.svelte:192`) | FGES2, «Para otros» |

**Lo mismo dicho varias veces en pantalla.** El agente de redundancia encontró 23 casos (FUX-04 a FUX-26). Casi todos están igual en el lienzo aprobado: no son errores, son propuestas de sacar o renombrar, nunca de esconder. Las que más rinden:

| Propuesta | Origen |
|---|---|
| Cobros recibidos: «hay 2 para revisar» se dice cinco veces. Sacar el aviso amarillo | FUX-04 |
| Hoy: «para reponer» y «pago vencido» están dos veces en la misma pantalla | FUX-05 |
| Espera de cobro: el importe tres veces. Sacar «Esperando $…» del pie | FUX-18 |
| Menú «Más»: «Ver ventas» y «Devolver una venta» abren lo mismo; la devolución tiene un paso de más («¿Qué pasó?») | FUX-19 |
| Caja cerrada: lo dice cuatro veces | FUX-10 |
| Compras: «Ver pagos» y «Ver qué reponer» al lado de la pestaña que hace lo mismo | FUX-08 |
| Facturas: el mismo botón en el renglón y en el detalle | FUX-09 |
| Mismo nombre para lo mismo: facturación automática, pedir factura, «Cómo está todo» | FUX-07, FUX-12, FUX-14 |
| «No es una venta»: confirmación de algo que se deshace | FUX-16 |

El conteo de pasos de las 8 tareas más frecuentes dio que la caja no tiene pasos de más en lo que se hace cien veces por día. La evaluación completa de experiencia de uso está en `docs/auditoria/INFORME_UX.md`.

## 8. Lo que no se revisó o no se pudo comprobar

**No se probó:**
- ARCA real, Mercado Pago real, Drive, Gemini, la impresora y la ventana Tauri.
- Tiempos (escaneo a ticket, 4.000 productos, ticket de 50 ítems) y memoria.
- Las suites completas, el build, eslint y `svelte-check` (los corre el auditor principal).
- Textos que se cortan a 1366×768: hay 201 `truncate` sin `title`. Visto de paso: la fecha de la cuenta del cliente se corta («26/12 16…»).
- Contraste medido y lectores de pantalla.

**Flujos del recorrido que quedaron a medias:** referencia (`B`) y producto rápido; cuotas 3 y 6 y mixto de tres; rubro no habilitado y un peso antes y después del tope; dos transferencias iguales y 429; facturar de nuevo un pago; devolución parcial, envase y seña; pago a proveedor; cliente vencido y saldo a favor; lotes y cobros recibidos en el Z; permisos sueltos del cajero; sin internet real; aumento, stock, mermas, importador, PLU y fotos; combos, ofertas por kilo y de grupo, carteles; modelos propios de etiqueta; boleta, listas, reposición y agenda; destrabar y reenviar; guardar cambios en Configuración y conectar Drive; el Asistente (sin clave).

**Código leído solo por encima:** `ModalCobro.svelte` y `ModalCobroCC.svelte` por dentro; `FormCompra`, `RevisionBoleta`, `RevisionLista`; moldes de cartel; `Genericos`, `Emparejar`; las 154 specs una por una; 16 de las 49 acciones de teclado; los 63 a 72 `<button>` y las 37 tablas a mano.

**Sospechas sin comprobar:**
- Las 7 ventanas con `VentanaConPin` frente al lector (F-011).
- Point y transferencia en F-005; con el tope de RN-09 en 0, un receptor opcional se perdería en el reintento.
- `ModalCancelarTicket.svelte:80`: una lectura que empiece con 1, 2 o 3 elige un motivo. No cancela sola.
- `ModalAsignarCliente.svelte:204-211`: `Esc` mientras espera podría asignar igual.
- `EsperaTransferencia` escucha Enter en toda la ventana: ver que no confirme con otra ventana encima.
- Un aviso de cobro QR que llegue antes que la respuesta del alta se descarta; «Verificar» lo recupera.
- `invalido()` con estado 0 en cuatro clientes de la API podría mostrarse como corte de red.
- Etiquetas con modelo, más de 20: el aviso final usa la cantidad pedida, no la impresa.
- El asistente descarta una boleta a medio revisar sin preguntar (`stores/boleta.svelte.ts:182`).
- `components/ModalDevolucion.svelte:395` y `:463` muestran la cantidad de un pesable como «0.25», con punto.
- El descuento en % queda como importe fijo si después cambia el ticket.
- `Alt+S` con el control de stock apagado no mostró nada.
- Después de reiniciar el backend, las facturas quedaron «En trámite» sin ningún intento. Lo más probable es que sea el ARCA falso.

**Descartados por la verificación o por decisión ya tomada (no son errores):**
- PIN dos veces al guardar una sección de Configuración: no pasa en uso normal (solo con el sistema lento).
- Los tres PIN armados a mano sí frenan al lector.
- `fiscal/servicio/contingencia.go:247` (`!MasDe24h`): es a propósito (ADR 0045).
- `POST /api/catalogo/aumento` sin PIN: conforme a RN-21.

**Contradicciones sin resolver:**
- «Un Cajero no puede» corregir y reenviar (encargo de auditoría) contra el backend, que lo permite con PIN del Dueño (`backend/internal/shared/permisos/rutas.go:381-382`). Va como decisión 3.
- Los conteos no coinciden entre agentes (formas de pedir el PIN: 3, 4 o 5; archivos con `base/Tabla`: 16 o 25; `<button>` a mano: 63 o 72; `$effect` en `CajaPC`: 27 o 30). No cambia ninguna conclusión.

## 9. Anexos

### A. Diferencias con el lienzo (solo lista, sin gravedad)

De `gestion-lienzo.md`. De 25 diferencias viejas revisadas, 23 ya estaban corregidas. No se compararon píxeles.

- **Frases de ayuda en gris que no están en la pantalla** (unas 45): caja («El número gris es el código…»), tickets en espera, pesable, contar la caja, Cierre X, todas las secciones de Configuración, Cobros recibidos, Mermas, Movimientos de caja, stock y baja, foto, genéricos, pedidos y reposición. Varias parecen aclaraciones del diseñador: decidir frase por frase. Con ADR 0133, «Guardar cualquier cambio pide el PIN» habría que adaptarla.
- **Cambiar de usuario** no dice cuántos intentos de PIN quedan (falta el dato en `POST /api/operador`).
- **Listas de precios:** siempre «Pack de N», nunca «Caja de N» (falta el campo en el backend).
- **Carteles:** la pantalla dice «reintentá cuando vuelva» y la lámina «sale cuando vuelva».
- **Espera de transferencia vencida:** el mensaje no es el de la lámina (va también como F-022).
- **Hoy:** dos botones «Ver» donde la lámina tiene uno (F-037); sobran «Productos por vencer» y «No facturé nada afuera» (posteriores al lienzo).
- **Facturas:** el pie dice «piden un motivo» y la lámina «piden el PIN del Dueño y un motivo».
- **Productos:** «Nota de vencimiento» pasó a fecha (propuesta 0149); «Control de stock» es una ventana con tres opciones; sobra «Buscar fotos que faltan» (ADR 0135).
- **Aumento:** «Redondear al más cercano» en vez de «hacia arriba» (regla nueva: gana la regla).
- **Compras:** paso intermedio «Pasar a la compra»; la vista del PDF es un dibujo; «Sugerencias de la IA» lleva al Asistente; faltan piezas en fiambres.
- **Cobros:** sobra la pestaña «Lotes de tarjeta», que **no tiene lámina**.
- **Cobro:** sigue la propuesta «cobro en una sola pantalla»; varias láminas K- quedaron viejas.
- **Sin dato en el backend:** «El Point no responde» como falla aparte; cuántos precios cambiaron mientras se miraba el aumento.
- **Documentación:** `docs/tareas/BACKEND-PENDIENTE.md` está desactualizado (líneas 362-377 y 848).
- **Sin comparar:** `Emparejar`, `VisorCliente`, primer uso, y 211 de las 236 diferencias declaradas el 24/12.

### B. Para cuando llegue Android

Sin gravedad ni prioridad.

- **Sirve tal cual:** todos los clientes de la API y `lib/api.ts`; `lib/dinero.ts`, las `*Vista.ts` y fechas; `lib/ws.ts` (ya contempla `wss`); los stores de datos; `components/base/`.
- **Atado a la PC:** `views/CajaPC.svelte` entera; `teclado/` y `main.ts:9` (el bloqueo de teclas se instala siempre, también en un teléfono); los stores de la caja, que se crean dentro de `CajaPC` e importan tipos de componentes de la PC; `lib/densidad.ts`; el menú lateral fijo; el visor y las pantallas de prueba.
- **Preferencias por equipo** (cobros vistos, avisos cerrados) empiezan de cero en otro dispositivo.
- **Idempotencia:** F-002, F-043, F-044 y F-045 necesitan una respuesta perdida. En la PC es raro; por red va a ser más fácil.
- **Orden sugerido antes de AND-1:** F-104, F-105, F-108 y recién después F-125 por bloques.
- **Seguridad:** casi todo lo que protege hoy depende de «solo 127.0.0.1». La tabla de qué cambia está en `seguridad-transversal.md`, sección 11.

### C. Los 22 flujos recorridos

B = bien. «—» = no se probó por ese medio. Lo que quedó sin probar de cada uno está en la sección 8.

| # | Flujo | Teclado | Mouse | Lector |
|---|---|---|---|---|
| 1 | Turno y ticket | B | B | B |
| 2 | Modos de teclado | B | B | B |
| 3 | En espera y seña | B | B | B |
| 4 | Cobro | F-004, F-020 | B | B |
| 5 | Validaciones | B | B | — |
| 6 | Estados del falso | B, F-021 | B | B |
| 7 | Facturas | B | B | — |
| 8 | Devoluciones | B | B | — |
| 9 | Movimientos | B | B | — |
| 10 | Cliente y cobro de cuenta | B | B | — |
| 11 | Cierre X y Z | B | B | — |
| 12 | Dueño y Cajero | B | B | B |
| 13 | Sin conexión | F-021 | F-021 | — |
| 14 | Productos | — | B | B |
| 15 | Ofertas | — | B | B |
| 16 | Etiquetas | B | B | — |
| 17 | Compras | — | abre | — |
| 18 | Clientes | — | B | — |
| 19 | Cobros y facturación | — | F-024 | — |
| 20 | Hoy e Informes | B | F-013 | — |
| 21 | Configuración | — | F-026 | — |
| 22 | Asistente y visor | — | visor B | B |

### D. Para el backend (visto desde la pantalla)

- `factura_pedida` en los candidatos de transferencia (F-014); `saldo_centavos` y `refacturable_centavos` (F-041); un dato propio para el Point vencido (F-046).
- Aviso de «24 h» para rechazadas recientes (F-013).
- Sin clave de solicitud: alta de producto, merma, alta de oferta, aumento masivo, borrador de oferta del asistente e impresión de carteles.
- `GET /api/backups/drive` devuelve el código de autorización sin mirar el rol; cancelar y reintentar no piden PIN (F-036).
- Baja de una cuenta de cobro con un cobro sin resolver: dio 200 (Bajo).
- `resumen-ventas` y `ventas-resumen` conviven; una sobra. `GET /api/compras` sin paginado.
- «Se factura sola» en el cobro con un CUIT sin certificado ni punto de venta.

### E. Índice de entregables

| Archivo | Tema | Prefijo |
|---|---|---|
| `docs/auditoria/frontend/verificacion.md` | Comprobación en la aplicación (manda) | — |
| `docs/auditoria/frontend/recorrido-flujos.md` | Los 22 flujos en pantalla | FLU |
| `docs/auditoria/frontend/caja-teclado-estado.md` | Caja: estado, WebSocket, teclado y lector | FCAJA |
| `docs/auditoria/frontend/cobro-mp-arca.md` | Cobro, Mercado Pago, ARCA y dinero | FCOB, FARCA |
| `docs/auditoria/frontend/logica-gestion.md` | Lógica de las pantallas de gestión | FGES |
| `docs/auditoria/frontend/logica-gestion-huecos.md` | Lo que había quedado sin revisar | FGES2 |
| `docs/auditoria/frontend/seguridad-rendimiento-pruebas.md` | Seguridad, rendimiento, pruebas y mapa | FSEG, FREN, FPRU |
| `docs/auditoria/frontend/arquitectura-buenas-practicas.md` | Arquitectura y buenas prácticas | FARQ |
| `docs/auditoria/frontend/redundancia-componentes.md` | Código repetido (con el anexo de 164 exportados sin uso) | FRED |
| `docs/auditoria/frontend/consistencia-interfaz.md` | Consistencia entre pantallas | FCON |
| `docs/auditoria/frontend/redundancia-interfaz.md` | Lo que se ve repetido | FUX |
| `docs/auditoria/frontend/gestion-lienzo.md` | Interfaz gráfica y lienzo | FDIS |
| `docs/auditoria/consistencia-api.md` | Contrato entre pantalla y backend | API |
| `docs/auditoria/seguridad-transversal.md` | Seguridad de punta a punta | SEC |
| `docs/auditoria/frontend/capturas/` | 7 capturas del recorrido | — |
| `docs/auditoria/frontend/capturas/verificacion/` | 37 capturas de la verificación | — |
| `docs/auditoria/INFORME_UX.md` | Experiencia de uso (otro informe) | — |

---

## Seguimiento de la corrección (auditoría del 2026-12-26)

El registro completo está en `AVANCE.md`. «Sin commit» quiere decir que el cambio está en el árbol y espera que el Dueño pida el commit.

| ID | Estado | Fecha | Commit | Qué se hizo |
| :-- | :-- | :-- | :-- | :-- |
| F-016 | Corregido | 2026-12-26 | sin commit | Vitest y la e2e al día con los ADR 0132, 0133 y 0135 y las propuestas 0141 a 0149: `emparejar()` de `frontend/e2e/ayudas.ts` deja al Dueño sin verificar y 28 specs actualizadas. Tercera corrida completa: 1.022 pasan, 4 fallan (3 errores reales de la pantalla, E-1 a E-3, y una spec ya corregida), 7 no corren. |
| F-017 | Corregido | 2026-12-26 | sin commit | Prueba de Vitest de `armarTramo` sin control de lotes y spec nueva `frontend/e2e/tarjeta-sin-lotes.spec.ts`. |
| F-014 | Corregido | 2026-12-26 | sin commit | Igual que B-023: el dato ahora llega y «Elegir el cobro» dice «Factura pedida». |
| E-3, N-20, N-25 | Corregido | 2026-12-26 | sin commit | El PIN del Dueño no se pide de más (ADR 0133): `stores/operador.svelte.ts`, `lib/api.ts`, `FacturarCobro.svelte`, `ConexionMP.svelte`. Pruebas: `operador.svelte.test.ts`, `api.test.ts`, `e2e/cuentas-mp.spec.ts`, `e2e/cobros-caja-facturar.spec.ts`. Revisor de seguridad. |
| E-1, E-2 | Corregido | 2026-12-26 | sin commit | Stock que se cortaba y ficha del Cajero que se desplazaba a 1366×768 (`CamposPanelProducto.svelte`, `CodigosProducto.svelte`). Pruebas: `e2e/stock.spec.ts`, `e2e/productos-grupos.spec.ts`. |
| F-013 | Corregido | 2026-12-26 | sin commit | Igual que B-004: el texto del aviso ya no dice «hace más de 24 h» y cuenta lo trabado. |
| F-008 | Corregido | 2026-12-26 | sin commit | La ficha del CUIT dice «Conectado con ARCA» solo si ARCA contestó alguna vez (`cartelConexionArca` en `lib/fiscalVista.ts`, con prueba). |
| F-007 | Frenado | 2026-12-26 | — | Toca una lámina aprobada (I-Facturas, «Todo en orden y ventas sin factura»). Propuesta 0151 escrita; espera al Dueño. |
| F-002 | Corregido | 2026-12-26 | sin commit | `lib/ncPendiente.ts` guarda en la PC, sin el PIN, la clave, el monto y el motivo de la nota de crédito antes de enviarla; al reabrir avisa y repite la misma clave. Pruebas: `lib/ncPendiente.test.ts` y `e2e/nota-credito-repetida.spec.ts`. Revisor de pagos: repetir el pedido pendiente no se frena por «lo que queda», y un PIN mal puesto con otros datos no borra el pedido anterior. |
| F-001 | Corregido | 2026-12-27 | sin commit | Igual que B-001: lo que la pantalla promete («Cliente: CUIT …») ahora pasa. La pantalla no cambió. |
| F-010 | Corregido | 2026-12-27 | sin commit | Operando un Cajero no se ofrece «Corregir y reenviar» y se lee «Corregirla y reenviarla lo hace el Dueño.» (decisión D3; enmienda del ADR 0045). El backend lo veda: `shared/permisos/rutas.go` y `fiscal/servicio/contingencia.go`. Pruebas: `lib/pendientes.test.ts`, `fiscal/servicio/reenviar_solo_dueno_test.go`, `shared/permisos/corregir_reenviar_test.go` y un caso con Cajero en `e2e/facturacion-pendiente.spec.ts`. |
| F-004, F-020 | Corregido | 2026-12-27 | sin commit | La tarjeta de la última venta nombra cada medio con su monto, y un fiado dice «fiada» y a quién (`lib/ultimaVenta.ts`, `CajaTicket.svelte`). Pruebas: `lib/ultimaVenta.test.ts`, `e2e/caja-cobro.spec.ts`. |
| F-003 | Corregido | 2026-12-27 | sin commit | Decisión D9 (a): dentro del cobro en efectivo la tecla `C` marca «Hacer factura por esta venta» (`teclado/caja.ts`, `ModalCobro.svelte`). Pruebas: `teclado/facturaC.test.ts`, `e2e/facturacion.spec.ts`. |
| F-005 | Corregido | 2026-12-27 | sin commit | «Cobrar de nuevo» repite el receptor y los rubros confirmados del primer pedido, en QR, Point y transferencia (`pedidoDeNuevo` en `lib/cobroCajaPuro.ts`). Tras recargar la página no los repite (N-36). |
| F-006 | Corregido | 2026-12-27 | sin commit | Plazo de pantalla de 20 s, sin cortar el pedido: «Salir y revisar en Ventas» libera la caja, abre Ventas y deja el aviso; nada se cobra de nuevo solo. Un cobro que falla por la conexión deja el mismo aviso. Pruebas: `stores/cobroSinRespuesta.test.ts`, `stores/ticket.svelte.test.ts`, `e2e/cobro-sin-respuesta.spec.ts`. |
| F-011 | Corregido | 2026-12-27 | sin commit | El lector quedó instalado en Hoy, Emparejar y Primer uso (N-03): una lectura se ignora con aviso y no se manda como PIN. Prueba: `e2e/lector-pin.spec.ts`. |
| F-021 | Corregido | 2026-12-27 | sin commit | «Sin conexión con el sistema.» se va al volver la conexión, también dentro del cobro (`sinAvisoDeConexion` en `lib/api.ts`). Pruebas: `lib/api.test.ts`, `stores/ticket.svelte.test.ts`, `e2e/cobro-qr.spec.ts`. |
| N-04, N-11, N-21, N-29 | Corregido | 2026-12-27 | sin commit | Aparecidos en la revisión: lote y cupón apagados por defecto en pantalla; `Enter` y `Esc` seguidos en «Asignar cliente»; volver al cobro con una parte cobrada; `Alt+T` antes de saber el turno. Cada uno con su prueba (ver `AVANCE.md`). |
| N-05, N-30 | Frenado | 2026-12-27 | — | Tocan láminas aprobadas (K-Fiado y K-Receptor). Propuestas 0156 y 0157 escritas; esperan al Dueño. |
| F-018 | Corregido | 2026-12-27 | sin commit | Igual que B-024. En «¿cuál es su cobro?» el Dueño sin verificar escribe su PIN en la misma tarjeta (una por vez; se borra después de usarlo); con un Cajero las opciones quedan apagadas, no hay «Confirmar» y dice «Elegir cuál es lo hace el Dueño.». Pruebas: `lib/transferenciasAElegir.test.ts` y 4 casos en `frontend/e2e/elegir-transferencia.spec.ts`. La tarjeta suma dos estados que el lienzo no dibuja. |
| F-009 | Corregido | 2026-12-27 | sin commit | Con U-059: Configuración pregunta antes de perder lo cargado. Prueba: `components/configuracion/guardado.test.ts`. |
| N-09 | Frenado | 2026-12-27 | — | Hay que elegir el color: propuesta 0160, punto 2. |
| F-019 | Corregido | 2026-12-27 | sin commit | El «Deshacer» de un ticket en espera descartado vence a los 10 min o al cambiar de turno (`stores/descarteEspera.svelte.ts`). |
| F-022 | Corregido | 2026-12-27 | sin commit | Aviso «Dejamos de buscar. Elegí la transferencia o cargala a mano.»; la lámina no dibuja la frase vieja. |
| F-023 | Frenado | 2026-12-27 | — | Descartado: la pestaña «Movimientos» de Informes no se renombra. |
| F-025 | Corregido | 2026-12-27 | sin commit | En los importes en $ el punto son miles; el error pasa a «El importe tiene que ser mayor a cero.». |
| F-026 | Corregido | 2026-12-27 | sin commit | La etiqueta de entorno de ARCA se ve también sin certificado, con el certificado vencido o por vencer, o sin punto de venta. |
| F-027 | Corregido | 2026-12-27 | sin commit | Razón social en cada factura cuando la venta tiene más de un CUIT (el dato ya venía). |
| F-028 | Frenado | 2026-12-27 | — | Decisión de formatos: un solo signo para la plata negativa. Espera al Dueño. |
| F-029 | Corregido | 2026-12-27 | sin commit | Si falla el cambio de plazo se avisa; «ver más» no mezcla plazos (`lib/preciosCarga.svelte.ts`). |
| F-030 | Corregido | 2026-12-27 | sin commit | Tipo y tamaño se validan antes de leer en foto, modelos de etiqueta y cartel, e importador (`lib/subidaVista.ts`). |
| F-031 | Corregido | 2026-12-27 | sin commit | `textoGanancia` en la ficha del grupo y en «Grupo nuevo». |
| F-032 | Corregido | 2026-12-27 | sin commit | `seguirNombre`: el historial de precios no toma una respuesta vieja. |
| F-033 | Corregido | 2026-12-27 | sin commit | Solo sin conexión: «No llegó la respuesta: el aumento pudo haber entrado. Mirá los precios antes de repetirlo.». |
| F-034 | Corregido | 2026-12-27 | sin commit | Ficha de oferta: la respuesta de un guardado que llega después de «Salir sin guardar» no vuelve a esa oferta. |
| F-035 | Corregido | 2026-12-27 | sin commit | Lo que ya salió en un lote de carteles queda destildado. |
| F-036 | Corregido en parte | 2026-12-27 | sin commit | Conectar Drive con el PIN del Dueño: el código no se pierde en el primer sondeo; cancelar con un Cajero pide el PIN (`conexionTrasSondeo`, `cancelarEspera`). Queda: el Dueño sin verificar ve el código y cancela sin PIN (el filtro mira solo el rol Cajero). |
| F-038 | Corregido | 2026-12-27 | sin commit | Se fue «Tamaño de las cosas»; Gestión queda en 15 px. Una PC con «normal» o «grande» guardado la ve un poco más chica (16 → 15 px). |
| F-039 | Frenado | 2026-12-27 | — | Toca una lámina (Diagnóstico con dos enlaces). Espera al Dueño. |
| F-040 | Frenado | 2026-12-27 | — | Decisión: rutas sin pantalla (restaurar renglón, baja y reactivación de categoría). Espera. |
| F-041 | Corregido en parte | 2026-12-27 | sin commit | «Nota de crédito» no se ofrece con saldo 0; «Facturar de nuevo» no se ofrece con 0, salvo nota en trámite o rechazada. Queda: la factura de un cobro recibido unido a la venta llega sin `pagoId` y no se cubre. |
| F-042 | Corregido en parte | 2026-12-27 | sin commit | Aclaración «Los packs suman $2.999,88 y no $3.000…» en Compras. Queda el rótulo dibujado «de la boleta», sin tocar. |
| F-043 | Corregido en parte | 2026-12-27 | sin commit | En pantalla: tras un alta sin respuesta, el segundo intento busca lo ya creado; se pierde si se sale del formulario. Falta el backend (`clave_solicitud`), en `BACKEND-PENDIENTE.md`. |
| F-044 | Corregido en parte | 2026-12-27 | sin commit | Igual que F-043 para la baja de merma. Falta el backend, en `BACKEND-PENDIENTE.md`. |
| F-045 | Corregido en parte | 2026-12-27 | sin commit | Alta de oferta: `altaYaGuardada` compara título, tipo, productos y fechas. Falta el backend, en `BACKEND-PENDIENTE.md`. |
| F-046 | Corregido | 2026-12-27 | sin commit | La pantalla usa `vencido: true` y no compara el texto de Mercado Pago. |
| F-047 | Corregido | 2026-12-27 | sin commit | Un 429 con `Retry-After` ya no bloquea el teclado del PIN: solo lo hace `pin_bloqueado` (`lib/api.ts`). |
| F-048 | Corregido | 2026-12-27 | sin commit | «Ya estaba anulado: no se anuló dos veces.» y «La corrección ya estaba registrada.». |
| F-049 | Corregido en parte | 2026-12-27 | sin commit | Productos espera 250 ms antes de buscar (`lib/conDemora.ts`). Falta Clientes. |
| F-050 | Corregido | 2026-12-27 | sin commit | Primer uso y las dos pantallas de prueba se cargan aparte. |
| F-051 | Corregido | 2026-12-27 | sin commit | Caso «sigue incierto» al reintentar, comprobado con una mutación. |
| F-052 | Corregido | 2026-12-27 | sin commit | Spec nueva `e2e/equipos-prueba-diagnostico.spec.ts` (3 de 3). |
| F-053 | Corregido en parte | 2026-12-27 | sin commit | Limpieza sin `expect` pasa a `afterAll`; `conciliacion` y `conciliacion-caja` calculan el mes dentro de la prueba. Queda la espera de 65 s: sacarla pide que el Mercado Pago falso deje fijar la fecha. |
| N-23 | Corregido | 2026-12-27 | sin commit | Solo el `aria-label` del botón de devolución decía «· PIN» con el Dueño verificado. |
| N-24 | Corregido | 2026-12-27 | sin commit | Vector `despachoCaja.json` al día, sin el pisado a mano en la spec. |
| N-32 | Corregido en parte | 2026-12-27 | sin commit | Si no se leyó la configuración, se pide de nuevo al abrir el cobro. Probada la pieza, no el cableado. |
| N-33 | Corregido | 2026-12-27 | sin commit | «Venta 8 cobrada en parte». |
| N-34 | Corregido | 2026-12-27 | sin commit | El aviso de cobro sin respuesta no se borra al abrir otro cobro, y se va cuando un cobro con QR, Point o transferencia sale bien. |
| N-35 | No es error | 2026-12-27 | — | No era cierto: U-003 ya lo cierra. El estado 0 de `cajaApi` tampoco. |
| N-36 | Corregido | 2026-12-27 | sin commit | Venta, cuenta y rubros confirmados en `sessionStorage`, sin el documento del cliente. |
| F-024 | Corregido | 2026-12-27 | `2df9d70e` | En la Tanda 8.3 (U-150): «Consumidor final, sin documento» en vez de «DNI 0». |
| F-037 | Corregido | 2026-12-27 | `2df9d70e` | En la Tanda 8.1 (U-080): el botón del efectivo dice «Ver cuánto hay» y «Ver el turno» abre «Cómo va el turno». |
