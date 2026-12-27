# Propuesta 0152 — Android: entrar desde el celular, imprimir y secciones de la app

- Estado: aprobada por el Dueño (2026-12-27); aplicada al maestro (v3.39) y al plan
- Detectada en: diseño de la fase Android (`docs/diseno/CONTEXTO-ANDROID.md` §9; aprobado por el Dueño el 2026-12-27)
- Sección del documento maestro: 1.4 (fase Android), RF-15, RF-16, RF-23, RF-24, RF-79, HU-09, sección 9 (criterios de cierre), casos de prueba
- Láminas: `docs/diseno/android/04-pantallas.html` y `04b-pantallas.html`
- Los números nuevos (CP) quedaron como están escritos acá al aplicarla (v3.39).

## Motivo

El documento describe la fase Android en tres renglones. El diseño aprobado la bajó a pantallas y encontró cuatro cosas que el texto no dice y que cambian lo que hay que programar:

1. **Vincular un celular hoy desconectaría la caja**: el sistema tiene un solo dispositivo («Caja PC»). Hace falta poder tener varios, cada uno con su nombre, y darlos de baja.
2. El Dueño aclaró que **vender desde el celular va a ser raro** y que lo que más quiere es **imprimir desde el celular**: etiquetas (también recorriendo una góndola) y carteles de oferta. RF-16 hoy no nombra el celular.
3. La app la usan **el Dueño y los cajeros**; el cajero no ve costos, ganancias ni ventas en plata.
4. La copia de datos del celular (RF-24) tiene que decir siempre de cuándo es, porque de ella dependen la calculadora del mayorista y la venta sin sistema (propuesta 0154).

## Texto actual

> * **AND-1 PWA en red local:** acceso seguro por Tailscale (HTTPS), consulta y edición de productos, impresión remota de etiquetas, cobro desde el celular.

> | **RF-23** | PWA en red local: productos, cobro, etiquetas, consultas. | Must | AND-1 | OBJ-06 |

> | **RF-24** | Modo Mayorista offline en la PWA. | Must | AND-2 | OBJ-07 |

> | **RF-79** | Tablero del Dueño en el celular: ventas del día por medio, diferencia de caja, % de tope por CUIT y avisos de salud. | Should | AND-3 | OBJ-06 |

(RF-15 y RF-16 no cambian de sentido; se les agrega una oración.)

## Texto propuesto

> * **AND-1 PWA en red local:** acceso seguro por Tailscale (HTTPS), **varios celulares vinculados sin desconectar la caja**, consulta y edición de productos, **impresión remota de etiquetas y carteles de oferta**, cobro desde el celular.

> | **RF-23** | PWA en red local. **Vincular:** el Dueño pide en la PC, con su PIN, un código de un solo uso (número y QR, vence a los 10 minutos); el celular lo escanea o lo escribe y queda como un dispositivo más, con nombre propio. Vincular un celular nunca desconecta la caja ni otro celular. El Dueño ve los dispositivos vinculados y da de baja uno con PIN (auditado, `DISPOSITIVO_REVOCADO`). **Quién la usa:** el Dueño y los cajeros, cada uno con su PIN (RF-26); el cajero no ve costos, ganancias ni ventas en plata. **Secciones:** Inicio, Productos, Compras, Imprimir y Más. **Cámara:** un solo escáner con modos (Consultar, Etiqueta, Mayorista, Foto, Control) que no se cierra entre lecturas. **Productos:** consulta, alta rápida (nombre, precio y rubro) y cambio de precio; el cambio de precio pide conexión con el local y avisa si el precio cambió mientras tanto. **Vender y cobrar** queda en Más: un medio por venta (efectivo, transferencia, QR o fiado); no abre el cajón ni imprime el ticket solo. Consultas, clientes y fiado, cobros recibidos y avisos, igual que en la PC. | Must | AND-1 | OBJ-06 |

> RF-15, se agrega: «En el celular, "Imprimir etiqueta" es de un toque desde la ficha y desde el escáner; el modo Etiqueta del escáner suma una etiqueta por lectura y las manda todas juntas. La sección Imprimir muestra la cola y, si la impresora falla, lo dice y deja reintentar.»

> RF-16, se agrega: «En el celular (AND-1), la sección Imprimir permite elegir ofertas vigentes, ver cómo sale el cartel con los modelos ya cargados e imprimirlo en la Epson del local. Los modelos se cargan y se editan solo en la PC.»

> | **RF-24** | Modo Mayorista offline en la PWA. **El celular guarda una copia de productos, códigos, precios, ofertas vigentes, rubros y proveedores; los costos, solo si quien la usa puede verlos.** Se actualiza sola, por diferencias, cada vez que el celular tiene conexión con el local. Toda pantalla muestra de cuándo es la copia y si hay conexión; con más de 24 horas, avisa. Sin conexión se puede consultar, calcular y anotar; lo anotado sube solo al volver (propuesta 0155). | Must | AND-2 | OBJ-07 |

> | **RF-79** | Tablero del Dueño en el celular: ventas del día por medio **comparadas con el día anterior a la misma hora**, diferencia de caja, % de tope por CUIT, avisos de salud, **cobros para revisar, etiquetas pendientes y deudores**. **El Inicio del cajero muestra solo la nota del turno anterior y lo que tiene para hacer (etiquetas, vencimientos, anotar un faltante).** | Should | AND-3 | OBJ-06 |

Escenarios nuevos en HU-09:

```gherkin
@AND-1
Escenario: Vincular un celular sin desconectar la caja
  Dado que la caja de la PC está abierta con un ticket
  Cuando el Dueño pide un código en la PC y lo escanea con un celular nuevo
  Entonces el celular entra a la app con su nombre
  Y la caja de la PC sigue abierta con su ticket

@AND-1
Escenario: Etiquetas recorriendo la góndola
  Dado el escáner en modo Etiqueta
  Cuando leo 7 productos y toco "Imprimir 7 etiquetas"
  Entonces la Epson del local imprime las 7

@AND-1
Escenario: Cartel de oferta desde el celular
  Dada la oferta "2 Yogures Tregar 900ml a $3.500" vigente
  Cuando la elijo en Imprimir y toco "Imprimir 1 cartel"
  Entonces la Epson del local imprime el cartel con el modelo elegido
```

Casos de prueba nuevos:

> | **CP-103** | Vincular un celular (RF-23) | Caja de la PC con sesión abierta | El celular queda vinculado y la sesión de la PC sigue. Un código usado o vencido se rechaza. | Positivo/Negativo |
> | **CP-104** | Dispositivo dado de baja (RF-23) | Celular vinculado y revocado con PIN | Su próximo pedido recibe 401 y queda auditado. | Negativo |
> | **CP-105** | El cajero no ve costos en el celular (RF-23, RF-24) | Cajero en un celular vinculado | Ni la ficha, ni la copia de datos, ni el Inicio traen costos, ganancias o ventas en plata. | Negativo |

## Impacto

- Requisitos / CP: RF-15, RF-16, RF-23, RF-24, RF-79, HU-09; CP-103 a CP-105 nuevos. RN-21 suma `DISPOSITIVO_VINCULADO` y `DISPOSITIVO_REVOCADO`.
- Tareas del plan: T-AND1-01 suma «varios dispositivos, código de un solo uso y baja» (acepta CP-103 y CP-104); T-AND1-02 suma carteles, modo Etiqueta y las cinco secciones (acepta CP-105 y los escenarios nuevos); T-AND2-01 suma ofertas y la edad de la copia; T-AND3-03 suma el Inicio del cajero.
- Código ya hecho: `Emparejar` usa siempre «Caja PC» y hay que cambiarlo (migración: nombre y tipo por dispositivo); el servidor escucha solo en `127.0.0.1` y valida `Host`/`Origin` (cambia la regla de red de `CLAUDE.md`, con ADR); el WebSocket manda todo a todos (hay que filtrar por dispositivo, sobre todo lo que lleva costos). Etiquetas, carteles, productos, asistente y lectura de boleta ya tienen API: es trabajo de pantalla.
- Decisiones técnicas que quedan para ADR al programar: un pedido único para el tablero, y una ruta para cambiar solo el precio con control de «precio visto».

## Alternativas

- Dejar un solo dispositivo y que el celular «tome» la sesión de la caja: descartada, deja al local sin caja.
- Vincular con el PIN del Dueño escrito en el celular: descartada; el PIN se pide en la PC, que es donde está el Dueño.
- Dejar Vender en la barra de abajo: el Dueño lo cambió por Imprimir (2026-12-27).
