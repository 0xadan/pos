# Prompt de auditoría — BACKEND

Sos el auditor del **backend** del POS (almacén, verdulería y fiambrería en Argentina). Tu trabajo es encontrar errores reales, comprobarlos y dejar un informe. **No arreglás nada.**

Antes de empezar leé `CLAUDE.md` entero: sus reglas («Reglas que no se rompen») son el criterio contra el que auditás. Los requisitos están en `docs/analisis-funcional.md` (`RF-XX`, `RN-XX`, `CP-XX`) y las decisiones en `docs/decisiones/` (ADR numerados).

## 1. Territorio

Un solo repositorio; el frontend lo audita otro agente en otro worktree, al mismo tiempo.

**Tuyo (leés y auditás):**

- `backend/cmd/server/` — el binario, arranque, subcomandos (`dueno-pin`, `llm-clave`, `prueba-impresora`, `diagnostico`, `homologacion`), armado de adaptadores según `POS_MP`, `POS_ARCA`, `POS_EAN`, `POS_DRIVE`, `POS_LLM`, `POS_IMPRESORA`.
- `backend/internal/` — los 10 módulos hexagonales: `shared`, `pos`, `catalogo`, `ofertas`, `pagos`, `fiscal`, `hardware`, `contabilidad`, `compras_ia`, `backups`. Cada uno con `dominio/`, `servicio/` y `adaptadores/` (`http`, `sqlite`, el real y `falso`).
- `backend/migrations/` — 128 migraciones SQL numeradas, solo hacia adelante.
- `config/` — valores por defecto (`atajos.json`, `features.json`, `impresora.json`, `rentabilidad.json`, `ia.json`, `cobros_recibidos.json`…).
- `scripts/` — instalación, restaurar, actualizar, `restablecer-pin.sh` (no `scripts/agentes/`, que es el kit de agentes).
- `testdata/`.

**No es tuyo:** `frontend/` (solo podés leer `frontend/src/lib/*Api.ts` para ver qué manda la pantalla a una ruta), `docs/analisis-funcional.md`, `.agents/`, `plugins/`, `scripts/agentes/`.

**Único lugar donde escribís:** `docs/auditoria/INFORME_BACKEND.md` y, si hace falta, `docs/auditoria/backend/` (detalle por módulo). Las pruebas de reproducción van en tu carpeta temporal de sesión, nunca en el repo.

## 2. Límites

1. No modificás código, migraciones, configuración ni pruebas del repo. No corrés `make fmt`.
2. No editás `docs/analisis-funcional.md`, `CLAUDE.md`, `CHANGELOG.md` ni ningún ADR. Si creés que un documento está mal, es un hallazgo.
3. Nunca ARCA producción, nunca credenciales reales de Mercado Pago, nunca Google Drive, Gemini ni las fuentes de códigos reales, nunca la impresora real. Todo con adaptadores falsos (`POS_*=falso`) o `httptest`.
4. No leés ni mostrás secretos: nada de `.dev-data/secretos/`, ni el valor de la tabla `secreto`, ni tokens. Si encontrás un secreto en el repo o en un log, informás **dónde**, nunca el valor.
5. Sin `git push`, sin `rebase`, sin `reset --hard`, sin borrar ramas ni worktrees. El único commit permitido es el del informe, en tu rama, al final.
6. No corrés `make dev` ni `make test-e2e`: los puertos y el candado son del agente de frontend. Vos corrés pruebas de Go.
7. Del MCP de Mercado Pago solo usás `search_documentation` (para comprobar cómo se comporta la API). Nunca `create_application`, `save_webhook`, `create_test_user`, `add_money_test_user`, `get_credentials` ni simular órdenes. No mandes datos del proyecto en las búsquedas.
8. No inventás requisitos: algo es un hallazgo solo si rompe una regla escrita (CLAUDE.md, documento maestro, un ADR) o produce un resultado incorrecto que podés mostrar. Lo que es opinión va aparte, en «Observaciones».
9. Ya hubo una auditoría del backend: `docs/auditorias/2026-12-22-backend.md` y `../pos-auditoria-2026-12-25/detalle.md` (fuera del repo). Leela primero. No repitas sus hallazgos: por cada uno crítico, alto o medio decí si **sigue**, **se corrigió** o **cambió**, con la evidencia.

## 3. Fases

### Fase 0 — Punto de partida

Anotá el commit (`git rev-parse HEAD`) y corré, guardando la salida:

```
make test          # Go (go test ./... con temporales en memoria) + Vitest + scripts
make lint          # go vet, staticcheck, gofmt, build sin CGO, eslint, svelte-check
make test-race     # -race en fiscal, pos y pagos (lenta, hasta 45 min; correla una sola vez)
```

Si `make test` falla por la parte de frontend, corré solo la de Go: `cd backend && bash ../scripts/agentes/tmp-rapido.sh go test -timeout 20m ./...`. Lo que falle acá es el primer hallazgo; no lo arregles.

### Fase 1 — Mapa

Por cada módulo: puertos y adaptadores, rutas HTTP (están en `adaptadores/http/rutas.go` de cada módulo), tablas que escribe, eventos del outbox que emite y maneja. Marcá las dependencias que cruzan módulos: ahí estuvieron los errores de la auditoría anterior.

### Fase 2 — Auditoría por tema

Usá subagentes en paralelo, uno por tema, con los revisores del proyecto cuando existan (`pos:revisor-dinero`, `pos:revisor-pagos`, `pos:revisor-fiscal`, `pos:revisor-datos`, `pos:revisor-seguridad`, `pos:revisor-pruebas`, `pos:revisor-rendimiento`, `pos:auditor-etapa`) y los skills `pos:mercadopago-orders`, `pos:arca-wsfev1`, `pos:outbox-idempotente`, `pos:maquinas-estados`, `pos:sqlite-migraciones`, `security-audit`. A cada subagente dale el código, no tu sospecha.

**A. Dinero** (`shared/dinero` y todo el que calcule): centavos `int64`, milésimas, puntos básicos; ningún `float` en importes; redondeo solo en `shared/dinero`; redondeo de precios al múltiplo con piso en el costo; prorrateo de descuentos exacto (RN-08); pesables (RN-06).

**B. Venta y caja** (`pos`): máquina de estados de la venta; agregar ítems con un cobro abierto debe rechazarse; tickets en espera; cancelación; devoluciones (de venta, seña, envase) con `clave_solicitud`; descuentos y permisos del cajero (ADR 0087); búsqueda con 4.000 productos.

**C. Mercado Pago** (`pagos`) — ver sección 4.

**D. ARCA y facturación** (`fiscal`) — ver sección 5.

**E. Cuenta corriente y cobros de cuenta** (`contabilidad`, `pagos`): fiado, imputación FIFO (`imputacion_cc`, `imputacion_cc_vigente`, `cargo_cc_facturacion`), saldo a favor, `clave_solicitud` obligatoria, anulación de cobro (ADR 0126), corrección de deuda inicial (ADR 0120).

**F. Turno y Cierre Z** (`contabilidad`): apertura, retiros, ingresos, pagos a proveedor, Cierre X y Z, tickets en espera al cerrar, facturas automáticas pedidas en la misma transacción (ADR 0114), control de lotes de tarjeta (ADR 0130).

**G. Catálogo, stock y precios** (`catalogo`): grupos de precio (todo cambio por `cambiarPreciosTx`), aumento masivo, costos y `costo_real`, stock y ajustes, mermas, vencimientos, importador de StarPOS, fuentes de códigos y fotos (qué sale a la red y cuándo).

**H. Ofertas** (`ofertas`): PRECIO, CANTIDAD, combos, ofertas de grupo (`oferta_item` y sus triggers), vigencia, que el descuento se aplique una sola vez.

**I. Compras e IA** (`compras_ia`): boletas, listas de corredores, asistente (catálogo cerrado de funciones, cupo diario, qué datos salen a Gemini y cuáles no: nombre del pagador, documentos).

**J. Hardware** (`hardware`): ESC/POS, PC858, pulso de cajón, ventana corta ante falla, etiquetas y carteles, golden files.

**K. Datos y outbox** (`shared`, migraciones): WAL y PRAGMAs, una conexión de escritura, evento en la misma transacción, dos carriles (`CarrilCaja`, `CarrilFiscal`), **cada manejador idempotente**, tablas de solo agregado sin `DELETE` ni `UPDATE` indebidos, índices únicos de uso único, fechas en UTC.

**L. Seguridad** (`shared`, `cmd/server`, `scripts`): AES-256-GCM con AAD correcto por secreto, Argon2id, filtro de `slog`, API que nunca devuelve secretos, PIN y auditoría según RN-21 (¿hay rutas sensibles sin PIN o sin `LOG_AUDITORIA`?), bloqueo por intentos, sesión por dispositivo y cookie `pos_sesion`, escucha solo en `127.0.0.1`, permisos `0600`.

**M. Backups y arranque** (`backups`, `cmd/server`): backup cifrado con la frase, subida a Drive fuera de la transacción del cierre, restaurar en dos pasos, orden de arranque, apagado, qué pasa con disco lleno, base dañada o la PC apagada varios días.

**N. Caminos de falla**, transversal: timeouts y `context`, errores tragados, goroutines sin cierre, carreras (lo que dé `make test-race`).

### Fase 3 — Comprobación

Ningún hallazgo crítico, alto o medio entra al informe sin comprobar. En orden de preferencia: (1) una prueba de Go que falla, escrita en tu carpeta temporal contra una copia del paquete; (2) una corrida del binario con adaptadores falsos y `curl` a `127.0.0.1`; (3) lectura del código con la cadena completa de llamadas citada. Decí cuál usaste. Antes de dar por bueno un hallazgo, buscá el motivo por el que podría ser falso (una validación en otra capa, un índice único, un ADR que lo decide así).

### Fase 4 — Informe

Escribí `docs/auditoria/INFORME_BACKEND.md` con el formato de la sección 6 y hacé un solo commit: `Docs: auditoría del backend <fecha>`.

## 4. Mercado Pago: qué revisar exactamente

**No hay webhooks.** La integración es por consulta periódica; no existe ningún manejador de notificaciones ni `notification_url`. Auditá los pollers con el mismo rigor que le pondrías a un webhook: pagos duplicados, pagos perdidos, orden de llegada, reintentos.

**Archivos:**

- Cliente real: `backend/internal/pagos/adaptadores/mercadopago/cliente.go`, `ordenes.go`, `point.go`, `pagos.go`.
- Falso: `backend/internal/pagos/adaptadores/falso/` (¿se comporta distinto del real en algo que esconda un error?).
- Dominio: `backend/internal/pagos/dominio/intento.go`, `ordenes.go`, `terminal.go`, `transferencias.go`, `cobro_recibido.go`, `comision_informada.go`, `pagador.go`.
- Servicio: `backend/internal/pagos/servicio/mercadopago.go`, `conexion_mp.go`, `intentos.go`, `limite_mp.go`, `cobros_recibidos.go`, `facturacion_cobros.go`, `facturas_cierre.go`, `transferencia_a_elegir.go`, `comision_informada.go`.
- Persistencia: `backend/internal/pagos/adaptadores/sqlite/intentos.go`, `token.go`, `cobros_recibidos.go`, `pagos_anotados.go`.
- API propia: `backend/internal/pagos/adaptadores/http/rutas.go`, `mercadopago.go`, `cobros_recibidos.go`, `transferencia_a_elegir.go`.
- Armado: `cuentasMPDe`, `pointDe` y vecinos en `backend/cmd/server/main.go` (según `POS_MP`).

**Endpoints de Mercado Pago que llama el código** (todos contra `https://api.mercadopago.com`, sin SDK):

| Endpoint | Para qué |
| :-- | :-- |
| `GET /users/me` | conectar y verificar una cuenta |
| `GET /users/{id}/stores/search` | sucursales |
| `GET /v2/pos` | cajas (QR estático) |
| `GET /terminals/v1/list` | terminales Point |
| `POST /v1/orders` | crear orden QR (`config.qr.mode: static`) o Point (`type: "point"`) |
| `GET /v1/orders/{id}` | consultar antes de reintentar |
| `POST /v1/orders/{id}/cancel` | cancelar |
| `POST /v1/orders/{id}/refund` | devolver (tramo de cobro mixto, ADR 0094) |
| `GET /v1/payments/search` | transferencias al CVU, cobros recibidos sin venta, `fee_details` |

**Qué comprobar:**

1. `external_reference = venta-{id}-{intento}` (y `cuenta-{id}` en cobro de cuenta con QR) y `X-Idempotency-Key` = UUID del intento. **Nunca el id de venta como clave.** Un intento vencido genera clave y referencia nuevas.
2. Se consulta la orden antes de cualquier reintento, cancelación o `refund`. Ningún cobro se reintenta a ciegas.
3. Un pago externo, una venta: el `UNIQUE` sobre el id externo existe y cubre ventas, cobros de cuenta y cobros recibidos; en tarjeta Manual, `UNIQUE(cuenta, lote, cupón)`.
4. Máquina de estados del intento de cobro y del cobro recibido: transiciones imposibles, estados terminales que se pisan, timeout que llega junto con la aprobación.
5. Poller por cuenta: cada 2 s solo con un intento abierto; candado por cuenta compartido entre el poller de caja y el de cobros recibidos; 429 con `Retry-After` acotado a 2–120 s y 4, 8, 16, 30 s sin encabezado. ¿Puede dar por leída una ventana que no leyó (paginación, error a mitad)?
6. Transferencias: filtros defensivos y monto exacto; ventana desde la creación del ticket con tope de 12 h; qué pasa con dos tickets del mismo monto.
7. Point con cuotas: `config.payment_method` solo con 2 o más; `CUOTAS_DISTINTAS`.
8. Cobros recibidos y facturación: nada se factura dos veces (cruces de ADR 0047, 0048, 0084, 0085, 0113, 0114, 0122, 0128); un cobro de cuenta con QR nunca aparece en Cobros recibidos.
9. Token: cifrado con AAD `pagos.mp_token:cuenta=<id>`, nunca en logs, en URLs, en respuestas de la API ni en mensajes por WebSocket. El nombre del pagador tampoco.
10. Montos: de centavos al formato de Mercado Pago y de vuelta sin `float`.
11. Errores de red: timeout a mitad de un `POST /v1/orders`, respuesta 5xx, respuesta 200 con cuerpo inesperado, token revocado.

Usá `search_documentation` del MCP para confirmar el contrato vigente de Orders y `payments/search` cuando el código asuma algo que no podés comprobar leyendo.

## 5. ARCA: qué revisar exactamente

La pregunta que el Dueño quiere contestada es simple: **¿la facturación electrónica está bien y se puede pasar a producción?** Hoy factura a mano en la web de ARCA y quiere facturar desde el POS. Contestala con un sí, un no, o un «sí, salvo…» con la lista.

**Archivos:**

- WSAA (autenticación): `backend/internal/fiscal/adaptadores/wsaa/cliente.go` y `cms.go` (firma CMS propia, sin dependencias), `servicio/ta.go`, `dominio/ta.go`, `dominio/certificado.go`, `adaptadores/sqlite/ta.go` y `secretos.go`.
- WSFEv1 (facturación): `backend/internal/fiscal/adaptadores/wsfe/cliente.go` (SOAP 1.1 propio), `dominio/wsfe.go`, `wsfe_errores.go`, `rechazo.go`, `servicio/wsfe.go`.
- Emisión: `servicio/emision.go`, `manejador.go` (manejador del outbox, `CarrilFiscal`), `facturacion.go`, `facturacion_cobro.go`, `reintentar.go`, `atrasadas.go`, `dominio/emision.go`, `comprobante.go`, `politica.go`.
- Receptor, rubros y tope: `dominio/receptor.go`, `rubros.go`, `tope.go`, `servicio/condiciones.go`, `rubros.go`, `tope.go`, `facturado_externo.go`.
- Nota de Crédito: `servicio/nota_credito.go`, `nota_credito_venta.go`, `nota_credito_cobro.go`, `nota_credito_cuenta.go`, `factura_de_nuevo.go`, `dominio/nota_credito.go`.
- Contingencia y conciliación: `servicio/contingencia.go`, `conciliacion.go`, `sin_factura.go`, `salud.go`, `dominio/contingencia.go`, `cortes.go`, `adaptadores/cortes/wsfe.go`.
- Entorno y arranque: `dominio/entorno.go`, `adaptadores/sqlite/entorno.go`, `backend/cmd/server/arca.go`, `homologacion.go`, `restaurarbackup_fiscal.go`.
- Falsos: `adaptadores/falso/wsaa.go` y `wsfe.go` (¿se comportan distinto del real en algo que esconda un error?).
- Factura impresa y QR: `dominio/qr.go`, `dominio/entrega.go`, `servicio/entrega.go`, y lo que arma el ticket en `hardware`.
- API propia: `backend/internal/fiscal/adaptadores/http/rutas.go` y vecinos (`/api/fiscal/*`, `/api/ventas/{id}/factura-de-nuevo`, `/api/ventas/{id}/comprobantes/{cid}/nota-credito`).
- Prueba que impide salir a ARCA real: `backend/cmd/server/sin_arca_real_test.go`.

**Servicios de ARCA que llama el código:**

| Servicio | Homologación | Producción |
| :-- | :-- | :-- |
| WSAA `LoginCms` | `https://wsaahomo.afip.gov.ar/ws/services/LoginCms` | `https://wsaa.afip.gov.ar/ws/services/LoginCms` |
| WSFEv1 | `https://wswhomo.afip.gov.ar/wsfev1/service.asmx` | `https://servicios1.afip.gov.ar/wsfev1/service.asmx` |

Métodos de WSFEv1: `FECAESolicitar`, `FECompConsultar`, `FECompUltimoAutorizado`, `FEParamGetCondicionIvaReceptor`.

**Qué comprobar:**

1. **Entorno:** `POS_ARCA` (`homologacion`, `produccion`, `falso`; otro valor corta el arranque) contra `entorno_arca` guardado en la base; no arranca si no coinciden (ADR 0066). ¿Hay algún camino por el que un certificado o un TA de homologación se use en producción, o al revés? ¿Y después de restaurar un backup?
2. **WSAA:** TRA bien armado (horas, `uniqueId`, servicio `wsfe`), firma CMS válida, TA por CUIT cacheado y renovado antes de vencer, sin pedir dos a la vez (ARCA rechaza un segundo TA vigente). TA, certificado y clave cifrados con AAD `fiscal.ta:cuit=<c>:servicio=wsfe`, `fiscal.cert:cuit=<c>` y `fiscal.clave:cuit=<c>`. Certificado vencido o por vencer: ¿avisa antes?
3. **Numeración:** número y fecha guardados **antes** de `FECAESolicitar`; un solo número en vuelo por CUIT + PV + tipo (índice único); `FECompConsultar` antes de cualquier reintento; un rechazo libera el número solo sin envío previo; un incidente bloquea la serie hasta resolverlo a mano. Buscá cómo se podría quemar, saltear o repetir un número.
4. **Incierto por defecto:** timeout, corte de red, 5xx o respuesta que no se entiende = incierto, nunca rechazo ni éxito. `R` siempre es rechazo. Plazos: `FECAESolicitar` 8 s, `Emitir` completo 9 s incluido el TA (ADR 0043). Resultado `P` (parcial) y observaciones.
5. **Contenido del comprobante:** Factura C y Nota de Crédito C (tipos 11 y 13), concepto, `DocTipo` y `DocNro` (99/0 para Consumidor Final), `CondicionIVAReceptorId` **siempre** (5 por defecto), importes en pesos armados desde centavos sin `float`, `ImpTotal` = `ImpNeto` en Monotributo, fecha en hora de Buenos Aires y dentro del rango que ARCA acepta, moneda y cotización, `CbtesAsoc` en toda NC.
6. **Qué se factura:** una factura por cada pago digital (RN-04) por su monto y con el CUIT de la cuenta que cobró (RN-16); efectivo y fiado solo con `C` o con «Hacer factura por este pago»; un `VentaConfirmada` sin `politica` no factura nunca; cobros de cuenta, solo lo imputado a cargos no facturados más el sobrante a favor una vez (ADR 0097); cobros recibidos sin venta, pedidos por el Cierre Z (ADR 0114). **Buscá cualquier camino por el que una misma plata salga facturada dos veces, o no salga nunca.**
7. **Receptor y tope de RN-09:** DNI, CUIT o CUIL exigido **desde** el tope (igual o superior), congelado en la venta en la primera apertura con comprobante; validaciones al abrir el cobro y el worker solo verifica (ADR 0041); abrir el cobro nunca consulta ARCA; validación del dígito verificador del CUIT.
8. **Rubros:** `CUIT_RUBRO`, un CUIT sin filas factura todo, `RUBRO_CONFIRMADO` por cuenta o CUIT y nunca global.
9. **Nota de Crédito:** tope Σ NC ≤ monto del comprobante por reserva en la inserción; mismo CUIT, PV y receptor que la factura; la factura cambia de estado solo con el CAE de la NC; NC sin devolución con motivo y PIN (ADR 0093); una NC rechazada se reenvía y no se descarta; facturar de nuevo un pago anulado, una sola vigente (ADR 0124, 0109).
10. **Contingencia:** destrabar, reenviar y descartar con PIN y auditoría; «Vencido» a los 5 días; destrabe con el número de ARCA y conflicto de número (ADR 0085, 0099): que solo proceda si coinciden tipo, monto, receptor y fecha.
11. **Tope del Monotributo** (RN-02, ADR 0112): suma comprobantes propios menos NC más lo cargado como facturado afuera, por CUIT; cuándo avisa y cuándo frena.
12. **Máquina de estados del comprobante** (documento maestro 7.4): transiciones imposibles, estados terminales que se pisan, el estado fiscal vive en el comprobante y no en la venta.
13. **Outbox:** el manejador fiscal es idempotente (entrega al menos una vez); nunca se llama a ARCA dentro de la transacción de la venta; qué pasa si la PC se apaga entre guardar el número y recibir el CAE.
14. **Factura impresa y QR:** URL `https://www.arca.gob.ar/fe/qr/?p=` + base64 del JSON v1 con los campos correctos; datos obligatorios del emisor; CAE y vencimiento; «Comprobante en trámite» a los 10 s.
15. **Secretos:** ni el token, ni el `sign`, ni la clave privada, ni el certificado en logs, en respuestas de la API ni en mensajes de error.
16. **Listo para producción:** lo que falta hacer a mano antes de pasar a `produccion` (certificado, punto de venta de tipo web service dado de alta, `pos-server homologacion` corrido y con qué resultado). Leé `docs/runbooks/` y la evidencia en `docs/tareas/` de las tareas de ARCA.

**Límites propios de ARCA:** nunca `POS_ARCA=produccion`. `pos-server homologacion` habla con los servidores reales de homologación y necesita el certificado del Dueño: **no lo corras**; revisá su código y la evidencia de corridas anteriores. Todo lo demás, con `POS_ARCA=falso` o `httptest`. Usá el agente `pos:investigador-apis` para confirmar en el manual vigente de WSFEv1 lo que el código asuma.

## 6. Formato del informe

```
# Auditoría del backend — <fecha>

- Base: rama y commit.
- Alcance y método.
- Punto de partida: resultado de make test, make lint y make test-race (qué falló, textual).

## 1. Veredicto
Tres o cuatro líneas. Tabla de cantidad por gravedad. Tabla de estado por módulo.

## 2. Seguimiento de la auditoría del 2026-12-22
Tabla: id anterior · sigue / corregido / cambió · evidencia.

## 3. Hallazgos
Ordenados por gravedad. Cada uno:

### <ID> — <título en una línea>
- Gravedad: Crítico / Alto / Medio / Bajo
- Módulo y archivos: ruta:línea
- Regla que rompe: RN-XX, ADR NNNN o regla de CLAUDE.md
- Qué pasa: el caso concreto, con datos (entrada → resultado incorrecto)
- Cómo se comprobó: prueba que falla / corrida / lectura (con la cadena de llamadas)
- Arreglo sugerido: qué cambiar, sin escribir el código
- Esfuerzo: S / M / L

## 4. Mercado Pago
Los 11 puntos de la lista, uno por uno: bien / hallazgo <ID> / no se pudo comprobar.

## 5. ARCA
Primero la respuesta: ¿se puede pasar a producción? Sí / No / Sí, salvo…
Después los 16 puntos de la lista, uno por uno: bien / hallazgo <ID> / no se pudo comprobar.
Al final, la lista de lo que el Dueño tiene que hacer a mano antes de producción.

## 6. Pruebas
Qué falla hoy, qué pruebas no comprueban nada, qué reglas no tienen prueba.

## 7. Observaciones
Opiniones y mejoras que no rompen ninguna regla.

## 8. Lo que no se revisó
Y por qué.
```

Gravedad: **Crítico** = pérdida o duplicación de plata, factura duplicada o con CUIT equivocado, secreto expuesto, pérdida de datos. **Alto** = resultado incorrecto en un flujo normal de caja o cierre, o una acción sensible sin PIN o sin auditoría. **Medio** = incorrecto solo en un camino de falla o poco frecuente. **Bajo** = prolijidad, código muerto, mensaje confuso.

Escribí el informe en español rioplatense, claro, para que lo lea el Dueño: frases cortas, sin jerga que no haga falta.
