# Análisis — T-PC1-20 Productos y etiquetas

## Tarea (del plan)
> Pantalla de productos completa; alta por EAN con API y `CACHE_EAN` (RF-12); aumento masivo con `COLA_ETIQUETA` (RF-13) con `RedondearPrecio` solo para el % (RF-40, propuesta 0002: el aumento en `$` y el precio escrito a mano no se redondean); etiquetas de 80 mm (11.1, RF-15); `Alt+E`.
> *Acepta:* CP-13 y un aumento del 10% que deja historial y etiquetas en cola.

Marcas: ninguna.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-12 | Consultar API de códigos al dar de alta un EAN, con caché `CACHE_EAN`; sin internet el alta sigue con campos vacíos | total |
| RF-13 | Aumento masivo % o $ por categoría, rubro, marca o proveedor; etiquetas afectadas a la cola | total |
| RF-40 | Precio calculado redondeado hacia arriba al múltiplo `redondeo_precio_multiplo_centavos`; vale para precio/kg; 0 = sin redondeo | solo aumento por % (el alta costo + margen: hueco 9) |
| RF-15 | Etiqueta de góndola 80 mm con precio por kg/100 g en fiambres | solo PC (la del celular es T-AND1-02) |
| RF-37 | Historial de precio y costo | ya existe (T-PC1-05); se usa con `origen = AUMENTO_MASIVO` y se muestra en la pantalla |
| RN-21 | Cambio de precio o costo: sin PIN, auditado además del historial | por cada cambio del aumento masivo |
| 11.1 | Etiqueta: nombre, precio grande, precio/kg y /100 g en pesables y fiambres, código de barras si tiene EAN, fecha de actualización del precio | total |
| Sec. 10 (pantallas) | Productos: ABM, códigos, pesables/PLU, categorías y rubros, historial, aumento masivo, etiquetas | total, en el frontend (el backend ya existe) |
| Sec. 5 | `Alt+E` Etiquetas (hoy "Próximamente" en `mapa.test.ts`) | habilitarla |

### Escenarios de la etapa en curso
- `@PC-1` HU-06 "Precio redondeado hacia arriba al múltiplo": múltiplo $50, +13% sobre $1.000 → $1.150; cálculo $1.180 → $1.200. Prueba de servicio del aumento.
- `@PC-1` HU-06 "Aumento, sangría y Cierre Z": solo la parte "aumenté 10% Bebidas → precios previos en historial, etiquetas de Bebidas en cola". Sangría y Z ya están (T-PC1-18); el backup es T-PC1-25: el escenario completo se cierra allí.
- HU-05 no tiene escenario `@PC-1` de alta por EAN: se cubre con CP-13.

### Casos de prueba del criterio *Acepta*
- CP-13 — Con API disponible (adaptador falso), el alta por EAN autocompleta y deja el foco en costo y precio. Más: sin red → campos vacíos sin bloquear; segunda consulta sale de `CACHE_EAN`.
- Aumento 10% por categoría → historial `AUMENTO_MASIVO`, auditoría `PRECIO_CAMBIADO`, una fila `COLA_ETIQUETA` `PENDIENTE` por producto.
- CP-43 (ya cubierto en `dinero`) vuelve a aplicarse: el aumento en `$` no se redondea; un precio múltiplo no cambia.

### Reglas de CLAUDE.md que aplican
- Centavos `int64` y % en puntos básicos; redondeo solo en `shared/dinero` (`RedondearPrecio` ya existe en `dinero/precio.go`; el cálculo del % usa el redondeo al centavo de `dinero` antes del múltiplo).
- Puerto + adaptador real + falso para la API de códigos; las pruebas nunca salen a internet.
- Offline primero: el alta y la búsqueda funcionan sin internet; la consulta tiene timeout corto.
- Impresora: ESC/POS PC858, golden files en `testdata/escpos/`, `FakeImpresora`; nunca la real. El código de barras con `GS k`.
- Auditoría RN-21 (sin PIN) e historial de solo agregado; `COLA_ETIQUETA` cambia de estado pero no se borra.
- Teclado RN-15: el alta de producto es un modal con campo de código (la lectura llena el campo); `Alt+E` en `config/atajos.json` y ayuda `H`.
- Migración nueva numerada (0010) para `cache_ean` y `cola_etiqueta`; no editar migraciones previas.
- Privacidad: a la API solo va el EAN; User-Agent genérico, sin datos del comercio.
- Toda función por API (la usa AND-1).

## Qué existe y qué falta (grep)
- Existe: ABM backend completo de rubros, categorías, productos, códigos con pack y proveedores (`catalogo/adaptadores/http/rutas.go`); historial con origen `AUMENTO_MASIVO` ya permitido en el `CHECK` (0002); auditoría `PRECIO_CAMBIADO`/`COSTO_CAMBIADO`/precio de pack; `dinero.RedondearPrecio`; flag `redondeo_precio_multiplo_centavos` en `flags.go`; `ModalProductoRapido.svelte` (alta mínima desde la caja); puerto `Impresora`, `escpos.go`, PC858, worker de impresión por outbox con ventana corta (ADR 0018); ruta por hash (`#/clientes` como modelo).
- Falta: tablas `cache_ean` y `cola_etiqueta`; puerto/adaptador de la API EAN; servicio y endpoint de aumento masivo; dominio de etiqueta (composición, precio/100 g, `GS k`); impresión de etiquetas y cambio de estado de la cola; vista `#/productos` en el frontend (no hay ninguna pantalla de productos); `Alt+E` funcional.

## Fuera de alcance (y quién lo hace)
- Etiquetas desde el celular, CP-14 → T-AND1-02.
- Etiqueta EAN-13 de balanza y exportación de PLU → PC-4.
- Alerta de precio desactualizado (RF-45) → PC-6. Ofertas y carteles A4 → PC-5. Fotos (RF-56) → PC-5/AND-3.
- Costo desde compras y "costo real" (RF-65) → T-PC1-21. Precio sugerido por IA (RF-41) → PC-5.
- Pantalla de Configuración (cambiar el múltiplo) → T-PC1-24. Backup del escenario de HU-06 → T-PC1-25.
- Importador UI y categorización (RF-49, RF-62): backend hecho en T-PC1-06/07; su pantalla no la pide esta tarea (ver hueco 12).

## Dependencias
- Usa: T-PC1-05 (catálogo, historial), T-PC1-02 (`RedondearPrecio`), T-PC1-03 (outbox, auditoría), T-PC1-11 (modos y lector), T-PC1-17 (impresora, ventana corta).
- Deja preparado: T-PC1-21 (pantalla de producto donde se verá el costo real), T-AND1-02 (API de etiquetas y cola reutilizables).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Qué API usa RF-12. El doc ("Sistemas Externos y Hardware", línea "API de Catálogo de Códigos de Barras") dice solo "Open Food Facts u otra base pública (cobertura argentina limitada)"; no hay ADR. Falta fijar fuente, campos y licencia | a) Open Food Facts (sin clave, ODbL) b) OFF + UPCitemdb de respaldo c) otra paga | a; investigador-apis confirma endpoint, campos (nombre, marca, cantidad) y User-Agent → ADR | sí |
| 2 | Vigencia de `CACHE_EAN` y si se guarda el "no encontrado" | a) sin vencimiento, guarda también "no encontrado" b) vence a los N días c) no cachea negativos | a con "no encontrado" vencible a 30 días | no |
| 3 | Dónde aplica CP-13: pantalla Productos y/o "Crear producto ahora" de la caja | a) ambos b) solo Productos | a (RF-12 dice "al dar de alta un EAN"); con timeout ≤ 3 s para no frenar la caja | sí |
| 4 | Qué abre `Alt+E` | a) cola de etiquetas: imprimir pendientes, descartar, agregar producto b) la pantalla Productos en la pestaña Etiquetas c) etiqueta del ítem seleccionado | a, como modal desde la caja | sí |
| 5 | ¿Un cambio manual de precio también encola etiqueta? RF-13 solo lo dice del aumento masivo | a) sí, motivo `PRECIO_MANUAL` b) no, solo masivo c) preguntar al guardar | a (si no, la góndola queda con precio viejo) | sí |
| 6 | Aumento masivo: qué precios toca | a) precio unitario y precio/kg; no `PRECIO_LIBRE`, no costo, no precio de pack b) también pack | a; el pack se avisa en la vista previa | sí |
| 7 | ¿Se permiten porcentajes o `$` negativos (baja masiva)? | a) solo positivos b) ambos (la baja también redondea hacia arriba) | a; la baja se hace a mano | no |
| 8 | Filtros: ¿uno solo o combinados? ¿Vista previa antes de confirmar? | a) uno solo + vista previa con antes/después b) combinables (categoría y marca) + vista previa | b con vista previa obligatoria y confirmación | no |
| 9 | RF-40 "costo + margen al crear un producto": la propuesta 0002 lo deja a "la tarea que calcule el precio desde el costo" y el plan no tiene ninguna | a) entra acá: botón "Calcular con margen de la categoría" (`margen_objetivo_pb`) b) a T-PC1-21 c) a PC-5 (RF-41) | a, opcional en el alta; si no, pedir que el plan lo asigne | sí |
| 10 | Etiqueta: un producto con varios códigos o con código no EAN-13 (EAN-8, interno) | a) el primer EAN-13/EAN-8 válido; sin EAN no se imprime barra b) el código principal elegido en el ABM | a | no |
| 11 | "Fiambres" en RF-15 / 11.1: ¿precio/kg solo en `PESABLE` o también en fiambres por unidad? | a) solo `PESABLE` b) agregar contenido neto al producto | a (b es dato nuevo del modelo) | no |
| 12 | Diseño de la etiqueta: tamaño del precio, un corte por etiqueta o varias por corte, formato de fecha, precio /100 g redondeado al centavo mitad lejos de cero | a) un corte por etiqueta, precio doble alto y ancho, fecha dd/mm/aaaa b) tira continua con corte parcial | a; muestra en golden y foto con la TM-T20II | no |
| 13 | Cuándo una etiqueta pasa a `IMPRESA` y qué hace la ventana corta (RF-39) | a) al escribir todos los bytes; si falla queda `PENDIENTE` y se avisa b) igual que el ticket (descarta a 120 s) | a: la cola ya es el reintento | no |
| 14 | Duplicados en la cola: ¿un producto con etiqueta `PENDIENTE` recibe otra? | a) no, se actualiza el motivo b) sí | a | no |
| 15 | Auditoría del aumento: ¿una entrada por producto o una por lote? | a) una por producto + lote en `detalle_json` b) una por lote | a (RN-21 por cambio, como ya hace el ABM) | no |

## Riesgos
- Cobertura argentina baja de la base pública: el alta debe ser útil igual con campos vacíos.
- Consulta externa colgada en la caja: timeout y cancelación obligatorios.
- Aumento sobre cientos de productos en una transacción con la conexión única de escritura: medir duración para no frenar ventas.
- Desborde en % alto o precio grande: `RedondearPrecio` ya devuelve error; el aumento debe rechazar el lote entero.
