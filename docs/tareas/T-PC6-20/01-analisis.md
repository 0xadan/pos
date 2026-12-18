# Análisis — T-PC6-20 Costo con impuestos

## Tarea (del plan)
> IVA y otros impuestos, o precio final, en la ficha, el alta y las compras, con el IVA por producto y la preferencia del proveedor (RF-92, propuesta 0050). Migración nueva. Va antes de T-PC6-08. *Acepta:* CP-75.

Marcas: ninguna. Modo: backend + pantalla en la misma tarea (decisión del encargo). Pantalla sin diseño aprobado: va por el flujo de diseño/aprobación de `.agents/ORQUESTADOR.md` §12.3.

## Estado actual del código (hallado)
- `dinero.ParsearCostoConIVA(costoTxt, ivaTxt)` existe en `shared/dinero/parseo.go` (un solo redondeo mitad lejos de cero). Solo lo usa el importador StarPOS (`catalogo/dominio/importador.go:872`). No sabe de «otros impuestos»: hace falta una función nueva (IVA y otros, ambos sobre el neto, un único redondeo), no encadenar dos redondeos.
- `proveedor` (migración `0002`, última migración hoy `0056`): sin columnas de impuestos. `DatosProveedor` (`catalogo/dominio/proveedor.go`) tampoco. Hay que sumar `costo_sin_impuestos`, `iva_pb`, `otros_impuestos_pb` (7.2) con migración `0058` (reservar con `reservar.py numero`; `ALTER TABLE ... ADD COLUMN`, `proveedor` es STRICT).
- Costo hoy: importe único. Backend lo recibe como `costo_centavos` en producto (`catalogo/adaptadores/http/productos.go`), compras (`costo_unitario_centavos`, `costo_pack_centavos`) y boleta (`compras_ia/adaptadores/http/boleta.go`: `precio_costo_centavos`, propuesta con `costo_unitario_centavos`). Todos ya reciben el costo final.
- Frontend: `FormProducto.svelte` (ficha y alta; campo `prod-costo`), `ModalProductoRapido.svelte` (alta rápida, `rapido-costo`), `compras/FormCompra.svelte` (`linea-costo`, pack), `ModalEditarLineaBoleta.svelte` y `RevisionBoleta.svelte` (boleta leída T-PC5-09), `ModalProveedor.svelte` / `Proveedores.svelte` (proveedor), `lib/dinero.ts`.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-92 | Al cargar costo (ficha, alta, compra): «Falta sumar impuestos» (IVA 21 / 10,5 / sin IVA + % otros) o «Ya es el precio final»; ambos % sobre el precio sin IVA; desglose en pantalla; se guarda siempre el costo final; en compra, a toda la boleta con IVA cambiable por producto; elección recordable por proveedor | total |
| 7.2 PROVEEDOR | `costo_sin_impuestos` (bool), `iva_pb`, `otros_impuestos_pb` | total: migración, dominio, SQLite, API proveedor, pantalla de proveedor |
| RNF-12 / CLAUDE.md dinero | Redondeo único en `shared/dinero`, mitad lejos de cero | cálculo nuevo en `shared/dinero` |
| RF-65 / 6.7 | La compra actualiza costo; ya recibe el costo final | solo el cálculo previo; sin cambiar la actualización |
| RF-41 / T-PC5-09 | Boleta leída por IA: revisión de líneas con costo | aplicar elección de boleta/IVA por línea en la revisión (costo propuesto sale final) |

### Escenarios de la etapa en curso
- No hay Gherkin con etiqueta `@PC-6` para RF-92 (búsqueda en el maestro: solo RF-92 y CP-75). La verificación es CP-75 y las pruebas del cálculo.

### Casos de prueba del criterio *Acepta*
- CP-75: $1.200 + IVA 21 % + otros 3 % → $1.488 (1.200 × 1,24). «Ya es el precio final» → $1.200. Boleta con un producto al 21 % y otro al 10,5 %: cada uno usa su IVA.
- Pruebas propias (propuesta 0050): preferencia del proveedor (se guarda y se precarga), redondeo (mitad lejos de cero, un solo paso), sin IVA, tope/validaciones.

### Reglas de CLAUDE.md que aplican
- Dinero en centavos `int64`, porcentajes en puntos básicos, sin `float`; redondeo solo en `shared/dinero`.
- Toda función por API (la PC y Android comparten backend): endpoint de cálculo/desglose y campos del proveedor por API.
- RN-21: el Cajero no ve ni carga costos (ficha de solo lectura; alta rápida manda costo 0 sin permiso): el selector de impuestos no se muestra sin permiso.
- No cambia facturación, precios cargados ni historial: `costo_centavos` sigue siendo el final; sin cambios en `HISTORIAL_PRECIO` ni rentabilidad.
- Migración nueva solo hacia adelante; nada se borra; auditoría de cambios del proveedor igual que hoy.
- Interfaz gráfica (ADR 0028): controles visibles con mouse/táctil; teclado RN-15 (los campos nuevos son de formulario/modal: el lector se ignora o llena solo campo de código).
- Mensajes en español rioplatense; `CHANGELOG.md`; ayuda `H` si se suma una tecla (no se prevé).
- Pruebas citan `// RF-92` y `CP-75`; sin servicios externos.

## Fuera de alcance (y quién lo hace)
- Listas de corredores (RF-17, RN-17): cotizaciones que no tocan `costo_centavos` → no se les aplica (hueco 5).
- Importador StarPOS (RF-49): ya tiene su IVA; no se toca.
- Guardar neto e impuestos por separado: descartado por la propuesta.
- Revisión final → T-PC6-08.

## Dependencias
- Usa: T-PC1-20 (ficha), T-PC1-xx alta rápida, T-PC3/PC5 compras y proveedor (RF-66), T-PC5-09 (boleta). Los «anteriores sin tildar» que lista `estado.py` no bloquean esta tarea (no tocan estas superficies); la T-PC6-19 también edita alta y alta rápida: puede haber conflicto de merge en `FormProducto`/`ModalProductoRapido`.
- Deja preparado para: T-PC6-08 (revisión final); T-PC6-09 (compra «a revisar» desde boleta) debería reutilizar el cálculo.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Valor inicial del selector sin preferencia del proveedor ni compra | a) «Ya es el precio final» b) «Falta sumar» con 21 % | a (no cambia lo que hoy se carga) | no |
| 2 | Alta/ficha sin proveedor: ¿de dónde sale la preferencia? | a) nunca precargada; el selector arranca en «precio final» b) la del proveedor elegido en la ficha, si lo hay | b si la ficha tiene proveedor; si no, a | no |
| 3 | Ficha y alta: ¿la elección se recuerda para el producto? | a) no, solo para esa carga (el costo guardado es el final) b) por producto | a (el maestro solo habla de recordar por proveedor) | no |
| 4 | IVA «por producto» en la ficha/alta: ¿no hay columna de IVA en PRODUCTO; se guarda? | a) no, solo se usa para calcular al cargar b) columna nueva | a (7.2 solo toca PROVEEDOR) | no |
| 5 | Listas de corredores: ¿entran? | a) no (cotizaciones, RN-17) b) también | a | no |
| 6 | Valores de IVA admitidos: solo 21 %, 10,5 % y sin IVA, o también 27 %/otro | a) solo los tres del texto b) permitir otro | a (`iva_pb` ∈ {0, 1050, 2100}; «otros» libre 0–100 %) | no |
| 7 | Tope de «otros impuestos» y recordar/ no recordar: ¿«recordar» dónde se marca? | a) casilla «Recordar para este proveedor» en la compra y en el modal de proveedor b) solo en el modal de proveedor | a | no |
| 8 | Dónde corre el cálculo | a) endpoint de backend que devuelve desglose y total; la pantalla lo llama (sin duplicar reglas) b) también en `lib/dinero.ts` | a, con vista previa local solo si el resultado es idéntico (misma entrada en pb, probada contra los mismos casos) | no |
| 9 | Compra por pack: el impuesto se aplica al costo del pack antes de dividir por unidades | a) sí, sobre el importe cargado (pack o unitario), luego el costo unitario existente b) sobre el unitario | a | no |
| 10 | Boleta con IA: ¿se aplica solo al precio leído o se pregunta antes de confirmar? | a) un selector para toda la boleta (precarga de la preferencia del proveedor) y IVA por línea en `ModalEditarLineaBoleta`; el precio leído no cambia hasta confirmar b) automático | a | no |

Ningún hueco bloquea: se avanza con la recomendación.

## Riesgos
- Dinero + migración (riesgo alto): errores de redondeo doble; probar casos de borde (centavos, 10,5 %, otros 0).
- Doble aplicación del impuesto (reeditar un costo ya final): el costo guardado es final; el selector solo opera sobre lo que se tipea ahora.
- Conflicto de merge con T-PC6-19 (alta y alta rápida) y diseño sin aprobar para las tres pantallas (ficha, alta rápida, compras/boleta).
