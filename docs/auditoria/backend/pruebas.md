# Auditoría del backend — calidad de las pruebas de Go (2026-12-26)

- Base: rama `frontend/desde-cero`, commit `ecad1889`, con los cambios sin commitear.
- Método: lectura, búsquedas, pruebas por paquete y 15 mutaciones a mano en una copia fuera del repo. No corrí `make test`.
- Ojo: las 12 fallas «del commit» las comprobé sobre una exportación limpia de `HEAD` (`git archive`).

## Veredicto

Las pruebas que hay son buenas: comprueban valores exactos y las 15 mutaciones se detectaron.
El problema es otro: **la suite de Go está en rojo** y lo más nuevo (tarjeta sin lote, fotos de internet) no tiene pruebas.

| Gravedad | Cantidad |
| :-- | :-- |
| Alto | 1 |
| Medio | 2 |
| Bajo | 2 |

## Hallazgos

### PRU-001 — Hay 14 pruebas de Go que fallan hoy (12 ya en el último commit)
- Gravedad: Alto
- Módulo y archivos: ver tabla.
- Regla que rompe: CLAUDE.md, «`make test` tiene que pasar antes de cerrar una tarea».
- Qué pasa: con la suite en rojo, una rotura nueva se pierde entre las viejas. Por lo que dicen los mensajes, son pruebas que no se actualizaron después de un cambio de producto; no vi un error de código detrás.

| Prueba | Mensaje / causa aparente | ¿Falla en `HEAD`? |
| :-- | :-- | :-- |
| `contabilidad/dominio` `TestValidarCobroVenta_TarjetaIntegradaYManual_RF06_RN12` (`clientes_test.go:851`) | exige rechazar tarjeta sin lote; desde ADR 0132 se acepta | sí |
| `hardware/dominio` `TestRenglonesOferta` (`ticket_oferta_test.go:16`) | espera un renglón de 32 letras donde entran 31; el texto no se corta, está mal la expectativa | sí |
| `shared/atajos` `TestPorDefecto_Catalogo`, `TestCatalogo_Seccion5`, `TestRutaTeclado_Forma` | cambió la descripción del atajo `justo` | sí |
| `shared/configuracion` `TestAvisoRetiro_GuardarOtraLlaveNoLoPierde` (`aviso_retiro_test.go:150`) | la huella devuelta no coincide | sí |
| `shared/flags` `TestCatalogo_RNF10`, `TestFeatures_StructCoincideCon105` | `controlar_lotes` editable y fuera de la lista de 10.5 | sí |
| `shared/usuarios` `TestHTTPUsuarios_AltaErrores`, `TestHTTPUsuarios_BajaYPIN` (`http_test.go:218`) | esperan `pin_requerido` y se crea el usuario (ADR 0133, Dueño verificado) | sí |
| `ofertas/servicio` `TestEditarActivaBajoPiso` (`ofertas_test.go:363`) | espera `pin_requerido` (mismo motivo probable) | sí |
| `migrations` `TestCatalogo_Columnas` (`catalogo_test.go:167`) | `producto` tiene 33 columnas | sí |
| `shared/flags` `TestFeaturesRepo` | `supermercados` en `true` y la prueba espera `false` | no, es de los cambios sin commitear |
| `catalogo/adaptadores/http` `TestHTTP_FotoSugerida_ProductoGuardado_RF12` | la respuesta trae `opciones` nuevas | no, es de los cambios sin commitear |

- Cómo se comprobó: pruebas que fallan (árbol de trabajo y exportación de `HEAD`).
- Arreglo sugerido: actualizar cada prueba contra la decisión vigente, revisando una por una que el cambio de comportamiento sea el buscado (sobre todo las dos de PIN).
- Esfuerzo: M

### PRU-002 — La tarjeta a mano sin control de lotes (lo que corre en producción) no tiene ninguna prueba
- Gravedad: Medio
- Módulo y archivos: `internal/contabilidad/servicio/control_lote.go:34-40`, `internal/pos/servicio/servicio.go:574`, `cmd/server/main.go:615-616`, `config/features.json:23`, `frontend/e2e/servidor.sh:64`
- Regla que rompe: ADR 0132 / RF-53, CP-99; definición de terminado (cada requisito con su prueba).
- Qué pasa: `config/features.json` trae `controlar_lotes: false`. En el servicio, «sin conectar» vale **prendido** (`controlaLotes()`), y ninguna prueba de Go llama a `ConControlarLotes`. La e2e además lo prende a la fuerza. O sea: dos ventas sin lote ni cupón, su factura, el Cierre Z sin lotes y «va los dos o ninguno» no se prueban. CP-99 no está citado en ninguna prueba. La única prueba que toca el tema todavía exige lo contrario (PRU-001).
- Cómo se comprobó: búsqueda en todas las `*_test.go` (`ConControlarLotes`, `ControlarLotes`: cero usos) y lectura de la cadena citada.
- Arreglo sugerido: una prueba de integración con la llave apagada que recorra CP-99, incluido el Cierre Z.
- Esfuerzo: M

### PRU-003 — «Fotos de internet» (ADR 0135) no tiene ninguna prueba
- Gravedad: Medio
- Módulo y archivos: `internal/catalogo/adaptadores/supermercados/cliente.go`, `internal/catalogo/servicio/fotos_internet.go`, `internal/catalogo/adaptadores/http/fotos_internet.go`, `cmd/server/main.go:926` (`fuentesFotoDe`). Todo sin commitear.
- Regla que rompe: definición de terminado; CLAUDE.md «con `POS_EAN=falso` o `apagado` no se consultan».
- Qué pasa: se puede sacar el filtro por código de barras (`cliente.go`, `strings.TrimLeft(it.EAN...)`), el tope de 30 por minuto o la condición de `falso`/`apagado` y ninguna prueba se entera. El primer caso ofrecería la foto de otro producto.
- Cómo se comprobó: `go test` del paquete da `[no test files]`, ningún otro paquete de prueba lo importa y no hay ninguna prueba que nombre `FijarFuentesFoto`, `EmpezarBusquedaFotos`, `fuentesFotoDe` ni `/api/fotos-internet`. Puede ser trabajo todavía en curso.
- Arreglo sugerido: pruebas con `httptest` del cliente y del recorrido «buscar fotos que faltan», y una de `fuentesFotoDe`.
- Esfuerzo: M

### PRU-004 — La red de seguridad contra salir a internet cubre solo `cmd/server`
- Gravedad: Bajo
- Módulo y archivos: `cmd/server/sin_arca_real_test.go:147`, `cmd/server/sin_ean_real_test.go:28-31`
- Regla que rompe: CLAUDE.md «Pruebas automáticas».
- Qué pasa: el transporte solo-loopback se instala en un único `TestMain`. Los paquetes de `internal/` no tienen nada: hoy todas las construcciones que revisé usan `httptest`, pero es por costumbre. La lista de hosts prohibidos no incluye Carrefour, Jumbo ni sus dos hosts de fotos.
- Cómo se comprobó: lectura y búsqueda (`func TestMain` solo en `cmd/server`).
- Arreglo sugerido: sumar esos hosts a la lista y un `TestMain` solo-loopback en los paquetes que arman clientes HTTP.
- Esfuerzo: S

### PRU-005 — El Mercado Pago falso devuelve órdenes sin cobrar y tiene una carrera
- Gravedad: Bajo
- Módulo y archivos: `internal/pagos/adaptadores/falso/ordenes.go:145-157`
- Regla que rompe: el falso tiene que comportarse como el real en las fallas.
- Qué pasa: `DevolverOrden` marca `refunded` una orden creada o vencida (nunca pagada). Además llama a `entrar` (que escribe un mapa) **antes** de tomar el candado.
- Cómo se comprobó: lectura.
- Arreglo sugerido: tomar el candado primero y rechazar la devolución si la orden no está `processed`.
- Esfuerzo: S

## Mutaciones (15 probadas, 0 sobrevivieron)

| N.º | Qué rompí | Lo detectó |
| :-- | :-- | :-- |
| 1 | redondeo mitad lejos de cero (`dinero.go`) | `TestMultiplicarDividir_RNF12` |
| 2 | mitad exacta del redondeo de precios (`precio.go`) | `TestRedondearPrecio_RF40_CP43` |
| 3 | desempate del prorrateo (`prorrateo.go`) | `TestProrratear_RN08` |
| 4 | orden FIFO de las deudas invertido (`sqlite/imputaciones.go`) | `TestCobroCC_CP47` |
| 5 | volver a facturar un cargo ya facturado (`imputacion.go`) | `TestImputarFIFO_CargoYaFacturado` |
| 6 | tope RN-09 `>=` por `>` (`receptor.go`) | `TestDecidirCC_Receptor` (CP-08) |
| 7 | no guardar el número antes de `FECAESolicitar` (`emision.go`) | contingencia y conciliación |
| 8 | sacar el `UNIQUE` de `pago.id_externo` (migración 0007) | **solo** `TestPagoUnico_IndicesUNIQUE_RN12`, que mira que el índice exista |
| 9 | `external_reference` sin número de intento | `TestReferenciaExterna_CP36` |
| 10 | id de venta como clave de idempotencia | apertura de cobro (`pos/servicio`) |
| 11 | permitir `Aprobado` a `Cancelado` | `TestIntento_Transiciones_RN03` |
| 12 | emitir aunque ya esté resuelto | `TestEmitir_Idempotente` |
| 13 | no controlar si el comprobante ya existe | `TestFacturacion_Reentrega_Idempotente` |
| 14 | no anotar la hora del reenvío | `TestDestrabar_CaidaDuranteElReenvioEsperaLos10Min` |
| 15 | liberar el número sin consultar | `TestEmitir_RechazoConNumeroPrevioSinIntentosConsulta` |

## Revisado y bien

- **Pruebas que solo miran «no hay error»:** de 3.831 funciones de prueba, una búsqueda automática marcó 58 sin comparaciones directas; las que miré comprueban valores exactos con ayudas. No las revisé una por una.
- **Reglas de plata, facturación, cobros, outbox y estados:** las 15 mutaciones de arriba se detectaron.
- **Casos borde del documento:** las 26 reglas RN están citadas en pruebas de Go. De 102 CP, 5 no figuran en ningún lado: CP-03 (diferido), CP-14, CP-18 y CP-27 (parecen de la fase Android) y CP-99 (PRU-002). Una cita no garantiza cobertura.
- **Hora y orden:** el dominio y los pollers usan reloj falso. Los `time.Now()` que miré arman fechas relativas. La mayoría de los `Sleep` son esperas con condición.
- **Salir a la red:** en `cmd/server` el transporte cubre los clientes que miré (ARCA, Mercado Pago, Drive, Gemini, fuentes y fotos): usan `DefaultTransport`. El binario como subproceso corre con todo en `falso` (`fallas_proceso_test.go:53-79`).
- **ARCA falso:** controla número siguiente, fecha que no retrocede, condición IVA obligatoria, comprobante asociado y simula respuesta perdida, rechazo y TA vencido.
- **Golden ESC/POS:** no encontré archivos huérfanos (por nombre) y las pruebas que comparan bytes pasan. La falla de `hardware/dominio` no es de un golden.

## Sospechas sin comprobar

- `pos/servicio/devolver_partes_dudas_test.go:55` usa `Sleep(100 ms)` para cruzar dos pedidos: si no se cruzan, da verde sin probar el «doble toque». Lo mismo, con menos riesgo, en `backups/servicio/revision_test.go:73` (300 ms) y `pos/servicio/serie_qr_test.go:445`.
- El ARCA falso no limita la fecha a una ventana de días ni compara el monto de la Nota de Crédito con la factura. No lo confirmé contra el manual de WSFEv1.
- El número 8 de la tabla: no hay una prueba que intente guardar dos veces el mismo pago externo y dependa del índice.

## Para otros

- Seguridad: confirmar que el alta y la baja de usuarios sin PIN con el Dueño verificado es lo que se quiso (PRU-001, ADR 0133).
- Proceso: la rama está en rojo desde commits recientes (por los temas, ADR 0132 y 0133 y las ofertas); no identifiqué commit por commit cuál rompió cada prueba.

## No revisado

- `cmd/server` no lo corrí entero (lento): puede tener más fallas. La corrida final lo dirá.
- `-race`, frontend y e2e.
- Las 955 `_test.go` una por una.
- Quedaron dos copias temporales en `/tmp/claude-1000/s/289071324339/scratchpad/` (`mut-p6Io` y `head-NFDC`), fuera del repo; no las borré porque `rm -rf` está bloqueado.
