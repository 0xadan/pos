# Plan — T-NUE-161 Sorteo con cupones
Estado: **propuesto** · Riesgo: **alto** (entra en la transacción de cada venta y devolución; un premio no se entrega dos veces) · Independiente de T-NUE-160

> **Aprobado por delegación del Dueño (2027-01-01, `docs/tareas/DELEGADO-20261231.md` filas 65 a 67).** Cambio sobre la D8: **elegir el ganador pide siempre el PIN del Dueño**, aunque ya esté verificado; el resto de las acciones sigue ADR 0133. `.claude/rules/` y `CLAUDE.md` no se editan en esta tarea.

> **Ajustes por las láminas (`laminas.md`, `DELEGADO-20261231.md` filas 68 a 72).** Mandan sobre lo de abajo:
> 1. Botón «Editar» en el detalle: con números entregados solo cambian nombre y enlace.
> 2. Marcar retirado pide confirmación, sin PIN. «Elegir» y «Elegir otro» muestran siempre el PIN.
> 3. Cupón: «REIMPRESIÓN» en texto invertido (se suma a `Linea`); nombre a doble alto y ancho (21 columnas, parte en dos renglones); tres números por renglón, dos si tienen 5 cifras; sin QR salen tres rayas y se van las dos frases del grupo.
> 4. API: `en-marcha` trae premio (sin costo), fechas, monto, tope y conteos; el detalle trae fecha y motivo de suspensión, quién y cuándo entregó, anulación del ganador, resultados anteriores, `total` de cupones y desde cuándo se puede elegir otro.
> 5. Textos: los de la fila 72; `409 otro_en_marcha` dice «Ya hay otro sorteo.»; error de carga con `ErrorCarga` («Reintentar»).
> 6. El Cajero ve una sola pestaña, la lista sin «Total» ni importes y el panel «El sorteo» sin costos.
> 7. (Fila 77) Con ganador elegido, el manejador no imprime cupones pendientes, pero la reimpresión con PIN sí sale. SHA-256 sobre los números decimales en orden unidos por `\n`. Devolver solo un recargo no resta números. Falla del sorteo en la venta: `slog` sin nombres, sin auditoría. QR con la versión que el enlace necesite (tope 120 bytes, corrección baja). Los CP del sorteo son CP-138 a CP-142, CP-148 y CP-149.

## Resumen (lo que ve el Dueño)
En Ofertas aparece la pestaña «Sorteos». Se arma un sorteo con premio, fechas y un número cada cierto monto, y se ve cuánto cuesta y cuánto hay que vender de más. Cada venta que alcanza el monto saca un cupón aparte del ticket, sin frenar el cobro. Hay cupones gratis con tope diario. El ganador se elige al azar, una sola vez, y el premio retirado sale del stock. Se prueba con CP-138 a CP-142, CP-148 y CP-149.
## Módulo: `ofertas`
RNF-07 fija diez módulos (`modulos_test.go`), así que no hay módulo nuevo. La sección es «Ofertas · Sorteos» y el módulo ya tiene PIN, catálogo y ventas por puertos. Va en archivos y tipos propios (`Sorteos`, no `Servicio`): no toca el cálculo de ofertas. `pos` avisa por un puerto, `hardware` imprime por otro y `contabilidad` registra el consumo.
## Archivos
| Archivo (`backend/internal/` salvo aviso) | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0151_sorteo.sql` y su prueba | nuevo | Tablas y triggers |
| `ofertas/dominio/{sorteo,sorteo_numeros,sorteo_situacion,enlace_whatsapp}.go` | nuevo | Validación, cuenta de números, situación, enlace |
| `ofertas/servicio/{sorteos,sorteo_cupones,sorteo_ganador}.go` | nuevo | Casos de uso y puertos `Azar`, `MargenDelMes`, `ConsumoInterno`, `ColaCupones` |
| `ofertas/adaptadores/{sqlite/sorteos,http/sorteos,azar/azar,contabilidad/consumo,ventas/sorteos}.go` | nuevo | Base, rutas, `crypto/rand`, consumo interno, margen del mes |
| `pos/servicio/sorteos.go`, `pos/adaptadores/ofertas/sorteos.go`, `pos/dominio/base_sorteo.go` | nuevo | Puerto `Sorteos`, su adaptador y lo que cuenta de una venta o devolución |
| `pos/servicio/{cobro,cobro_parcial,devolucion,eventos,repartidor,servicio}.go` | modif. | Dos llamadas al confirmar, una al devolver; `impresion_sorteo_id` en `VentaConfirmada` |
| `contabilidad/servicio/mermas.go` | modif. | Sacar de `RegistrarMerma` una variante dentro de una transacción |
| `hardware/dominio/escpos.go` | modif. | `Linea.Tamano` (×3) y `Linea.QRModulo`; en cero, los mismos bytes de hoy |
| `hardware/{dominio,servicio}/cupon_sorteo.go` y golden, `hardware/adaptadores/ofertas/cupon.go` | nuevo | Composición, manejador y fuente; se registra en `hardware.go` y `servicio/puertos.go` (modif.) |
| `shared/dinero/dinero.go` | modif. | Ventas de más, hacia arriba al peso |
| `shared/flags/{flags,catalogo}.go`, `config/features.json` | modif. | `sorteos` (prendido si falta) y `sorteo_gratis_por_dia` (10 si falta) |
| `shared/permisos/rutas.go`, `backend/cmd/server/main.go`, `cruces_tablas_test.go`, `backend/migrations/esquema_test.go` | modif. | Permisos, cableado, tablas nuevas |
| `frontend/src/components/sorteos/{ListaSorteos,FormularioSorteo,DetalleSorteo,CuponesSorteo,CostoSorteo,PanelGanador,VistaCupon,DialogoSorteo}.svelte`, `frontend/src/lib/{sorteosApi,sorteosVista}.ts` | nuevo | Láminas, contrato y textos |
| `frontend/src/views/Ofertas.svelte`, `frontend/src/lib/{gestion,auditoriaVista}.ts` | modif. | Pestaña, entrada del Cajero, acciones nuevas |
| `docs/sistema/modulos/ofertas-sorteos.md`, `docs/sistema/flujos/sorteo.md` | nuevo | `ofertas.md` está al tope (198 de 200 líneas): allí solo el enlace |
| `docs/sistema/` (README, hardware, devolución, datos, generado), `CHANGELOG.md`, ADR 0157, propuesta 0197 | modif. / nuevo | Mismo commit |

**Se pisan con T-NUE-160:** `pos/servicio/devolucion.go`, `shared/flags/flags.go`, `config/features.json`, `permisos/rutas.go`, `main.go`, `cruces_tablas_test.go`, `esquema_test.go`, `CHANGELOG.md` y `docs/sistema/`. Son agregados de pocas líneas. La tanda 2b espera a que T-NUE-160 cierre `devolucion.go`. No se tocan `ofertas/servicio/servicio.go`, `FichaOferta` ni `ListaOfertas`.
## Migración `0151_sorteo.sql` (todas STRICT, fechas en UTC)
| Tabla | Columnas además de 7.2 | Regla |
| :--- | :--- | :--- |
| `sorteo` | `estado` (`BORRADOR`, `ACTIVO`, `SUSPENDIDO`), `motivo_suspension`, `creado_en`, `clave_solicitud` UNIQUE | Las fechas y los números van NULL solo en `BORRADOR`. Trigger: dos `ACTIVO` no se superponen en fechas. Trigger: con números entregados no cambian premio, fechas, monto, tope ni plazo. No se borra |
| `sorteo_premio` | `UNIQUE(sorteo_id, producto_id)` | Se reemplaza solo sin números entregados |
| `sorteo_cupon` **(no está en 7.2)** | `id, sorteo_id, venta_id` UNIQUE NULL, `base_centavos, fiado_centavos, tope_aplicado, usuario_id, autorizado_por, clave_solicitud` UNIQUE NULL, `creado_en` | Solo agregado. Una venta tiene un cupón como mucho |
| `sorteo_numero` | `id, cupon_id` FK | Solo agregado, `UNIQUE(sorteo_id, numero)`; su venta es la del cupón (trigger) |
| `sorteo_anulacion` | `sorteo_numero_id` UNIQUE, `devolucion_id, creado_en` | Solo agregado |
| `sorteo_impresion` **(no está en 7.2)** | `id, cupon_id, reimpresion, clave_solicitud` UNIQUE NULL, `usuario_id, autorizado_por, pedido_en, impreso_en` | Solo cambia `impreso_en`, de NULL a una fecha, una vez |
| `sorteo_resultado` | `id, orden, retira_hasta, usuario_id, autorizado_por, clave_solicitud` UNIQUE, `en_juego, gratis, anulados, indice, lista_sha256` | Solo agregado. `UNIQUE(sorteo_id, orden)` y `UNIQUE(sorteo_numero_id)`. Trigger: no hay otro si el anterior tiene retiro |
| `sorteo_retiro` | `sorteo_resultado_id` UNIQUE, `clave_solicitud` UNIQUE | Solo agregado |

Las columnas de más requieren ADR 0157 y propuesta 0197. Motivo de las dos tablas: la lista dibuja «Fiado $15.000», «Tope de 5» y «Sin imprimir», que no salen de `sorteo_numero`.
## Estados
No se agrega una quinta máquina a 7.4 ni se cambian las cuatro. La columna guarda tres valores; lo demás se calcula con las fechas, el resultado y el retiro. La propuesta 0192 ya aprobó los comportamientos (activar, suspender, reanudar, elegir, retirar), pero **no** la columna ni la tabla de abajo: van en la 0197.
| Desde | Acción | Hacia | Condición |
| :--- | :--- | :--- | :--- |
| `BORRADOR` | Activar | `ACTIVO` | Datos completos, ningún otro programado ni en marcha, último día sin pasar |
| `ACTIVO` | Suspender, con motivo | `SUSPENDIDO` | Hasta el último día de compras |
| `SUSPENDIDO` | Reanudar | `ACTIVO` | Igual que activar |

Lo que se muestra de un `ACTIVO`: «Programado» (antes de empezar), «En marcha», «Listo para sortear» (pasó el último día; el botón se prende el día del sorteo), «Sorteado · sin retirar», «Premio retirado».
## Diseño
**1. Cuánto cuenta (`pos/dominio.BaseSorteo`).** Suma de los renglones que no son seña ni envase, con ofertas y descuentos, sin los recargos (`AJUSTE` positivo sin oferta), menos lo fiado; nunca menos de 0. Números = mín(base / monto, tope), con división entera.

**2. Venta.** `cobro.go` y `cobro_parcial.go` llaman a `Sorteos.EntregarTx(ctx, tx, VentaSorteo)` antes de publicar `VentaConfirmada`.
- Busca el sorteo `ACTIVO` con la hora de confirmación entre sus fechas. Si no hay, o el flag está apagado, son una lectura por índice y nada más.
- Con 1 número o más guarda cupón, números (máximo + 1) e impresión. Hay una sola conexión de escritura: dos ventas a la vez van en fila.
- **No frena el cobro:** corre en un `EnSavepoint`. Si falla, la venta se confirma sin números y queda en el log y en la auditoría. `ErrSavepointRoto` sí corta, como hoy.
- Vale igual para la caja y el celular. `contingencia.go` no lo llama: una venta sin sistema no da números.
- El cobro, la factura y el Cierre Z no cambian.

**3. Impresión.** `VentaConfirmada` lleva `impresion_sorteo_id`. El repartidor publica `CuponSorteoImpresionPedida` después del ticket, en la misma transacción, aunque no se imprima ticket, sin vencimiento. Si el ticket está esperando el CAE (hasta 10 s), el cupón puede salir antes.
- El manejador lee los datos al imprimir. Cierra sin imprimir si `impreso_en` ya tiene fecha, si hay una impresión más nueva del mismo cupón, si no quedan números válidos o si ya se eligió ganador.
- Si sale bien, `Aplicar` marca `impreso_en` en la misma transacción que cierra el evento. Además recuerda en memoria lo ya enviado, como los otros manejadores.
- Política `SinTope` en `CarrilCaja`: reintenta con espera de hasta 10 minutos, y lo que no falló pasa primero.
- **Cupón (lámina):** comercio, nombre del sorteo, fecha con día, premio, «TU NÚMERO» o «TUS NÚMEROS», ticket o «Cupón gratis», QR, plazo y «SIN OBLIGACIÓN DE COMPRA». Números a ×3: entran tres de 4 cifras por renglón en 42 columnas. QR con módulo 8 y solo si hay enlace. Un corte propio y sin pulso de cajón.

**4. Reimprimir.** Agrega una fila en `sorteo_impresion` y publica su evento; el papel dice «REIMPRESIÓN» y lleva solo los números válidos. Si el original seguía en la cola, queda reemplazado: sale un solo papel. Antes del ganador no pide PIN ni se audita; después pide PIN y audita `SORTEO_CUPON_REIMPRESO`.

**5. Cupón gratis.** Un número, mientras el sorteo está en marcha. Cuenta los del día de Buenos Aires dentro de la transacción; pasado el tope pide PIN. Siempre audita `SORTEO_CUPON_GRATIS`. `clave_solicitud` contra el doble clic.

**6. Devolución.** `RegistrarDevolucion` llama a `Sorteos.AjustarTx` en su transacción. Nueva base = base de la venta − todo lo devuelto, sin contar lo devuelto por señas y envases. Quedan mín(los que tenía, base / monto, tope), se anulan del último al primero y nunca se suman. Venta anulada: todos.
- Acá **no** hay savepoint: si no se puede anular, la devolución falla entera y se repite con su clave. Así un número inválido nunca gana.
- También corre después del sorteo. Si cae el ganador sin retirar, se habilita elegir otro. Si ya se retiró, no se revierte nada.
- Una nota de crédito sin devolución no toca los números.

**7. Ganador.** Solo el Dueño, con PIN, desde las 00:00 del día del sorteo. En una transacción: relee los números válidos en orden, sortea un índice con `crypto/rand.Int` y guarda el resultado.
- Para demostrarlo guarda cuántos había en juego, gratis y anulados, el índice y el SHA-256 de la lista. Los números y las anulaciones tienen fecha y no se borran, así que la lista se puede rearmar. Audita `SORTEO_GANADOR`.
- Misma clave: devuelve el mismo ganador. Otra clave: `409 ya_hay_ganador`. Un corte antes del commit no deja nada; después, al volver ya figura.
- «Elegir otro»: sin retiro y con el plazo vencido (desde el día siguiente) o el número anulado. El pedido lleva `reemplaza_a`; los números que ya ganaron quedan afuera.

**8. Retiro.** Solo el Dueño, sin PIN, con auditoría. Exige el resultado vigente y su número sin anular. En la misma transacción guarda el retiro y un `CONSUMO_INTERNO` por producto, motivo «Premio de sorteo», al costo de ese momento. Un producto inactivo o sin stock no lo traba.

**9. Costo.** Premio = suma de los costos guardados con el sorteo. Margen = ganancia neta / ventas del mes en curso. Ventas de más = costo / margen, hacia arriba al peso ($22.501,60 al 21 % = $107.151). Sin ventas o con margen de 0 o menos: «Todavía no se puede calcular.».

**10. Enlace.** Función pura, sin red. `https`, host exacto, sin usuario ni puerto. Acepta `chat.whatsapp.com/<código>` y `whatsapp.com/channel/<código>`, con código de letras, números, `-` y `_`, hasta 120 caracteres en total. Recorta espacios y descarta lo que siga a `?` o `#`. El backend no se conecta a WhatsApp.

**11. Privacidad.** No hay nombre ni teléfono del participante en ninguna tabla, ruta ni papel. Los eventos llevan solo ids. El enlace no va a logs ni a la IA. El asistente no lee sorteos.

**12. Pantalla.** Rutas `#/ofertas/sorteos`, `/nuevo` y `/<id>`. Textos y disposición de las láminas; se reutilizan `Pestanas`, `EncabezadoPantalla`, `Boton` y el campo de PIN. El Cajero ve «Ofertas» en el menú y entra solo a Sorteos. **Sin teclas nuevas:** el maestro no las pide; Enter, Esc y Tab como en las demás listas.
## Contrato de la API
Solo PC: ninguna ruta se abre al celular, y el Encargado recibe 403. Sin eventos de WebSocket nuevos. «D» = solo Dueño; «C» = también Cajero. Importes en `*_centavos`, días como `AAAA-MM-DD`.
| Ruta | Quién | Pide | Devuelve | PIN |
| :--- | :--- | :--- | :--- | :--- |
| `GET /api/sorteos` | D | — | `{sorteos:[{id,nombre,situacion,…,en_juego,premio_centavos,ganador}]}` | no |
| `GET /api/sorteos/en-marcha` | C | — | `{sorteo \| null, gratis_hoy, gratis_tope}`, sin costos ni margen | no |
| `GET /api/sorteos/{id}` | D | — | Ficha, conteos, costo, resultados y retiro | no |
| `GET /api/sorteos/{id}/cupones?antes_de=` | C | — | `{cupones:[{id,cuando,numero_ticket,gratis,numeros:[{numero,anulado}],tope_aplicado,sin_imprimir,…}]}` de a 50. Al Cajero, sin `total`, `fiado` ni `devuelto`, y solo el sorteo en marcha | no |
| `POST /api/sorteos/simular` | D | `{premio, monto_por_numero_centavos, tope}` | `{costo_centavos, margen_pb \| null, ventas_de_mas_centavos \| null, ejemplos}` | no |
| `POST /api/sorteos`, `PUT /api/sorteos/{id}` | D | Datos, `activar`, `pin`; el alta, `clave_solicitud` | `{sorteo}` | sí |
| `POST /api/sorteos/{id}/suspender`, `…/reanudar` | D | `{motivo, pin}` / `{pin}` | `{sorteo}` | sí |
| `POST /api/sorteos/{id}/cupones-gratis` | C | `{clave_solicitud, pin?}` | `{cupon, gratis_hoy}` | pasado el tope |
| `POST /api/sorteos/cupones/{id}/reimprimir` | C; D tras el ganador | `{clave_solicitud, pin?}` | `{cupon}` | tras el ganador |
| `POST /api/sorteos/{id}/ganador` | D | `{clave_solicitud, pin, reemplaza_a?}` | `{resultado}` | sí |
| `POST /api/sorteos/{id}/retiro` | D | `{clave_solicitud, resultado_id}` | `{retiro}` | no |

| Error | Texto |
| :--- | :--- |
| `400 datos_invalidos` + `campo` | Los cuatro de la lámina · «Poné un monto mayor que cero.» · «Escribí el motivo.» |
| `409 pin_requerido` · `403 pin_incorrecto` | «Hoy ya salieron 10 cupones gratis: ingresá el PIN del Dueño.» · «Ese PIN no es el del Dueño. Te quedan 3 intentos.» |
| `409 otro_en_marcha` | «Ya hay un sorteo en marcha: Canasta de Reyes.» |
| `409 sorteo_con_numeros` | «Ya se entregaron números: solo se cambian el nombre y el enlace.» |
| `409 todavia_no` · `409 sin_numeros` | «Se elige desde el 06/01.» · «No hay números para sortear.» |
| `409 ya_hay_ganador` | «Ya hay un ganador: el 0147.» |
| `409 numero_anulado` · `ya_retirado` · `no_en_marcha` · `404 no_existe` | «Ese número quedó anulado: elegí otro ganador.» · «El premio ya se retiró.» · «El sorteo no está en marcha.» · «Ese sorteo no existe.» |
## Tandas de F3
1. **Dominio**, en paralelo: (a) `ofertas` y `shared/dinero`; (b) `pos/dominio/base_sorteo.go`; (c) `hardware/dominio` con golden.
2. **Integración.** 2a: migración, repositorio, servicios, rutas, flags, consumo interno. 2b, después de la 2a y de T-NUE-160: venta, devolución, repartidor, manejador y `main.go`.
3. **Pantalla**, en paralelo con la 2a, con este contrato. Lo que no tiene lámina espera al diseñador. Al final, e2e, documentación, ADR y propuesta.
## Plan de pruebas (lo completa `qa-pruebas`)
Fechas fijas con `Reloj` falso (compras 02/01/2027 a 05/01, sorteo 06/01, plazo 7); `Azar`, impresora y red falsos; SQLite en `t.TempDir()`. Rutas desde `backend/internal/`. Montos en pesos: un número cada $10.000, tope 5.

**Tanda 1, dominio** (tabla y golden)
| Prueba (archivo) | Comprueba | Cubre |
| :--- | :--- | :--- |
| `TestNumerosPorCompra` (`ofertas/dominio/sorteo_numeros_test.go`) | $9.999,99→0; $10.000→1; $35.000→3; $50.000→5 sin tope; $60.000→5 con `tope_aplicado`; $80.000→5 | CP-138 |
| `TestQuedanTrasDevolver` (ídem) | 3 números, devuelve $10.000→2; $4.000→3; $80.000 con 5, devuelve $10.000→5; total→0; nunca suma | CP-139 |
| `TestSorteoValido` (`…/sorteo_test.go`) | Textos de la fila 72 y lámina 16 por campo; borrador incompleto se guarda | RF-100 |
| `TestSituacionSorteo` (`…/sorteo_situacion_test.go`) | Programado / En marcha (05/01 23:59:59 AR) / Listo para sortear (06/01 00:00) / Suspendido / Sorteado / Retirado; `retira_hasta` 13/01, otro elegido el 14/01→21/01; «otro» desde 22/01 | RN-32, CP-142 |
| `TestEnlaceGrupo` (`…/enlace_whatsapp_test.go`) | Vale `chat.whatsapp.com/Ab_-9` y `whatsapp.com/channel/X`, recorta `?`/`#`; no `http`, `wa.me`, `x.chat.whatsapp.com`, usuario, puerto, 121 caracteres | RN-32 |
| `TestVentasDeMas_HaciaArribaAlPeso` (`shared/dinero/dinero_test.go`) | $22.501,60 al 2100 pb→10715100 centavos; margen 0, negativo o sin ventas→sin valor | RF-100 |
| `TestBaseSorteo` (`pos/dominio/base_sorteo_test.go`) | $30.000 + recargo $1.500 + seña $5.000 + envase $2.000→$30.000; oferta $12.000−$1.200→$10.800; $40.000 con $15.000 fiados→$25.000 (2); fiado mayor→0; devolver envase, seña o el recargo no resta | CP-148, RN-32 |
| `TestGoldenCuponSorteo` (`hardware/dominio/golden_cupon_sorteo_test.go`, `testdata/escpos/cupon_sorteo_*`) | 42 col.: compra (0145–0147, ticket 004871); gratis; «REIMPRESIÓN» con `GS B`; sin QR (3 rayas, sin frases del grupo); cinco números 3+2; 5 cifras 2 por renglón; nombre largo a doble en 2 renglones de ≤21; un corte, sin pulso de cajón. Compra también a 48 | RF-100, CP-140 |
| golden actuales (sin archivo nuevo) | `Tamano`, `QRModulo` e invertido en cero dan los mismos bytes | RF-100 |

**Tanda 2a, integración** (SQLite y API)
| Prueba (archivo) | Comprueba | Cubre |
| :--- | :--- | :--- |
| `TestMigracion0151_SoloAgregadoYUnicos` (`backend/migrations/sorteo_test.go`) | `DELETE`/`UPDATE` fallan en cupón, número, anulación, resultado, retiro; `impreso_en` una sola vez; UNIQUE (sorteo, número), `venta_id`; dos `ACTIVO` superpuestos fallan | RN-32, 7.2 |
| `TestSorteos_UnoSoloALaVez` (`ofertas/servicio/sorteos_test.go`) | Con otro programado o en marcha, activar y reanudar→`409 otro_en_marcha` «Ya hay otro sorteo.»; pasado el último día del anterior, sí | RF-100 |
| `TestSorteos_EdicionConNumeros` (ídem) | Solo nombre y enlace; lo demás `409 sorteo_con_numeros` | fila 69 |
| `TestSorteos_SuspenderReanudar` (ídem) | Motivo y PIN; conserva números; suspendido no entrega ni sortea; tras 05/01 no suspende ni reanuda | RN-32 |
| `TestCuponGratis_TopeDiario` (`…/sorteo_cupones_test.go`) | 10 sin PIN, el 11 pide PIN; 02:59Z y 03:00Z son días distintos; misma clave, un número; fuera de marcha o flag `sorteos` apagado no sale | CP-149 |
| `TestGanador_AzarInyectado` (`…/sorteo_ganador_test.go`) | Lista de 214, 3 anulados→`Azar` recibe n=211 y el índice fijo da ese número; guarda en juego, gratis, anulados, índice y SHA-256 (números decimales en orden, unidos por `\n`) | RN-32 |
| `TestGanador_UnaSolaVez` (ídem) | Misma clave, mismo ganador; otra, `409 ya_hay_ganador`; dos goroutines, una fila; antes del 06/01 `todavia_no`; sin válidos `sin_numeros` | CP-141 |
| `TestGanador_ElegirOtro` (ídem) | 13/01 rechaza, 14/01 acepta (n sin el anterior); anulado habilita antes; `reemplaza_a` viejo rechaza; el primero queda | CP-142 |
| `TestRetiro` (`…/sorteo_retiro_test.go`) | Consumo «Premio de sorteo» una vez, al costo del momento; inactivo y sin stock no traban; anulado o reemplazado rechaza; vencido sin otro, permite | RN-32, RF-51 |
| `TestRutasSorteos_Permisos` (`ofertas/adaptadores/http/sorteos_test.go`) | Encargado 403; Cajero solo en-marcha, cupones (sin `total`, fiado, devuelto, costos) y gratis; reimprimir tras ganador 403. Celular: rutas en `rutas-sin-celular.txt` | RN-30, fila 46 |
| `TestSorteos_PINyAuditoria` (ídem) | Ganador con Dueño ya verificado y sin `pin`→`pin_requerido`; retiro sin PIN; acciones `SORTEO_*` de RN-21 auditadas; reimprimir antes del ganador no | RN-21, fila 66 |
| `TestCostoDelPremio` (`ofertas/servicio/sorteos_costo_test.go`) | Costo guardado al crear; ventas de más con `MargenDelMes` falso; sin margen→null | RF-100 |

**Tanda 2b, venta, devolución e impresión**
| Prueba (archivo) | Comprueba | Cubre |
| :--- | :--- | :--- |
| `TestSorteo_NumerosEnCadaCamino` (`backend/cmd/server/sorteo_venta_test.go`) | Efectivo, mixta, QR, Point, fiado parcial, celular: números 1..n consecutivos; sin sistema, fuera de fecha o flag apagado, ninguno; cobro, factura y Cierre Z iguales | CP-138, CP-148 |
| `TestSorteo_DosVentasALaVezYReintento` (ídem) | Sin huecos ni repetidos; reintentar la confirmación no suma | RN-32 |
| `TestSorteo_FallaNoFrenaVenta` (ídem) | Trigger que aborta el insert: venta confirmada, sin números, auditada; ticket y factura salen | D1 |
| `TestSorteo_Devolucion` (`…/sorteo_devolucion_test.go`) | $35.000 devuelve $10.000: anula solo el 3.º y nunca gana; total y venta anulada: todos; con fiado y envase; tras sorteo habilita otro; retirado no se revierte | CP-139, fila 47 |
| `TestSorteo_FallaEnAnulacion` (ídem) | Trigger que aborta: la devolución entera no queda; repetida con su clave, una sola | D2 |
| `TestCuponSorteo_Manejador` (`hardware/servicio/cupon_sorteo_test.go`) | Apagada→«Sin imprimir», reintenta sin vencer; entregado dos veces, un original; reimpresión marcada y solo válidos; pendiente reemplazado; sin válidos o con ganador no sale, salvo reimpresión pedida después | CP-140, D5 |
| `TestCuponSorteo_ReinicioYOrden` (`backend/cmd/server/sorteo_outbox_test.go`) | Tras reiniciar sale; después del ticket, también sin ticket y sin CAE | CP-140, fila 50 |
| `TestSorteo_SinDatosPersonales` (ídem) | Con pago de Mercado Pago con nombre: no está en tablas `sorteo*`, eventos, logs, WebSocket ni papel; sin columnas nombre/teléfono; enlace fuera de logs; asistente sin herramienta de sorteos | RN-32 |

**Tanda 3, pantalla**
| Prueba (archivo, en `frontend/`) | Comprueba | Cubre |
| :--- | :--- | :--- |
| `src/lib/sorteosVista.test.ts` | Estados, textos de láminas y fila 72, `0147`, «Se ven 50 de 94», margen sin calcular | RF-100 |
| `src/components/sorteos/Sorteos.test.ts` | Cajero una pestaña sin plata; campos bloqueados; PIN visible siempre al elegir; confirmación al retirar; «Reintentar» | filas 69–72 |
| `e2e/sorteo.spec.ts` (reloj del servidor de prueba) | Crear, vender, cupón gratis, sortear y retirar, con mouse y con Tab/Enter/Esc | RF-100, CP-141 |
## Estados visibles sin lámina (para `disenador`)
1. Vista del Cajero, con sorteo y sin ninguno.
2. Detalle: «Programado», «Suspendido» con motivo y «Reanudar», «Premio retirado», plazo vencido, ganador anulado, sin números todavía, ganadores anteriores.
3. Diálogos: PIN del cupón gratis, PIN de la reimpresión, reanudar, marcar retirado, elegir otro ganador.
4. Formulario: campos bloqueados con números entregados, errores bajo cada campo, otro en marcha, guardando.
5. Margen que no se puede calcular; «Elegir» apagado sin números; error de carga; lista larga con «Ver más».
## Riesgos
| Riesgo | Mitigación |
| :--- | :--- |
| Cupón o números duplicados por un reintento | Números en la transacción de la venta, `venta_id` UNIQUE, `impreso_en`. Queda un caso: un corte entre el papel y la marca repite el papel con los mismos números, que no da ventaja |
| Gana el número de una venta devuelta | Se anula en la transacción de la devolución; ganador y retiro lo vuelven a mirar |
| Elección repetida por doble clic o corte | `clave_solicitud`, `UNIQUE(sorteo_id, orden)`, `reemplaza_a` |
| Premio entregado dos veces | Retiro UNIQUE por resultado y trigger que impide otro ganador |
| El cobro se hace más lento | Una lectura por índice sin sorteo; medir la confirmación con 10.000 números antes de cerrar la 2b |
| Cero cupones | Botón apagado y `409 sin_numeros` |
| Se restaura una copia vieja y se repiten números ya impresos | El detalle muestra ticket y fecha del ganador: se comparan con el papel antes de entregar. Va en la guía del Dueño |

Descartado: módulo nuevo (rompe RNF-07); asignar números en el outbox (RN-32 pide la transacción de la venta); usar `vence_en` del ticket (el cupón se perdería a los 120 s); semilla pública para el azar (RN-32 no la pide).
## Decisiones propuestas (para aprobar)
- **D1.** Si el sorteo falla al confirmar, la venta se cobra igual, sin números. *Cobrar va primero.*
- **D2.** Si no se pueden anular los números, la devolución no se registra. *Si no, podría ganar un número inválido.*
- **D3.** El plazo de retiro corre desde el día en que se elige cada ganador. Nunca vence antes de lo impreso. *Nadie pierde un premio por una elección tardía.*
- **D4.** Vencido el plazo, el premio se puede marcar retirado mientras no se haya elegido otro. *Sigue habiendo un solo ganador vigente.*
- **D5.** Un cupón pendiente no sale solo después de elegido el ganador; se reimprime con PIN. *Nadie se lleva un papel con el número ya sorteado.*
- **D6.** Señas y fiado en la misma venta: el fiado se resta de lo que no es seña ni envase. Devolver una seña o un envase no quita números. *Da menos números, nunca de más.*
- **D7.** Pasado el último día de compras se puede activar otro sorteo, aunque falte sortear el anterior. *Ya no entrega números.*
- **D8.** El PIN sigue la regla general: el Dueño ya verificado no lo repite (ADR 0133), tampoco al sortear.
- **D9.** El Cajero ve siempre «Ofertas» en el menú; sin sorteo en marcha lee «No hay un sorteo en marcha.».
- **D10.** La caja no muestra un aviso propio si falla el cupón: figura «Sin imprimir» en Sorteos.
## ADR, propuesta y pedidos al Dueño
- **ADR 0157:** sorteos dentro de `ofertas`; `sorteo_cupon` y `sorteo_impresion`; cupón sin vencimiento; cómo se demuestra la elección; savepoint en la venta y no en la devolución.
- **Propuesta 0197:** columnas y tablas en 7.2; tabla de estados en RN-32; decisiones 46 a 50 y D1 a D7; `sorteos` y `sorteo_gratis_por_dia` en 10.5 al archivo.
- **Pedido (no se edita acá):** en `.claude/rules/impresion.md`, que el cupón no vence y que una venta del celular sí lo imprime sola; en `seguridad.md`, qué ve el Cajero en Sorteos.
## Pasos [Persona]
1. En la TM-T20 real, con un sorteo de prueba: cupón con compra de tres números, cupón gratis y reimpresión. Mirar tamaño, acentos, corte aparte del ticket y que no se abra el cajón por el cupón.
2. Cargar el enlace real y leer el QR con un celular: tiene que abrir el grupo.
3. Apagar la impresora, vender, prenderla: el cupón sale solo, una vez, en hasta 10 minutos.
4. Antes de anunciar un sorteo, hacer la consulta legal (propuesta 0192).
## Revisores previstos (F4)
revisor-alcance, verificador, disenador, revisor-dinero, revisor-datos, revisor-pagos (cambia la confirmación del cobro), revisor-caja, revisor-seguridad, revisor-pruebas.

**Fuera de alcance:** datos del participante, conexión con WhatsApp, anunciar al ganador, controlar compras partidas, sorteos desde el celular o el asistente, pantalla de Configuración para los dos ajustes.
