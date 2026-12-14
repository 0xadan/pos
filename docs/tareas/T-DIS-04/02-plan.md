# Plan — T-DIS-04 Aplicar el diseño Mostrador a los modales de la caja

Estado: **borrador (a aprobar por el Dueño)**. **Supuestos:** (1) el Dueño acepta las 6 recomendaciones de `01-analisis.md` §5: 1a solo marco, colores, tamaños y disposición, conservando campos, pasos y datos (lo nuevo del §4 va a `docs/ideas.md`); 2a PIN como campo dentro de cada modal; 3a tipo fijado por la tecla, sin pestañas; 4b devolución dentro de Consultar ventas con − / + junto al campo; 5a X y Z separados, declaración como importe; 6a títulos y textos de hoy, ayuda por modo. (2) Falta la lista de «cosas que no me gustaron» de T-DIS-02/03 (`ESTADO.md`): por eso la tanda 0 deja el marco en **un solo lugar**, y si su lista toca el marco se aplica ahí antes de la tanda 1.

## Resumen (lo que ve el Dueño)
Los 20 modales de la caja (todos menos el cobro, ya hecho) pasan al estilo del cobro: cabecera con título y ✕, pie con botones grandes, paleta cálida, campos grandes con halo y atajos ocultos hasta mantener Alt. No cambia qué hace cada uno, ni sus campos, ni sus textos. 6 tandas, un commit cada una; cada tanda deja la caja usable.

## Reglas de todas las tandas
- **Solo presentación.** No se tocan backend, API, `config/atajos.json`, `teclado/`, `lib/modalesCaja.ts`, stores, `esDeRafaga`, `crearGuardaRafaga`, `restaurarSiRafaga`, ni el orden audio → mensaje → foco. Ninguna cifra nueva (Nuevo total, Ticket promedio): solo las que ya se muestran.
- **Testids conservados todos** y textos de hoy (títulos que usan las specs: «Crear producto ahora», «Abrir turno», «Asignar cliente», «Cancelar ticket», «Aplicar recargo/descuento», «Retiro de caja», «Ingreso a caja», «Declaración de caja», «Cierre Z», «Ayuda de teclas»). Labels iguales (`getByLabel('PIN del Dueño')`, «Motivo», «Monto»…).
- Atajos a `<kbd>` ocultos sin Alt; único cambio permitido en specs: nombre accesible sin «(Esc)»/«(Enter)» (~27 usos, ~10 specs), por constante en `e2e/ayudas.ts`, justificado en `03-implementacion.md`.
- Sin «Cancelar» en el pie: la ✕ hace lo mismo que Esc (con `enviando`, deshabilitada). «Volver» dentro de pasos (Proveedor, Z) se conserva.
- `<select>` siguen siendo `<select>` (Ajuste: Alcance y Modo; Seña: Tipo; Proveedor) con estilo de 52 px.
- **CSP**: nada de `style=`/`style:`; px del lienzo → `em` (÷ 16) en clases Tailwind; estados por mapa de clases.
- Botones, píldoras y filas que no son campo: `tabindex="-1"` + `onmousedown` con `preventDefault` (Fondo fijo, Pesable y Genérico no pierden el foco del campo, RN-15). Excepción: botones del pie que una caracterización exige enfocados (anotar).
- Controles ≥ 44 px; botones del cuerpo 56, pie 60. Sin `backdrop-blur`, transiciones ≤ 150 ms, sin dependencias nuevas.
- Cuerpo con scroll interno y pie siempre visible a 1366×768 (Declaración, Z, Informe, Cliente, Ventas).

## Tandas
**Tanda 0 — marco común y línea base (sin cambio visible en la caja).**
| Archivo | Cambio |
| :--- | :--- |
| `components/marco/MarcoModal.svelte` (nuevo, = `MarcoCobro` movido) | Mismas props (`titulo`, `onCerrar`, `pie?`, `dialogo`, `tamano`, `idTitulo`, `cuerpoLibre`, `cerrarDeshabilitado`, `testid`, eventos) + `testidCerrar` (por defecto `marco-modal-cerrar`). Sin pie = 5,5 em más bajo |
| `components/cobro/MarcoCobro.svelte` | Pasa a envoltorio de 1 línea sobre `MarcoModal` con `testidCerrar="marco-cobro-cerrar"` (así no cambia ninguna spec del cobro); o se borra y los 5 usuarios importan `MarcoModal` con esa prop. Se elige lo que dé menos JS |
| `app.css` | `.marco-cobro` → `.marco-modal` (una sola regla de foco/halo/`.sin-aro`). Clases de componente en `@layer components`: `.boton-primario` (negro 60), `.boton-secundario` (56), `.boton-peligro` (rojo 60), `.campo-grande` (4,5 em, cifra 2,5 em), `.campo-chico` (3,5 em), `.etiqueta-campo`, `.insignia-{exito,aviso,error,info}`, `.fila-tabla`/`.fila-elegida`, `.pildora`. Clases y no componentes: cambio de estilo en un solo lugar y sin JS extra |
| `components/marco/CampoPin.svelte` (nuevo, sin uso) | `<label>` «PIN del Dueño» + `input type="password" inputmode="numeric" autocomplete="off"`, `bind:value`, `bind:ref` y `data-campo="pin"` (para `r.foco === 'pin'`) |
| `CobroPie`, paneles del cobro | Reemplazan sus clases sueltas por las nuevas donde sean iguales (verifica que la refactorización no mueve un píxel) |
Línea base: `make capturas-diseno` ×2 (`../pos-rediseno/t-dis-04/antes-1`, `antes-2`), `caracterizacion-latencia`, `gzip` del JS. Criterio: `comparar-capturas` **sin diferencias**; specs del cobro (`cobro-diseno`, `cobro-cc-diseno`, `caja-cobro`) verdes.

**Tanda 1a — ventas en curso, alta y peso.** `ModalPesable`, `ModalGenericoImporte`, `ModalProductoRapido` sobre `MarcoModal` (Pesable 54×37,5 em; Genérico 51×31; Producto rápido 54×37,5). Pesable: Gramos e Importe lado a lado (los dos, como hoy, RN-06), «$X el kilo», PLU y $/100 g. Producto rápido: Código sigue `input` editable (campo de código, RN-15), Categoría como `<select>`, Marca, Costo, aviso EAN y atribución de Open Food Facts (ADR 0021) se conservan. Specs: `caja-pesables`, `caja-balanza`, `caja-busqueda`, `caja-ticket`, `productos-etiquetas` (alta rápida), `caracterizacion-modales`, `caracterizacion-lectura`.

**Tanda 1b — ventas en curso, ticket.** `ModalAsignarCliente` (filas 4,5 em con iniciales e insignia «Debe»/«Al día» con ícono; «Administrar clientes» se conserva), `ModalEspera` (lista + detalle como hoy; nota «Al retomar uno, el ticket abierto pasa a espera» si el Dueño la acepta), `ModalCancelarTicket` (motivo libre; botón `.boton-peligro`), `ModalAjuste` (`CampoPin` en descuento), `ModalSenaEnvase` (`CampoPin` en devolución). Specs: `caja-clientes`, `caja-espera`, `caja-modos`, `caja-ticket`, `ajustes-devoluciones`, `caja-cobro`, `caracterizacion-rafaga`.

**Tanda 2 — dinero de la caja.** `ModalFondoFijo`, `ModalMovimientoCaja` (título por tecla), `ModalPagoProveedor` (tres pasos de hoy, filas con ↑ ↓), `ModalAbrirCajon` (`CampoPin`). Specs: `caja-apertura`, `caja-cierre`, `caja-diseno-estados`, `caja-modos`, `compras`, `ajustes-devoluciones`.

**Tanda 3 — cierres e informes.** `ModalDeclaracion` (declaración y Z, pasos de hoy), `ResumenCierre` en dos tarjetas «Ventas por medio» y «Efectivo en el cajón» con todas las filas de hoy (CC, gastos, devoluciones, ventas por cuenta, **conciliación de lotes**, aviso de tickets en espera RF-20); `ModalCierreX` (sin esperado ni diferencia, maestro §10), `ModalReimprimirCierre`, `ModalInformeVentas` (filtro, tablas y CSV de hoy). `ResumenCierre` y `FiltroPeriodo` solo los usan modales de la caja: se restilan sin prop. Specs: `caja-cierre`, `ajustes-devoluciones`, `caja-cobro`, `informe-ventas`, `offline`.

**Tanda 4 — consultas y ayuda.** `ModalConsultarVentas` en dos columnas (lista + panel de 21 em), partido en componentes de presentación (`consultar/DetalleVenta.svelte`, `consultar/PanelDevolucion.svelte`) sin mover lógica; − / + de 3 em junto al campo de cantidad (mismo valor, mismos topes); `nc-eleccion-*` y «Devolución total (anular venta)» se conservan; `CampoPin`. `ModalConsultor` (datos de hoy, precio 4 em). `ModalEtiquetas`: **`ColaEtiquetas` no se toca por dentro**; el modal le pasa una prop `variante="caja"` (por defecto `"gestion"`, que deja Productos idéntico) y el estilo nuevo vive en ramas de clase de esa prop. `ModalAyuda`: grupos por modo en columnas, `<kbd>`, etapas futuras en gris. Specs: `consultar-ventas`, `consultar-ventas-factura`, `nota-credito`, `caracterizacion-devolucion-errores`, `caracterizacion-rafaga`, `facturacion-pendiente`, `caja-busqueda`, `productos-etiquetas`, las 5 de ayuda. Cierre: `make test-e2e` completo.

**PIN unificado** (repartido): `CampoPin` en 1b (Ajuste, Seña), 2 (Cajón), 4 (devolución). `CobroPin` del cobro no se toca (ya cerrado en T-DIS-03).

**Estimación:** 4,5 a 5,5 sesiones.

## Criterio por tanda
`make test`, `make lint`, `make test-e2e SPEC="e2e/<specs de la tanda> e2e/modales-diseno.spec.ts e2e/caracterizacion-*.spec.ts"` en verde; `make capturas-diseno` + `comparar-capturas` contra `antes-1/2`: **idénticas salvo los modales de la tanda** (y las de tandas anteriores); en la tanda 4, **Productos y su cola de etiquetas idénticos**; `caracterizacion-latencia` ≤ línea base (Pesable, Genérico, Cliente); `gzip` del JS ≤ +5 % sobre la base de la tanda 0.

## Plan de pruebas
- **Playwright nuevo `e2e/modales-diseno.spec.ts`** (1366×768 y 1920×1080), un `describe` por tanda, escrito rojo antes de cada tanda: por modal, todos los controles visibles ≥ 44 px (pie ≥ 60); ✕ (`marco-modal-cerrar`) cierra igual que Esc y vuelve el foco a la caja; pie visible sin scroll; `kbd` ocultos sin Alt, visibles con Alt, ocultos al soltar, sin romper `Enter`/`Esc`/`↑ ↓`; lector por tipo de `lib/modalesCaja.ts` (RN-15): Producto rápido y Etiquetas llenan Código, Consultor llena y consulta, Pesable y el resto ignoran con sonido de error y sin cambiar valores; tocar píldoras/botones no saca el foco del campo (Fondo fijo, Pesable, Genérico); `CampoPin` con error deja el foco en el PIN.
- Gestión: un caso que abre Productos → cola de etiquetas y compara alturas/clases con la base (además de las capturas).
- **Vitest:** solo si se extrae lógica pura (p. ej. topes del − / + en `lib/cantidadDevolucion.ts`: no baja de 0 ni supera lo vendido menos lo devuelto, milésimas enteras). No se espera más.
- Specs existentes: solo selectores/nombres; ningún valor de negocio esperado cambia.

## Revisores previstos (F4)
`revisor-alcance` (solo visual, textos, testids, sin funciones del §4), `revisor-caja` (foco, lector, Alt, ✕, flujos), `revisor-rendimiento` (latencia de modales y `gzip`), `revisor-seguridad` (`CampoPin`: sin eco, sin autocompletar, nada en logs), `revisor-dinero` solo si entra `cantidadDevolucion`; `verificador` siempre.

## Fuera de alcance (a `docs/ideas.md`)
Teclado numérico en pantalla, PIN en ventana aparte, atajos de valores, motivos en píldoras, pestañas Recargo/Descuento y Retiro/Ingreso, Proveedor en un paso, conteo por billete, X dentro del Z, informe con barras/Imprimir, columnas Medio/Factura y búsqueda por importe, consultor por nombre, precio anterior tachado, ayuda por tema, «+ Nuevo cliente», dato del último turno.

## Riesgos
- Mover `MarcoCobro` puede cambiar el cobro: tanda 0 con capturas idénticas y specs del cobro como guarda.
- `ColaEtiquetas` compartida con Productos: prop `variante` y captura de Gestión idéntica.
- `ModalConsultarVentas` (907 líneas): partirlo puede reordenar efectos del foco; `caracterizacion-devolucion-errores` lo vigila.
- Nombre accesible con `<kbd>`: cambio por constante, nunca por lógica.
- Descartado: componentes Svelte por botón/campo (más JS que clases CSS); restilar `ColaEtiquetas` sin prop (cambia Gestión).
