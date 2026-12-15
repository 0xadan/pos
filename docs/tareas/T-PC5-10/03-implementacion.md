
## Tandas 1 a 3 (backend-dev)
Hecho, con pruebas primero (RN-24, RF-82, CP-52):
- **T1:** `migrations/0045_asistente.sql` (3 tablas de solo agregado con triggers `_sin_update/_sin_delete/_sin_reemplazo`, CHECK de rol/estado/numero 1–6, herramienta ≤ 64, `argumentos_json` ≤ 2048) + `migrations/asistente_test.go`; `esquema_test.go` suma las 3 tablas. Flag `asistente_enabled` (false, PC-5, `AplicaReinicio`) en `shared/flags` y `config/features.json`. `config/ia.json` con `asistente {cupo_diario: 30}` (1–200, sin `enviar_costos`) y `Config.CupoDiario` en `compras_ia/servicio/config.go`.
- **T2:** `compras_ia/dominio/{asistente,argumentos,catalogo_asistente}.go` (puertos `Conversador` y `Herramienta`, `MaxPasos=6`, `Plazo=90s`, validador estricto, catálogo solo `LECTURA`); falso `adaptadores/falso/conversador.go` (prioridad Error > Responder > Guion > palabras clave; cuenta y guarda pedidos; «subí 10% el aceite» sin funciones).
- **T3:** `compras_ia/adaptadores/herramientas/` con las 11 funciones, interfaces angostas solo de lectura y DTO de lista blanca. Pruebas: `TestHerramientas_ListaBlanca`, `_SoloMetodosDeLectura`, `_MasVendidosDesdeRentabilidad`, `_VentasSinFiado`, `_Rentabilidad`, `_ComprasResumen`, `_CompararCostos`, `_RangoInvalido`, `_Declaraciones`.

Desvíos / decisiones menores:
1. `asistente_enabled` es **opcional al cargar** (si falta vale `false`), igual que `fiado_plazo_dias`: un `features.json` ya instalado no corta el arranque.
2. `Herramienta` es interfaz con `Declaracion()` y `Ejecutar` (sin `UsaCostos`, por el ajuste 1); la clase la valida `NuevoCatalogoAsistente`.
3. `productos_mas_vendidos` ordena por **monto** (Rentabilidad ordena por ganancia neta); las filas sin `ProductoID` se juntan en una sola «Sin producto / varios» (solo monto, sin cantidad).
4. `rentabilidad` no manda la cuenta corriente ni los avisos de comisión; `ventas_resumen` no manda productos.
5. `cobros_recibidos` lee hasta 500 cobros del servicio y filtra por día local en la herramienta (el servicio no filtra por fecha).
6. `asistente_mensaje.texto` tiene CHECK 1–20000 letras (el servicio acota pedido a 1000 y respuesta a 4000).
7. Las herramientas dependen de servicios que exigen dispositivo en el `ctx` (`pos/servicio`): el servicio del asistente tiene que pasar el `ctx` de la petición (tandas 4 y 6).

## Tandas 4 a 6 (backend-dev)
Hecho, con pruebas primero (RF-82, RN-24, CP-52, CP-53, CP-55, CP-56, CP-57, HU-23):
- **T4:** `compras_ia/adaptadores/sqlite/asistente.go` (`RepoAsistente`, sin estado propio: escribe en la tx de quien llama, lee por `Lector()`), `compras_ia/dominio/registro_asistente.go` (registros) y errores nuevos en `dominio/errores.go`; `compras_ia/servicio/asistente.go` (`Asistente`, `DepsAsistente`). Orden de chequeos: Dueño verificado (`Exento`), flags, clave, texto (1–1000 letras, sin corridas de 7+ dígitos), conversación, uno por vez, cupo. Pedido registrado → consume cupo; cada paso se inserta con `context.WithoutCancel` antes de mandar el resultado al modelo (si falla: se corta, queda el mensaje final y vuelve `ErrRegistroAsistente`); nombre ≤ 64 y argumentos ≤ 2 KiB como JSON válido `{"truncado":true,...}`; resultado ≤ 16 KiB igual. Pruebas en `servicio/asistente_test.go` (MasVendidosIgualAlRanking, FuncionFueraDeCatalogo, NoCambiaPrecios, CortaASeisPasos, CortaA90s con herramienta lenta que respeta y que ignora el contexto, Cancelar, UnoPorVez, CupoDiario, SinClave, Desactivado, DuenoSinVerificar, TextoDelPedido, Historial, TopesDeLoGuardado, PasoSinRegistroCorta, ErroresDelProveedor).
- **T5:** `compras_ia/adaptadores/gemini/conversador.go`: `Cliente.Turno` sobre Interactions (`store:false`, `tools` de tipo function, `user_input`/`model_output`/`function_result` con `call_id`, pasos del modelo reenviados tal cual, `UseNumber`). Pruebas `TestConversador_*` con `httptest`.
- **T6:** `compras_ia/adaptadores/http/asistente.go` (las 5 rutas, sin `envia_costos`), las 5 rutas en `permisos.Vedadas`, `armarAsistente` en `cmd/server/llmclave.go` y cableado en `main.go` (`POS_LLM=falso` usa el falso). `cmd/server/asistente_test.go`: CP-56, CP-55 (con Gemini cortado por el transporte solo-loopback y con la IA colgada a mitad de pedido), flujo HU-23 contra `GET /api/informes/rentabilidad`, asistente desactivado.

Desvíos / decisiones menores:
1. Rutas en `RutasAsistente` (mismo archivo `asistente.go`); `rutas.go` no se tocó: se registra aparte en `main.go`.
2. `Cliente` de Gemini implementa los dos puertos (`dominio.LLM` y `dominio.Conversador`); no hay tipo nuevo.
3. Un pedido cortado por el cliente (se cae la conexión) queda `CANCELADO`.
4. `Cancelar` entre el chequeo de «uno por vez» y el primer turno contesta `sin_consulta_en_curso` (ventana de microsegundos).
5. La prueba CP-52 del servicio compara contra un `Rentabilidad` falso del mismo período; la prueba de `cmd/server` lo hace contra el endpoint real con ventas reales.

## Ronda 1 de revisión (correcciones)
- `rentabilidad`: «Sin producto / varios» se reubica por ganancia neta antes de recortar a 20 (`productos_mas_vendidos` ya ordenaba por monto antes de recortar; se agregó prueba de tabla para ambas).
- Historial del modelo: los DUENO consecutivos sin respuesta se descartan (queda el más reciente, y el último previo del Dueño no se duplica con el pedido nuevo).
- Bucle: antes de cada turno al proveedor se vuelve a chequear `Exento`; si se desverificó, corta como CANCELADO (sin texto propio para ese caso).
- Pruebas nuevas: rechazo RECHAZADA con mensaje, orden turno→paso→turno, nombre con instrucción como dato, desverificación a mitad. `ErrTextoConDocumento` y `caja_turno_actual` (sin fondo/efectivo/cajero) ya estaban cubiertas por `TestAsistente_TextoDelPedido` y la lista blanca/`prohibidos`.
- `ofertas_vigentes`: el campo JSON `cantidad_minima` pasa a `unidades_minimas` (unidades enteras, N de «llevando N»); se actualizó la lista blanca de la prueba.
