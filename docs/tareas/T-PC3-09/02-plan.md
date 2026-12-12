# Plan — T-PC3-09 Tope anual, proyección y recategorización

Estado: **borrador v2** (huecos 1, 2, 4, 5 y 7 con la recomendación del analista; v2 suma los CAMBIOS del Dueño delegado y del abogado del diablo)

## Resumen (lo que ve el Dueño)
En Configuración → CUITs aparece el bloque **«Tope anual»**: carga de topes por categoría con fecha de vigencia (PIN) y, por cada CUIT, lo facturado en los últimos 12 meses (Facturas − NC con CAE) y aparte «en trámite $X», el % del tope con color (amarillo desde 80%, rojo desde 95%) y «A este ritmo llega al tope en N meses». Aclara que mide lo facturado desde el POS, no los ingresos brutos que usa ARCA. Al abrir la caja del 1/1 al 5/2 y del 1/7 al 5/8 sale el aviso «Recategorización hasta el 5 de agosto» (o «5 de febrero») con el facturado de cada CUIT; no bloquea y se cierra con «Entendido». En el cobro se preselecciona la cuenta/CUIT con más margen y se avisa si el elegido está en amarillo o rojo; nunca cambia de CUIT solo. Todo con datos locales: no consulta ARCA. Pruebas: Go (tabla + SQLite), Vitest y Playwright.

## Decisiones adoptadas (huecos del análisis)
1. **Qué suma** (h1). Verificado en el código: `fecha_cbte` es ISO `AAAA-MM-DD` (CHECK de 0019) y una NC con CAE solo está en `FacturadaCAE` (nunca `ConNC*`).
   - **Facturado oficial** `F` = facturas `tipo_cbte=11` en `FacturadaCAE`/`ConNCParcial`/`AnuladaConNC` − NC `tipo_cbte=13` en `FacturadaCAE`. `RechazadaARCA` y `Descartado` no cuentan.
   - **En trámite** `P` = facturas `tipo_cbte=11` en `PendienteCAE` (lado seguro). Se muestra aparte; las NC pendientes **no** restan.
   - **Nivel y alerta** usan `F + P`; margen, sugerido y proyección también (lado seguro). El número «facturado» que se muestra es `F`.
   - **NC fuera de ventana** (lo seguro): la NC resta solo si su factura (`cbte_asociado_id`, que 0026 hace obligatorio en tipo 13) tiene `fecha_cbte` dentro de la ventana. Como la NC es posterior a su factura, queda en la ventana también. Una factura fuera de ventana no suma, así que su NC no resta: el facturado nunca baja de más.
2. **Topes** (h2): tabla vacía, sin semilla; los carga el Dueño. Sin tope vigente: «Falta cargar el tope», sin %, sin alerta y el CUIT no se sugiere.
3. **Umbrales** (h3), con `A = F + P`: amarilla `A·100 ≥ T·80`, roja `A·100 ≥ T·95`, «superado» `A ≥ T` (enteros exactos; el % mostrado va truncado en pb). CP-09 dice 79%: la tarea cierra CP-09 con 80% y **no cierra el CP-09 literal hasta que el Dueño real apruebe la propuesta 0034**.
4. **Sugerido** (h4/h5): entre los CUIT de `CuitsParaFacturar` con tope vigente y certificado no vencido. Se **excluye** el que tiene `A ≥ T`. Orden: primero los que no están en rojo, por mayor margen `T − A` en centavos; los rojos (≥ 95%) solo si no hay otro. Empate → menor CUIT. Ninguno → sin sugerido (vuelve el orden actual). Se compara en centavos aunque los CUIT tengan topes distintos (es lo que queda por facturar antes del límite, que es lo que importa); queda documentado en el ADR. Siempre el de más margen (opción a); la diferencia con 10.6 #4 va al Dueño real (propuesta 0034).
5. **Proyección** (h7): `días` = desde `MIN(fecha_cbte)` **solo de facturas** (`tipo_cbte=11` con CAE o en trámite) de la ventana hasta hoy, ambos inclusive (máx. los días de la ventana). Mes = 30 días; `meses = ⌈(T−A)·días / (A·30)⌉`. `A ≤ 0` → «Sin datos para proyectar»; `A ≥ T` → «Ya llegó al tope». HU-21: A=60%, 225 días ⇒ 8%/mes ⇒ 5 meses. Limitación aceptada (ADR): al alternar CUIT, el ritmo histórico de cada uno no predice el futuro.
6. **Ventana** (h12): `fecha_cbte` en `(inicio, hoyBA]`, con `inicio` = mismo día de hace 12 meses en hora de Buenos Aires. Si ese día no existe (29/2), se toma el último día del mes, sin `AddDate`, que normaliza a 1/3: 2028-02-29 → inicio exclusivo 2027-02-28. **Tope vigente** (h11): la fila de la categoría con mayor `vigencia_desde ≤ hoyBA`, para toda la ventana. La categoría de `cuit_monotributo` se normaliza (trim + mayúscula). Si no es `[A-K]`: «Falta cargar el tope» y el aviso «Categoría inválida en el CUIT».
7. **Recordatorio** (h6): fechas BA 1/1–5/2 y 1/7–5/8 inclusive; aviso por turno hasta «Entendido» (descarte en `localStorage` por `turno_id`+vencimiento). **Dónde** (h9/h10): bloque en Configuración → CUITs (sin vista nueva) y aviso en la caja al abrir + en el modal de cobro. Sin atajo nuevo.
8. **Alta/edición de tope** (h8): PIN del Dueño y auditoría `CONFIGURACION_CAMBIADA` (fila «Cambio de configuración» de RN-21 que ya existe; la propuesta solo lo aclara). Se editan monto y vigencia; no se borra.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0029_tope_monotributo.sql` | N | Tabla `tope_monotributo` + índice parcial de `comprobante_fiscal` para el acumulado |
| `backend/migrations/tope_monotributo_test.go` | N | CHECK, UNIQUE e índice usado (`EXPLAIN QUERY PLAN`) |
| `backend/internal/shared/dinero/dinero.go` (+`_test`, `sinfloat_test`) | M | `MultiplicarDividirHaciaArriba(a,b,d)` (techo, sin overflow, reusa `multiplicarDividir`) y `ProporcionPB(parte,total)` truncada |
| `fiscal/dominio/tope.go` (+`_test`) | N | `TopeMonotributo`+`Validar`, `VentanaTope(ahora)`, `NormalizarCategoria`, `TopeVigente`, `EstadoTope(F,P,T,días)` (nivel, pb, margen, proyección), `ElegirSugerido`, `Recordatorio(ahora)`. Puro, sin float |
| `fiscal/servicio/tope.go` (+`_test`) | N | `ResumenTopes`, `SugerenciaTope(ctx,q)`, `AltaTope`/`EditarTope` (PIN vía `verificarPIN`, auditoría en la misma transacción) |
| `fiscal/servicio/servicio.go` | M | `Repositorio` suma `ListarTopes`, `InsertarTope`, `ActualizarTope`, `FacturadoPorCuit` |
| `fiscal/adaptadores/sqlite/tope.go` (+`_test`) | N | Consultas; `FacturadoPorCuit(desde,hasta)` → `{facturado, en_tramite, primera_factura}` por CUIT en un `SELECT … GROUP BY cuit` |
| `fiscal/adaptadores/http/tope.go` (+`_test`), `rutas.go` | N/M | Endpoints de abajo |
| `pos/servicio/factura_manual.go` | M | Puerto `CuitsFacturables` suma `SugerenciaTope(ctx,q) (SugerenciaTope, error)` |
| `pos/servicio/aptitud_cobro.go` (+`_test`) | M | `AptitudCobro` suma `CuitSugerido` y `TopesMonotributo []NivelTopeCuit` (no se toca `TopeCentavos`, que es el de RN-09); `CuentaAptitud` suma `CUIT` |
| `pos/adaptadores/fiscal/adaptador.go`, `pos/adaptadores/http/aptitud_cobro.go` | M | Delegar y serializar; fakes de pruebas de `pos` actualizados |
| `frontend/src/lib/topeApi.ts` (+test) | N | Cliente tipado de `/api/fiscal/tope` y `/api/fiscal/topes` |
| `frontend/src/lib/topeVista.ts` (+test) | N | Textos (nivel, %, proyección, «Falta cargar el tope», recordatorio), clase de color, clave de descarte |
| `frontend/src/components/configuracion/TopeAnual.svelte`, `Cuits.svelte` | N/M | Bloque «Tope anual»: tabla por CUIT + topes por categoría con alta/edición (`ModalPIN`) |
| `frontend/src/components/AvisoTope.svelte`, `views/CajaPC.svelte` | N/M | Aviso no modal (recordatorio + CUIT en alerta), botón «Entendido»; no cambia el modo de teclado |
| `frontend/src/lib/cobro.ts` (+test), `components/ModalCobro.svelte` | M | Preselección por sugerido; selector de la `C` arranca en el sugerido; aviso de nivel del CUIT elegido |
| `frontend/e2e/fiscal-tope.spec.ts` | N | Flujos de pantalla (abajo) |
| `docs/decisiones/0046-tope-anual-monotributo.md` | N | ADR (abajo) |
| `docs/propuestas/0034-tope-monotributo.md` | N | Propuesta al maestro (abajo) |
| `docs/ideas.md` | M | Una línea: nivel del tope con la venta en curso (`A + monto ≥ T`) |
| `CHANGELOG.md` | M | Entrada visible |

## Diseño
- **Módulos:** cálculo y topes en `fiscal`; `pos` solo consume la sugerencia por su puerto `CuitsFacturables` (adaptador `pos/adaptadores/fiscal`). Sin puertos externos nuevos: no hay sistema externo.
- **Datos — `0029_tope_monotributo.sql`:** `tope_monotributo (id INTEGER PK, categoria TEXT NOT NULL CHECK (categoria GLOB '[A-K]'), tope_anual_centavos INTEGER NOT NULL CHECK (> 0), vigencia_desde TEXT NOT NULL CHECK (GLOB fecha), created_at, updated_at)`, `UNIQUE (categoria, vigencia_desde)`. Columnas de 7.2 iguales; `created_at/updated_at` como el resto de las tablas (va en el ADR). Índice `comprobante_fiscal_tope ON comprobante_fiscal (cuit, fecha_cbte) WHERE tipo_cbte IN (11,13) AND estado NOT IN ('RechazadaARCA','Descartado')`. No es tabla de registro: se edita, no se borra.
- **Consulta** (una por CUIT agrupada, con `c.tipo_cbte IN (11,13)` y `fecha_cbte > ? AND fecha_cbte <= ?`):
  - facturado: `SUM(CASE WHEN tipo 11 AND estado IN ('FacturadaCAE','ConNCParcial','AnuladaConNC') THEN monto WHEN tipo 13 AND estado='FacturadaCAE' AND factura asociada (JOIN por cbte_asociado_id) en ventana THEN -monto ELSE 0 END)`;
  - en trámite: `SUM(CASE WHEN tipo 11 AND estado='PendienteCAE' THEN monto ELSE 0 END)`;
  - `MIN(CASE WHEN tipo 11 AND estado <> 'RechazadaARCA' AND estado <> 'Descartado' THEN fecha_cbte END)`.
  - Una `PendienteCAE` sin número no tiene `fecha_cbte` (CHECK de 0019): no se ve en la ventana. Se suma aparte por `created_at` en la ventana, lado seguro.
  - Derivado al consultar: no hay cache (CU-02 paso 5 se cumple solo).
- **Arrastre NC / `sin_nota_credito`:** el acumulado lee solo `comprobante_fiscal`, nunca devoluciones ni pagos. Una devolución con `sin_nota_credito` no resta (ese pago no tenía factura: ADR 0044 lo garantiza); una NC `PendienteCAE` no resta hasta su CAE (y su factura sigue sumando); un `Alt+W` facturado y devuelto sin NC queda sumado (riesgo conocido, T-PC3-07).
- **Estados (7.4):** no toca transiciones; solo lee estados del comprobante. Sin outbox ni eventos nuevos.
- **Integración con T-PC3-05:** `AptitudCobro` agrega `cuit_sugerido` y `topes_monotributo` leyendo la base local en la misma lectura. Nunca consulta ARCA (prueba con el WSFE falso: 0 llamadas).
  - Preselección de cuenta (RN-16), en `cuentaInicial` → `lib/cobro.ts`: aptas del sugerido (la integrada primero) > resto de las aptas en el orden actual (la integrada primero). Toda preseleccionada es apta (CP-28 sigue verde).
  - Lo elegido por el cajero no se pisa (flag existente). El backend no cambia `cuitFacturaDelCobro`: con varios CUIT la `C` sigue exigiendo elección explícita, que el frontend precarga con el sugerido.
- **API** (HTTP JSON; importes `*_centavos`, pb enteros):
  - `GET /api/fiscal/tope` → `{aclaracion, ventana:{desde,hasta}, cuits:[{cuit, razon_social, categoria, tope_anual_centavos|null, facturado_centavos, en_tramite_centavos, categoria_invalida, porcentaje_pb|null, nivel:"sin_tope"|"normal"|"amarilla"|"roja"|"superado", margen_centavos|null, proyeccion:{tipo:"meses"|"sin_datos"|"superado"|"sin_tope", meses?}}], cuit_sugerido|null, recordatorio:null|{vence:"AAAA-MM-DD"}}`. Sin PIN, solo lectura.
  - `GET /api/fiscal/topes` → `[{id, categoria, tope_anual_centavos, vigencia_desde}]`.
  - `POST /api/fiscal/topes {categoria, tope_anual_centavos, vigencia_desde, pin}` → 201; 409 `tope_duplicado`; 400 `datos_invalidos`; PIN malo → 403 como `GuardarDatos`.
  - `PUT /api/fiscal/topes/{id} {tope_anual_centavos, vigencia_desde, pin}` → 200; 404; 409.
  - `GET /api/caja/ticket/aptitud-cobro` suma `cuit_sugerido` (string|null), `topes_monotributo:[{cuit, nivel, porcentaje_pb|null}]` y `cuentas[].cuit`; `tope_centavos` (RN-09) no cambia.
- **Auditoría:** `CONFIGURACION_CAMBIADA`, entidad `tope_monotributo`, detalle `{accion:"tope_alta"|"tope_editado", categoria, vigencia_desde, tope_anual_centavos, antes?}`. Sin acción nueva en `rn21_test`.
- **Frontend:** sin teclas nuevas (la ayuda `H` no cambia); todo con botones (ADR 0028). Contrato fijado arriba para trabajar backend y frontend en paralelo.

## Plan de pruebas (por tanda)
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| **Tanda 1 — dominio** | | | |
| `TestMultiplicarDividirHaciaArriba`, `TestProporcionPB` | tabla | RN-02 (sin float, sin overflow) | `shared/dinero/dinero_test.go` |
| `TestEstadoTope` (79,99% normal; 80% amarilla `// CP-09`; 94,99%; 95% roja; 100% superado; `P` suma al nivel; sin tope; A ≤ 0) | tabla | RN-02, RF-11, CP-09 | `fiscal/dominio/tope_test.go` |
| `TestProyeccionTope` (60%/225 días → 5; techo; sin datos; superado) | tabla | RF-70, @PC-3 HU-21 «Proyección de tope» | idem |
| `TestElegirSugerido` (más margen; empate; excluye ≥100%, sin tope y cert vencido; rojo después de no rojo; rojo solo si no hay otro; topes distintos) | tabla | RF-11, RN-02, RN-16, CP-09 | idem |
| `TestVentanaTope` (borde; 2028-02-29 → inicio 2027-02-28; medianoche BA vs UTC), `TestTopeVigente` (futura ignorada), `TestNormalizarCategoria` (« b » → B; «Z» inválida) | tabla | RF-11, RN-02 | idem |
| `TestRecordatorio` (31/12 no; 1/1 y 5/2 sí; 6/2 no; 30/6 23:00 BA no; 1/7 «5 de agosto»; 6/8 no) | tabla | RF-70, @PC-3 HU-21 «Recordatorio» | idem |
| **Tanda 2 — integración** | | | |
| `TestFacturadoPorCuit` (CAE suma; Pendiente va a trámite, también sin número; Rechazada/Descartado no; NC CAE resta; NC Pendiente no; `AnuladaConNC`+NC = 0; otro CUIT aparte; NC cuya factura quedó fuera de ventana no resta; MIN solo de facturas) | SQLite | RN-02, RF-11 | `fiscal/adaptadores/sqlite/tope_test.go` |
| `TestMigracion0029` | SQLite | 7.2 | `backend/migrations/tope_monotributo_test.go` |
| `TestTope_AltaEdicion_PINAuditoria` (PIN malo no escribe; detalle con antes/después) | integración | RN-21, RF-09 | `fiscal/servicio/tope_test.go` |
| `TestDevolucionSinNC_NoCambiaAcumulado` | integración | RN-02 + arrastre T-PC3-07 | `pos/servicio/…_test.go` |
| `TestAptitudCobro_CuitSugerido` `// CP-09`: A al 80% → nivel amarilla; sugiere B (30%); la cuenta ya elegida de A no cambia (reabrir el cobro con la cuenta fijada); sin topes → null; 0 llamadas a ARCA | integración | CP-09, RN-02, RN-16 | `pos/servicio/aptitud_cobro_test.go` |
| `TestTope_HTTP` (contrato, 201/400/403/404/409) | httptest | RF-11, RF-70 | `fiscal/adaptadores/http/tope_test.go` |
| **Tanda 3 — pantalla** | | | |
| `topeVista.test.ts` («A este ritmo llega al tope en 5 meses», «1 mes», colores, recordatorio) | Vitest | RF-70, HU-21 | `frontend/src/lib/` |
| `topeApi.test.ts`; `cobro.test.ts` `// CP-09` (preselecciona el sugerido; no pisa la elegida; sugerido con solo cuenta manual y otro CUIT con integrada → la manual del sugerido; nunca una no apta, CP-28) | Vitest | RF-11, RN-16, CP-09, CP-28 | idem |
| Cargar tope con PIN → % y aclaración; facturar `C` y ver el acumulado | Playwright | RF-09, RF-11 | `e2e/fiscal-tope.spec.ts` |
| Caja con `/api/fiscal/tope` interceptado al 1/7 → «Recategorización hasta el 5 de agosto» y «Entendido» | Playwright (`page.route`) | @PC-3 HU-21 «Recordatorio» | idem |
| Configuración → CUITs con `/api/fiscal/tope` interceptado (60%, 8%/mes) → «A este ritmo llega al tope en 5 meses» | Playwright (`page.route`) | @PC-3 HU-21 «Proyección de tope» | idem |
| HU-08 y CU-02 (`facturacion.spec.ts`, `validacion-cobro.spec.ts`) siguen verdes | Playwright | regresión | existentes |

## Verificación
- `make test`, `make lint`, `make test-e2e` (toca la caja y el cobro).
- Manual (Dueño): cargar el tope de la categoría, ver % y proyección en Configuración → CUITs; en el cobro con `C` ver el CUIT sugerido preseleccionado. [Persona]: no aplica.

## Decisiones
- **ADR 0046 «Tope anual y CUIT sugerido»:** qué suma (F, P, NC por factura en ventana), ventana y 29/2, tope vigente y categoría normalizada, proyección (mes = 30 días; limitación con alternancia), sugerido (rojos al final, margen en centavos entre topes distintos), recordatorio, `created_at/updated_at` y el índice de 0029. Punto abierto: 10.6 #4 vs RF-11/RN-16.
- **Propuesta 0034** (no se edita el maestro), con puntos para el Dueño real:
  - (a) 10.6 #4 («se usa hasta acercarse al tope») contra RF-11/RN-16 («más margen»): se implementó «más margen».
  - (b) CP-09 «79%» → «80%»; el CP-09 literal no se cierra hasta aprobarla.
  - (c) RN-02: la factura en trámite cuenta para la alerta, y la NC resta solo si su factura está en la ventana.
  - (d) RN-21 aclara que el alta y la edición de topes son «Cambio de configuración».
  - (e) RF-70/HU-21: cómo se mide el ritmo.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-fiscal, revisor-dinero, revisor-datos, revisor-pruebas (riesgo alto), revisor-seguridad (PIN y auditoría), revisor-caja (aviso y modal de cobro).

## Fuera de alcance
- `CUIT_RUBRO` y preselección por rubro (10.6 #4); cambio automático de CUIT (RN-02).
- RF-58 resumen diario (PC-4), RF-79 (AND-3), RF-89/RF-48 (T-PC5-08 reutiliza `ResumenTopes`), facturar cobros recibidos (T-PC3-11; ya cuentan como comprobantes).
- NC de `Alt+W` devuelto; ingresos brutos reales de ARCA; limitar `GET /api/fiscal/tope` por rol (T-PC4-02).
- Reloj falso en el backend de e2e: los escenarios de HU-21 se prueban en Go con `reloj.Falso` y datos sembrados, y en Playwright con la respuesta interceptada.
- Nivel del tope sumando la venta en curso (`A + monto ≥ T`): a `docs/ideas.md`.

## Riesgos
- **Riesgo: alto** (fiscal, migración, `shared/dinero`).
- Contar mal estados o NC cambia el sugerido: tabla de `TestFacturadoPorCuit` con todos los estados.
- NC de una factura fuera de ventana: no resta (lado seguro, propuesta 0034 c).
- Sumar `PendienteCAE` puede adelantar la alerta si la factura termina rechazada (lado seguro).
- `Alt+W` devuelto sin NC deja el acumulado alto (lado seguro: alerta antes).
- Sin tope cargado no hay alerta ni sugerido: el bloque lo muestra en ámbar («Falta cargar el tope») para que no pase inadvertido.
- Proyección con poca historia (pocos días) exagera el ritmo: es una estimación y así se rotula.
- Alternativas descartadas: cache del acumulado (riesgo de desfase, se calcula al consultar); semilla de topes de ARCA (montos inventados); usar el CUIT hasta el 80% (contradice RF-11 «más margen»).
