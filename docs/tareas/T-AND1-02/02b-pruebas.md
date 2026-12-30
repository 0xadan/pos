# Pruebas — T-AND1-02

## Plan de pruebas
Carpetas: `S/` = `backend/cmd/server/` (HTTP, SQLite temporal, adaptadores falsos), `I/` = `backend/internal/`, `F/` = `frontend/src/celular/`, `E/` = `frontend/e2e/`. Se extienden `TestCelular_ListaDeAbiertas`, `rutas-sin-celular.txt`, `csp()` de `celular_test.go` y `celular.spec.ts`.

| Archivo · prueba | Comprueba | Cubre |
| :-- | :-- | :-- |
| **T1** (servicio, con dispositivo `PWA`) | | |
| `I/pos/servicio/cobro_celular_test.go` · `SinCajonNiImpresion` | Efectivo, $2.500 recibidos $3.000, `imprimir:true` y modo «siempre»: vuelto $500, `AbrirCajon=false`, `Imprimir=false`, sin eventos de cajón ni ticket. La PC sí los publica | R1, RF-23 |
| íd. · `QRyTransferenciaNoImprimen` | Modo «siempre»: intento con `imprimir=0`; al aprobar por poller o confirmar, sin ticket ni factura impresa; `CuentaCobro` factura igual | RF-23, RN-13 |
| íd. · `NoTocaElVisor` | PC con ticket en visor. Venta, QR y transferencia del celular: ningún `venta_visor`, `cobro_visor` ni `ticket_visor` vacío, tampoco cuando confirma el poller | R9, RF-52 |
| `I/contabilidad/servicio/cobro_celular_test.go` · `DeudaSinCajon` | Deuda $5.000 en efectivo desde `PWA`: entra al arqueo, sin cajón. PC: con cajón | R1 |
| `I/shared/usuarios/pin_celular_autoriza_test.go` · `NoBloqueaLaCaja` | 5 PIN errados del Cajero al autorizar fiado: bloqueado en celular, entra en la caja; el 6.º no verifica; PIN bueno antes del 5.º limpia | R4, ADR 0143 |
| `I/pos/servicio/cancelar_celular_test.go` · `EnCurso` | Con motivo: `Cancelada`, `TICKET_CANCELADO` con nombre del celular; motivo vacío y 501 fallan; venta de la PC: `venta_no_encontrada`; celular dado de baja: cancela | R2, RN-21 |
| íd. · `QRImpago` | Sin `cancelar_cobro`: `cobro_en_curso` con medio y monto, sin llamar a MP. Con él: cancela y consulta, `Cancelada` | R2, CP-36 |
| íd. · `QRPagado` / `QRSinRespuesta` | Pagado: `venta_ya_cobrada`, un solo `PAGO`, sin cajón. Sin respuesta: nada cambia (venta, intento, auditoría) | R2, RN-03 |
| íd. · `ParcialOPagoSinCerrar` | `cobro_parcial` / `pago_sin_cerrar`; sin cambios | R2, 7.4 |
| íd. · `CarreraConElCelular` (`-race`) | PC cancela contra: efectivo, verificar QR, confirmar transferencia y poller. Termina `Confirmada` con 1 pago o `Cancelada` con 0; nunca ambas | R2 |
| `S/celulares_cierre_test.go` · `ZMuestraElCelular` | 409 `ticket_en_curso` con `venta_id`, nombre, `es_celular`, `dado_de_baja`, estado, total; tras cancelar, el Z sale sin internet. Cancelar desde un celular: 403 | R2, RF-33 |
| íd. · `DeudaQRDelCelular` | El Z la nombra y la PC la cancela desde el cliente | R2 |
| `F/../components/cierre/ModalCierreBloqueado.test.ts` | Lista celulares; motivo obligatorio; segunda confirmación si hay cobro | R2 |
| **T2** | | |
| `S/celulares_permisos_test.go` · `CajeroSinPlata` | Recorre **cada** ruta abierta (se completa por tanda) con datos con costo: ninguna clave con `costo`, `margen` o `ganancia`; las de Dueño dan 403; panel, turno, cierres, informes, `resumen-ventas`, `/historial`, `PUT` producto: 403. Falla si una ruta abierta no está en el recorrido | **CP-105**, R8, RN-24 |
| `S/celulares_precio_test.go` · `VistoViejo` | Yerba 500g $2.500; la PC pone $2.700; pide $2.900 viendo $2.500: `precio_cambio`, actual 270000, usuario; nada escrito | RF-23 |
| íd. · `ClaveRepetida` / `Cruzados` | Misma clave y datos: misma respuesta, 1 historial, 1 etiqueta. Otros datos: `clave_repetida`. Dos a la vez sobre $2.500: uno gana, otro `precio_cambio` | RF-23 |
| íd. · `BajoElCosto` | Costo $2.000: Cajero $1.999,99 da `precio_muy_bajo`, sin «2000»/«200000» en el cuerpo, auditoría que sobrevive al rechazo; $2.000 pasa; costo 0 pasa; el Dueño $1.999 pasa | CP-105, RN-21 |
| íd. · `Grupo` | Cajero: `sin_permiso`. Dueño sin confirmar: `confirmar_grupo`; confirmado: `productos_cambiados=3`, historial de los 3 | RF-93 |
| íd. · `Pesable` / `SinPrecioFijo` / `SinCambio` | Queso $12.000/kg, costo $8.000: $7.900 rechazado, $12.500 cambia `precio_kg`; precio libre `sin_precio_fijo`; 0 y baja rechazados; mismo precio: 0 cambios, sin etiqueta | RF-15, RF-23 |
| `S/celulares_alta_test.go` · `ClaveYSinCodigo` | 201 y luego 200 con el mismo `producto`; sin código, un solo producto; otros datos `clave_repetida`; etiqueta pendiente; código repetido rechazado | R6, CP-74 |
| `S/celulares_etiquetas_test.go` · `YaEstaba` | Primera `false`, segunda `true`, una sola en cola | R5 |
| íd. · `HU09_EtiquetaDesdeElCelular` | Cambia precio de Yerba 500g, imprime: la impresora falsa recibe el precio nuevo en la misma respuesta (<3 s); repetir ids no imprime otra; falla devuelve `fallida_id` y queda pendiente | **CP-14**, HU-09 |
| íd. · `HU09_SieteEnGondola` | 7 productos, «Imprimir 7»: 7 trabajos | HU-09 |
| `I/shared/web/celular_test.go` | CSP celular con `script-src 'self' 'wasm-unsafe-eval'`; la caja sin eso; `.wasm` como `application/wasm` y en `sw.js` | ADR 0145 |
| `F/lib/lecturas.test.ts`, `productosCelular.test.ts` | Dos lecturas iguales y verificador; «Deshacer» no descarta si `ya_estaba`; no se encola precio sin señal | R5, RN-15 |
| `F/lib/foto.test.ts`, `camara.test.ts` | Foto con `X-Pos-Llave` y `data:`; `locateFile` propio (ningún pedido a jsDelivr); apaga al ocultar; sin permiso ofrece escribir | R7 |
| `E/celular-productos.spec.ts` | Consultar, alta, precio y 7 etiquetas; video de cámara falso; CSP sin errores; Cajero sin costos en pantalla | CP-105, HU-09 |
| **T3** | | |
| `S/celulares_carteles_test.go` · `HU09_CartelDeOferta` | Dueño elige «2 Yogures Tregar 900ml a $3.500», imprime 1 con el modelo elegido; repetir en 10 s no duplica; Cajero 403 | **HU-09**, RF-16 |
| **T4** | | |
| `S/celulares_vender_test.go` · `UnSoloMedio` | Sin `venta_id` o total: rechazo; dos medios o parcial: `un_solo_medio`; pesable 250 g de $12.000/kg = $3.000; sin turno no vende | RF-23, CP-40 |
| íd. · `CorteAntesDelCommit` | GET da `EnCurso`; cobrar con igual id y total: 1 venta | R3 |
| íd. · `CorteDespuesDelCommit` | GET da `Confirmada`, total y vuelto; segundo `cobrar`: `ticket_vacio`, 1 pago | R3 |
| íd. · `DosCobrarALaVez` | Concurrentes: un 200 y un error, 1 `PAGO`, 1 descuento de stock | R3, RN-12 |
| íd. · `EstadoDeOtroCelular` | 404; también tras volver a vincular | R3 |
| íd. · `CuentaOcupada` | QR de la PC abierto en la cuenta: el celular recibe `cobro_en_curso`, sin segundo intento; y al revés | RN-03, CP-21 |
| íd. · `FiadoYManualConPIN` | Cajero sin PIN no confirma; con PIN del Dueño sí; auditado | RF-77, R4 |
| `F/lib/ventaPendiente.test.ts` | Cada fila de la tabla y 404; ante cualquier error dudoso consulta antes de mostrar «Cobrar»; guarda `venta_id` y total antes del POST, nunca el PIN | R3 |
| `E/celular-vender.spec.ts` | Respuesta cortada tras el commit: «Venta hecha», 1 venta; cancelar desde la PC: «Esta venta se canceló desde la PC.» | R3, R2 |
| **T5** | | |
| `S/celulares_clientes_test.go` · `CobroDeDeudaConCorte` | Misma `clave_solicitud`: 1 pago, sin cajón; Cajero no factura cobros ni ve avisos | R1, R3, CP-105 |
| `F/lib/apiCelular.test.ts` | `pedir` respeta plazo propio (cobro 15 s) y `alEstado`; el resto corta a 8 s | R3 |
| `F/vistas/inicio.test.ts` | Inicio de ambos roles sin ningún importe | CP-105 |

## Solo en celular o impresora reales (guía [Persona])

- **Permiso de cámara** en la app instalada: cerrar, reabrir, otro día, y negarlo y volver a darlo.
- **Lectura real:** lente trasero elegido y foco de cerca; góndola con poca luz; envases curvos o brillantes y etiquetas arrugadas; linterna.
- **Sistema del celular:** bloquear la pantalla o cambiar de app a mitad del escaneo y del cobro; la cámara tiene que apagarse.
- **Batería y velocidad** escaneando 30 productos seguidos.
- **Red real con Tailscale:** modo avión o salir del Wi-Fi justo al tocar «Cobrar» y al cambiar un precio.
- **Impresora:**
  - tiempo de CP-14 medido desde el toque (menos de 3 s);
  - 7 etiquetas seguidas con sus cortes;
  - código de la etiqueta legible con el celular y con el lector;
  - cartel con el modelo elegido;
  - sin papel o apagada, y reintento sin duplicados.
- **Cajón:** venta y cobro de deuda en efectivo desde el celular no lo abren.
- **Mercado Pago real:** el cliente paga el QR impreso cobrado desde el celular, lejos del mostrador; y una transferencia.
