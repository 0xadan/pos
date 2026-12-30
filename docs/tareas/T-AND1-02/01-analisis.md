# Análisis — T-AND1-02 Productos, cobro, etiquetas y carteles desde el celular

## Tarea (del plan)
> RF-15, RF-16, RF-23: cinco secciones, escáner (Consultar, Etiqueta), alta rápida, precio con «precio visto», cola de Imprimir, carteles (0152). *Acepta:* CP-14, CP-105, HU-09. Marcas: ninguna.

## En alcance
| ID | Parte de esta tarea |
| :--- | :--- |
| RF-15 | Celular: un toque desde ficha y escáner, modo Etiqueta, cola con falla y reintento, precio por kg/100 g |
| RF-16 | Solo «parte AND-1»: ofertas vigentes, vista previa e impresión en Epson; sin editar modelos |
| RF-23 | Secciones, escáner Consultar y Etiqueta, productos, Vender (un medio), consultas, clientes y fiado, cobros recibidos, avisos |
| RF-26 / RN-21 / RN-24 | Operador, permisos, auditoría con dispositivo, PIN, sin costos al Cajero |
| RF-77, RN-13, RN-15, RN-20 | Manual con PIN si es Cajero; impresión según configuración; lecturas; orden de códigos |

- Escenarios `@AND-1` de HU-09: etiqueta desde el celular (<3 s), 7 etiquetas en góndola, cartel de oferta. «Vincular» ya está (T-AND1-01).
- CP-14: imprime en < 3 s (adaptador falso; la medida real es [Persona]). CP-105: ficha e Inicio del Cajero sin costos, ganancias ni ventas en plata (la copia es de T-AND2-01).
- Reglas: centavos; idempotencia; `cambiarPreciosTx`; un precio no se encola; outbox; SQLite; lámina antes que código; mouse/dedo.

## 1. Funciones por sección (lista propuesta; láminas en `docs/diseno/android/`)
| Sección | Dueño | Cajero | Lámina |
| :--- | :--- | :--- | :--- |
| Inicio | Nota del turno, etiquetas pendientes, Escanear, anotar (P2) | Igual | Cajero: «Inicio del cajero»; la del Dueño es del tablero (T-AND3-03) |
| Productos | Buscar; ficha con costo; cambiar precio; etiqueta; Se acabó; alta rápida | Buscar; ficha sin costo; etiqueta; Se acabó; alta rápida (P3) | Ficha, Cambiar precio, Alta rápida. **Sin lámina: buscador/lista, ficha del Cajero, ficha pesable** |
| Escáner | Consultar, Etiqueta, escribir código | Igual | Consultar, Etiqueta, código no existe. **Sin lámina: permiso de cámara, escribir código** |
| Compras | Faltantes (P4) | Faltantes | **Sin lámina** |
| Imprimir | Cola de etiquetas; carteles | Cola de etiquetas | Cola, se frenó, sin nada, carteles |
| Más | Vender; Clientes y fiado; Cobros recibidos; Avisos; persona; este celular | Igual, sin Avisos | «Más», Cargando |
| Más › Vender | Ticket, cantidad, pesable, cobro por 4 medios, espera, venta hecha | Igual | **Sin lámina** (solo flujo §7 y «Vender sin sistema») |
| Más › resto | Lista y cuenta de clientes, cobrar deuda, cobros recibidos, avisos | Sin Avisos | **Sin lámina** |

## 2. Rutas
La entrada de celulares solo registra web y sesión (`cmd/server/celulares.go:manejador`): **toda** ruta nueva se registra ahí y se suma a `permisos.Celular` (`shared/permisos/celular.go`).

| Sirven tal cual (falta exponerlas) | Nota |
| :--- | :--- |
| `GET /api/productos[/{id}]`, `/api/caja/consultor*`, `/api/catalogo/ean/{codigo}`, rubros, categorías | Filtro de costos vía `atenderCajero` |
| `POST /api/productos/{id}/faltante`, `GET /api/faltantes`, notas de turno | — |
| `/api/etiquetas*` (cola, imprimir, descartar, `imprimir-modelo`) | La falla vuelve 200 con `fallida_id` |
| `/api/ofertas/carteles`, `/api/carteles*` | Solo Dueño; el PNG lo dibuja el navegador (`frontend/src/lib/cartelesRaster.ts`) |
| `/api/caja/ticket/*`, clientes, `/api/cobros-recibidos*`, `/api/cuentas-cobro`, `/api/salud/avisos` | Elegir ruta por ruta |

| Falta o cambia | Por qué |
| :--- | :--- |
| Precio con `precio_visto` y clave | No existe; `PUT /api/productos/{id}` pide el producto entero y pisa sin avisar (`catalogo/servicio/productos.go:ModificarProducto`); con grupo, solo Dueño y con confirmación |
| Alta rápida sin ticket, apta para Cajero | `POST /api/productos` da 403 al Cajero (`leerCompleto` exige `costo_centavos`; `traeCostos` lo rechaza); `producto-rapido` agrega al ticket y pide categoría |
| Cajón y ticket según el dispositivo | Ver abajo |
| Avisos en vivo o consulta periódica | `tiemporeal/avisos.go`: `avisosCelular` vacío y filtra por rol, no por dispositivo |

Al vender hoy desde un celular:
- Turno: único y global (`contabilidad/servicio/turno.go:ExigirTurnoAbierto`); sin turno no vende; el efectivo entra al arqueo de la caja.
- Ticket: uno por `dispositivo_id` (`pos/adaptadores/sqlite/repositorio.go`); no pisa el de la PC.
- Cajón: **se abre** con efectivo (`pos/servicio/cobro.go`, `AbrirCajon: res.IncluyeEfectivo`), contra RF-23.
- Ticket impreso: según `impresion_modo` (`pos/dominio/cobro.go:ResolverImpresion`); con «siempre» imprime aunque el celular mande `imprimir:false`.

## 3. Riesgos encontrados
| # | Riesgo | Dónde |
| :--- | :--- | :--- |
| R1 | Cajón abierto por una venta del celular | `cobro.go`, `repartidor.go:Manejar` |
| R2 | Un ticket con renglones en el celular traba el Cierre Z y la PC no puede cancelarlo; si el celular se da de baja queda huérfano | `contabilidad/adaptadores/sqlite/cierres.go:TicketsEnCurso`; `sesion/celulares.go:darDeBaja` no toca ventas |
| R3 | La app corta a los 8 s aunque el servidor siga; cobrar no tiene `clave_solicitud`: antes de reintentar hay que consultar si la venta quedó confirmada | `celular/lib/apiCelular.ts:ESPERA_MS`; `cobro.go` compara `venta_id` y total |
| R4 | PIN del Dueño mal escrito por un Cajero en el celular (fiado sobre límite, cobro manual) bloquea a ese Cajero en la caja, contra ADR 0143 | `usuarios/servicio.go` (`verificarPIN`, no la cuenta de celular) |
| R5 | «Deshacer» en modo Etiqueta podría descartar una etiqueta que ya estaba en la cola | `catalogo/servicio/etiquetas.go:EncolarEtiqueta` devuelve la PENDIENTE existente |
| R6 | Alta repetida tras un corte: sin clave; solo el código de barras la frena | `POST /api/productos` |
| R7 | Fotos con `<img>` no mandan la llave del Dueño; la CSP no admite `blob:` | `permisos/celular.go`, `web/web.go:nuevoSitio` |
| R8 | CP-105: abrir `caja/panel`, `turno`, `cierres` o informes daría ventas en plata; lista cerrada ruta por ruta y prueba con Cajero. `ClavesCosto` no tiene p. ej. `ultimo_costo_centavos` | `permisos/filtro.go` |
| R9 | Una venta en efectivo del celular muestra «Gracias» y vuelto en el visor de la caja | `pos/servicio/visor.go:avisarVentaVisor` |

## 4. Tandas
1. Base y backend: rutas del celular, permisos, precio con «precio visto», alta rápida, cajón/impresión, R2.
2. Productos, escáner y etiquetas, cola de Imprimir (CP-14, CP-105, dos escenarios).
3. Carteles (tercer escenario).
4. Vender y cobrar (láminas primero; revisores de dinero, pagos y fiscal).
5. Clientes, cobros recibidos, avisos, Faltantes, Inicio (láminas primero).

## Fuera de alcance
- Tablero «Vendido hoy» e Inicio completo: T-AND3-03. Asistente: T-AND1-03. Encargado y vista simple: T-AND1-04 (no atar permisos a «no es Dueño» más de lo que ya está).
- Copia sin conexión: T-AND2-01. Vender sin sistema (reemplaza «Sumar precios»): T-AND2-04. Mayorista y costo visto: T-AND2-02. Compra encargada y «Queda poco»: T-AND2-03.
- Foto: T-AND3-01. Publicar/Compartir: T-AND3-02. Control: T-AND3-04. Conteo: T-AND3-05. Recepción: T-AND3-06.
- Sin tarea asignada, propongo dejar afuera: leer boleta, pedidos, Por vencer, Tema y sonidos, Dispositivos en el celular, ticket en espera, tarjeta, pagos mixtos.

## Dependencias
- Usa T-AND1-01, T-PC6-18/21 (carteles y modelos), cobros PC-2/PC-3. Deja base para T-AND1-04, T-AND2-01 y T-AND2-04.
- Cámara: el plan pone «Librería WASM» en T-AND2-02, pero HU-09 la necesita ya (ver supuesto 1 y `01b-investigacion.md`).

## Supuestos
1. (Corregido por `01b-investigacion.md`) Cámara con `zxing-wasm`, sujeto a la aprobación del Dueño; `BarcodeDetector` solo no alcanza.
2. La etiqueta usa el mismo modelo predeterminado que la PC; el pesable que no sirve sale con la clásica y avisa.
3. La venta del celular nunca abre el cajón; no imprime sola ni con «siempre»; queda el botón «Imprimir ticket».
4. Sin conexión no se cambia precio, no se vende ni se imprime (no se encola hasta T-AND2-05).
5. «Deshacer» de precio es otro cambio de precio, con historial.
6. Cambio de precio con grupo: solo Dueño, con el aviso de cuántos productos cambia.
7. QR ocupado por la caja: el celular avisa y ofrece otro medio.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| P1 | ¿Se entrega de a partes? | a) las 5 tandas en orden en esta tarea b) Vender y Más pasan a otra tarea | a: cada tanda se prueba sola; b adelanta la copia sin conexión | sí |
| P2 | ¿Qué hay en Inicio por ahora? | a) lo mismo para ambos, sin plata b) además «Vendido hoy» al Dueño | a: la plata es de T-AND3-03 | sí |
| P3 | ¿Qué hace el Cajero con productos? (hoy en la PC no cambia precios) | a) alta rápida sí, precio no b) también precio c) ninguna | a: igual que en la caja | sí |
| P4 | ¿Qué va en Compras? | a) solo Faltantes b) además leer boleta y pedidos | a | sí |
| P5 | Alta rápida: RF-23 dice «rubro», el sistema pide categoría | a) elegir rubro y después categoría b) solo categoría, como la PC c) categoría fija por rubro | a: un toque más si el rubro tiene una sola categoría | sí |
| P6 | ¿Qué son «Consultas» en Más (RF-23)? | a) consultar ventas y reimprimir b) consultar precios (ya está en el escáner) | b: nada nuevo; consultar ventas expone plata al Cajero | sí |
| P7 | Cierre Z con un ticket abierto en un celular | a) la PC lo muestra y lo puede cancelar con motivo b) sigue trabado hasta vaciarlo en el celular | a: cubre celular perdido o apagado; es pantalla nueva en la PC (lámina) | sí (tanda 4) |
