# Plan — T-PC6-20 Costo con impuestos

Estado: **aprobado por el Dueño delegado (2026-12-18, con cambios aplicados abajo)**

## Resumen (lo que ve el Dueño)
Al cargar un costo en la ficha, en el alta o en una compra (manual o boleta leída), el Dueño elige «Ya es el precio final» o «Falta sumar impuestos» (IVA 21 %, 10,5 % o sin IVA, más un % de otros impuestos, los dos sobre el precio sin IVA). La pantalla muestra el desglose (precio del proveedor, IVA, otros, costo final) y se guarda siempre el costo **final** en `costo_centavos`. En la compra la elección vale para toda la boleta, el IVA se cambia por producto y se puede recordar para el proveedor. Se prueba con CP-75: $1.200 + 21 % + 3 % → $1.488; «Ya es el precio final» → $1.200; boleta con un producto al 21 % y otro al 10,5 %, cada uno con su IVA.

## Decisiones de los huecos del análisis (Dueño delegado)
1. Sin preferencia del proveedor, el selector arranca en «Ya es el precio final» (no cambia lo que hoy se carga). (Dueño delegado)
2. Ficha y alta: precarga la preferencia del proveedor elegido en la ficha; sin proveedor, «Ya es el precio final». Alta rápida de caja (no tiene proveedor): siempre «Ya es el precio final». (Dueño delegado)
3. La elección no se recuerda por producto: solo por proveedor. (Dueño delegado)
4. El IVA por producto **no se guarda** en `PRODUCTO` (7.2 solo cambia `PROVEEDOR`): se usa para calcular al cargar. (Dueño delegado)
5. Listas de corredores (RF-17, RN-17) quedan afuera. (Dueño delegado)
6. IVA admitido: `iva_pb` ∈ {0, 1050, 2100}; otros impuestos de 0 a 100 % (0–10000 pb). (Dueño delegado)
7. «Recordar para este proveedor»: casilla en la compra (manual y boleta) y edición directa en el modal del proveedor. (Dueño delegado)
8. El cálculo corre **solo en el backend** (`shared/dinero`) por un endpoint; el frontend no redondea impuestos ni duplica la fórmula. (Dueño delegado)
9. Compra por pack: el impuesto se aplica al costo del pack tal como se cargó; después sigue el unitario de hoy. (Dueño delegado)
10. Boleta con IA: un selector para toda la boleta (precarga del proveedor elegido) e IVA por línea en `ModalEditarLineaBoleta`; el precio leído se toma como precio del proveedor y el final se muestra antes de confirmar. (Dueño delegado)
11. Doble aplicación: el precio del proveedor nunca se precarga con un costo ya guardado. En la ficha de un producto existente el selector arranca en «Ya es el precio final» con el costo guardado; al pasar a «Falta sumar impuestos» el campo del precio del proveedor arranca vacío. (Dueño delegado)
12. Desglose: IVA = neto × iva (redondeado aparte, solo para mostrar); otros = final − neto − IVA; el **final** sale de un solo redondeo de neto × (1 + iva + otros). Así el desglose siempre suma el final. (Dueño delegado)
13. Permisos: igual que hoy. El cálculo es aritmética sin datos guardados (como `precio-sugerido`) y los datos del proveedor siguen las reglas de `PUT /api/proveedores/{id}`; el Cajero no ve el selector porque la pantalla ya no le muestra costos (RN-21). (Dueño delegado)

## Archivos

### Tanda 1 — dominio (`shared/dinero` y catálogo)
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/shared/dinero/impuestos.go` | nuevo | `CostoConImpuestos(neto Centavos, ivaPB, otrosPB PuntosBasicos) (DesgloseCosto, error)`: final = `MultiplicarDividir(neto, 10000+iva+otros, 10000)` (un redondeo, mitad lejos de cero, 128 bits); `DesgloseCosto{Neto, IVA, Otros, Final}`. Neto < 0 → `ErrImporteNegativo`; pb < 0 o > 10000 → `ErrImporteInvalido`; no entra en int64 → `ErrDesborde`. |
| `backend/internal/shared/dinero/impuestos_test.go` | nuevo | Tabla de la tanda 1 (RF-92, CP-75). |
| `backend/internal/catalogo/dominio/impuestos_costo.go` | nuevo | `PreferenciaImpuestos{CostoSinImpuestos bool, IVAPB, OtrosPB}` con valores por defecto (false, 2100, 0); `ValidarPreferenciaImpuestos` (IVA en {0,1050,2100}, otros 0–10000); `CalcularCostoConImpuestos` que valida, llama a `dinero.CostoConImpuestos` y rechaza final > `dinero.MaxImporteCentavos`. Mensajes en rioplatense. |
| `backend/internal/catalogo/dominio/impuestos_costo_test.go` | nuevo | Validaciones y tope. |
| `backend/internal/catalogo/dominio/proveedor.go` | modif. | `DatosProveedor.Impuestos *PreferenciaImpuestos` (nil = en alta, valores por defecto; en PUT, conservar los guardados); `Proveedor` siempre con la preferencia leída. `ValidarProveedor` valida si viene. |

### Tanda 2 — migración y repositorio
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0058_proveedor_impuestos.sql` (número provisorio) | nuevo | Tres `ALTER TABLE proveedor ADD COLUMN` (7.2, nombres iguales): `costo_sin_impuestos INTEGER NOT NULL DEFAULT 0 CHECK (costo_sin_impuestos IN (0, 1))`, `iva_pb INTEGER NOT NULL DEFAULT 2100 CHECK (iva_pb IN (0, 1050, 2100))`, `otros_impuestos_pb INTEGER NOT NULL DEFAULT 0 CHECK (otros_impuestos_pb BETWEEN 0 AND 10000)`. Solo hacia adelante; las filas existentes quedan en «precio final». |
| `backend/migrations/proveedor_impuestos_test.go` | nuevo | Columnas, valores por defecto en filas previas, CHECK. |
| `backend/internal/catalogo/adaptadores/sqlite/proveedores.go` | modif. | `columnasProveedor` y `leerProveedor` con las tres columnas; `InsertarProveedor` escribe la preferencia (o los valores por defecto); `ActualizarProveedor` las escribe solo si vienen; `ActualizarImpuestosProveedor` (UPDATE de las tres + `updated_at`). |
| `backend/internal/catalogo/servicio/servicio.go` | modif. | Interfaz del repositorio: `ActualizarImpuestosProveedor`. |
| `backend/internal/catalogo/servicio/proveedores.go` | modif. | `ModificarProveedor` conserva la preferencia si no viene; nuevo `GuardarImpuestosProveedor(ctx, id, PreferenciaImpuestos)` en una transacción (mismo control de existencia que `ModificarProveedor`). |
| `backend/internal/catalogo/servicio/impuestos.go` | nuevo | `CostosConImpuestos(lineas)`: 1 a 200 líneas (mismo tope que `revisar-costos`), sin tocar la base. |
| `backend/internal/catalogo/servicio/impuestos_test.go`, `proveedores_test.go` | nuevo / modif. | Servicio con SQLite temporal. |

### Tanda 3 — API
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/catalogo/adaptadores/http/impuestos.go` | nuevo | `POST /api/catalogo/costo-con-impuestos` y `PUT /api/proveedores/{id}/impuestos`. |
| `backend/internal/catalogo/adaptadores/http/proveedores.go` | modif. | Entrada y salida con `costo_sin_impuestos`, `iva_pb`, `otros_impuestos_pb` (opcionales en POST/PUT vía `leerCompleto(..., opcionales...)`; si viene uno, vienen los tres). |
| `backend/internal/catalogo/adaptadores/http/rutas.go` | modif. | Montar las dos rutas. |
| `backend/internal/catalogo/adaptadores/http/impuestos_test.go`, `proveedores_test.go` | nuevo / modif. | Contrato. |
| `CHANGELOG.md` | modif. | Entrada visible. |

### Tanda 4 — pantallas (después de aprobar el diseño, §12.3)
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `frontend/src/lib/costoImpuestos.ts` (+ `.test.ts`) | nuevo | Tipos, cliente de `POST /api/catalogo/costo-con-impuestos`, opciones de IVA {0,1050,2100}, estado inicial desde la preferencia del proveedor (huecos 1, 2, 11), armado del pedido. Sin aritmética de impuestos. |
| `frontend/src/components/costo/SelectorImpuestosCosto.svelte` | nuevo | Control reusado: «Ya es el precio final» / «Falta sumar impuestos», IVA (21 / 10,5 / sin IVA), % otros, desglose y costo final; botones visibles (ADR 0028), pide el cálculo con espera corta al tipear. |
| `frontend/src/lib/proveedores.ts` (+ test) | modif. | Campos nuevos y `guardarImpuestos(id, pref)`. |
| `frontend/src/components/productos/FormProducto.svelte`, `frontend/src/lib/formProducto.ts` (+ test) | modif. | Selector junto a «Costo» (página y modal de alta); oculto si `soloLectura` (Cajero). El costo final alimenta `costo_centavos` y «Calcular…» (precio sugerido). |
| `frontend/src/components/compras/FormCompra.svelte`, `frontend/src/lib/compra.ts` (+ test) | modif. | Selector de boleta precargado del proveedor, IVA por línea, línea con neto, IVA y final; casilla «Recordar para este proveedor» (al guardar la compra con éxito, `PUT …/impuestos`; si falla, aviso suave sin tocar la compra). |
| `frontend/src/components/compras/RevisionBoleta.svelte`, `ModalEditarLineaBoleta.svelte`, `frontend/src/lib/boleta.ts` / `boletaVista.ts` (+ tests) | modif. | Selector de boleta y casilla de recordar en la revisión; IVA por línea en el modal; `revisar-costos` y `POST /api/compras` con el final. |
| `frontend/src/components/compras/ModalProveedor.svelte` | modif. | Sección «Costos de este proveedor». |
| `frontend/e2e/costo-impuestos.spec.ts` | nuevo | Flujos de CP-75 en pantalla. |

## Diseño
- Módulos: `shared/dinero` (cálculo) y `catalogo` (validación, proveedor, API). `compras_ia` no cambia: la boleta ya manda el costo final a `POST /api/compras`.
- Puertos y adaptadores: ninguno nuevo (sin sistemas externos). Funciona sin internet: todo es local.
- Datos: migración `0058_proveedor_impuestos.sql` (provisoria; se reserva al aprobar con `scripts/agentes/reservar.py numero migracion T-PC6-20` y el definitivo lo pone `carril.sh integrar`). Columnas de 7.2 sin agregados; no requiere ADR. `PRODUCTO`, `COMPRA`, `HISTORIAL_PRECIO` sin cambios: `costo_centavos` sigue siendo el final.
- Estados (7.4): ninguno.
- Outbox: ninguno. Idempotencia: el cálculo no escribe; `PUT …/impuestos` es idempotente por naturaleza; las compras conservan su `clave_solicitud` de hoy.
- Auditoría: igual que hoy para el proveedor (sin acción nueva en RN-21).
- Frontend: sin teclas nuevas (ayuda `H` sin cambios). Los campos nuevos están dentro de formularios y modales: el lector se ignora ahí, salvo el campo de código que ya existe (RN-15).

## Contrato de la API
| Ruta | Pide | Devuelve | Errores (código y mensaje al usuario) | PIN / permiso |
| :--- | :--- | :--- | :--- | :--- |
| `POST /api/catalogo/costo-con-impuestos` | `{ "lineas": [ { "neto_centavos": 120000, "iva_pb": 2100, "otros_impuestos_pb": 300 } ] }` (1 a 200) | `200 { "lineas": [ { "neto_centavos": 120000, "iva_centavos": 25200, "otros_impuestos_centavos": 3600, "final_centavos": 148800 } ] }`, en el mismo orden | `400 datos_invalidos`: «Los datos enviados no son válidos.» (JSON roto, campo de más o faltante); «Mandá entre 1 y 200 costos.»; «Línea N: el costo no puede ser negativo.»; «Línea N: el IVA tiene que ser 21 %, 10,5 % o sin IVA.»; «Línea N: los otros impuestos van de 0 a 100 %.»; «Línea N: el costo con impuestos es demasiado alto.» (final > $100.000.000 o desborde) | Sesión del dispositivo, como `precio-sugerido`. Sin PIN. La pantalla lo usa solo con el Dueño (RN-21). |
| `GET /api/proveedores`, `GET /api/proveedores/{id}` | — | Cada proveedor suma `"costo_sin_impuestos": false, "iva_pb": 2100, "otros_impuestos_pb": 0` | Los de hoy | Igual que hoy |
| `POST /api/proveedores`, `PUT /api/proveedores/{id}` | Los campos de hoy + opcionales `costo_sin_impuestos` (bool), `iva_pb`, `otros_impuestos_pb` (los tres juntos) | El proveedor con la preferencia | Los de hoy + `400 datos_invalidos`: «Mandá los tres datos de impuestos juntos.»; «El IVA tiene que ser 21 %, 10,5 % o sin IVA.»; «Los otros impuestos van de 0 a 100 %.» | Igual que hoy. Sin los campos: el alta usa (false, 2100, 0) y el PUT conserva lo guardado (los clientes de hoy siguen andando). |
| `PUT /api/proveedores/{id}/impuestos` | `{ "costo_sin_impuestos": true, "iva_pb": 1050, "otros_impuestos_pb": 300 }` (los tres obligatorios) | `200` el proveedor completo | `400 datos_invalidos` (mismos mensajes); `404 no_existe` «Eso no existe.» | Igual que `PUT /api/proveedores/{id}`. Sin PIN. |
- Eventos de WebSocket: ninguno.
- La compra (`POST /api/compras`, `POST /api/compras/revisar-costos`), el producto (`POST/PUT /api/productos`) y la boleta no cambian: reciben el costo final ya calculado.

## Pantallas (para el diseñador, estilo Almacén/Mostrador)
Sin lienzo para el control de impuestos. Artboards a imitar: `ProductoFicha`, `ProductoRapido`, `CompraNueva`, `BoletaRevision`, `BoletaEditarLinea`, `Proveedor`.
- **Selector de costo** (pieza común): estados «Ya es el precio final» (inicial); «Falta sumar impuestos» con IVA 21 % y otros 3 % mostrando el desglose $1.200,00 + IVA $252,00 + otros $36,00 = **$1.488,00**; IVA 10,5 %; sin IVA; calculando; error (tope o % fuera de rango, con el mensaje de la API).
- **Ficha / alta** (`FormProducto`, página y modal): selector junto a «Costo» y antes de «Calcular…»; precargado del proveedor; producto existente con costo guardado (arranca en precio final); Cajero (sin selector ni costos, como hoy).
- **Compra manual** (`FormCompra`): selector para toda la boleta precargado del proveedor; tabla con un producto al 21 % y otro al 10,5 % (CP-75) con su final por línea; línea por pack; casilla «Recordar para este proveedor»; aviso suave si no se pudo recordar.
- **Boleta leída** (`RevisionBoleta`, `ModalEditarLineaBoleta`): selector de boleta y casilla de recordar en la revisión; IVA por línea en el modal de editar; costo leído vs. final.
- **Proveedor** (`ModalProveedor`): sección «Costos de este proveedor» (precio final / falta sumar, IVA, % otros); error de validación.

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestCostoConImpuestos_RF92` | tabla | RF-92, CP-75: (120000, 2100, 300) → IVA 25200, otros 3600, final **148800**; (120000, 1050, 300) → 12600, 3600, **136200**; (120000, 0, 300) → 0, 3600, **123600**; (120000, 0, 0) → **120000**; (0, 2100, 300) → 0 | `shared/dinero/impuestos_test.go` |
| `TestCostoConImpuestos_RedondeoMitadLejosDeCero` | tabla | RF-92, RNF-12: (50, 2100, 0) → 60,5 → **61** (IVA 11); (100, 1050, 0) → 110,5 → **111**; (1, 2100, 0) → 1,21 → **1**; (2, 2100, 300) → 2,48 → **2** | idem |
| `TestCostoConImpuestos_UnSoloRedondeo` | tabla | RF-92: (50, 1050, 50) → 55,5 → **56** (IVA 5, otros 1); redondear IVA y otros por separado daría 55: la prueba falla si se encadenan redondeos | idem |
| `TestCostoConImpuestos_DesgloseSuma` | tabla (barrido de neto 0–10000 × IVA {0,1050,2100} × otros {0,50,300,10000}) | RF-92: `Neto+IVA+Otros == Final`, `Otros >= 0`, y con otros 0, `Otros == 0` | idem |
| `TestCostoConImpuestos_IgualQueImportador` | tabla | RF-92 vs RF-49: con otros 0, `Final == ParsearCostoConIVA` para los mismos casos | idem |
| `TestCostoConImpuestos_Errores` | tabla | RNF-12: neto −1 → `ErrImporteNegativo`; iva −1 u otros 10001 → `ErrImporteInvalido`; (MaxInt64, 2100, 0) → `ErrDesborde` | idem |
| `TestCalcularCostoConImpuestos_Tope` | tabla | RF-92: (8_064_516_129, 2100, 300) → **10_000_000_000** (justo el tope, pasa); (8_064_516_130, 2100, 300) → 10_000_000_001 → «demasiado alto»; IVA 2700 → «21 %, 10,5 % o sin IVA» | `catalogo/dominio/impuestos_costo_test.go` |
| `TestValidarProveedor_Impuestos` | tabla | 7.2: valores por defecto, IVA fuera del conjunto, otros fuera de 0–10000 | `catalogo/dominio/proveedor_test.go` |
| `TestMigracionProveedorImpuestos` | integración | 7.2: proveedor cargado antes de la migración queda (0, 2100, 0); CHECK rechaza `iva_pb` 2700, `otros_impuestos_pb` 10001 y `costo_sin_impuestos` 2 | `backend/migrations/proveedor_impuestos_test.go` |
| `TestProveedorPreferenciaImpuestos` | integración | RF-92 (recordar): alta sin campos → (false, 2100, 0); `GuardarImpuestosProveedor(true, 1050, 300)` y se relee igual; `ModificarProveedor` sin campos conserva la preferencia | `catalogo/servicio/proveedores_test.go` |
| `TestCostosConImpuestos_Servicio` | integración | RF-92: 0 y 201 líneas rechazadas; 2 líneas 21 % y 10,5 % devueltas en orden | `catalogo/servicio/impuestos_test.go` |
| `TestAPICostoConImpuestos_CP75` | integración HTTP | CP-75: cuerpo de la tabla del contrato → 148800 y 136200 en una sola llamada; errores 400 con su mensaje y número de línea; campo de más → 400 | `catalogo/adaptadores/http/impuestos_test.go` |
| `TestAPIProveedorImpuestos` | integración HTTP | RF-92: `PUT …/impuestos` → `GET` precarga; 404; PUT de hoy sin campos sigue andando; solo uno de los tres → 400 | `catalogo/adaptadores/http/proveedores_test.go` |
| `costoImpuestos.test.ts` | Vitest | Huecos 1, 2, 11: estado inicial (sin proveedor → precio final; proveedor (true,1050,300) → falta sumar 10,5 % y 3 %); producto existente arranca en precio final con neto vacío; el pedido lleva pb enteros | `frontend/src/lib/costoImpuestos.test.ts` |
| `compra.test.ts`, `boleta.test.ts`, `proveedores.test.ts`, `formProducto.test.ts` | Vitest | CP-75: dos líneas con IVA propio guardan su final; pack con impuesto sobre el pack; cambiar el IVA de la boleta no pisa una línea cambiada a mano; Cajero sin selector | `frontend/src/lib/*.test.ts` |
| `costo-impuestos.spec.ts` | Playwright | CP-75: ficha $1.200 + 21 % + 3 % → se guarda $1.488; «Ya es el precio final» → $1.200; compra con un producto al 21 % y otro al 10,5 %; «Recordar» y la próxima compra lo precarga; boleta leída (LLM falso) con IVA por línea; Cajero sin selector | `frontend/e2e/costo-impuestos.spec.ts` |

Todas las pruebas citan `// RF-92` y, las que corresponden, `CP-75`. Ninguna usa servicios externos.

## Verificación
- Tandas 1–3: `make test`, `make lint`. Tanda 4: `make test-frontend` por tanda; al cierre `make test`, `make lint` y `make test-e2e` de las specs afectadas (`scripts/agentes/specs_afectadas.py <commit-base> T-PC6-20`).
- Criterio manual para el Dueño: en una compra, poner «Falta sumar impuestos» con 21 % y 3 %, cargar un producto a $1.200 y ver $1.488; cambiar otro producto a 10,5 % y ver su final; tildar «Recordar» y ver que la próxima compra del proveedor arranca igual.
- [Persona]: no aplica.

## Decisiones
- ADR necesarios: ninguno (columnas de 7.2, sin dependencias ni puertos nuevos).
- Propuestas al documento maestro: ninguna.
- Dependencias nuevas: ninguna.

## Carriles
- Migración: número provisorio 0057; al aprobar, `scripts/agentes/reservar.py numero migracion T-PC6-20`.
- Zonas: `pantalla-productos` y `pantalla-compras` (tanda 4; hoy `pantalla-compras` figura tomada por T-PC6-02: las tandas 1–3 no la necesitan y la 4 espera si sigue tomada). `caja` no se toma: `ModalProductoRapido.svelte` vive fuera de `components/caja/` y `CajaPC.svelte` no se toca; si hiciera falta tocarlo, se toma `caja` antes.

## Revisores previstos
revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pruebas (riesgo alto: dinero + migración, con mutación a mano del redondeo), revisor-caja y disenador (tanda 4).

## Fuera de alcance
- **Alta rápida de caja (`ModalProductoRapido`)**: su diseño de caja lo aprueba solo el Dueño (decisión 2026-12-15). Hoy sigue igual (el costo cargado es el final). Queda en `docs/tareas/FRONTEND-PENDIENTE.md`; la tarea cierra «salvo alta rápida (diseño del Dueño)». (Dueño delegado)
- Listas de corredores (RF-17, RN-17) e importador StarPOS (RF-49).
- Guardar neto o IVA por producto (descartado por la propuesta 0050).
- Cambios en compras, historial, rentabilidad o facturación.
- T-PC6-09 (compra «a revisar» desde boleta) reutilizará el endpoint; no se hace acá.

## Riesgos
- Redondeo doble o fórmula duplicada en el frontend: el cálculo vive solo en `shared/dinero` y lo prueban `UnSoloRedondeo` y `DesgloseSuma`.
- Doble aplicación sobre un costo ya final: hueco 11 y prueba Vitest.
- Romper clientes de `POST/PUT /api/proveedores` (pago a proveedor `Y`, asistente): campos opcionales y PUT que conserva.
- Conflicto de merge con T-PC6-19 en `FormProducto`.
- Diseño sin aprobar: la tanda 4 espera al flujo de §12.3.
- Alternativa descartada: calcular dentro de `POST /api/compras` (cambia el contrato de compras y boleta sin ganancia; el costo final ya viaja hoy).
- Alternativa descartada: vista previa local en `lib/dinero.ts` (duplica el redondeo fuera de `shared/dinero`).

## Cambios tras la Parada 1 (Dueño delegado + abogado del diablo)
1. Alta rápida fuera (ver «Fuera de alcance»).
2. **Compra y boleta, doble impuesto:** la línea nunca precarga el costo guardado (final) como precio del proveedor; la línea guarda aparte el «precio del proveedor» tipeado y el final calculado, y cambiar el selector recalcula desde ese precio, nunca desde el final. Prueba Vitest: alternar el selector dos veces y reabrir una revisión no compone impuestos.
3. **Carrera del cálculo:** mientras hay un cálculo pendiente o con error, Guardar, «Calcular…» y confirmar quedan apagados; una respuesta vieja se descarta (número de pedido). Con error nunca se cae al valor del campo. Prueba Vitest.
4. **Pack:** el impuesto va sobre el importe cargado (pack) y el unitario sale con la división de hoy; Go prueba que pack y unitario guardados vienen del mismo final. Caso: pack 2 a $0,50, 21 % → final del pack 61, unitario según la regla actual de compras (se documenta en la prueba).
5. **Clientes de `/api/proveedores`:** PUT sin los campos conserva; los tres campos nuevos del GET no rompen el pago `Y` ni el asistente (prueba de que sus DTO ignoran/aceptan los campos).
6. **Permisos y auditoría:** `PUT /api/proveedores/{id}/impuestos` usa el mismo permiso y la misma auditoría que `PUT /api/proveedores/{id}` (el dev lo verifica y copia exactamente).
7. «Recordar» falla: el aviso dice «No se pudo recordar. La próxima compra va a arrancar en “Ya es el precio final”.».
8. Boleta leída: el precio leído se toma como precio del proveedor solo si el selector de la boleta está en «Falta sumar»; la preferencia del proveedor se muestra visible en la franja antes de confirmar.
9. Migración: el dev revisa `INSERT`/`SELECT *` sobre `proveedor` fuera del repositorio (importador, restauración, semillas).
