# Auditoría del backend — 2026-12-26

- **Base:** rama `frontend/desde-cero`, commit `ecad1889`, más 146 archivos sin commitear. La rama está 435 commits adelante de `main`.
- **Alcance:** los 10 módulos de `backend/internal/`, `backend/cmd/server`, `backend/migrations/` (128 migraciones), `config/`, `scripts/` y los documentos que mandan (CLAUDE.md, maestro v3.37, ADR).
- **Método:** 14 entregables por tema (`docs/auditoria/backend/`), tres transversales (API, documentos, seguridad) y una verificación que volvió a comprobar los hallazgos más fuertes. Lectura del código, pruebas propias en copias fuera del repo y 15 mutaciones a mano. Este informe **junta** esos entregables; no agrega hallazgos.
- **No se probó nada** contra ARCA real, Mercado Pago real, Google Drive, Gemini ni la impresora.
- **Punto de partida:** `make test` falla hoy (14 pruebas de Go en 9 paquetes y al menos 3 de Vitest). El CI de `main` lleva 5 corridas en rojo. Ver sección 8.
- Rutas relativas a `backend/internal/` salvo que empiecen con `backend/`, `cmd/`, `scripts/`, `docs/`, `config/` o `frontend/`.
- Cada hallazgo lleva su ID nuevo (`B-…`) y, entre paréntesis, los ID de los entregables de origen.

---

## 1. Veredicto

**¿Se puede instalar? Sí para vender, con una lista corta de arreglos antes.** No apareció ningún camino comprobado que pierda o duplique plata en la caja, que exponga un secreto o que emita una factura con el CUIT equivocado. El dinero, la venta, el outbox, la emisión en ARCA y el cobro con Mercado Pago están bien resueltos, y los arreglos de la auditoría del 22/12 se hicieron (1 crítico, 4 altos y 18 medios corregidos).

**Antes de instalar:**
1. Poner `make test` en verde, commitear los 146 archivos e integrar la rama a `main` (B-003). Con la suite en rojo, un error nuevo no se ve.
2. Resolver el receptor que se descarta (B-001): como mínimo, sacar el botón «Identificar cliente» en ventas chicas.
3. Arreglos chicos que protegen plata y datos: Nota de Crédito repetida (B-002), Cierre Z con reloj atrasado (B-008), frase de la copia previa a actualizar (B-009), «Facturar» a mano sin mirar devolución (B-007), elegir transferencia solo el Dueño (B-024).
4. Las pruebas que solo puede hacer el Dueño: Mercado Pago con plata chica (sección 4) y la caja contra homologación de ARCA (sección 5).

**Puede esperar:** todo lo de rendimiento (aparece con meses de historia), las mejoras de estructura de la sección 6 y los bajos.

**¿Se puede facturar en producción? Sí, salvo** lo de la sección 5.

| Gravedad | Cantidad |
| :-- | --: |
| Crítico | 0 |
| Alto | 3 |
| Medio | 21 |
| Bajo | 48 |
| Mejoras de estructura (no son errores) | 16 |

| Módulo | Estado |
| :-- | :-- |
| `shared` | Sólido. Bloqueo del PIN que no crece (B-022) y registros fuera del filtro (B-028) |
| `cmd/server` | Bien arranque y restauración. Frase sin comparar al actualizar (B-009); armado en una función enorme (B-104) |
| `pos` | Sólido. Un caso de oferta de grupo en el alta rápida (B-011) y un aviso que promete de más (B-013) |
| `catalogo` | Sólido. Un caso de grupo de precio en compras (B-012); fotos de internet sin pruebas (B-020) |
| `ofertas` | Sin errores de plata. Dos bajos |
| `pagos` | Muy bueno en caja. Cobros recibidos se pone lento con la historia (B-005, B-006) |
| `fiscal` | La emisión está bien. El problema es de regla y pantalla (B-001) y de avisos (B-004, B-015) |
| `contabilidad` | Sólido. Cierre Z sensible al reloj (B-008) |
| `hardware` | Sólido. Falta medir impresiones largas con la impresora real |
| `compras_ia` | Bien aislado. El asistente suma compras anuladas (B-010) |
| `backups` | Buen cifrado. La copia del Z tarda y usa memoria con la base grande (B-017) |
| `scripts` | La actualización no prueba quién hizo el paquete (B-021) |

---

## 2. Mapa: cómo está armado el backend

**Un solo programa** (`backend/cmd/server`) con 10 módulos. Cada módulo tiene tres capas: `dominio` (reglas, sin base ni red), `servicio` (casos de uso) y `adaptadores` (base SQLite, HTTP y los sistemas de afuera). Cada sistema externo es un **puerto** con un adaptador real y uno falso.

**Quién depende de quién (en el código Go).** Los cruces pasan siempre por adaptadores; ningún dominio importa infraestructura y una prueba lo vigila (`modulos_test.go`).

```mermaid
flowchart TD
  subgraph Caja
    pos[pos: venta, ticket, cobro]
  end
  catalogo[catalogo: productos, precios, stock, compras]
  ofertas[ofertas]
  conta[contabilidad: turno, Cierre Z, fiado, tabla pago]
  pagos[pagos: cuentas, Mercado Pago, cobros recibidos]
  fiscal[fiscal: ARCA, facturas, NC]
  hardware[hardware: impresora, cajón]
  ia[compras_ia: boletas, listas, asistente]
  backups[backups: copias, Drive]
  shared[shared: dinero, outbox, usuarios y PIN, permisos, cifrado]

  pos --> catalogo & ofertas & conta & pagos & fiscal & hardware
  catalogo --> ofertas & hardware
  ofertas --> catalogo & pos
  conta --> pagos & hardware
  hardware --> pos & conta & fiscal
  ia --> catalogo & conta & ofertas & pagos & pos

  pos -. "VentaConfirmada → VentaFacturacionPedida" .-> OB[(outbox)]
  conta -. CobroCCFacturacionPedida .-> OB
  pagos -. CobroRecibidoFacturacionPedida .-> OB
  OB == "carril caja: cajón, ticket, impresos, PLU" ==> hardware
  OB == "carril fiscal: emisión en ARCA" ==> fiscal
```

- `pagos`, `fiscal`, `backups` y `shared` no importan a ningún otro módulo. Todos usan `shared`.
- `compras_ia` no lo importa nadie: se puede sacar entero.
- **Lo que el dibujo no muestra:** en la base, `pos`, `pagos`, `contabilidad` y `fiscal` son casi un solo módulo. `fiscal` es el que más tablas ajenas lee (54 apariciones de tablas de `pagos`, 51 de `contabilidad`). El compilador no avisa si cambia una columna (B-101).

**Outbox y carriles.** Todo lo que pasa después de confirmar una venta (facturar, imprimir, abrir el cajón) se guarda como evento en la **misma transacción** que la venta. Dos workers lo procesan, de a uno por carril:
- **Carril caja:** cajón, ticket, impresos, exportación a la balanza y el reparto de `VentaConfirmada`.
- **Carril fiscal:** emisión en ARCA. Así una factura lenta no frena el ticket.

El outbox entrega al menos una vez; cada manejador es idempotente (revisado uno por uno, sección 3 de `datos-backups-arranque.md`). Un evento sin manejador queda pendiente y avisa: no se pierde.

**Las cuatro máquinas de estados** (maestro 7.4), todas con `UPDATE … WHERE estado = desde` y triggers en la base que permiten las mismas transiciones que el código:

| Máquina | Dónde vive | Nota |
| :-- | :-- | :-- |
| Venta | `pos/dominio` | `Cancelada` y `Anulada` son finales también por trigger |
| Intento de cobro | `pagos/dominio/intento.go` | `Timeout` solo va a `Aprobado` o `Cancelado` |
| Comprobante fiscal | `fiscal/dominio` | El estado fiscal vive en el comprobante, no en la venta |
| Cobro recibido | `pagos/dominio/cobro_recibido.go` | `fiscal` también le cambia el estado, por SQL propio (B-101) |

**Dónde vive cada regla de plata:**

| Regla | Lugar |
| :-- | :-- |
| Centavos, redondeo, prorrateo, pesables, costo estimado | `shared/dinero` (único lugar que redondea) |
| Precio y costo de un producto o grupo | `catalogo/servicio`, siempre por `cambiarPreciosTx` |
| Ofertas: cuál se aplica y una sola vez | `pos/dominio/ofertas.go`; las de grupo, además por triggers (migración 0128) |
| Qué se factura de cada pago | `fiscal/dominio/politica.go` y `fiscal/servicio/facturacion*.go` |
| Receptor y tope de Consumidor Final | `fiscal/dominio/receptor.go`, y una copia en `pos/servicio/validacion_fiscal.go` (B-103) |
| Fiado e imputación FIFO | `contabilidad`, leído por vistas (`imputacion_cc_vigente`, `cargo_cc_facturacion`) |
| «¿Esta plata ya tiene factura?» | Repartida en `fiscal`, `pagos`, `contabilidad` y `hardware` (B-101) |
| Un pago externo, una venta | Índices únicos y triggers de la base |
| Esperado del Cierre Z | `contabilidad/dominio/cierre.go` |
| Comisión de Mercado Pago | `pagos/dominio/comision.go`, y una copia en `pos/dominio/rentabilidad.go` (B-103) |

---

## 3. Parte 1 — Errores

### Altos

### B-001 — El cliente identificado en una venta chica se descarta sin avisar y la factura sale a Consumidor Final
(ARCA-01; verificación n.º 1)
- **Gravedad:** Alto. Es el único alto funcional. **No es un error de programación:** el backend hace lo que dice el ADR 0041 (punto 14); la pantalla promete otra cosa. Es una decisión de regla.
- **Dónde:** `pos/servicio/validacion_fiscal.go:153`; `fiscal/servicio/facturacion.go:233-240`; `frontend/src/components/ModalCobro.svelte:1164` y `:1515`.
- **Qué pasa:** venta de $50.000,00 por transferencia. El cliente pide factura con su CUIT. El cajero toca «Identificar cliente», carga el CUIT y ve «Cliente: CUIT 30…». El backend recibe el dato, no lo valida, no lo guarda y no avisa. La factura sale 99 / 0 / Consumidor Final. Con el tope en $10.000.000,00, pasa en casi toda venta del local.
- **Qué puede hacer hoy el cajero:** nada en el momento. Después, con PIN del Dueño: Nota de Crédito y «Factura de nuevo» con el receptor corregido (quedan tres comprobantes). Rodeo: cargarlo como fiado y cobrar la cuenta, donde el receptor sí vale (ADR 0104).
- **Cómo se comprobó:** prueba del repo (`TestAperturaCobro_Ronda1_P1_ReceptorSoloSiHaceFalta` pasa y fija ese comportamiento) más la cadena de llamadas leída hasta la factura. No se probó hasta el CAE ni en pantalla.
- **Arreglo:** validar y guardar el receptor que se manda bajo el tope, como ya hace el cobro de cuenta. Hay que pensar el cobro mixto y escribir un ADR. Mínimo, mientras tanto: no mostrar el botón bajo el tope.
- **Esfuerzo:** M (S el mínimo).

### B-002 — Una Nota de Crédito parcial puede salir dos veces si se pierde la respuesta y se reabre la ventana
(consistencia-api, sospecha 1; confirmado por la verificación general según el encargo)
- **Gravedad:** Alto, por ser un comprobante fiscal de más. **Necesita una respuesta perdida:** no pasa en uso normal.
- **Dónde:** `frontend/src/components/consultar/VentanaNotaCreditoVenta.svelte:67` (crea la `clave_solicitud` al abrir la ventana); rutas de Nota de Crédito en `fiscal/adaptadores/http/`.
- **Qué pasa:** el Dueño pide una Nota de Crédito parcial. El pedido llega y la respuesta se pierde. Cierra la ventana y la vuelve a abrir: viaja una clave nueva y el sistema no reconoce la repetición. Quedan dos Notas de Crédito con CAE. Las devoluciones no tienen este problema: guardan la clave fuera de la ventana.
- **Cómo se comprobó:** la verificación lo dio por confirmado (Medio-Alto). El detalle de esa prueba no está en los entregables del backend; lo que hay ahí es la lectura de `consistencia-api.md`.
- **Arreglo:** conservar la clave fuera de la ventana, como en devoluciones; y que el backend rechace una segunda Nota de Crédito parcial idéntica mientras haya una reciente por el mismo monto, o pida confirmar.
- **Esfuerzo:** S.

### B-003 — La suite de Go está en rojo: 28 pruebas en 10 paquetes (corrida final)
(PRU-001, CC-1, DAT-01, SEG-02, HW-01; verificación n.º 12)
- **Gravedad:** Alto de proceso, no de funcionamiento. Los agentes no encontraron un error de código detrás: son pruebas que no se actualizaron.
- **Qué pasa:** `make test` no pasa, el CI de `main` lleva 5 corridas en rojo, y una rotura nueva se pierde entre las viejas. El detalle por paquete está en la sección 8.
- **Cómo se comprobó:** pruebas que fallan, en el árbol de trabajo y en una copia limpia de `HEAD`.
- **Arreglo:** actualizar cada prueba contra la decisión vigente, mirando una por una que el cambio sea el buscado (sobre todo las de PIN).
- **Esfuerzo:** M.

### Medios

### B-004 — El aviso dice «trabada hace más de 24 h» de una factura recién rechazada
(FLU-02; verificación n.º 3)
- **Dónde:** `contabilidad/dominio/salud.go` (`AvisoPendienteCAE`); `fiscal/servicio/contingencia.go` (`armarPendiente`).
- **Qué pasa:** un comprobante rechazado hace un minuto ya cuenta como alerta y el texto dice «Hay 1 factura trabada hace más de 24 h.». Además sale el aviso propio de rechazadas: dos renglones por lo mismo. También cuentan en el acto las detenidas, las de serie trabada y las vencidas.
- **Cómo se comprobó:** prueba propia.
- **Arreglo:** que el texto diga lo que cuenta («Hay 1 factura para revisar») o que solo cuente lo que de verdad pasó las 24 h; un solo renglón por comprobante.
- **Esfuerzo:** S.

### B-005 — Saber por qué un cobro recibido está dudoso se calcula uno por uno, y el Cierre Z se pone lento
(REN-001; verificación n.º 4a)
- **Dónde:** `pagos/adaptadores/sqlite/cobros_sugerencias.go:40`; `pagos/servicio/facturas_cierre.go` (`planDelCierre`); `pagos/servicio/cobros_recibidos.go:880-896`.
- **Qué pasa:** cada cobro hace unas 8 consultas; una recorre todos los pagos de la cuenta (95 ms con 2 años de historia). Con 90 cobros sueltos nuevos en un turno, el Cierre Z tardó 8,3 s dentro de la transacción de escritura. En un día normal (15 cobros) es cerca de 1,3 s. Solo se calcula para cobros nuevos de cuentas con facturación prendida.
- **Cómo se comprobó:** medición con una base inventada de 2 años (149 MB) en una máquina más rápida que la del local; la verificación confirmó el código por lectura y no repitió los tiempos.
- **Arreglo:** índice de `pago` por cuenta y fecha; leer una vez para toda la lista.
- **Esfuerzo:** S (índice) / M (en lote).

### B-006 — Los cobros recibidos sin facturar se acumulan para siempre y se leen todos cada vez
(REN-002; verificación n.º 4b)
- **Dónde:** `pagos/servicio/cobros_recibidos.go:225`; `pagos/servicio/facturas_cierre.go:129`; `pagos/adaptadores/sqlite/cobros_recibidos.go:740`.
- **Qué pasa:** un cobro queda `Recibido` para siempre si la cuenta tiene la facturación apagada (lo de fábrica) o si se unió a una venta con QR o Point. Con 10.800 acumulados, pedir la lista «de 200» devolvió 10.825 filas (300 a 380 ms y 39 MB), y la pantalla la relee después de cada cobro. El Cierre Z los lee todos (580 a 700 ms y 97 MB). Solo pasa en cuentas con «Ver los cobros» y crece con los meses.
- **Cómo se comprobó:** corrida de las funciones reales sobre la base inventada; lectura confirmada por la verificación.
- **Arreglo:** tope a los pendientes viejos con un total aparte; que el cierre pida solo los sueltos sin factura; índice por estado.
- **Esfuerzo:** M.

### B-007 — «Facturar» a mano un cobro recibido no pregunta si la plata se devolvió
(MP-1; verificación n.º 5)
- **Dónde:** `pagos/servicio/facturacion_cobros.go:227`; `fiscal/servicio/facturacion_cobro.go:101` (`revisar := !p.Manual && …`).
- **Qué pasa:** entra una transferencia de $10.000,00 y queda «A revisar». Días después el local la devuelve desde la app de Mercado Pago. El POS no se entera. Si el Dueño toca «Facturar», sale la Factura C por plata que ya no está.
- **Cómo se comprobó:** prueba propia (no hubo ninguna consulta a Mercado Pago) y lectura del worker.
- **Por qué podría discutirse:** el ADR 0114 pide ese control solo para la factura automática; CLAUDE.md dice «con toda la plata devuelta no se factura», sin distinguir.
- **Arreglo:** que el pedido manual pase por la misma comprobación; si está devuelto o no figura, pedir confirmar o no dejar.
- **Esfuerzo:** S.

### B-008 — Si la hora de la PC retrocede, el Cierre Z deja ventas afuera
(Z-1; verificación n.º 7)
- **Dónde:** `contabilidad/servicio/cierres.go:143` y `:292-293`; `contabilidad/adaptadores/sqlite/movimientos.go:158`, `:165`.
- **Qué pasa:** el resumen filtra por turno y además por «hasta ahora». Venta de $5.000,00 y después el reloj atrasa 30 segundos: el esperado baja $5.000,00, el Z cierra sin error con ese «sobrante» y la venta no cuenta en ningún turno. Hace falta que la PC ande adelantada y se corrija (vuelve internet, pila de la placa). Poco frecuente. Hay un aviso de reloj sin confirmar, pero no frena nada.
- **Cómo se comprobó:** prueba propia con reloj falso.
- **Arreglo:** en el turno abierto, sumar todo lo del turno sin corte por hora; guardar como hora de cierre la mayor entre «ahora» y el último registro.
- **Esfuerzo:** S.

### B-009 — La copia previa a una actualización se cifra con la frase tipeada, sin compararla con la cargada
(BAK-01; verificación n.º 8)
- **Dónde:** `cmd/server/actualizacion.go:86` y `:169`.
- **Qué pasa:** el Dueño actualiza y se equivoca en una letra de la frase. No sale ningún error y la actualización dice que terminó bien. Esa copia no se abre con la frase de verdad: si días después hay que volver atrás con ella, no se puede. La vuelta atrás automática de los 60 s sí anda, y las copias de los Cierres Z no se afectan.
- **Cómo se comprobó:** prueba propia (frase F cargada, F+«x» tipeada: responde `AUTORIZADO` y `LISTO`; restaurar con F falla).
- **Arreglo:** comparar con `ClaveFrase.Coincide` y volver a pedirla; sin frase cargada, pedirla dos veces.
- **Esfuerzo:** S.

### B-010 — El asistente suma las compras anuladas y las usa para comparar costos
(IA-1; verificación n.º 11)
- **Dónde:** `compras_ia/adaptadores/herramientas/compras.go:58`, `:69`, `:116`, `:127`.
- **Qué pasa:** se carga por error una compra de $320.000,00, se anula y se carga la correcta de $3.200,00. El asistente contesta «2 compras por $323.200,00». Una compra anulada a $1,00 sale como el costo más barato. RF-65 dice que la anulada «no suma».
- **Cómo se comprobó:** prueba propia, repetida por la verificación.
- **Arreglo:** excluir las anuladas antes de contar, sumar y recortar.
- **Esfuerzo:** S.

### B-011 — Alta rápida dentro de un grupo con oferta: la primera unidad se cobra a precio normal
(POS-01)
- **Dónde:** `pos/servicio/ticket.go:917-985` (`CrearProductoRapidoYAgregar`).
- **Qué pasa:** grupo «Gaseosas» a $1.000,00 con oferta a $800,00. El Dueño da de alta un código nuevo desde la caja dentro del grupo: la línea entra a $1.000,00. El segundo escaneo entra a $800,00. Total $1.800,00 en vez de $1.600,00, y la primera línea no se corrige sola. Solo pasa con el Dueño operando.
- **Cómo se comprobó:** prueba propia.
- **Arreglo:** aplicar las ofertas en ese camino, como en los otros cinco que agregan productos.
- **Esfuerzo:** S.

### B-012 — Dos productos del mismo grupo con precios distintos en una compra: uno se pierde sin aviso
(CAT2-1)
- **Dónde:** `catalogo/servicio/compras_precios.go:24` (`AplicarPreciosCompra`).
- **Qué pasa:** Yogur Frutilla y Yogur Vainilla son del mismo grupo, a $1.200,00. En «Precios para revisar» se tildan con $1.500,00 y $1.400,00. Los dos quedan a $1.400,00, sin error, el historial muestra un paso de más y la respuesta dice 4 precios cambiados cuando son 2.
- **Cómo se comprobó:** prueba propia.
- **Arreglo:** agrupar el pedido por grupo; con precios distintos, rechazar y nombrar los productos.
- **Esfuerzo:** S.

### B-013 — El aviso de venta cruzada promete más ahorro que el real cuando se pisa con otra oferta
(OFE2-1)
- **Dónde:** `pos/dominio/ofertas.go:613`, `:634` (`AvisoCruzada`).
- **Qué pasa:** pan a $1.000,00, queso a $1.200,00, cruzada de $300,00. Si el pan ya está en oferta a $800,00, el aviso dice «$300 menos» y el ahorro real es $100,00. Si el queso tiene una oferta de $400,00, el aviso anuncia $300,00 y la cruzada nunca se aplica. **El cobro es correcto**; lo que está mal es el importe anunciado.
- **Cómo se comprobó:** prueba propia.
- **Arreglo:** calcular el ahorro probando en una copia del ticket, como ya hace `AvisoFaltaUna`, y no avisar si la cruzada no entraría.
- **Esfuerzo:** M.

### B-014 — La prueba manual de ARCA que falta puede aprobar algo que no se probó
(ARCA-02)
- **Dónde:** `docs/tareas/T-PC3-10/persona.md` (paso 6), `docs/tareas/PARA-EL-DUENO.md`, `docs/runbooks/produccion-arca.md:10`.
- **Qué pasa:** la guía pide una venta por cada condición de IVA (1, 4, 6) y una con CUIL, sin decir el monto. Con una venta chica el receptor se descarta (B-001), ARCA acepta un Consumidor Final y se anota «acepta» sin haber probado nada. Además dice «CUIL (tipo 80)» cuando la caja usa 86, y el runbook no pide este paso como requisito.
- **Cómo se comprobó:** lectura de los tres documentos.
- **Arreglo:** corregir B-001 primero o indicar un tope bajo en la base de prueba; pedir que se mire en ARCA el documento y la condición de cada comprobante; corregir el tipo.
- **Esfuerzo:** S.

### B-015 — Un cobro recibido con la factura pedida y trabada no aparece en «Facturación pendiente»
(ARCA-03)
- **Dónde:** `fiscal/adaptadores/sqlite/contingencia.go:233` (`EventosFacturacion`); `pagos/servicio/facturacion_cobros.go:227`.
- **Qué pasa:** a un CUIT le falta el punto de venta. El Dueño toca «Facturar» con PIN. El pedido se acepta y el worker lo posterga cada vez, con aviso solo en el registro. La lista de pendientes no mira este tipo de pedido. No se pierde ni se duplica nada: falta el aviso.
- **Cómo se comprobó:** lectura de la consulta y del manejador. Sin prueba propia.
- **Arreglo:** sumar ese evento a la lista, o rechazar «Facturar» si falta el punto de venta.
- **Esfuerzo:** S.

### B-016 — Un informe de un año usa cientos de MB y tarda 8 a 10 s
(REN-003; sigue B11 del 22/12, ahora medido)
- **Dónde:** `pos/adaptadores/sqlite/informe.go:25`; `rentabilidad.go:40`.
- **Qué pasa:** carga todas las ventas del período en memoria. 60 días: 1,1 s y 82 MB. 366 días: 8 s y 588 MB pedidos; el programa llegó a 361 MB. La PC del local tiene 4 GB y un procesador lento; la caja sigue andando pero compite.
- **Cómo se comprobó:** corrida sobre la base inventada.
- **Arreglo:** sumar en SQL o procesar por tramos.
- **Esfuerzo:** M.

### B-017 — La copia del Cierre Z hace esperar al cajero y sube la memoria
(REN-004)
- **Dónde:** `backups/paquete.go:146-186`; `contabilidad/servicio/cierres.go:379`.
- **Qué pasa:** arma el paquete entero en memoria, dos veces. Con la base de 149 MB: 5,2 s y un pico de 157 MB. Crece con la base. El Z responde recién cuando termina. Además las copias locales no se rotan: cada Z suma una copia completa.
- **Cómo se comprobó:** corrida de la función que usa el Z.
- **Arreglo:** hacer la copia después de responder el Z, o comprimir a un archivo temporal y cifrar por partes (cambia el formato: decisión 9).
- **Esfuerzo:** M.

### B-018 — Varias búsquedas en el outbox y en comprobantes recorren la tabla entera
(REN-005)
- **Dónde:** `hardware/adaptadores/fiscal/fuente.go:111`; `fiscal/adaptadores/sqlite/contingencia.go:195`, `:309`, `:313`; `contabilidad/adaptadores/sqlite/clientes.go:514`; `shared/outbox/outbox.go:230`; `fiscal/adaptadores/sqlite/nota_credito.go:24`.
- **Qué pasa:** el outbox no se borra nunca. Con 324.000 eventos: 219 ms por comprobante al imprimir, 109 ms en la exportación a la balanza (dentro de un cambio de precio), 80 ms al leer una Nota de Crédito.
- **Cómo se comprobó:** `EXPLAIN` y medición de cada una.
- **Arreglo:** repetir la condición del índice parcial, o un índice por `comprobante_id`; partir el `OR` en dos consultas.
- **Esfuerzo:** S.

### B-019 — La tarjeta a mano sin control de lotes (lo que corre en el local) no tiene ninguna prueba
(PRU-002, DOC-08)
- **Dónde:** `contabilidad/servicio/control_lote.go:34-40`; `pos/servicio/servicio.go:574`; `cmd/server/main.go:615-616`; `config/features.json:23`.
- **Qué pasa:** la llave `controlar_lotes` viene apagada. En el servicio, «sin conectar» vale prendido, y ninguna prueba de Go lo conecta; la e2e lo prende a la fuerza. Dos ventas sin lote ni cupón, su factura y el Cierre Z sin lotes no se prueban. CP-99 no está citado en ninguna prueba.
- **Cómo se comprobó:** búsqueda en todas las pruebas (cero usos).
- **Arreglo:** una prueba de integración con la llave apagada que recorra CP-99, incluido el Z.
- **Esfuerzo:** M.

### B-020 — «Fotos de internet» (Carrefour y Jumbo) no tiene ninguna prueba
(PRU-003)
- **Dónde:** `catalogo/adaptadores/supermercados/cliente.go`; `catalogo/servicio/fotos_internet.go`; `cmd/server/main.go:926`. Todo sin commitear.
- **Qué pasa:** se puede sacar el filtro por código de barras, el tope de 30 pedidos por minuto o la condición de `POS_EAN=falso` y ninguna prueba se entera. El primer caso ofrecería la foto de otro producto. Tampoco hay adaptador falso: en desarrollo no se puede probar. Puede ser trabajo en curso.
- **Cómo se comprobó:** `go test` del paquete da «sin archivos de prueba».
- **Arreglo:** pruebas con `httptest` del cliente y del recorrido, y un falso.
- **Esfuerzo:** M.

### B-021 — La actualización comprueba que el paquete no esté roto, no que sea el tuyo
(SEC-01)
- **Dónde:** `scripts/actualizar.sh:132-148` y `:177`; `scripts/mint/comun.sh`.
- **Qué pasa:** con una dirección web, baja el paquete y su suma de control **del mismo lugar**, y acepta `http://`. Quien pueda cambiar el paquete cambia la suma. El script corre con `sudo`: un paquete falso quedaría como servicio con acceso a la clave de datos, los tokens y los certificados. Si las actualizaciones van siempre en un pendrive desde la PC donde se compiló, el riesgo baja a «alguien toca el pendrive».
- **Cómo se comprobó:** lectura de la cadena completa; no hay firma en ningún lado.
- **Arreglo:** rechazar `http://`; exigir la suma escrita a mano o firmar el paquete; no ejecutar nada del paquete antes de verificar.
- **Esfuerzo:** M.

### B-022 — El bloqueo del PIN es siempre de 5 minutos y nadie avisa
(SEC-02)
- **Dónde:** `shared/usuarios/bloqueo.go:17-18` y `:168-170`; `shared/usuarios/servicio.go:364-367`.
- **Qué pasa:** 5 errores bloquean 5 minutos y el contador vuelve a cero. No crece. Un cajero tiene dos contadores (el suyo y el del Dueño). Con un PIN de 4 dígitos, tipeando 5 PIN cada 5 minutos durante el turno, cae en unas 3 semanas; antes si es una fecha o `1234`. Cada error queda en la auditoría, pero no hay aviso en «Hoy».
- **Cómo se comprobó:** lectura de los tres caminos que verifican el PIN.
- **Arreglo:** bloqueo que crece (5 min, 15, 1 h); un solo contador para el PIN del Dueño; aviso en «Hoy» cuando hubo bloqueos; pedirle 6 dígitos al Dueño (decisión 7).
- **Esfuerzo:** S/M.

### B-023 — «Elegir el cobro» dice «Todavía sin factura» de un cobro con la factura ya pedida
(API-01)
- **Dónde:** `pagos/adaptadores/http/transferencia_a_elegir.go:20`; `pagos/adaptadores/http/cobros_recibidos.go:17-40`; `frontend/src/lib/transferenciasAElegir.ts:40`.
- **Qué pasa:** la pantalla lee `factura_pedida` de cada candidato y el backend no lo manda (el dominio sí lo sabe). Si el Z pidió la factura y todavía no salió, la pantalla muestra «Todavía sin factura». El Dueño puede elegir mal. Ya estaba anotado en `docs/tareas/BACKEND-PENDIENTE.md:955`.
- **Cómo se comprobó:** lectura con la cadena completa; el campo no existe en ningún `.go`.
- **Arreglo:** sumar el campo a la salida.
- **Esfuerzo:** S.

### B-024 — Elegir a qué cobro corresponde una transferencia lo puede hacer un Cajero sin PIN
(seguridad-transversal, punto 1; **decidido por el Dueño el 2026-12-26: tiene que ser solo del Dueño**)
- **Dónde:** `POST /api/transferencias-a-elegir/{pago}`; `pagos/servicio/transferencia_a_elegir.go:57`; `shared/permisos/rutas.go`.
- **Qué pasa:** la elección decide si un pago anotado a mano se factura. Hoy la puede hacer un Cajero; queda auditada (`TRANSFERENCIA_ELEGIDA`), pero sin PIN.
- **Cómo se comprobó:** lectura.
- **Arreglo (cambio a hacer):** vedar la ruta al Cajero o pedir el PIN del Dueño, y sumar la fila a RN-21 con una propuesta.
- **Esfuerzo:** S.

### Bajos

| ID | Qué pasa | Dónde | Cómo se comprobó | Arreglo | Esf. |
| :-- | :-- | :-- | :-- | :-- | :-: |
| B-025 | Se puede dar de baja una cuenta de cobro con un cobro abierto. El cobro no se pierde, pero un pago tardío suelto ya no se vería (verificación n.º 6) | `pagos/servicio/servicio.go:648` | Prueba propia | Llamar a `sinCobroAbierto`, como `QuitarMP` | S |
| B-026 | Compra por pack: el total da $2.999,88 cuando la boleta dice $3.000,00. Decidido en ADR 0022; falta el aviso en pantalla y el rótulo dice «de la boleta» (verificación n.º 9) | `frontend/src/components/compras/FormCompra.svelte:829` | Prueba propia | Texto que explique la diferencia | S |
| B-027 | Reimprimir el comprobante de un cobro de cuenta no queda auditado (SEG-01; verificación n.º 10) | `contabilidad/servicio/cobro_detalle.go:99-113` | Lectura | Auditar en la misma transacción | S |
| B-028 | 88 registros salen por el logger global, sin filtro de secretos ni formato. Revisados los 88: ninguno expone secretos (GO-01; verificación n.º 13) | `cmd/server/main.go:224` | Programa mínimo y revisión de las 88 | `slog.SetDefault(logger)` | S |
| B-029 | La puesta al día de cobros recibidos puede no avanzar nunca con conexión lenta y un día de más de 150 pagos (MP-2) | `pagos/servicio/cobros_recibidos.go:302`, `:397-401` | Lectura | No aplicar el tope de 5 s hasta guardar un tramo | S |
| B-030 | Point: al reenviar tras un apagón, un rechazo cierra el cobro aunque pueda haber una orden viva en la terminal (MP-3) | `pos/servicio/cobro_point.go:233`, `:271` | Lectura | En reenvío, pasar a `Timeout` como el QR | S |
| B-031 | Un pago tardío de una deuda se puede anotar aunque ya se haya devuelto en Mercado Pago (MP-M1) | `contabilidad/servicio/cobro_integrado.go:678` | Prueba propia | Consultar la orden antes de anotar | S |
| B-032 | Pasar a mano un QR de venta no queda auditado; el de una deuda y el de Point sí (MP-M2) | `pos/servicio/cobro_qr.go:748` | Lectura | Auditarlo igual | S |
| B-033 | Los adaptadores falsos aceptan lo que el real rechaza: el QR falso devuelve una orden sin cobrar y tiene una carrera; el Point falso devuelve órdenes que no existen; ARCA falsa informa solo la condición IVA 5 y en `make dev` rechaza las demás después de la primera factura; Carrefour y Jumbo no tienen falso (ARQ-04, ARQ-05, MP-4, PRU-005) | `pagos/adaptadores/falso/ordenes.go:145-157`; `fiscal/adaptadores/falso/wsfe.go:190-197` | Prueba propia con `-race` | Candado antes de `entrar`; pruebas de contrato contra falso y real | S / M |
| B-034 | El control de «base limpia» del runbook no mira los cobros de deuda con QR: puede dar 0 y el sistema negarse a arrancar en producción (ARCA-04) | `docs/runbooks/produccion-arca.md:45` | Comparación de consultas | Sumar la tabla o usar `pos-server revisar-modo-arca` | S |
| B-035 | `Omitidos` no descuenta lo ya facturado por adelantado: informa «faltó» de algo que sí se facturó. No se llega en uso normal (ARCA-05) | `fiscal/dominio/politica.go:116`, `:166` | Prueba propia | El mismo cálculo en las dos funciones | S |
| B-036 | Por la API, un Cajero puede conocer el efectivo esperado sin que quede auditado (Z-2) | `contabilidad/servicio/cierres.go:304` | Prueba propia | No devolver el monto, o auditar el rechazo | S |
| B-037 | Al apagar, la base se cierra antes de parar dos seguidores de cobros de cuenta y el refresco de condiciones IVA. Queda un error en el registro; no se pierde plata (FALLA-01, GO «para otros») | `cmd/server/main.go:828-831`, `:869-875`; `fiscal/servicio/condiciones.go:97` | Lectura | Sumarlos al apagado ordenado | S |
| B-038 | Los intentos de PIN desde «emparejar» se le cuentan al Dueño aunque opere un cajero, y lo pueden dejar bloqueado (SEG-03) | `shared/sesion/http.go:81` | Lectura | Contar contra el cajero del dispositivo | S |
| B-039 | El cliente de acceso a ARCA (WSAA) es el único que sigue redirecciones (SEC-03) | `fiscal/adaptadores/wsaa/cliente.go:84` | Lectura | El mismo `CheckRedirect` que WSFEv1 | S |
| B-040 | La cookie de sesión no distingue el puerto: otro servicio web de la misma PC la recibe si se abre en el mismo navegador. Solo en el plan B (Chromium) (SEC-04) | `shared/sesion/http.go:100-111`; `shared/servidor/origen.go:24` | Lectura; no probado en navegador | Exigir `Origin` o `Sec-Fetch-Site` en `/api` | S |
| B-041 | Nadie revisa las dependencias contra fallas conocidas (SEC-05) | `.github/workflows/ci.yml` | Búsqueda | Trabajo semanal con `govulncheck`, `pnpm audit`, `cargo audit` | S |
| B-042 | Un combo aceptado desde una sugerencia no se redondea al múltiplo: $3.355,00 contra $3.350,00 por el otro camino. Queda en borrador (OFE-1) | `ofertas/servicio/combos.go:428` | Prueba propia | Usar `precioBorrador` en los dos | S |
| B-043 | El backend acepta un vencimiento en un producto que controla stock y no tiene; lo frena solo la pantalla (CAT-1, DOC-02) | `catalogo/servicio/desactualizados.go:90` | Prueba propia y del repo | Validar en el servicio | S |
| B-044 | La revisión de una lista de corredor compara un costo sin IVA contra costos finales: muestra una baja del 17 % que no existe (IA-2) | `compras_ia/servicio/lista.go:340`, `:351` | Lectura | Llevar a precio final o avisar «sin confirmar IVA» | S |
| B-045 | Una boleta larga que llega cortada da un error genérico y gasta cupo; las listas sí avisan «subila por partes» (IA2-1) | `compras_ia/adaptadores/gemini/boleta.go` | Prueba propia | Detectar «cortada» en la función común | S |
| B-046 | `compras_resumen` pierde el total con unos 40 proveedores o más (IA2-2; el mismo problema que B15, corregido en ventas) | `compras_ia/adaptadores/herramientas/compras.go:93` | Prueba propia | Totales primero, compras al final | S |
| B-047 | El filtro del asistente deja pasar un DNI con puntos y un teléfono con espacios (IA2-3) | `compras_ia/servicio/asistente.go:457` | Prueba propia | Contar dígitos sin separadores, cuidando los importes | S |
| B-048 | Una compra anulada sigue ocupando su boleta: hay que leer la foto de nuevo (IA2-4) | `compras_ia/servicio/boleta.go:572` | Prueba propia | No contar las anuladas | S |
| B-049 | Por la API se puede confirmar una boleta con otro proveedor; las listas lo rechazan (IA2-5) | `compras_ia/servicio/boleta.go:672` | Prueba propia | Comparar con el de la lectura | S |
| B-050 | Una oferta con ventas y un producto dado de baja no admite cambiar el título ni acortar la fecha; solo terminarla (OFE2-2) | `ofertas/servicio/ofertas.go` (`Modificar`) | Prueba propia | Con ventas, comparar contra lo guardado | S |
| B-051 | En el alta se pierde la foto del supermercado si ninguna fuente conoce el nombre (CAT2-2) | `catalogo/servicio/ean.go:124` | Prueba propia | Devolver la foto también con `no_encontrado` | S |
| B-052 | El aviso de PIN mal escrito dice «entre 4 y 6 números» en Cuentas de cobro y Facturación; son de 4 a 8. Además el PIN vacío da dos códigos distintos y Ofertas no audita el mal formado (ARQ-01, ARQ-02, MOD-06) | `pagos/adaptadores/usuarios/adaptador.go:39`; `fiscal/dominio/errores.go:72` | Lectura y prueba mínima | Usar `shared/usuarios.TraducirErrorPIN` en todos | S |
| B-053 | Cinco llaves de `features.json` se pueden editar y no cambian nada (`pin_intentos_max`, `monotributo_alerta_pct`, `pendiente_cae_alerta_horas`, `cert_arca_alerta_dias`, `multi_cuit_enabled`); otras tres son reservas de funciones futuras. La política de facturación y el tope de Consumidor Final solo se cambian en el archivo (ARQ-03, MOD-05, DOC-01) | `shared/flags/flags.go:78-104` | Compila igual sin los campos | Conectarlas o sacarlas (decisión 4) | S |
| B-054 | Errores de la base reconocidos por el texto del mensaje, en 22 lugares. Si cambia un texto, el error sale equivocado (GO-02) | `fiscal/adaptadores/sqlite/comprobantes.go:91` y otros 11 archivos | Lectura | Ayudante en `shared/db` que mire el código de error | M |
| B-055 | Lecturas con el error descartado: el aviso de los 60 s para pasar a mano puede no mandarse; un dato propio dañado se lee como ceros (GO-03) | `pos/servicio/poller_qr.go:529`; `pos/servicio/cobro_point.go:430`; `fiscal/servicio/contingencia.go:223` | Lectura | Registrar y marcar «avisado» solo si salió bien | S |
| B-056 | Las tareas de fondo (seguidores, fotos, Drive) no atajan un pánico: tiraría todo el programa en medio de una venta; systemd lo reinicia (GO-14) | `cmd/server/main.go:1010`, `:1034`, `:1055` y 6 más | Lectura | Un lanzador común que ataje y registre | S/M |
| B-057 | La red que impide salir a internet en las pruebas cubre solo `cmd/server` y no incluye a Carrefour ni Jumbo (PRU-004) | `cmd/server/sin_arca_real_test.go:147` | Lectura | Sumar los hosts y un `TestMain` en los paquetes con clientes HTTP | S |
| B-058 | La pantalla reconoce un Point vencido comparando el texto «El cobro venció.» (API-03) | `pos/servicio/cobro_point.go:266`; `frontend/src/lib/cobroQR.ts:156` | Lectura | Mandar un dato propio (`vencido`) | S |
| B-059 | El aviso de «PIN bloqueado» se dispara con cualquier 429 que traiga espera, no por el código (API-04) | `frontend/src/lib/api.ts:120` | Lectura | Condicionar a `pin_bloqueado` | S |
| B-060 | Faltan dos datos que la pantalla necesita (`saldo_centavos` de la factura de un cobro y `refacturable_centavos` de la venta): se ofrecen botones que terminan en error. No se factura de más (API-05) | `contabilidad/adaptadores/http/clientes.go:157-164` | Lectura | Lo que ya dice `BACKEND-PENDIENTE.md:371` | S |
| B-061 | El backend avisa cuando una operación fue repetida (200 en vez de 201) y varias pantallas no lo muestran (API-06) | `contabilidad/adaptadores/http/anulacion_cobro.go:72` y otros | Lectura | Mostrar «ya estaba registrada» o dejarlo así | S |
| B-062 | Diferencias chicas de API: `sin_foto` da 409 en un lado y 404 en otro; los carteles aceptan campos desconocidos; dos comentarios contradicen el código (ARQ-13) | `compras_ia/adaptadores/http/fondo.go:66`; `ofertas/adaptadores/http/carteles.go:232` | Lectura | Unificar y corregir comentarios | S |
| B-063 | La zona horaria tiene copias fuera de su «única fuente»; dos con desplazamiento fijo de -3 h (ARQ-12) | `shared/auditoria/consulta.go:34`; `fiscal/adaptadores/sqlite/tope.go:89-110` | Búsqueda | Usar `shared/reloj` | S |
| B-064 | El ajuste de stock «no pide motivo» según la propuesta 0149, pero la API lo exige y guarda «Conteo» (DOC-03) | `catalogo/dominio/stock.go:52-58` | Lectura | Aceptar vacío o dejarlo escrito | S |
| B-065 | El ADR 0118 quedó viejo: «Se acabó» ya no está en la caja, y sus rutas siguen abiertas al Cajero (DOC-04) | `docs/decisiones/0118-se-acabo.md`; `shared/permisos/rutas.go:215` | Lectura | Nota en el ADR; rutas a solo Dueño | S |
| B-066 | Frases repetidas en CLAUDE.md y AGENTS.md (DOC-05) | `CLAUDE.md:90`, `:106` | Búsqueda | Borrar la copia | S |
| B-067 | RN-10 dice una cola por CUIT + punto de venta; el código (bien) la hace también por tipo (DOC-06) | `docs/analisis-funcional.md:351` | Lectura | Propuesta para corregir el texto | S |
| B-068 | El redondeo por defecto no coincide: el maestro dice sin redondeo y la instalación trae múltiplos de $50,00 (DOC-07) | `config/features.json`; maestro 10.5 | Lectura | Propuesta que actualice 10.5 | S |
| B-069 | El plan y el registro de tareas quedaron atrás: desde el plan no se sabe qué está cerrado (DOC-09) | `docs/PLAN_IMPLEMENTACION.md:343-376` | Lectura y `git log` | Tildar o marcarlo como histórico | S |
| B-070 | Falta en el CHANGELOG el «Guardar» único de Configuración (DOC-10) | `CHANGELOG.md` | Búsqueda | Agregar el renglón | S |
| B-071 | La trazabilidad cuenta copias viejas de `.claude/worktrees/`, y esa carpeta se puede commitear sin querer (DOC-11) | `scripts/agentes/trazabilidad.py` | Corrida del script | Excluir `.claude/` | S |
| B-072 | La llave general de Mercado Pago no frena el seguimiento de cobros recibidos, que se apaga cuenta por cuenta (MOD-07) | `pagos/servicio/cobros_recibidos.go:652-688` | Lectura | Aclararlo en el texto de la llave | S |

---

## 4. Mercado Pago

**No hay webhooks:** todo es por consulta periódica. No se pudo consultar la documentación oficial en esta auditoría; lo que depende del contrato real va como duda.

### Endpoints que llama el código

| Endpoint | Para qué | Resultado |
| :-- | :-- | :-- |
| `GET /users/me` | Conectar y verificar una cuenta | Bien |
| `GET /users/{id}/stores/search` | Sucursales | Bien |
| `GET /v2/pos` | Cajas (QR estático) | Bien |
| `GET /terminals/v1/list` | Terminales Point | Bien |
| `POST /v1/orders` | Crear orden QR o Point | Bien. Dudas S1 y S5 |
| `GET /v1/orders/{id}` | Consultar antes de reintentar | Bien. En Point, B-030 |
| `POST /v1/orders/{id}/cancel` | Cancelar | Bien: siempre consulta después |
| `POST /v1/orders/{id}/refund` | Devolver un tramo de cobro mixto | Bien. Duda S3 |
| `GET /v1/payments/search` | Transferencias, cobros recibidos, comisión | Bien. B-007, B-029, dudas S2 y S4 |

### Qué está bien (los 11 puntos)

| # | Punto | Resultado |
| :-: | :-- | :-- |
| 1 | Referencia y clave por intento | Bien. `venta-{id}-{n}` y UUID nuevo por intento; nunca el id de venta. Lo cubren las mutaciones 9 y 10 |
| 2 | Consultar antes de reintentar, cancelar o devolver | Bien en QR, deudas y devolución. Point: B-030 |
| 3 | Un pago externo, una venta | Bien: índices únicos y control dentro de la transacción |
| 4 | Máquinas de estados | Bien |
| 5 | Poller, candado y 429 | Bien: 2 s solo con intento abierto, espera acotada a 2–120 s. Resto: B-029 |
| 6 | Transferencias | Bien: monto exacto, desde que se creó el ticket (tope 12 h), nunca confirma sola |
| 7 | Point con cuotas | Bien |
| 8 | Cobros recibidos y facturación | Bien el control de dudas único. Problema: B-007 |
| 9 | Token y nombre del pagador | Bien: cifrado con su AAD, solo en `Authorization`, fuera de registros, API y WebSocket |
| 10 | Montos sin `float` | Bien |
| 11 | Errores de red | Bien: 5 s de tope; 5xx y respuesta ilegible quedan inciertos |

### Hallazgos de Mercado Pago

B-007 (Medio), B-005 y B-006 (Medios, rendimiento), B-024 (Medio, cambio decidido), B-025, B-029, B-030, B-031, B-032 y B-033 (Bajos).

Dos observaciones sin gravedad: un cobro cerrado como «No pudimos confirmar» no se vuelve a consultar y, si se pagó, no queda forma de anotarlo desde el POS; la búsqueda de transferencia en caja lee como máximo 150 pagos y corta sin avisar.

### Comparación de los dos motores de cobro

El cobro con QR está escrito dos veces: para ventas (`pos/servicio/`) y para deudas (`contabilidad/servicio/cobro_integrado.go`). **No se encontró ninguna diferencia de gravedad media o más.** En crear, consultar, cancelar, vencer, 429, token rechazado, reinicio y Cierre Z deciden lo mismo.

| Caso | ¿Igual? |
| :-- | :-- |
| Idempotencia, referencia, un cobro abierto por cuenta | Igual (ADR 0128) |
| Consultar antes de reintentar, respuesta perdida, cancelar, vencimiento | Igual |
| Rechazo al reenviar | Igual en QR. Point no mira si es reenvío (B-030) |
| Pasar a mano | Distinto: el de venta con QR no se audita (B-032) |
| Pago tardío | Distinto a propósito (ADR 0128, propuesta 0139) |
| Devolución del pago antes de resolverlo | Distinto: en la deuda no se vuelve a consultar (B-031) |
| Devolución por API, Point | Solo en ventas, a propósito |

No hay una tabla de casos común que corra contra los dos: es la mejora B-102.

### Dudas que solo se cierran con una cuenta real

Conviene probar S1, S2 y S3 con plata chica antes de usarlo en el local.

- **S1. Reenvío con la misma clave.** Si Mercado Pago responde «clave ya usada» en vez de devolver la orden original, una orden cuya respuesta se perdió no se recupera: termina en «revisá en Mercado Pago» aunque se haya pagado. Los falsos devuelven la orden original, así que las pruebas no lo cubren.
- **S2. `external_reference` en la búsqueda de pagos.** El pago de una orden QR se reconoce como propio solo por ese campo. Si no viniera, cada venta con QR aparecería en Cobros recibidos y podría facturarse dos veces.
- **S3. Respuesta de la devolución.** Si no trae el total, queda «pendiente» aunque se haya devuelto. Es seguro: después se consulta.
- **S4.** Un pago creado como pendiente y aprobado más de 5 minutos después no entra en Cobros recibidos. Duda abierta desde el 22/12.
- **S5.** Después de restaurar un backup se repiten los id de venta y por lo tanto `venta-{id}-{n}`: Mercado Pago podría rechazar la primera orden.

---

## 5. ARCA

### ¿Se puede pasar a producción?

**Sí, salvo lo siguiente.** No se encontró ningún camino comprobado que duplique una factura, pierda un CAE o use un CUIT equivocado. Los cortes de red y los apagones a mitad de emisión están resueltos y probados con adaptadores falsos. La corrida real en homologación del 2026-12-12 dio OK (110 comprobantes, sin duplicados).

**Condiciones:**
1. Decidir y corregir B-001 (receptor descartado). Si nunca facturás a nombre de un cliente, no frena; si alguien pide factura con su CUIT, sí.
2. Corregir B-002 (Nota de Crédito repetida).
3. Hacer la prueba de la caja contra homologación, que nunca se hizo, con la guía corregida (B-014).
4. Probar la primera conexión con el servidor de facturación de producción, que nunca se probó. «Probar conexión» llega solo a WSAA.
5. Los pasos manuales de abajo.

### Qué está bien (los 16 puntos)

| # | Punto | Resultado |
| :-: | :-- | :-- |
| 1 | Entorno | Bien. Un valor desconocido corta el arranque; el permiso lleva entorno y huella del certificado; al restaurar se pausa la automática |
| 2 | WSAA | Bien. Firma aceptada por ARCA real, un pedido por CUIT a la vez, renovación 10 minutos antes, aviso de vencimiento a 30 días. Resto: B-039 |
| 3 | Numeración | Bien. Número y fecha guardados antes de enviar; un número en vuelo; consulta antes de reenviar (mutaciones 7, 14 y 15) |
| 4 | Incierto por defecto | Bien. Plazos de 8 y 9 s |
| 5 | Contenido | Bien. Tipos 11 y 13, condición IVA siempre, sin `float`, factura asociada en toda Nota de Crédito |
| 6 | Qué se factura | Bien, con B-015. Límite conocido: un fiado ya facturado que se paga en partes no se reconoce |
| 7 | Receptor y tope | **B-001.** El tope en sí está bien: igual o superior, congelado, dígito verificador |
| 8 | Rubros | Bien |
| 9 | Nota de Crédito | Bien en la base (saldo controlado, mismo CUIT y punto de venta). Resto: B-002 |
| 10 | Contingencia | Bien, con B-004 y B-015. `contingencia.go:247` (`!MasDe24h`) es a propósito (ADR 0045): descartado como error |
| 11 | Tope del Monotributo | Bien. Avisos al 80 y 95 %, fijos en el código (B-053) |
| 12 | Estados | Bien |
| 13 | Outbox | Bien. Si se apaga entre el número y el CAE, al volver consulta y adopta |
| 14 | Factura impresa y QR | Bien en el código. **No se pudo comprobar** en papel |
| 15 | Secretos | Bien |
| 16 | Listo para producción | Falta lo manual |

### Hallazgos de ARCA

B-001 y B-002 (Altos), B-004, B-014 y B-015 (Medios), B-034, B-035 y B-039 (Bajos). La estructura (SQL dentro de `fiscal/servicio`) va en B-101.

### Dudas sin comprobar

1. **Conexión con `servicios1.afip.gov.ar`.** Solo se probó homologación. El de producción tuvo problemas conocidos de cifrado viejo con clientes modernos; no se confirmó si afecta a Go 1.27. Si falla, no se emite nada y queda pendiente: no duplica. Conviene que «Probar conexión» consulte también el último comprobante autorizado.
2. **CUIL en la ficha del cliente.** Un documento de 11 cifras se toma siempre como CUIT (tipo 80). Si es un CUIL, ARCA podría rechazarlo.
3. **Condiciones IVA 1, 4 y 6 con CUIT real:** ARCA las lista, pero no se emitió ninguna factura con ellas.

### Pasos manuales del Dueño, en orden

1. **Caja contra homologación**, en una base de prueba: condiciones 1, 4 y 6, un CUIL, una devolución con Nota de Crédito. Hasta corregir B-001, usar un tope bajo en esa base y mirar en ARCA qué documento salió.
2. **Copia de seguridad** y **base limpia**: ningún comprobante ni cobro de prueba (pasos 0 y 1 de `docs/runbooks/produccion-arca.md`; ojo con B-034).
3. **Pasar a producción con el instalador** (`sudo POS_ARCA=produccion scripts/instalar.sh`), reiniciar y ver `modo=produccion` en el registro.
4. **Por cada CUIT que cobra:** certificado de producción, delegación del servicio `wsfe` y un punto de venta nuevo y exclusivo, tipo «Factura Electrónica - Monotributo - Web Services». Cargarlos y tocar «Probar conexión». Guardar la clave fuera de la PC.
5. **Datos del emisor** completos (razón social, domicilio, inicio de actividades): un dato faltante no se imprime y no avisa en el papel.
6. **Topes y lo facturado afuera:** la categoría de cada CUIT y lo que ya facturaste a mano en la web de ARCA en los últimos 12 meses. Sin eso el aviso del tope llega tarde.
7. **Rubros de cada CUIT.** Sin cargar, factura todos.
8. **Primera factura real, chica, una por CUIT.** Buscarla en ARCA (monto, fecha, CUIT) y escanear el QR del papel.
9. **Dejar «Facturarlos solos» apagado** al principio. Si lo prendés, anotá los pagos de fiados en su cuenta antes del Cierre Z.
10. **Una semana mirando «Facturación pendiente»** todos los días, con 0 incidentes. No sigas facturando con el mismo punto de venta desde la web.

---

## 6. Parte 2 — Mejoras de estructura (no son errores)

Ninguna da hoy un resultado incorrecto en caja. Son costo y riesgo al cambiar algo. Ordenadas por lo que más conviene. **Las 5 primeras están marcadas con ★.**

**Lo que no se recomienda:** separar bases, pasar a microservicios, agregar una librería de inyección de dependencias ni rehacer ningún módulo.

| # | ID | Mejora | Beneficio | Esf. | Riesgo |
| :-: | :-- | :-- | :-- | :-: | :-- |
| ★1 | B-101a | **Prueba con la lista de cruces de tablas permitidos** entre módulos; falla si aparece uno nuevo (MOD-01 a, ARQ-09) | Alto: hoy renombrar una columna de `pago` compila y rompe 5 módulos | S | Nulo |
| ★2 | B-106 | **Contrato de los eventos del outbox:** comparar también los campos, y avisar cuando un evento de facturación se cierra por ilegible (MOD-03). Hoy, si alguien renombra `venta_id`, fiscal lee 0 y cierra sin facturar y sin error | Alto | S | Bajo |
| ★3 | B-104a | **Lista única de tareas de fondo** que el apagado recorra, y un control al arrancar que nombre lo que quedó sin conectar (MOD-08, ARQ-11, GO-04). Resuelve B-037 de raíz | Alto | S | Bajo |
| ★4 | B-102a | **Tabla de casos común a los dos motores de cobro** (pagada, vencida, cancelada, sin respuesta, 429, token rechazado), corrida contra ventas y deudas (ARQ-07) | Alto: es el principal riesgo de cambio en la parte de plata | M | Bajo |
| ★5 | B-105 | **PIN, `clave_solicitud` y `DuenoConPIN` en `shared`:** hoy hay 5 adaptadores de PIN, 7 interfaces, 3 validadores de clave y 4 copias de la consulta del Dueño (ARQ-01, ARQ-02, ARQ-06, MOD sección 9). Resuelve B-052 | Medio | S/M | Bajo |
| 6 | B-107 | Rechazar en ejecución las rutas sin clasificar para el Cajero. Hoy una ruta sin anotar quedaría abierta; una prueba lo vigila (MOD-04) | Medio | S | Bajo |
| 7 | B-103 | Reglas copiadas entre módulos sin prueba que avise si se separan: receptor de la factura (pos y fiscal), tarifa de comisión (pagos y pos), espera ante 429 (la copia de pos solo corre en pruebas), aviso de certificado (ARQ-08). Modelo a copiar: `fiscal/servicio/rn23_contrato_test.go` | Medio | M | Bajo |
| 8 | B-108 | Código y rutas sin uso: 18 funciones que el programa no alcanza, 7 que solo usan las pruebas, y rutas sin pantalla (`mas-usados`, `resumen-ventas`, `disenos`, baja de categoría, restaurar renglón) (ARQ-10, CAT2-3, API-02; sigue B13). Las rutas, preguntarlas antes (decisión 3) | Medio | S/M | Bajo |
| 9 | B-109 | Un tipo de error común y una sola función que responda fallos HTTP. Hoy hay 6 tipos `Error` iguales, 12 traductores, y un código que nadie mapea cae en 409 (GO-06) | Medio | M | Bajo-medio |
| 10 | B-104b | Partir `run()` (676 líneas, unas 76 conexiones a mano) en una función por módulo, y sacar de ahí las reglas chicas que quedaron adentro (MOD-08, ARQ-11, GO-08) | Alto | M | Medio: el orden importa |
| 11 | B-110 | Ayudas de prueba comunes (`postest`): hoy la base de prueba se abre a mano 147 veces y hay 59 `INSERT INTO venta` sueltos; una columna nueva rompe decenas (GO-07) | Medio | M-L | Bajo |
| 12 | B-111 | Ayudas chicas repetidas (`soloDigitos` 7 copias, lectura del `{id}` de 4 formas, escritura atómica 5 veces) y listados SQL con el mismo bucle 177 veces, 9 de ellos cerrando a mano (GO-11, GO-12) | Bajo | S-M | Bajo |
| 13 | B-112 | Un `shared/medios` con los medios de pago: hoy el texto `"TARJETA"` está suelto en 5 módulos y el nombre visible en 6 funciones (ARQ, tabla «agregar o quitar») | Medio | M | Bajo |
| 14 | B-113 | Partir los puertos gigantes al tocar cada tema: `Repositorio` de catálogo 159 métodos, contabilidad 97, pagos 75. `PagosQR` (32), antes de sumar otra terminal (MOD-09, GO-05) | Medio | M c/u | Medio |
| 15 | B-101b | SQL de `fiscal/servicio` a los adaptadores; un solo dueño que escriba `pago.id_externo` y el estado del cobro recibido; «ya facturado» en vistas, como las de las migraciones 0119 y 0125 (ARQ-09, ARCA-06, MOD-01 b, MOD-02, GO-13; sigue B12) | Alto | M | **Alto: decide facturas.** Solo con pruebas previas y después de instalar |
| 16 | B-102b / B-114 | Unir los dos motores de cobro, con B-102a y B-103 en verde. Partir las funciones enormes de plata (`CobrarTicket` 405 líneas, `cobrarEnTx` 322, `RegistrarDevolucion` 269) y las firmas largas, solo cuando haya que tocarlas (ARQ-07, GO-09, GO-10) | Alto | L | **Alto** sin red de pruebas |

### Qué se puede agregar o quitar sin romper nada

| Si querés… | ¿Se puede? | Qué hay que tocar |
| :-- | :-- | :-- |
| Cambiar un proveedor externo (Mercado Pago, ARCA, Drive, Gemini, códigos, impresora) | **Sí** | Un adaptador y un archivo de `cmd/server` |
| Apagar la IA, las fuentes de códigos, Point, el cobro integrado o Drive | **Sí**, con una llave o desconectando; la caja sigue | Nada |
| Sacar `compras_ia` entero | **Sí** | `main.go`, `llmclave.go`, permisos |
| Separar `backups` o `hardware` | Con trabajo acotado | Adaptadores de impresora, Cierre Z, diagnóstico |
| Sacar `ofertas` | La lógica sí; sus tablas no | `pos` lee `oferta` en cada renglón y hay triggers |
| Agregar una función dentro de un módulo | Sí, con costo | `main.go`, el `Repositorio` del módulo y la tabla de permisos |
| Agregar un medio de pago | Con cuidado | Textos sueltos en 5 módulos (B-112) |
| Cambiar cómo se cobra con Mercado Pago | Con cuidado | Dos motores (B-102) |
| Separar `pos`, `pagos`, `contabilidad` o `fiscal` | **No** | En la base son casi un solo módulo |
| Cortar todo Mercado Pago con una sola llave | **No existe** | B-072 |

### Patrones de Go: lo que está bien

No hay `init()`, ni `fmt.Print`, ni SQL armado con datos del usuario. Toda salida a red tiene plazo y tope de tamaño. Toda transacción pasa por un único ayudante con vuelta atrás. Los errores se envuelven bien (1.181 `%w`). Las 17 tareas de fondo tienen dueño y cierre. Los puertos están del lado que los usa. Ningún `TODO` ni `FIXME`. Lo que falla: B-028, B-054, B-055 y B-056.

### Consistencia de la API

El contrato entre pantalla y backend está **sano**: de 430 rutas, ninguna llamada a una ruta que no exista, ningún método cruzado, los 13 mensajes de WebSocket con oyente, los estados de las cuatro máquinas letra por letra, y las 15 entradas que piden `clave_solicitud` la reciben. El backend rechaza los campos desconocidos. Lo que queda: B-023, B-058 a B-062, y las rutas sin pantalla de B-108. No existe una prueba que compare las rutas del backend con las que llama la pantalla: hoy ese cruce es manual.

### Consistencia de los documentos

Ninguna regla de plata, facturación o caja contradice al código en lo comprobado. Las 26 RN tienen código y pruebas que las citan; versiones, direcciones, plazos y AAD de CLAUDE.md coinciden. Lo que queda es prolijidad: B-053, B-064 a B-071.

### Rendimiento

El camino de escaneo, búsqueda y cobro está bien y dentro del presupuesto. Lo que se degrada con los meses: B-005, B-006, B-016, B-017 y B-018.

| Medida | Valor | Presupuesto |
| :-- | :-- | :-- |
| Búsqueda por nombre, 4.000 productos | 14–22 ms | < 50 ms |
| Búsqueda tolerante | 30–44 ms (justo: medir en la PC del local) | < 50 ms |
| Escaneo / cobro de 50 ítems | 8–11 ms / 10–34 ms (medición del 16/12, no repetida) | < 300 ms |
| Memoria con ticket de 50 | 73 MB (ídem) | ≤ 100 MB |
| Resumen de un turno | 2–3 ms | < 10 ms |
| Cierre Z con 90 cobros sueltos | 8,3 s | — |
| Informe de 366 días | 8 s, 361 MB | ≤ 100 MB |
| Copia del Cierre Z (base de 149 MB) | 5,2 s, pico 157 MB | ≤ 100 MB |

Medido con una base inventada de 2 años, en una máquina más rápida que la del local. No reemplaza la medición en la PC real.

---

## 7. Seguridad

**No hay nada crítico ni alto.** No se vieron secretos en el repositorio, en su historial ni en los registros revisados.

**Lo que está bien:**
- **Cifrado:** AES-256-GCM con número al azar por cifrado y un contexto (AAD) por secreto. Clave de datos `0600`. Argon2id para PIN y frase, comparación en tiempo constante.
- **PIN y auditoría:** todas las filas de RN-21 que piden PIN pasan por `RequierePIN`. El código de auditoría de cada fila «sin PIN» existe y se usa. Único hueco: B-027. `POST /api/catalogo/aumento` sin PIN es conforme a RN-21.
- **Rol:** se resuelve en el servidor en cada pedido. Las 427 rutas están clasificadas, con prueba en las dos direcciones. El filtro saca los costos de toda respuesta al Cajero.
- **Sesión y red:** token de 256 bits (en la base solo su hash), cookie `HttpOnly` y `SameSite=Strict`, Host y Origin exactos, escucha solo en `127.0.0.1`.
- **Entrada de afuera:** fotos, boletas, backups y SVG con tope, tipo real y lista blanca. SQL siempre con parámetros. Descargas con lista cerrada de servidores.
- **Instalación:** usuario propio sin shell, carpetas `0700`; `POS_ARCA` nunca pasa a producción solo.
- **Tauri:** sin permisos ni comandos propios.
- **Hardware:** un nombre de producto no puede meter comandos en la impresora; el cajón pide PIN o permiso y queda auditado.

**Hallazgos:** B-021 y B-022 (Medios), B-024 (cambio decidido), B-027, B-028, B-036, B-038, B-039, B-040 y B-041 (Bajos).

**Lo que más pesa en el día a día no es un error:** después de prender la PC, quien esté frente a la caja opera como «Dueño sin verificar» y puede, sin PIN, hacer un aumento masivo (también bajar precios), cargar y anular compras, y ver costos, rentabilidad y auditoría. Así lo decide el ADR 0133. Es la decisión 6.

**Observaciones:** `pos.service` no tiene endurecimiento de systemd; el token de sesión no vence; en el plan B (Chromium en kiosco) la consola del navegador está disponible y facilita B-022.

**Sin comprobar:** qué llevan los mensajes de `/ws` cuando opera un Cajero (no pasan por el filtro de costos); si quien pueda editar `config/ia.json` puede mandar la clave de la IA a otra dirección.

Android va al anexo A.

---

## 8. Pruebas

### Calidad

**Las pruebas que hay son buenas.** Se rompió el código a propósito en 15 lugares de plata y las 15 roturas se detectaron: redondeo, prorrateo, orden FIFO de las deudas, volver a facturar un cargo, tope de Consumidor Final, número guardado antes de pedir el CAE, índice único del pago externo, referencia y clave de Mercado Pago, transiciones del intento, idempotencia de la emisión y de la facturación, y liberación del número.

Único matiz: sacar el índice único del pago externo lo detecta **solo** una prueba que mira que el índice exista; ninguna intenta guardar dos veces el mismo pago.

### Huecos

- Tarjeta a mano sin control de lotes, que es lo que corre en el local (B-019).
- Fotos de internet (B-020).
- La red contra salir a internet cubre solo `cmd/server` (B-057).
- Los falsos de Mercado Pago no paginan, no simulan devoluciones en la búsqueda ni el rechazo por clave repetida; el de ARCA no limita la fecha ni compara el monto de la Nota de Crédito (B-033).
- No hay tabla de casos común a los dos motores de cobro (B-102).
- De 102 CP, 5 no figuran en ninguna prueba: CP-99 (B-019) y cuatro diferidos o de Android (CP-03, 14, 18, 27).
- Tres pruebas usan una espera fija para cruzar dos pedidos: si no se cruzan, dan verde sin probar nada (`pos/servicio/devolver_partes_dudas_test.go:55` y otras dos). Sin comprobar.

### Pruebas en rojo, por paquete

Las 14 son pruebas atrasadas, no errores del código, según los agentes. 12 ya fallan en el último commit; 2 son de los cambios sin commitear.

| Paquete | Prueba | Causa | ¿En `HEAD`? |
| :-- | :-- | :-- | :-: |
| `contabilidad/dominio` | `TestValidarCobroVenta_TarjetaIntegradaYManual_RF06_RN12` | Exige rechazar tarjeta sin lote; desde el ADR 0132 se acepta | Sí |
| `hardware/dominio` | `TestRenglonesOferta` | Espera 32 letras donde entran 31; lo impreso está bien | Sí |
| `shared/atajos` | `TestPorDefecto_Catalogo`, `TestCatalogo_Seccion5`, `TestRutaTeclado_Forma` | Cambió la descripción del atajo `justo` | Sí |
| `shared/configuracion` | `TestAvisoRetiro_GuardarOtraLlaveNoLoPierde` | La huella no coincide; causa probable, el PIN una sola vez | Sí |
| `shared/flags` | `TestCatalogo_RNF10`, `TestFeatures_StructCoincideCon105` | `controlar_lotes` editable y fuera de la lista de 10.5 | Sí |
| `shared/flags` | `TestFeaturesRepo` | `supermercados` en `true` y la prueba espera `false` | No |
| `shared/usuarios` | `TestHTTPUsuarios_AltaErrores`, `TestHTTPUsuarios_BajaYPIN` | Esperan «falta el PIN» después de un PIN bueno; el Dueño queda verificado (ADR 0133). El control sigue: con un Cajero da 409 | Sí |
| `ofertas/servicio` | `TestEditarActivaBajoPiso` | Mismo motivo probable (ADR 0133) | Sí |
| `migrations` | `TestCatalogo_Columnas` | `producto` tiene 33 columnas (se sumó `vence_el`, migración 0127) | Sí |
| `catalogo/adaptadores/http` | `TestHTTP_FotoSugerida_ProductoGuardado_RF12` | La respuesta trae `opciones` nuevas | No |

`cmd/server` no se corrió entero: puede tener más. Las de Vitest (al menos 3) están en el informe del frontend.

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




---

## 9. Seguimiento de la auditoría del 2026-12-22

**Resumen:** el crítico, los 4 altos y los 18 medios están corregidos. De los 17 bajos, 13 corregidos y 4 siguen.

| Ítem | Estado hoy | Evidencia |
| :-- | :-- | :-- |
| **C1** Dos Facturas C por un cobro de deuda | Corregido | `Alt+W` vincula en su transacción; `planCC` no factura lo ya facturado (`fiscal/servicio/facturacion.go:44`) |
| **A1** Restaurar volvía a facturar | Corregido | `cmd/server/restaurarbackup_fiscal.go` pausa la automática y detiene lo pendiente sin número |
| **A2** Disco lleno al restaurar | Corregido | `backups/paquete.go`: `Sync`, error real, lo anterior queda en `.rollback` |
| **A3** PC apagada más de 24 h | Corregido | `pagos/servicio/cobros_recibidos.go:322-335` (hasta 30 días) |
| **A4** Orden de arranque | Corregido | `cmd/server/main.go:228` toma el puerto primero |
| **M1** Point sin red dice «venció» | Corregido | `pos/servicio/cobro_point.go` (`cerrarSinSaber`) |
| **M2** Más de 150 pagos | Corregido, queda un resto | B-029 |
| **M3** Devolución repetida | Corregido | `clave_solicitud` única (migración 0067) |
| **M4** Reintegro a una sola cuenta | Corregido | `contabilidad/dominio/devolucion_cuentas.go:23` |
| **M5** Venta con ítems a $0 y recargo | Corregido | `pos/dominio/devolucion.go:127-134` |
| **M6** Anular compra de un producto agrupado | Corregido | `catalogo/servicio/compras_anular.go:55`, con pruebas |
| **M7** Costo sin impuestos al Cajero | Corregido | `shared/permisos/filtro.go:13-19` |
| **M8** Cambio de impuesto mueve el costo | Corregido | `catalogo/servicio/impuestos_compra.go:254` |
| **M9** Carrera del bloqueo por PIN | Corregido | `shared/usuarios/bloqueo.go`, con prueba en paralelo |
| **M10** No restaura con base dañada | Corregido | `cmd/server/restaurarbackup.go:168-236` |
| **M11** Copia sin cifrar tras fallar | Corregido | Limpieza al fallar y al arrancar |
| **M12** `actualizar.sh` mata al controlador | Corregido | Manda `FIN` y espera |
| **M13** Reenviar un cobro recibido rechazado | Corregido | `TopeDeComprobante` |
| **M14** Conciliación «sin comprobante» falsa | Corregido | `fiscal/adaptadores/sqlite/conciliacion.go:26-31` |
| **M15** Aviso mensual de restauración | Corregido | `cmd/server/main.go:733` |
| **M16** Lista de corredor larga | Corregido | `config/ia.json`, aviso de respuesta cortada. La boleta no lo tiene: B-045 |
| **M17** Asistente «no hubo cobros» | Corregido | `compras_ia/adaptadores/herramientas/pagos.go:45` |
| **M18** Dos transferencias iguales | Corregido | `transferencia_a_elegir` (ADR 0084). Falta que sea solo del Dueño: B-024 |
| **B1**, **B2**, **B3**, **B4**, **B5**, **B6**, **B7**, **B8**, **B9**, **B10**, **B17** | Corregidos | Ver los entregables por tema |
| **B11** Informe de un año en memoria | Sigue, ahora medido | B-016 (Medio) |
| **B12** SQL dentro de `fiscal/servicio` | Sigue | B-101 |
| **B13** Código que solo usan las pruebas | Sigue | B-108 |
| **B14** Límites de módulos sin controlar | Corregido | `modulos_test.go` cubre los 9 módulos |
| **B15** El asistente recorta los totales | Corregido en ventas; aparece igual en compras | B-046 |
| **B16** Plazo de 5 s por impresión | Sigue, sin medir | Necesita la impresora real |
| Duda: pago pendiente aprobado más tarde | Sigue abierta | Sección 4, S4 |
| Duda: el reloj retrocede en un turno | Confirmada | B-008 |

El archivo `docs/auditorias/detalle.md` que citaba el encargo no existe.

---

## 10. Decisiones que son del Dueño

**Ya decidido (2026-12-26), no es pregunta:** elegir a qué cobro corresponde una transferencia pasa a ser solo del Dueño (B-024).

1. **Cliente identificado en una venta chica (B-001).** Opciones: (a) guardar y validar el receptor aunque la venta esté bajo el tope, con ADR nuevo; (b) sacar el botón «Identificar cliente» bajo el tope. *Recomendación: (b) ya, para que la pantalla no prometa de más, y (a) como arreglo de fondo.*
2. **«Facturar» a mano un cobro recibido (B-007).** ¿Consulta antes a Mercado Pago si se devolvió? *Recomendación: sí; pide ajustar el ADR 0114.*
3. **Rutas sin pantalla (B-108).** Opciones por cada una: sumar el control o sacar la ruta. *Recomendación: sacar las duplicadas (`resumen-ventas`, `mas-usados`, `disenos`); dejar «restaurar renglón» y la baja de categoría hasta decidir si se quieren en pantalla. Tener en cuenta que Android usa la misma API.*
4. **Llaves de `features.json` que no hacen nada (B-053).** Opciones: conectarlas o sacarlas del archivo y del maestro 10.5 (lleva propuesta). *Recomendación: conectar las cuatro de avisos y PIN; decir en 10.5 cuáles son solo de archivo.*
5. **Una sola llave que corte todo Mercado Pago (B-072).** *Recomendación: no hace falta; aclarar el texto de la llave.*
6. **«Dueño sin verificar» al prender la PC.** Opciones: (a) dejarlo como está (ADR 0133); (b) que la caja arranque pidiendo quién opera; (c) que la verificación venza a los N minutos sin uso. *Recomendación de la auditoría de seguridad: (b) o (c).*
7. **Bloqueo del PIN (B-022).** ¿Bloqueo que crece, aviso en «Hoy» y PIN del Dueño de 6 dígitos? *Recomendación: sí a las dos primeras; los 6 dígitos, a tu criterio.*
8. **Actualizaciones (B-021).** Opciones: (a) siempre por pendrive y rechazar direcciones web; (b) exigir la suma escrita a mano; (c) firmar el paquete. *Recomendación: rechazar `http://` y (b) ahora; (c) antes de Android.*
9. **Copia del Cierre Z (B-017).** Opciones: (a) hacerla después de responder el Z; (b) cambiar el formato para no armarla en memoria. *Recomendación: (a), que no toca el formato. Aparte, decidir cuántas copias locales se guardan.*
10. **Descuento global cuando después se quitan renglones.** Hoy el descuento queda fijo en pesos y pasa a ser un porcentaje mayor. Opciones: anularlo, recalcularlo o dejarlo. *Los entregables no recomiendan; lo anotan para decidir.*
11. **Rutas de «Se acabó» (B-065).** ¿Pasan a solo Dueño? *Recomendación: sí, ya no tienen pantalla para el Cajero.*
12. **Motivo del ajuste de stock (B-064).** Opciones: aceptar vacío o dejar escrito que queda «Conteo». *Recomendación: dejarlo escrito.*
13. **Dos correcciones de texto al maestro (B-067, B-068):** RN-10 (cola también por tipo) y el redondeo por defecto de 10.5. *Recomendación: aprobar las dos propuestas.*
14. **ADR 0126, punto 4 (`saldo_ya_facturado`):** el propio ADR dice que falta tu confirmación.
15. **Modelos de cartel y etiqueta sin PIN:** ¿cuentan como «configuración» de RN-21? *Recomendación de seguridad: dejarlos como están.*
16. **Plan de tareas (B-069).** Opciones: tildarlo o marcarlo como histórico. *Recomendación: marcarlo histórico y decir dónde se sigue.*
17. **Operaciones repetidas (B-061).** ¿Mostrar «ya estaba registrada» en anulación de cobro y corrección de deuda? *Recomendación: sí en esas dos; el resto, dejarlo.*
18. **Integrar la rama.** 435 commits adelante de `main` y 146 archivos sin commitear. *Recomendación: suite en verde, commitear e integrar antes de instalar.*

---

## 11. Lo que no se revisó o no se pudo comprobar

**No se probó nada contra** ARCA real, Mercado Pago real, Google Drive, Gemini ni la impresora.

- **Suites completas:** ningún agente corrió `make test`, `make lint`, `make test-race` ni la e2e enteras. `cmd/server` no se corrió entero.
- **Mercado Pago:** el contrato vigente de Orders, Point y `payments/search` contra la documentación oficial (la herramienta no estuvo disponible). Point y transferencia en la baja de cuenta con cobro abierto.
- **ARCA:** el manual vigente de WSFEv1; el servidor de producción; el QR escaneado en papel; `cmd/server/homologacion.go` completo; conciliación y exportación mensual.
- **B-001:** no se armó una prueba hasta el CAE ni se recorrió la pantalla.
- **B-002:** el detalle de la prueba que lo confirma no está en los entregables del backend.
- **Rendimiento:** tiempos en la PC real del local; importador, fotos, PDF de carteles, asistente; aumento masivo de 4.000 productos (mientras corre no se puede escanear: sin medir).
- **Seguridad:** la revisión por unidades con segundo chequeo; dependencias contra una base de fallas; la cadena completa hasta la auditoría de cada fila «sin PIN»; `restaurar.sh`, `volver-atras.sh`, `primer-arranque.sh` línea por línea; los mensajes de `/ws` uno por uno.
- **Catálogo e IA:** `catalogo/dominio/importador.go` a fondo; búsqueda a fondo; `compras_ia/adaptadores/falso`.
- **Contabilidad:** mermas, notas de turno, avisos de salud, resumen diario, impresión de los cierres.
- **Hardware:** la factura y los cierres impresos renglón por renglón; el plazo de 5 s con un cartel largo.
- **Documentos:** el maestro frase por frase; ADR 0001 a 0099; el modelo de datos 7.2 contra las migraciones.
- **Las 955 pruebas** una por una.

**Sospechas que quedaron sin comprobar** (además de las de las secciones 4 y 5):
- Una transferencia en «Buscar de nuevo» (hasta 12 h) podría facturarse a Consumidor Final en el Z antes de confirmarla. No se vio doble factura posible.
- Por la API, lote «12» y « 12» serían dos lotes en un cobro de cuenta con tarjeta.
- Una oferta de grupo se lee y se guarda en dos transacciones: un producto sumado justo en el medio no entraría.
- Descuento global fijo más una oferta que aparece después podría dejar el total en cero; el cobro lo rechazaría.
- Si el reloj retrocede, los eventos pendientes del outbox esperan hasta que el reloj los alcance.
- Si una versión nueva levanta y falla dentro de los 60 s, podría emitir algo que la base restaurada no conoce.
- La exportación a la balanza corre en el carril de la caja: si su carpeta es de red y se cuelga, podría demorar el cajón y el ticket.
- Tres tablas (`compra_pedido_cambio`, `lectura_boleta_resultado`, `lectura_lista_resultado`) que nadie lee; pueden ser registro a propósito.
- El arranque no corre un chequeo rápido de la base: un daño en una zona poco usada se descubre tarde.

**Contradicciones entre entregables y cómo se resolvieron:**
- Gravedad de la suite en rojo: Alto (pruebas), Medio (cuenta y cierre), Bajo (datos, seguridad). Quedó Alto de proceso, como un solo hallazgo (B-003).
- SEG-01, GO-01, REN-001 y REN-002: los agentes decían Medio o Alto; la verificación los bajó (Bajo, Bajo, Medio, Medio). Gana la verificación.
- La verificación cita `fiscal/servicio/facturacion_cobro.go:111`; la línea es la `:101`. Corregido acá.
- Cantidad de conexiones a mano en `main.go`: 63, 76 o 99 según cómo se cuente. No cambia la conclusión.

**Sin resolver:** ninguna.

**Quedaron copias temporales fuera del repo** (`/tmp/verif-36PC` y dos en el scratchpad de la sesión): los agentes no las borraron porque `rm -rf` está bloqueado.

---

## Anexo A — Para cuando llegue Android

Sin gravedad ni prioridad. Hoy casi todo lo que protege depende de que el backend escuche solo en `127.0.0.1`. Al abrirlo a otra red, eso deja de alcanzar.

**Ya está listo:** todas las funciones salen por HTTP y `/ws`; sesión por dispositivo; permisos aplicados en el servidor; la pantalla no usa funciones propias de Tauri.

| Supuesto de hoy | Qué hay que hacer antes |
| :-- | :-- |
| Escucha solo en `127.0.0.1` y acepta un solo origen (`shared/config/config.go:167`, `shared/servidor/origen.go:24`) | Lista cerrada de Host y Origin; nunca «cualquiera» |
| HTTP sin cifrar y cookie sin `Secure` | HTTPS y cookie con `Secure` |
| «Emparejar» es público y solo pide el PIN | Código de un solo uso que muestre la caja, además del PIN |
| `POST /api/dueno/pin` es público mientras no haya PIN | Dejarlo solo para la PC |
| Un solo dispositivo; emparejar pisa el anterior | Varios dispositivos, con lista y «desvincular» |
| Token sin vencimiento | Vencimiento por falta de uso |
| «Dueño verificado» hasta reiniciar | Vencimiento corto en móviles |
| Un dispositivo nuevo arranca como «Dueño sin verificar» | Elegir operador al emparejar; por defecto, el rol más bajo |
| `/ws` manda todo a quien esté conectado, sin filtro de costos | Revisar cada mensaje antes de sumar un segundo dispositivo |
| Sin tope de pedidos por dispositivo | Tope simple |
| Parte del estado vive en el navegador de cada pantalla | No pasa de un dispositivo a otro |
| Un solo turno abierto | Evaluar si alcanza con varias cajas |

Además: las rutas sin pantalla (B-108) y las validaciones que hoy frena solo la pantalla (B-043, B-049) pesan más cuando haya otra pantalla usando la misma API. Los RF y CP sin prueba que son de esta fase: RF-23, 42, 78, 79 y CP-14, 18, 27.

## Anexo B — Índice de entregables

| Archivo | Qué trae |
| :-- | :-- |
| `docs/auditoria/backend/verificacion.md` | Volvió a comprobar 13 puntos; fija las gravedades. **Manda** |
| `docs/auditoria/backend/arca.md` | Los 16 puntos de ARCA, la respuesta de producción y los pasos del Dueño |
| `docs/auditoria/backend/mercadopago.md` | Los 11 puntos, las dudas de contrato y la comparación de los dos motores |
| `docs/auditoria/backend/dinero-venta.md` | Dinero (todo bien) y venta y caja (alta rápida con oferta de grupo) |
| `docs/auditoria/backend/cuenta-cierre.md` | Cuenta corriente y Cierre Z (reloj que retrocede) |
| `docs/auditoria/backend/catalogo-ofertas-compras.md` | Catálogo, ofertas e IA: el asistente y las compras anuladas |
| `docs/auditoria/backend/catalogo-ia-huecos.md` | Segunda pasada: confirma 8 de 9 sospechas de la anterior |
| `docs/auditoria/backend/datos-backups-arranque.md` | Base, outbox, backups, arranque y caminos de falla |
| `docs/auditoria/backend/seguridad-hardware.md` | Seguridad del backend e impresora |
| `docs/auditoria/backend/rendimiento.md` | Mediciones con una base inventada de 2 años |
| `docs/auditoria/backend/pruebas.md` | Las 14 pruebas en rojo, 15 mutaciones y los huecos |
| `docs/auditoria/backend/arquitectura-consistencia.md` | Lo que se ve comparando módulos: reglas y motores repetidos |
| `docs/auditoria/backend/modularidad-acoplamiento.md` | Quién lee tablas de quién; qué se puede sacar |
| `docs/auditoria/backend/patrones-buenas-practicas.md` | Patrones de Go: qué está bien y 14 puntos a mejorar |
| `docs/auditoria/consistencia-api.md` | Cruce de las 430 rutas contra la pantalla |
| `docs/auditoria/consistencia-documentos.md` | CLAUDE.md, maestro y ADR contra el código; las 26 RN |
| `docs/auditoria/seguridad-transversal.md` | Seguridad de punta a punta y lo que cambia con Android |
| `docs/auditorias/2026-12-22-backend.md` | La auditoría anterior |

---

## Seguimiento de la corrección (auditoría del 2026-12-26)

El registro completo está en `AVANCE.md`. «Sin commit» quiere decir que el cambio está en el árbol y espera que el Dueño pida el commit.

| ID | Estado | Fecha | Commit | Qué se hizo |
| :-- | :-- | :-- | :-- | :-- |
| B-003 | Corregido | 2026-12-26 | sin commit | Las 28 pruebas de Go atrasadas se pusieron al día con los ADR 0132, 0133 y 0135; ninguna era un error del código. `go test ./...`: 92 paquetes en verde. |
| B-019 | Corregido | 2026-12-26 | sin commit | Prueba nueva `backend/cmd/server/tarjeta_sin_lotes_test.go` (CP-99, con el cableado real de `controlar_lotes`). |
| B-020 | Corregido | 2026-12-26 | sin commit | 21 pruebas nuevas de las fotos de internet (ADR 0135) en 4 archivos; comprobadas rompiendo 19 condiciones en una copia. |
| B-023 | Corregido | 2026-12-26 | sin commit | La salida de cada cobro lleva `factura_pedida` (pedida a mano o en cola por el Cierre Z). Prueba: `backend/internal/pagos/adaptadores/http/factura_pedida_test.go`. |
| B-004 | Corregido | 2026-12-26 | sin commit | El aviso `PENDIENTE_CAE` cuenta lo trabado sin los rechazados (`ContarTrabadasCAE`) y dice «Hay N facturas trabadas.», sin «hace más de 24 h». Pruebas en `contabilidad/dominio/salud_test.go`, `contabilidad/servicio/salud_test.go` y `cmd/server/salud_test.go`. |
| B-015 | Corregido | 2026-12-26 | sin commit | «Facturación pendiente» lista el pedido de factura de un cobro recibido sin venta (`cobro_recibido_id`), y la falta de punto de venta avisa en el acto (N-12). Prueba: `fiscal/servicio/pendientes_cobro_recibido_test.go`. |
| B-002 | Corregido | 2026-12-26 | sin commit | Arreglo en la pantalla (ver F-002): la clave del pedido de la nota de crédito se guarda fuera de la memoria y se repite. El backend ya devolvía la primera con la misma clave. |
| B-007 | Corregido | 2026-12-26 | sin commit | «Facturar» a mano consulta a Mercado Pago por la devolución, después del PIN y fuera de la transacción (decisión D18; enmienda del ADR 0114 y regla de Red). Sin respuesta: duda nueva `sin_comprobar`. Prueba: `pagos/servicio/facturar_a_mano_devolucion_test.go`. Revisor de pagos: la consulta va sin filtro de estado (un pago devuelto entero deja de estar «approved» y no aparecía) y vuelve a preguntar aunque ya haya una parte devuelta. Queda N-08 (por cuánto sale con devolución parcial): decisión D20. |
| B-001 | Corregido | 2026-12-27 | sin commit | El receptor que llega al abrir el cobro se valida y se guarda también bajo el tope; uno solo por venta (decisión D1, ADR 0137). Pruebas: `pos/servicio/apertura_cobro_b001_test.go`, `fiscal/dominio/politica_receptor_bajo_tope_test.go`, `frontend/e2e/receptor-venta-chica.spec.ts`. Revisor fiscal: al reabrir el cobro (QR vencido, cancelado o pasado a mano) el documento guardado se conserva. |
| B-014 | Corregido | 2026-12-27 | sin commit | Solo documentos: CUIL tipo 86, cómo cargar el cliente y mirar cada comprobante (`docs/tareas/T-PC3-10/persona.md`); el runbook de producción pide el chequeo de la caja en homologación. |
| B-010 | Corregido | 2026-12-27 | sin commit | El asistente saca las compras anuladas antes de contar, sumar y recortar (`comprasVigentes`). Pruebas en `compras_ia/adaptadores/herramientas/herramientas_test.go`. |
| B-012 | Corregido | 2026-12-27 | sin commit | Aplicar precios de una compra a dos productos del mismo grupo con precios distintos da 409 `precios_de_grupo_distintos` y nombra los dos; no cambia nada. Prueba: `TestHTTP_Compra_AplicarPrecios_MismoGrupo_B012`. |
| B-011 | Corregido | 2026-12-27 | sin commit | El alta rápida en caja aplica las ofertas como los otros caminos (`pos/servicio/ticket.go`). Prueba: `cmd/server/ofertas_alta_rapida_test.go`. |
| B-008 | Corregido | 2026-12-27 | sin commit | Con N-07 y la decisión D7 (a). El turno suma todo lo suyo sin cortar por hora: vista previa, Z, X de ahora (pantalla y papel), reimpresión, lista de cierres y resumen del día. El X pedido «hasta» una hora sigue cortando. Aviso `HORA_POSTERIOR_EN_TURNO` en la vista previa del Z y en Hoy; no frena. Pruebas `…_B008` en `contabilidad/servicio/cierres_test.go` y `dominio/salud_reloj_test.go`. Revisores de dinero y pagos: la lista de cierres y el X impreso se corrigieron después de su lectura. |
| B-009 | Corregido en parte | 2026-12-27 | sin commit | La frase tipeada se compara con la cargada antes de actualizar (3 intentos; si no coincide, no se actualiza nada). Si la guardada no se puede leer, avisa. Enmienda del ADR 0027. **Falta decidir:** pedirla dos veces cuando no hay frase cargada (cambia el punto 2 del ADR 0027). Pruebas `TestActualizarGuardia_…_B009` en `cmd/server/actualizacion_test.go`. |
| B-024 | Corregido | 2026-12-27 | sin commit | `POST /api/transferencias-a-elegir/{pago}` vedada al Cajero y con PIN del Dueño (vacío con el Dueño verificado); la auditoría guarda quién autorizó. Enmienda del ADR 0084 y propuesta 0158 para RN-21 (espera aprobación). Pruebas en `pagos/servicio`, `pagos/adaptadores/http` y `shared/permisos`. Queda una decisión: N-37 («No es venta» sin PIN suelta la elección). |
| B-013 | Corregido | 2026-12-27 | sin commit | El aviso de venta cruzada simula sumar el complemento en una copia del ticket y anuncia lo que de verdad se paga de menos, contando ofertas de precio, por cantidad y combos; si la cruzada no entraría, no avisa. Pruebas `TestAvisoCruzada_AhorroReal_B013`. El revisor de dinero encontró dos casos más (cantidad y combo), corregidos. El mismo cálculo en «te falta una» queda anotado (N-38). |
| B-005 | Corregido | 2026-12-27 | sin commit | Con N-10. La búsqueda de «venta a mano con otro monto» usa el índice por hora que ya existía (sin migración) y la última recuperación se lee una vez por cierre. Cierre Z con 90 cobros sueltos, base de 2 años: 3,1 s → 0,1 s (con B-006). Pruebas `…_B005` y `…_N10` en `pagos/servicio/rendimiento_cierre_test.go`. |
| B-006 | Corregido en parte | 2026-12-27 | sin commit | Decisión D12 (a): sin tope. Migración 0129 (índice de cobros que esperan). El Z lee, dentro de su transacción, solo lo que puede facturar: 245 ms y 97 MB → 11–16 ms y 0 MB. La vista previa ya no lee los unidos a una venta (97 → 59 MB). **Queda igual** la lista de la pantalla: trae todos los pendientes viejos (10.825 filas en la base inventada) después de cada cobro; achicarla es la opción (b), que cambia el ADR 0114. Pruebas `…_B006`. Tras los revisores: la vista previa del Z lee solo los «A revisar» sueltos (95 → 60 MB) y la primera página de la lista usa el índice nuevo `cobro_recibido_fecha` (35–85 → 1,7 ms). |
| B-016 | Corregido | 2026-12-27 | sin commit | Informe, rentabilidad y mapa leen las ventas por tramos de 15 días y las suman; mismo resultado (prueba que lo compara con la lectura entera). Un año: pico de memoria 330 → 49 MB (informe) y 344 → 53 MB (rentabilidad). El tiempo no cambia. Prueba `TestInformeYRentabilidad_PorTramos_IgualQueTodoJunto_B016`. |
| B-017 | Corregido en parte | 2026-12-27 | sin commit | Decisión D13 (a): solo memoria, sin cambiar el formato. El paquete se junta en bloques y se cifra en el mismo lugar: memoria pedida 91,6 → 48,7 MB (paquete de 23 MB). **Queda igual:** el Z espera la copia (1,6 s acá) y las copias locales no se rotan (falta que el Dueño diga cuántas guardar). Prueba `TestCrearConClave_MemoriaAcotada_B017`. |
| B-018 | Corregido | 2026-12-27 | sin commit | Las siete consultas dejaron de recorrer el outbox o los comprobantes: tres repiten la condición del índice de eventos sin procesar, `LeerNC` parte el `OR` en dos búsquedas y la migración 0130 suma dos índices parciales para el tope de un pedido de factura. De 19–83 ms a menos de 1 ms. Pruebas de plan `…_B018` en cuatro paquetes, con la ayuda `shared/db/dbtest`. |
| B-021 | Corregido en parte | 2026-12-27 | sin commit | Con N-06 y la decisión D8 (a). `actualizar.sh` baja solo por `https://`, la suma de un paquete bajado se escribe a mano (`--sha256`), no ejecuta nada del paquete ni toca `releases/<versión>` antes del PIN, y muestra versión y suma antes de pedirlo. Prueba `test_actualizar_no_confia_en_el_paquete` (`scripts/mint/instalacion_test.sh`). Enmienda del ADR 0027. **Falta:** la firma del paquete (D8 b): esquema escrito en el ADR 0138, en estado «propuesta», sin programar. |
| B-022 | Corregido en parte | 2026-12-27 | sin commit | Decisión D14. El bloqueo crece con los bloqueos de las últimas 24 horas (5 min, 15 min, 1 h) y «Hoy» avisa `PIN_BLOQUEADO` con los nombres. Los dos contadores del ADR 0052 siguen igual (decisión). Pruebas `…_B022` en `shared/usuarios` y `contabilidad/servicio`. Enmienda del ADR 0052. **Sin tocar:** los 6 dígitos del PIN (sin contestar). |
| B-027 | Corregido | 2026-12-27 | sin commit | Reimprimir el comprobante de un cobro de cuenta audita `COBRO_CC_REIMPRESO` (sin PIN). Prueba `TestReimprimirCobroCC_QuedaAuditado_B027`. |
| B-028 | Corregido | 2026-12-27 | sin commit | `main` pone el registro del servidor (filtro de secretos y formato) como registro global; las pruebas no lo ponen. Prueba `TestServidor_EntregaSuRegistroParaElGlobal_B028`. |
| B-036 | Corregido | 2026-12-27 | sin commit | El rechazo del Cierre Z que dice cuánto cambió el esperado queda auditado como `EFECTIVO_ESPERADO_VISTO`. El monto sigue en la respuesta: la pantalla lo usa. Prueba `TestCierreZ_ElRechazoPorEsperadoQuedaAuditado_B036`. |
| B-038 | No es error | 2026-12-27 | — | Riesgo aceptado en el ADR 0052. |
| B-039 | Corregido | 2026-12-27 | sin commit | El cliente de WSAA no sigue redirecciones, como el de WSFEv1. Prueba `TestClienteWSAA_NoSigueRedirecciones_B039`. |
| B-040 | Corregido | 2026-12-27 | sin commit | La API y el WebSocket rechazan lo que el navegador marca como venido de otra página (`Sec-Fetch-Site` distinto de `same-origin` y `none`). La cookie sigue siendo del host: otro servicio local todavía la recibiría si se abre en el mismo navegador (solo plan B). Prueba `TestProtegerOrigen_PedidoDeOtraPagina_B040`. |
| B-041 | Frenado | 2026-12-27 | — | Suma herramientas nuevas y un trabajo en el CI: espera que el Dueño lo apruebe. |
| B-025 | Corregido | 2026-12-27 | sin commit | No se da de baja una cuenta de cobro con un cobro abierto. Tampoco se desconecta ni se da de baja con un pago tardío sin anotar (ver B-031). |
| B-029 | Corregido | 2026-12-27 | sin commit | El tope de 5 s de la puesta al día de cobros recibidos corta recién cuando el avance supera los 5 min sobre lo ya leído. |
| B-030 | Corregido | 2026-12-27 | sin commit | Point: un rechazo al reenviar tras reiniciar pasa a «sin confirmar», como el QR. Tras un 429 sin reinicio sigue rechazando. |
| B-031 | Corregido | 2026-12-27 | sin commit | «Anotar» un pago tardío de una deuda consulta antes la orden: devuelto da 409 `pago_devuelto`; sin respuesta, 429 o token rechazado no anota; si la consulta no dice aprobado, `pago_no_confirmado`. Quitar Mercado Pago y dar de baja la cuenta se frenan con un pago tardío sin anotar. Toca plata: el revisor de pagos aprobó con observaciones. |
| B-032 | Corregido | 2026-12-27 | sin commit | Pasar a mano un QR de venta audita `COBRO_QR_PASADO_MANUAL` con el operador que lo pasó (QR y Point). |
| B-033 | Corregido en parte | 2026-12-27 | sin commit | Carrera del QR falso corregida (prueba con `-race`). Queda: las pruebas de contrato del falso contra el real. |
| B-034 | Corregido | 2026-12-27 | sin commit | Runbook de ARCA: cuenta también `intento_cobro_cc` y nombra `pos-server revisar-modo-arca`. Solo documentación. |
| B-035 | Corregido | 2026-12-27 | sin commit | Zona A de la Tanda 10. La bitácora no describe el cambio: confirmar antes del commit. |
| B-042 | Corregido | 2026-12-27 | sin commit | Un combo aceptado desde una sugerencia redondea al múltiplo: $3.350 y no $3.355. |
| B-043 | Corregido | 2026-12-27 | sin commit | El backend no acepta un vencimiento en un producto que controla stock y no tiene stock contado; con el control apagado, sí. |
| B-044 | Corregido en parte | 2026-12-27 | sin commit | Lista de corredor con proveedor «sin IVA»: la revisión compara el precio final y el costo que se muestra y guarda no cambia. Queda: lista leída con IVA y proveedor marcado «sin IVA» después (las variaciones salen con 21 % de más). |
| B-045 | Corregido | 2026-12-27 | sin commit | Boleta que llega cortada: aviso «Subila por partes o cargala a mano». El cupo se gasta como en las listas. |
| B-046 | Corregido | 2026-12-27 | sin commit | `compras_resumen`: totales primero y compras al final; no pierde el total con 40 proveedores o más. |
| B-047 | Corregido en parte | 2026-12-27 | sin commit | Asistente: un DNI o un teléfono con puntos, espacios, guiones o paréntesis se frena. Importes con `$`, «ARS», «pesos», `,dd` o terminados en `.000` pasan. Quedan frenados «10 200 300», «1,250,000» y listas tipo «200 300 1500». Un «1.250.000» sin `$` ni «pesos» se frena por parecer DNI: a mirar con el revisor. |
| B-048 | Corregido | 2026-12-27 | sin commit | Migración 0132: el índice de boleta única pasa a un trigger que no cuenta las anuladas. Una boleta anulada se puede volver a leer. No existe «des-anular». |
| B-049 | Frenado | 2026-12-27 | — | Decisión del Dueño: la revisión de la boleta deja cambiar el proveedor después de leer. Opciones: (a) cerrar como no error; (b) bloquear el selector y rechazar en la API como en las listas. |
| B-050 | Corregido | 2026-12-27 | sin commit | Oferta con ventas: se puede cambiar el título y acortar la fecha, comparando contra lo guardado, también con el producto dado de baja. |
| B-051 | Corregido | 2026-12-27 | sin commit | En el alta por código, la foto del supermercado se devuelve también con `no_encontrado`. |
| B-053 | Frenado | 2026-12-27 | — | Decisión del Dueño: cinco llaves de `features.json` no cambian nada y tres son reservas. Espera. |
| B-054 | Corregido | 2026-12-27 | sin commit | `db.EsUnico` y `db.EsRegla` en catálogo, pagos y ofertas; ningún error de SQLite se reconoce por texto fuera de `shared/db`. |
| B-055 | Corregido | 2026-12-27 | sin commit | Aviso en el registro en `cobro_point.go`. Sin prueba. |
| B-056 | Corregido | 2026-12-27 | sin commit | `seguirSiempre` vuelve a arrancar un proceso de fondo a los 5 s tras un pánico; atajo en el seguidor del QR, cobros de cuenta, fotos, EAN y condiciones IVA; el candado del intento se libera con `defer`. Sin prueba: la goroutine del alta de `ean.go` y `buscarFotos`. |
| B-057 | Corregido | 2026-12-27 | sin commit | Ayuda `shared/redpruebas` y `TestMain` en los 8 paquetes con clientes HTTP; ninguna prueba sale a un host real. La guarda cubre solo `http.DefaultTransport`. |
| B-058 | Corregido | 2026-12-27 | sin commit | `vencido: true` en `cobro` y en `ultimo_fallido`. |
| B-059 | Corregido | 2026-12-27 | sin commit | Solo `pin_bloqueado` bloquea el teclado del PIN (ver F-047). |
| B-060 | Corregido en parte | 2026-12-27 | sin commit | `saldo_centavos` en `GET /api/clientes/{id}/movimientos` y `refacturable_centavos` en `GET /api/ventas/{id}`; la pantalla ya los usa (F-041). Queda: la factura de un cobro recibido unido a la venta llega sin `pago_id`. Ver `docs/tareas/BACKEND-PENDIENTE.md`. |
| B-061 | Corregido | 2026-12-27 | sin commit | Backend sin cambios: 201 con clave nueva, 200 si se repite. La pantalla dice «ya estaba» (F-048). |
| B-062 | Corregido en parte | 2026-12-27 | sin commit | Carteles rechazan campos desconocidos y se agregaron cuatro comentarios. `sin_foto` no se unificó: 409 es precondición y 404 recurso que falta; la pantalla fija el 409. |
| B-063 | Corregido | 2026-12-27 | sin commit | Auditoría, diagnóstico, tope, `pago_pendiente.go` y `textos_etiqueta.go` usan `shared/reloj`; prueba `TestZonaAR_UnicaFuente` y un borde de 2009. |
| B-064 | Corregido | 2026-12-27 | sin commit | Nota en la propuesta 0149: la pantalla no pide motivo y manda «Conteo». Solo documentación. |
| B-065 | No es error | 2026-12-27 | — | Vedar al Cajero las rutas de «Se acabó» contradice RF-18 (sin PIN, con o sin turno) y CP-87. `shared/permisos/rutas.go` queda como estaba; la nota del ADR 0118 dice por qué. |
| B-066 | Corregido | 2026-12-27 | sin commit | Dos frases repetidas de `CLAUDE.md` quitadas; `AGENTS.md` regenerado con `generar.py`. |
| B-067 | Frenado | 2026-12-27 | — | Propuesta 0162 escrita (RN-10: la cola también por tipo de comprobante). Espera al Dueño. |
| B-068 | Frenado | 2026-12-27 | — | Propuesta 0163 escrita (redondeo por defecto de la instalación). Espera al Dueño. |
| B-069 | Corregido | 2026-12-27 | sin commit | Nota arriba del plan: es histórico. `cola_test.py` pasa. |
| B-070 | Corregido | 2026-12-27 | sin commit | Renglón del «Guardar» único en el CHANGELOG. |
| B-071 | Corregido | 2026-12-27 | sin commit | `trazabilidad.py` excluye `.claude`. |
| B-072 | Frenado | 2026-12-27 | — | El texto de la llave vive solo en la pantalla (`FlagsCobros.svelte:71`). Se corrige en el frontend. |
| N-16 | Corregido | 2026-12-27 | sin commit | Migración `0131_oferta_grupo_alta`, preventiva: hoy ningún camino crea un producto con el grupo ya puesto. No era un error del local. |
| N-17 | Corregido | 2026-12-27 | sin commit | Buscar fotos que faltan: si un supermercado falla y el otro contesta, el producto no cuenta como falla. |
| N-18 | Corregido | 2026-12-27 | sin commit | Al cortar por 5 fallas, el producto cuenta en «revisados». |
| N-19 | Corregido | 2026-12-27 | sin commit | Descartar la foto de un producto que no existe responde 404. |
| N-38 | Corregido | 2026-12-27 | sin commit | «Te falta una»: solo se anulan las ofertas repetidas del mismo producto (el caso del revisor da $50.000 y no $100.000). |
| N-39 | Corregido | 2026-12-27 | sin commit | `venta_id` opcional en `cobro-qr`, `cobro-transferencia` y `cobro-point`; si no es el ticket abierto, 409 `ticket_modificado`. Queda: el texto dice «mientras autorizabas», raro en un QR. |
| N-41 | Frenado | 2026-12-27 | — | ADR 0139 en estado «propuesta», sin programar: seguir consultando la orden sin confirmar y avisar, sin anotar solo. |
| B-026 | Corregido | 2026-12-27 | sin commit | Igual que F-042: una línea en la compra explica la diferencia por pack. El rótulo «Total de la boleta» no se tocó (está dibujado). |
| B-037 | Corregido | 2026-12-27 | `7f676e24` | En la Tanda 9 (B-104a): lista única de tareas de fondo en `cmd/server/tareas.go`; todas se paran antes que la base. Prueba `tareas_arranque_test.go`. |
| B-052 | Corregido | 2026-12-27 | `7f676e24` | En la Tanda 9 (B-105): los cinco adaptadores usan `TraducirErrorPIN` («de 4 a 8»), el PIN vacío da siempre `pin_requerido` y Ofertas audita el mal formado. |
