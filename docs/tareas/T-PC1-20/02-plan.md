# Plan — T-PC1-20 Productos y etiquetas

Estado: **aprobado 2026-12-06** (margen = recargo sobre el costo)

## Resumen (lo que ve el Dueño)
- Pantalla `#/productos`: lista con búsqueda, alta/edición (códigos, pack, pesable/PLU), historial, categorías y rubros, aumento masivo con vista previa y cola de etiquetas.
- Al cargar un EAN (en Productos y en "Crear producto ahora") se consulta Open Food Facts (3 s); nombre y marca se completan y el foco queda en costo/precio. Sin internet, sigue con campos vacíos.
- Aumento masivo por % o $ con filtros combinables; el % se redondea hacia arriba al múltiplo ($50). Deja historial, auditoría y etiquetas en cola.
- `Alt+E` en la caja abre la cola: imprimir, descartar o agregar un producto. Etiqueta de 80 mm con precio grande, $/kg y $/100 g en pesables, código de barras y fecha.

## Tandas (para implementar por partes; si no entra en una sesión, se corta entre B y C)
A) migración + EAN (puerto, adaptadores, caché, endpoint). B) aumento + cola + etiqueta ESC/POS + impresión. C) vista Productos. D) `Alt+E`, EAN en la caja, e2e, ADR, CHANGELOG.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0010_etiquetas_ean.sql` (+ `etiquetas_ean_test.go`) | N | `cache_ean`, `cola_etiqueta`, triggers |
| `catalogo/dominio/ean.go` | N | `ResultadoEAN`, `EsEANConsultable` (EAN-8/13 con dígito verificador), armado del nombre |
| `catalogo/dominio/aumento.go` | N | `FiltroAumento`, `PedidoAumento`, `CalcularAumento`, `PrecioDesdeCosto` |
| `catalogo/dominio/etiqueta.go` | N | `MotivoEtiqueta`, `EstadoEtiqueta`, `DatosEtiqueta` (sin bytes) |
| `catalogo/servicio/ean.go` | N | `ConsultarEAN`: producto existente → caché → puerto; escribe caché |
| `catalogo/servicio/aumento.go` | N | `PrevisualizarAumento`, `AplicarAumento` (una transacción) |
| `catalogo/servicio/etiquetas.go` | N | encolar, listar, descartar, `ImprimirEtiquetas` |
| `catalogo/servicio/servicio.go` | M | puertos `ConsultorEAN`, `ImpresoraEtiquetas`; métodos nuevos del `Repositorio`; `Texto/RubroID/Marca/ProveedorID` en `FiltroProductos` |
| `catalogo/servicio/productos.go` | M | `guardar` encola etiqueta si cambia PRECIO/PRECIO_KG con origen MANUAL o AUMENTO_MASIVO; `lote` opcional (`omitempty`) en `detalleCambio` |
| `catalogo/adaptadores/sqlite/{ean,etiquetas,aumento}.go` | N | SQL de caché, cola y selección del lote |
| `catalogo/adaptadores/openfoodfacts/cliente.go` (+test con `httptest`) | N | adaptador real |
| `catalogo/adaptadores/falso/ean.go` | N | falso: mapa en memoria + modos `sin_conexion`/`no_encontrado`; también "apagado" |
| `catalogo/adaptadores/impresora/etiquetas.go` | N | adaptador de `ImpresoraEtiquetas` sobre `hardware/servicio` |
| `catalogo/adaptadores/http/{ean,aumento,etiquetas}.go`, `rutas.go`, `codigos.go`, `productos.go` | N/M | endpoints; `GET /api/productos/{id}/codigos`; filtros nuevos en la lista |
| `hardware/dominio/escpos.go` | M | `Linea.DobleAncho` y `Linea.Barras` (EAN-13/8 con `GS h`, `GS w`, `GS H 2`, `GS k 67/68`); con valores cero no emite nada (goldens actuales intactos) |
| `hardware/dominio/etiqueta.go` | N | `ComponerEtiqueta(DatosEtiqueta, columnas) []Linea` |
| `hardware/servicio/etiquetas.go` | N | `ImprimirEtiqueta(ctx, d)`: compone y llama `Impresora.Enviar` (sin ventana corta) |
| `shared/config/config.go` | M | `POS_EAN` = `openfoodfacts` (defecto) \| `falso` \| `apagado` |
| `cmd/server/main.go`, `Makefile`, `frontend/playwright.config.ts` | M | cableado; `make dev-backend` y e2e fijan `POS_EAN=falso` (con prueba, como `sin_impresora_real_test.go`) |
| `testdata/escpos/etiqueta-{normal,pesable,sin-ean}-{42,48}.{bin,txt}` | N | golden |
| `frontend/src/views/Productos.svelte` + `components/productos/{ListaProductos,FormProducto,CodigosProducto,HistorialPrecio,RubrosCategorias,AumentoMasivo,ColaEtiquetas}.svelte` | N | pantalla completa |
| `frontend/src/lib/{productosApi,etiquetasApi,aumento,ean}.ts` (+tests) | N | API y lógica pura (validación, formateo, relleno sin pisar) |
| `frontend/src/components/ModalEtiquetas.svelte` | N | modal `Alt+E` (reusa `ColaEtiquetas`) |
| `frontend/src/components/ModalProductoRapido.svelte`, `views/CajaPC.svelte` | M | consulta EAN; `Alt+E`; enlace a `#/productos` |
| `frontend/src/stores/ruta.svelte.ts`, `App.svelte` | M | ruta `productos` |
| `frontend/src/teclado/{acciones,modos}.ts`, `mapa.test.ts` | M | `etiquetas` implementada; `ModalEtiquetas` es `campo_codigo` |
| `frontend/e2e/productos-etiquetas.spec.ts` | N | flujo CP-13, aumento y `Alt+E` |
| `docs/decisiones/0021-ean-aumento-etiquetas.md`, `README.md`, `CHANGELOG.md` | N/M | ADR e índice |

`config/atajos.json` y `shared/atajos/catalogo.go` ya tienen `Alt+E` → `etiquetas`: no se tocan.

## Diseño
- **Módulos:** todo en `catalogo` (EAN, aumento, cola); composición ESC/POS en `hardware/dominio`. `catalogo` no importa `hardware`: el puerto `ImpresoraEtiquetas` vive en `catalogo/servicio` y el adaptador en `catalogo/adaptadores/impresora`.
- **Puerto `ConsultorEAN`** `Consultar(ctx, ean) (dominio.ResultadoEAN, error)`; errores `ErrEANNoEncontrado`, `ErrEANSinConexion`.
  - Real (OFF): `GET {base}/api/v2/product/{ean}.json?fields=code,product_name,product_name_es,brands,quantity`; `http.Client{Timeout: 3s}` + contexto con deadline 3 s; `User-Agent: POS-Almacen/<version>` sin contacto ni datos del comercio; un intento, sin reintento; `io.LimitReader` 256 KiB; solo viaja el EAN; 404 o `status==0` o sin nombre → no encontrado; 429/503/timeout/red → sin conexión. Una consulta a la vez (mutex) y tope 15/min en memoria (si se pasa, sin conexión). Base URL por constructor (pruebas con `httptest`). Logs: solo EAN y resultado.
  - Falso: mapa fijo (fixture de `01b`), modo configurable. `apagado`: siempre sin conexión.
- **Servicio EAN:** valida (`EsEANConsultable`; otro código → `no_consultable`, sin red); si el código ya existe en `codigo_barra` → `existe_producto` + id; si hay caché vigente la usa; si no, puerto y guarda la caché (transacción corta, upsert). Nombre = `product_name_es` \|\| `product_name`, + `quantity` si no está incluida, recortado a 100. No mapea categorías.
- **Datos (0010):**
  - `cache_ean(codigo PK, fuente, respuesta_json, consultado_en)` como 7.2. `respuesta_json` guarda solo los campos pedidos (≤ 16 KiB, `CHECK json_valid`). "No encontrado" se guarda como `{"encontrado":false}` y vence a 30 días; lo encontrado no vence. Fallas de red no se guardan. Es una caché: admite upsert y no es tabla de registro.
  - `cola_etiqueta(id, producto_id FK, motivo CHECK IN ('AUMENTO_MASIVO','PRECIO_MANUAL','MANUAL'), estado CHECK IN ('PENDIENTE','IMPRESA','DESCARTADA'), impresa_en, created_at, updated_at)`. `created_at/updated_at` no están en 7.2: convención de las migraciones previas (orden y fecha de descarte) → **requiere ADR** (0021). Índice único parcial `(producto_id) WHERE estado='PENDIENTE'` (hueco 14). Triggers: sin DELETE; IMPRESA/DESCARTADA son finales (no se modifican); `impresa_en` obligatorio si y solo si IMPRESA.
- **Estados (7.4):** no toca venta, intento de cobro ni comprobante. La cola tiene su ciclo propio y simple (PENDIENTE → IMPRESA \| DESCARTADA), sin estados nuevos de 7.4.
- **Outbox:** no se usa. El aumento y el encolado son cambios de catálogo; la impresión de etiquetas es a pedido y la cola es el reintento (hueco 13).
- **Aumento masivo:**
  - Selección: productos activos `NORMAL` (`precio_venta`) y `PESABLE` (`precio_kg`) que cumplen **todos** los filtros dados (categoría, rubro, marca sin distinguir mayúsculas, proveedor; al menos uno). No toca `PRECIO_LIBRE`, costo ni pack. La vista previa cuenta los códigos con `precio_pack` propio del lote y avisa.
  - Cálculo (`CalcularAumento`, dominio con `shared/dinero`): % → `base + AplicarPorcentaje(base, pb)` (al centavo, mitad lejos de cero) y después `RedondearPrecio(·, redondeo_precio_multiplo_centavos)`; $ → `base + valor` con control de desborde, sin redondeo. Solo valores positivos (hueco 7): pb 1..1.000.000, importe > 0.
  - `PrevisualizarAumento` (pool de lectura) devuelve filas antes/después y una `huella` (sha256 de pedido + ids + precios actuales). `AplicarAumento(pedido, huella)`: una transacción de escritura; recalcula; si la huella cambió → 409 `vista_previa_vencida` (también evita un doble envío); por producto `cambiarPreciosTx(origen AUMENTO_MASIVO)` (historial + `PRECIO_CAMBIADO` sin PIN, con `lote`=huella en `detalle_json`, hueco 15) y encolado `AUMENTO_MASIVO`. Cualquier error (desborde, validación) → rollback del lote entero y 409 con el nombre del producto. Sin cambios → 409 `nada_para_aumentar`.
- **Costo + margen (decisión 9, opcional):** `PrecioDesdeCosto(costo, margen_objetivo_pb)` = `costo + AplicarPorcentaje(costo, margen)` → `RedondearPrecio`. Margen como recargo sobre el costo (lectura literal de "costo + margen"; a confirmar en PARADA 1). El formulario tiene "Calcular con el margen de la categoría"; el precio se puede editar después y se guarda tal cual.
- **Encolado por cambio manual (decisión 5):** en `guardar`, si cambia PRECIO o PRECIO_KG con origen MANUAL → `PRECIO_MANUAL`; con AUMENTO_MASIVO → ese motivo. Si ya hay una PENDIENTE, se actualiza el motivo. IMPORTACION, COMPRA y BOLETA_IA no encolan. El alta no encola (se agrega a mano).
- **Etiqueta 80 mm (11.1, RF-15, huecos 10–12):** un corte por etiqueta. Nombre en negrita (2 líneas como máximo), precio con doble alto y doble ancho, en pesables `$ x/kg` grande y `$ y/100 g` (`precio_kg/10`, mitad lejos de cero vía `dinero`), código de barras del primer EAN-13/EAN-8 válido del producto (sin EAN, no hay barra), `Precio al dd/mm/aaaa` (`precio_actualizado_en` en Buenos Aires). PC858; columnas 42/48. Golden por columna. `PRECIO_LIBRE` no se puede encolar (no tiene precio).
- **Impresión de la cola:** `ImprimirEtiquetas(ids)`: lee las PENDIENTE (pool de lectura), por cada una arma `DatosEtiqueta` con precio y fecha actuales y llama al puerto **fuera de toda transacción**; si se escribió todo → transacción corta `UPDATE … SET estado='IMPRESA', impresa_en WHERE id=? AND estado='PENDIENTE'`; si falla, queda PENDIENTE y se corta la tanda (respuesta con impresas y la falla). Un mutex del servicio evita dos tandas a la vez. La impresora comparte el mutex del adaptador con el worker del outbox.
- **API (JSON, `*_centavos`, `*_pb`):**
  - `GET /api/catalogo/ean/{codigo}` → `{estado: encontrado|no_encontrado|sin_conexion|no_consultable|existe_producto, nombre, marca, cantidad, fuente, desde_cache, producto_id}`.
  - `POST /api/catalogo/aumento/previsualizar` y `POST /api/catalogo/aumento` (cuerpo `{filtro:{categoria_id,rubro_id,marca,proveedor_id}, tipo: PORCENTAJE|IMPORTE, valor_pb|valor_centavos, huella}`).
  - `POST /api/catalogo/precio-sugerido` `{costo_centavos, categoria_id}` → `{precio_centavos, margen_pb, multiplo_centavos}`.
  - `GET /api/etiquetas?estado=PENDIENTE`, `POST /api/etiquetas` `{producto_id | codigo}` (MANUAL), `POST /api/etiquetas/{id}/descartar`, `POST /api/etiquetas/imprimir` `{ids}`.
  - `GET /api/productos/{id}/codigos`; `GET /api/productos` suma `texto`, `rubro_id`, `marca`, `proveedor_id`.
- **Frontend:**
  - `#/productos`: pestañas Productos / Categorías y rubros / Aumento / Etiquetas. Es una pantalla de gestión (como `#/clientes`): sin modos de la caja; la lectura del lector escribe en el campo de código y su `Enter` dispara la consulta EAN. EAN: rellena solo campos vacíos, muestra "Datos de Open Food Facts" (atribución ODbL), foco en costo (CP-13); sin conexión, un aviso suave.
  - Caja: `ModalProductoRapido` consulta el EAN al abrir y al recibir una lectura (si el usuario ya escribió, no pisa). `Alt+E` (modo Escaneo, sin cobro abierto) abre `ModalEtiquetas` (`campo_codigo`: la lectura llena "Agregar producto"); Enter imprime las tildadas (todas por defecto), Supr descarta, Esc/Alt+V cierra. Se agrega `etiquetas` a `ACCIONES_IMPLEMENTADAS` (la ayuda `H` la muestra disponible).

## Plan de pruebas (qa-pruebas)
Rutas Go relativas a `backend/internal/`. Reloj falso en todo vencimiento y fecha; sin `time.Sleep`; base en `t.TempDir()`; nunca OFF real ni la impresora real. El cálculo del aumento vive solo en el backend: no hace falta vector compartido.

| Tanda | Prueba | Tipo | Cubre | Archivo | Casos clave |
| :--- | :--- | :--- | :--- | :--- | :--- |
| A | `TestEsEANConsultable`, `TestNombreDesdeEAN` | tabla | RF-12 | `catalogo/dominio/ean_test.go` | EAN-13/8 con dígito bien y mal, PLU y códigos internos → `no_consultable` sin red; `product_name_es` \|\| `product_name`, + cantidad si no está, recorte a 100 |
| A | `TestMigracion0010` | integración | RF-12, RF-13 | `backend/migrations/etiquetas_ean_test.go` | `json_valid` y ≤ 16 KiB; DELETE rechazado; IMPRESA/DESCARTADA finales; `impresa_en` si y solo si IMPRESA; segunda PENDIENTE del mismo producto rechazada; motivo fuera del CHECK |
| A | `TestClienteOFF_*` | integración (`httptest`) | RF-12 | `catalogo/adaptadores/openfoodfacts/cliente_test.go` | fixture `01b` → encontrado; 404, `status:0` o sin nombre → no encontrado; 429, 503, red caída y servidor colgado hasta el deadline → sin conexión; UA `POS-Almacen/…` sin contacto; la URL solo lleva el EAN y `fields`; cuerpo > 256 KiB cortado; el 16.º pedido del minuto → sin conexión (reloj falso) |
| A | `TestConsultarEAN_CP13` | integración | RF-12, CP-13 | `catalogo/servicio/ean_test.go` | código ya cargado → `existe_producto` sin red; segunda consulta `desde_cache` sin llamar al puerto (contador); "no encontrado" cacheado: a 29 días no consulta, a 30 días + 1 s vuelve al puerto; sin conexión no escribe caché y repite; `apagado` → `sin_conexion` |
| A | `TestHTTP_EAN`, `TestConfig_POS_EAN`, `TestSinEANReal` | integración / tabla | RF-12 | `catalogo/adaptadores/http/ean_test.go`, `shared/config/config_test.go`, `cmd/server/sin_ean_real_test.go` | estados JSON; 400 con código inválido; valor inválido de `POS_EAN` falla al arrancar; `Makefile` y `playwright.config.ts` fijan `POS_EAN=falso` |
| B | `TestCalcularAumento` | tabla | RF-13, RF-40, HU-06 "Precio redondeado hacia arriba al múltiplo" | `catalogo/dominio/aumento_test.go` | múltiplo 5.000: +13% sobre 100.000 → 115.000; cálculo 118.000 → 120.000; ya múltiplo queda igual; múltiplo 0 sin redondeo; % al centavo mitad lejos de cero antes del múltiplo; **$ no redondea** (+5.050 sobre 100.000 → 105.050); igual sobre `precio_kg`; desborde `int64` → error; pb 0, negativo o > 1.000.000 e importe ≤ 0 → error |
| B | `TestPrecioDesdeCosto` | tabla | RF-40 | `catalogo/dominio/aumento_test.go` | costo 80.000 + 3.000 pb = 104.000 → 105.000; margen 0 → solo redondeo |
| B | `TestAumento_Bebidas10_HU06` y casos | integración | RF-13, HU-06 "Aumento, sangría y Cierre Z" (parte historial y cola) | `catalogo/servicio/aumento_test.go` | Bebidas +10%: historial con precio previo y origen `AUMENTO_MASIVO`, `PRECIO_CAMBIADO` con `lote`=huella, una PENDIENTE por producto; filtros en Y (categoría + marca sin mayúsculas); no toca `PRECIO_LIBRE`, costo, pack ni inactivos; aviso de packs; **huella**: cambia un precio entre vista previa y aplicar → 409 `vista_previa_vencida`, doble envío → 409; **desborde en un producto rechaza el lote entero** (nada cambió, 409 con el nombre); sin coincidencias → `nada_para_aumentar` |
| B | `TestGuardar_EncolaEtiqueta` | integración | RF-13, RF-40 | `catalogo/servicio/productos_test.go` | MANUAL → `PRECIO_MANUAL`; **precio manual no se redondea** (123.456 queda 123.456); con PENDIENTE previa actualiza el motivo sin duplicar (**una por producto**); IMPORTACION, COMPRA, BOLETA_IA, alta y cambios sin precio no encolan |
| B | `TestColaEtiquetas_*` | integración | RF-13, RF-15 | `catalogo/servicio/etiquetas_test.go` | encolar MANUAL por id y por código; `PRECIO_LIBRE` rechazado; descartar; imprimir con falsa → IMPRESA con `impresa_en` del reloj; falla en la 2.ª → la 1.ª IMPRESA, el resto PENDIENTE y corta; el puerto falso escribe en la base mientras imprime (prueba que no hay transacción abierta); dos tandas a la vez no imprimen dos veces |
| B | `TestEscPos_DobleAnchoBarras` | tabla | RF-15 | `hardware/dominio/escpos_test.go` | bytes `GS h`, `GS w`, `GS H 2`, `GS k 67/68`; con valores cero no emite nada (goldens actuales sin cambios) |
| B | `TestComponerEtiqueta_Golden` | golden | RF-15 | `hardware/dominio/etiqueta_test.go` + `testdata/escpos/etiqueta-{normal,pesable,sin-ean}-{42,48}.{bin,txt}` | **42 y 48 columnas**; fiambre `precio_kg` 1.234.500 → `/100 g` 123.450 y 1.234.505 → 123.451 (mitad lejos de cero); nombre largo en 2 líneas; acentos PC858; fecha en Buenos Aires (07/12 03:00 UTC → 07/12; 07/12 02:00 UTC → 06/12); sin EAN sin barra; EAN-8 |
| B | `TestHTTP_Aumento`, `TestHTTP_Etiquetas` | integración | RF-13, RF-15 | `catalogo/adaptadores/http/{aumento,etiquetas}_test.go` | códigos 409, `*_centavos`/`*_pb`, `ids` vacíos → 400 |
| C | `ean.test.ts` | Vitest | RF-12, CP-13 | `frontend/src/lib/ean.test.ts` | rellena solo campos vacíos; atribución OFF solo si vino de OFF; sin conexión → aviso suave, no bloquea |
| C | `aumento.test.ts` | Vitest | RF-13 | `frontend/src/lib/aumento.test.ts` | "10" → 1.000 pb, "2,5" → 250; negativo, 0 y vacío rechazados; importe en centavos; formateo antes/después |
| C | `productosApi.test.ts`, `etiquetasApi.test.ts` | Vitest | RF-12, RF-13 | `frontend/src/lib/` | URLs, cuerpos y filtros nuevos (`texto`, `rubro_id`, `marca`, `proveedor_id`) |
| D | `mapa.test.ts` + modos | Vitest | RN-15 | `frontend/src/teclado/` | `etiquetas` implementada (ayuda `H`); `ModalEtiquetas` es `campo_codigo`: la lectura llena "Agregar producto"; con cobro abierto `Alt+E` no abre |
| D | `productos-etiquetas.spec.ts` | Playwright | CP-13, RF-12, RF-13, RF-15, HU-06 | `frontend/e2e/productos-etiquetas.spec.ts` | **CP-13**: lector con EAN del falso en `#/productos` → nombre y marca, **foco en costo** y precio a mano; EAN "sin conexión" del falso → campos vacíos y se guarda igual; "Crear producto ahora" en la caja con el mismo foco; +10% Bebidas: vista previa, aplicar, historial y cola; `Alt+E`: Enter imprime (cola vacía, `impresora-falsa.bin` crece), Supr descarta, Esc cierra |

Rojo esperado en F3: funciones y paquetes que no existen (compilación) y aserciones; se anota en `03-implementacion.md`. Por tanda: `go test ./internal/catalogo/... ./internal/hardware/... ./migrations/...`, `pnpm vitest run <archivo>`, `pnpm exec playwright test e2e/productos-etiquetas.spec.ts`; al cerrar, `make test`, `make lint`, `make test-e2e`.
Criterio manual del Dueño: en `#/productos` el EAN del falso completa y deja el foco en costo; +10% a una categoría muestra precios redondeados a $50 en la vista previa y en el historial; `Alt+E` imprime y la cola queda vacía; la etiqueta (en `impresora-falsa.bin` o en la TM-T20II) se lee bien y un fiambre muestra $/kg y $/100 g.

## Verificación
- `make test`, `make lint`, `make test-e2e` (toca la caja: `Alt+E` y "Crear producto ahora").
- Manual: con `make dev`, cargar un EAN del falso (autocompleta), aumentar 10% una categoría, ver historial y la cola, imprimir y revisar `impresora-falsa.bin`.
- [Persona]: ninguna obligatoria. Recomendado: una etiqueta impresa en la TM-T20II para ajustar tamaños.

## Decisiones (huecos no bloqueantes, según el análisis)
- 2: caché sin vencimiento; "no encontrado" vence a 30 días; los errores no se guardan.
- 7: solo aumentos positivos; la baja se hace a mano.
- 8 (opción b): filtros combinables (Y) y vista previa obligatoria con huella.
- 10: primer EAN-13/EAN-8 válido; sin él, la etiqueta sale sin barra.
- 11: $/kg y $/100 g solo en `PESABLE`.
- 12: un corte por etiqueta, precio doble alto y ancho, fecha dd/mm/aaaa, /100 g mitad lejos de cero.
- 13: IMPRESA cuando se escribió todo; si falla queda PENDIENTE (sin ventana corta).
- 14: una sola PENDIENTE por producto; se actualiza el motivo.
- 15: una auditoría por producto con `lote` en `detalle_json`.
- Propias: timeout de 3 s en todos lados (Dueño); `POS_EAN` igual que `POS_LLM`; margen = recargo sobre el costo (confirmar); el alta no encola.
- **ADR 0021:** Open Food Facts (endpoint v2, campos, UA genérico, límite, atribución, caché), columnas extra de `cola_etiqueta`, motivos, huella del aumento, puerto de impresión de etiquetas.
- Propuestas al maestro: ninguna obligatoria. Si el Dueño quiere, 7.2 puede sumar `created_at/updated_at` a `COLA_ETIQUETA` y los valores de `motivo`.
- Dependencias nuevas: ninguna (`net/http`, `crypto/sha256`).

## Revisores previstos
revisor-alcance, verificador, revisor-dinero (aumento, redondeo, /100 g), revisor-datos (0010, triggers, transacción del lote), revisor-caja (`Alt+E`, lector en modales, e2e), revisor-seguridad (llamada externa: UA, timeout, límite de cuerpo, privacidad, logs).

## Fuera de alcance
- Etiquetas desde el celular y CP-14 (T-AND1-02); etiqueta de balanza y PLU (PC-4); RF-45 (PC-6); ofertas y carteles (PC-5); fotos de OFF (CC BY-SA, no se bajan).
- Costo real desde compras (T-PC1-21); precio sugerido por IA (PC-5); pantalla de Configuración para el múltiplo (T-PC1-24); backup del escenario HU-06 (T-PC1-25); pantalla del importador y de la categorización.
- Bajas masivas (% o $ negativos) y aumento de precios de pack.

## Riesgos
- Cobertura argentina baja de OFF: el alta sirve igual con campos vacíos.
- Sin captura en vivo de OFF (`01b`): el fixture es de la documentación; cuando haya red, verificar a mano una respuesta real antes del cierre.
- Lote grande en la conexión única de escritura: medir con 2.000 productos (objetivo < 2 s); si no da, pedir partir por categoría.
- Escritura parcial de una etiqueta: puede salir media etiqueta y quedar PENDIENTE (se reimprime; riesgo aceptado).
- Alternativas descartadas: outbox para etiquetas (la cola ya es el reintento); UPCitemdb de respaldo (el Dueño eligió solo OFF); guardar la respuesta completa de OFF (pesada e innecesaria).
