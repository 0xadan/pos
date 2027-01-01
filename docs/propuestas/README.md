# Propuestas de cambio al documento maestro

El documento maestro (`docs/analisis-funcional.md`) no se edita sin aprobación del Dueño. Cada propuesta es un archivo `NNNN-tema.md` (plantilla `.agents/plantillas/propuesta-cambio.md`) con estado `propuesta`, `aprobada` o `rechazada`.

Se crean con el comando `proponer-cambio`. Una propuesta aprobada se aplica en un commit aparte:

```bash
POS_DOC_APROBADO=1 git commit -m "Docs: aplica propuesta NNNN"
```

## Índice

| Nº | Tema | Estado | Tarea |
| :--- | :--- | :--- | :--- |
| 0001 | Redondeo de efectivo (prorrateo) | reemplazada por 0002 | T-PC1-02 |
| 0002 | El redondeo es del precio de venta, no del cobro | aprobada (2026-11-29) | T-PC1-02 |
| 0003 | Apertura de caja auditada sin PIN y Más usados al abrir | aprobada (2026-12-02) | T-PC1-09 |
| 0004 | Avisos del lector fuera del cobro y aviso sin turno (RN-15) | aprobada (2026-12-03) | T-PC1-11 |
| 0005 | La impresora es una Epson TM-T20II (RNF-05, 1.1, 1.3, 10.3) | aprobada (2026-12-07) | T-PC1-17 |
| 0006 | Pendiente 7 resuelto; pendiente 11 abierto hasta cargar los datos reales (10.6) | aprobada (2026-12-07) | T-PC1-17 |
| 0007 | Ventana corta ante falla de la impresora (RF-39, RN-13) | aprobada (2026-12-07) | T-PC1-17 |
| 0008 | La reimpresión lleva la línea «REIMPRESIÓN» (11.1) | aprobada (2026-12-07) | T-PC1-17 |
| 0009 | Apertura del cajón en retiro, ingreso y pago a proveedor (RF-39) | aprobada (2026-12-06) | T-PC1-18 |
| 0010 | Contenido impreso de los Cierres X y Z y reimpresión `F6` (sec. 11.1) | aprobada (2026-12-06) | T-PC1-18 |
| 0011 | Devoluciones de señas/envases sin ticket (`7.2` / `RF-35`) y tecla `G` sin turno abierto (sec. `5`) | aprobada (2026-12-07) | T-PC1-19 |
| 0012 | Etiquetas por precio manual, columnas de `COLA_ETIQUETA` y margen (RF-13, RF-40, 7.2) | aprobada (2026-12-07) | T-PC1-20 |
| 0013 | Clave idempotente de la compra en 7.2 (`COMPRA.clave_solicitud`) | aprobada y aplicada (2026-12-07) | T-PC1-21 |
| 0014 | El aviso de falla al reimprimir desde `Alt+T` (RN-13) | aprobada y aplicada (2026-12-07) | T-PC1-22 |
| 0015 | Líneas de cada devolución en el modelo de datos (7.2 `DEVOLUCION_ITEM`) | aprobada y aplicada (2026-12-07) | T-PC1-22 |
| 0016 | Medios admitidos en `CUENTA_COBRO`, `CONCILIACION_LOTE`, `RN-21`/`RN-22` e impresos `11.1` para cuentas y lotes | aprobada y aplicada (2026-12-08) | T-PC1-23 |
| 0017 | Cobros recibidos sin ticket: verlos y facturarlos (RF-80, RF-81, RN-23) | aprobada y aplicada (2026-12-08) | T-PC2-02 |
| 0018 | QR estático de la caja y salidas de `Creado` en el intento de cobro (RF-08, CU-01, 7.3, 7.4) | aprobada y aplicada (2026-12-08) | T-PC2-03 |
| 0019 | Visor y CP-16 sin QR por venta (RF-52, HU-13, CP-16) | aprobada y aplicada (2026-12-09) | T-PC2-03 |
| 0020 | Columnas de `INTENTO_COBRO` en 7.2 (`imprimir`, `visto_en`, `created_at`, `mp:PAY…`) | aprobada y aplicada (2026-12-09) | T-PC2-03 |
| 0021 | Panel de cobros recibidos en la pantalla principal (RF-80) | aprobada y aplicada (2026-12-09) | T-PC2-04 |
| 0022 | Asistente IA en lenguaje natural, PC y celular (RF-82, RF-83, RN-24) | aprobada y aplicada (2026-12-10) | pedido del Dueño |
| 0023 | Combos y venta cruzada con piso de margen (RF-14, RN-18, RF-84, RF-85, RN-25) | aprobada y aplicada (2026-12-10) | pedido del Dueño |
| 0024 | Antigüedad de la deuda de fiado (RF-86) | aprobada y aplicada (2026-12-10) | pedido del Dueño |
| 0025 | Búsqueda tolerante a errores y sinónimos (RF-87) | aprobada y aplicada (2026-12-10) | pedido del Dueño |
| 0026 | Rentabilidad neta con comisiones y mapa de productos (RF-22, RN-26) | aprobada y aplicada (2026-12-10) | pedido del Dueño |
| 0027 | Conciliación mensual para el contador (RF-89) | aprobada y aplicada (2026-12-10) | pedido del Dueño |
| 0028 | Pedido al proveedor por WhatsApp y notas de turno (RF-90, RF-91) | aprobada y aplicada (2026-12-10) | pedido del Dueño |
| 0029 | Tabla `IMPUTACION_CC` (FIFO de la cuenta corriente) y `C` sin venta (7.2, RN-01) | aprobada y aplicada (2026-12-11) | T-PC3-04 |
| 0030 | Receptor de la venta, `CUIT_RUBRO`, caché de condiciones IVA y `RUBRO_CONFIRMADO` (7.2, RF-54, RN-09, RN-11, RN-16, RN-21) | aprobada y aplicada (2026-12-11) | T-PC3-05 |
| 0031 | Escenario `@PC-3` para el cobro de cuenta con receptor desde el tope (HU-08, aclaración de RN-09, CP-08) | aprobada y aplicada | T-PC3-12 |
| 0032 | Nota de Crédito en 11.1 (impresión), `devolucion_nc` en 7.2 y aclaración de RN-01 y RF-86 (el ajuste de fiado se imputa a su propio cargo) | aprobada y aplicada (2026-12-12) | T-PC3-07 |
| 0033 | RN-21: reenviar, descartar y destrabar comprobantes; aclaración de 7.4 | aprobada y aplicada (2026-12-12) | T-PC3-08 |
| 0034 | Tope de monotributo: CUIT sugerido con más margen, facturado y alerta, ritmo de la proyección, CP-09 | aprobada y aplicada (2026-12-12) | T-PC3-09 |
| 0035 | RN-20.1: un EAN exacto en `CODIGO_BARRA` gana al prefijo de balanza; 10.4: exportación completa de PLU ante cambios de pesables y botón «Exportar a la balanza» | aprobada y aplicada (2026-12-13) | T-PC4-01 |
| 0036 | Tablas del backup en Drive (`BACKUP`, `BACKUP_SUBIDA`, `DRIVE_CONEXION`) en 7.2 y aclaración de que la cola no es una quinta máquina en 7.4 | aprobada y aplicada (2026-12-15, v3.10) | T-PC4-03 |
| 0037 | Sección 5: en el cobro los dígitos escriben el monto y el medio se elige con `Alt+1`…`Alt+5`, `↑`/`↓` o tocándolo | aprobada y aplicada (2026-12-14, v3.9) | T-DIS-05 |
| 0038 | Boletas con IA: `cantidad` en el JSON de CU-03, `LECTURA_BOLETA` y su resultado en 7.2 y tope diario en RN-24 | aprobada y aplicada (2026-12-15, v3.10) | T-PC5-09 |
| 0039 | Payway sale del alcance (RF-06, RF-53, RN-12, 7.1, 7.2, sección 9, pendiente 5) | aprobada y aplicada (2026-12-15, v3.11) | auditoría 2026-12-15 |
| 0040 | `PAGO.clave_solicitud` en 7.2 y en la lista de unicidad | aprobada y aplicada (2026-12-16, v3.13) | T-PC6-15 |
| 0041 | Uso de «Quitar fondo» (`FOTO_QUITAR_FONDO_USO`) y `DISPOSITIVO.operador_usuario_id` en 7.2 | aprobada y aplicada (2026-12-16, v3.13) | T-PC6-13 |
| 0042 | Listas de corredores: CU-03 sin `cantidad` en listas, el paso 5 (costos/precios/etiquetas) no corre para listas (RN-17), tablas `LECTURA_LISTA`, `LECTURA_LISTA_RESULTADO`, `LISTA_PROVEEDOR_CARGA` en 7.2 y tope `lista_lecturas_por_dia` en RN-24 | aprobada y aplicada (2026-12-16, v3.13) | T-PC6-01 |
| 0043 | Carteles de ofertas en Epson 80 mm y contenido neto del producto (RF-16, 7.2, CP-73, PC-6) | aprobada y aplicada (2026-12-16, v3.12) | T-PC5-03 / T-PC6-18 |
| 0044 | Pagos pendientes a proveedores (`PAGO_PENDIENTE_PROVEEDOR`) en 7.2 y registros de solo agregado | aprobada y aplicada (2026-12-16, v3.13) | T-PC6-03 |
| 0045 | Tabla `COLA_CARTEL` para carteles de ofertas en Epson 80 mm (7.2) | aprobada y aplicada (2026-12-16, v3.12) | T-PC6-18 |
| 0046 | `MOVIMIENTO_STOCK` en 7.2 y en la lista de registros de solo agregado (saldo = Σ movimientos; ADR 0071) | aprobada y aplicada (2026-12-16, v3.13) | T-PC6-04 |
| 0048 | Asistente con borradores en 7.2: `ASISTENTE_ADJUNTO` con columnas, `LECTURA_BOLETA.asistente_adjunto_id`, `LECTURA_BOLETA_REVISION` (solo agregado) y compra del asistente como `BOLETA_IA` sin `asistente_paso_id` | aprobada y aplicada (2026-12-16, v3.13) | T-PC6-09 |
| 0049 | La etiqueta de un producto nuevo va sola a la cola (RF-13) | aprobada y aplicada (2026-12-16, v3.14) | pedido del Dueño |
| 0050 | Costo con impuestos: sumar IVA y otros, o usar el precio final | aprobada y aplicada (2026-12-16, v3.14) | pedido del Dueño |
| 0051 | Modelos de etiqueta de góndola diseñados por el Dueño (subir un SVG) (RF-15) | aprobada y aplicada (2026-12-16, v3.14) | pedido del Dueño |
| 0052 | «Lista de ofertas» de las elegidas: guardar qué ofertas lleva la lista en `COLA_CARTEL` (7.2, RF-16) | rechazada; el Dueño eligió la alternativa B (2026-12-17): sin el botón en la barra de selección | T-PC5-03 |
| 0053 | Pantalla «Informes» en Gestión: los informes del Dueño y el Asistente salen del menú de la caja (sección 11) | aprobada y aplicada (2026-12-18, v3.15) | pedido del Dueño |
| 0054 | Reordenar el menú «Caja y cierres» sin el grupo «Otros» | aprobada (2026-12-18) | pedido del Dueño |
| 0055 | Barra de Gestión en tres grupos | aprobada (2026-12-18) | pedido del Dueño |
| 0056 | Accesos que faltan o sobran: Control, pruebas de instalación y Listas de corredores | aprobada (2026-12-18) | pedido del Dueño |
| 0057 | Configuración en cuatro grupos y «Opciones» repartida (sección 11) | aprobada y aplicada (2026-12-18, v3.15) | pedido del Dueño |
| 0058 | Una sola versión de etiquetas, cobro de cuenta y cobros recibidos | aprobada (2026-12-18) | pedido del Dueño |
| 0059 | Cinco detalles de flujo en la caja y el cobro (RF-47 y sección 5 por la tecla `P`) | aprobada y aplicada (2026-12-18, v3.15) | pedido del Dueño |
| 0060 | Modelos de cartel de oferta diseñados por el Dueño (RF-16, 7.2) | aprobada y aplicada en RF-16 (2026-12-18, v3.16) | pedido del Dueño |
| 0061 | Pantalla «Etiquetas y carteles» y ayudas detrás del «?» (sección 11) | aprobada y aplicada (2026-12-18, v3.17) | pedido del Dueño |
| 0062 | Más fuentes de códigos de barras y foto sugerida (RF-12) | aprobada y aplicada (2026-12-18, v3.17) | pedido del Dueño |
| 0063 | Grupos de precio (RF-93 nuevo, RF-13, 7.2) y ficha de producto más simple | aprobada y aplicada (2026-12-19, v3.18) | pedido del Dueño |
| 0066 | La compra dice cómo se paga, pedido mínimo del proveedor y «Aplicar precios» (RF-65, RF-43, RF-66, RF-72, 7.2) | aprobada y aplicada (2026-12-23, decisión delegada, v3.21) | pedido del Dueño |
| 0067 | Anular o corregir una compra, agenda por fecha y pasos conectados en Compras (RF-65, RF-43, RF-66, RF-17, RN-21, 7.2) | aprobada y aplicada (2026-12-23, decisión delegada, v3.21) | pedido del Dueño |
| 0068 | Etiquetas, Carteles y Modelos: los modelos del sistema se eliminan y se vuelven a poner (RF-15, RF-16, 7.2, sección 11) | aprobada y aplicada (2026-12-23, decisión delegada, v3.21) | pedido del Dueño |
| 0069 | «Cobros recibidos» y «Facturas pendientes» en una sola pantalla (sección 11, RF-80, RF-81) | descartada (2026-12-27; el lienzo aprobado el 23/12 conserva las dos pantallas) | pedido del Dueño |
| 0070 | Clave por envío en las devoluciones (7.2, Unicidad) | aprobada y aplicada (2026-12-23, v3.20) | auditoría del backend (M3) |
| 0071 | Transferencias iguales: elegir antes de facturar (RN-23.3, 7.2) | aprobada y aplicada (2026-12-23, v3.20) | auditoría del backend (M18) |
| 0072 | Transferencia hecha bastante antes de cobrar (RN-03, RN-23.3) | aprobada y aplicada (2026-12-23, decisión delegada, v3.21) | auditoría del backend |
| 0073 | Pendientes del rediseño de Productos (RF-18, RF-19, RF-30, RF-36, RF-54, RF-93, RN-21, 7.2) | aprobada y aplicada (2026-12-23, decisión delegada, v3.21) | backend pendiente |
| 0074 | Permisos del cajero, copias desde la pantalla, límite de fiado por defecto y primer PIN (RF-25, RF-26, RF-71, RF-74, RN-21, RNF-04, 7.2) | aprobada y aplicada (2026-12-23, decisión delegada, v3.21) | BACKEND-PENDIENTE |
| 0075 | Probar impresora, cajón y balanza desde la pantalla, subir una lista CSV, hora pico, cobros por medio y margen sobre el costo (RF-39, RF-49, RF-64, RF-22, RN-21, 10.4) | aprobada y aplicada (2026-12-23, decisión delegada, v3.21) | pedido del Dueño |
| 0076 | Difundir ofertas, motivo de la venta cruzada y «Armar oferta con estos» (RF-57, RF-83, RF-84, RN-24, 7.2) | aprobada y aplicada (2026-12-23, decisión delegada, v3.21) | backend pendiente |
| 0077 | Pagos de la agenda que se repiten todos los meses (RF-43) | aprobada y aplicada (2026-12-23, decisión delegada, v3.23) | rediseño desde cero (N9) |
| 0078 | Deshacer un pago marcado pagado (RF-43, RN-21, 7.2) | aprobada y aplicada (2026-12-23, decisión delegada, v3.23) | rediseño desde cero (N17) |
| 0079 | Descartar un ticket en espera (RF-02, RN-21, 7.4) | aprobada y aplicada (2026-12-23, decisión delegada, v3.22) | rediseño desde cero (N1) |
| 0080 | Nota en el ticket, impresa al pie (11.1, 7.2) | aprobada y aplicada (2026-12-23, decisión delegada, v3.22) | rediseño desde cero (N3) |
| 0081 | Deshacer el último renglón quitado (RF-02, RN-21) | aprobada y aplicada (2026-12-23, decisión delegada, v3.22) | rediseño desde cero (N5) |
| 0082 | Mensaje al pie del ticket (11.1) | aprobada y aplicada (2026-12-23, decisión delegada, v3.22) | rediseño desde cero (N12) |
| 0083 | Nota de Crédito de una venta sin devolución | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-40 |
| 0084 | «Más usados»: verlos sin turno y poder ocultarlos | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-14 |
| 0085 | El recargo por cuotas lo fija el Dueño | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-15 |
| 0086 | Salir de un cobro mixto devolviendo lo cobrado | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-17 |
| 0087 | El Cierre Z cancela los tickets en espera y admite una nota | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-20 |
| 0088 | «Efectivo en el cajón ahora», solo para el Dueño | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-21 |
| 0089 | El resumen del día lo ve solo el Dueño | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-23 |
| 0090 | «No controlar» el stock de un producto | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-27 |
| 0091 | Aumentar precios: elegir el redondeo, aumentar el costo y bajar precios | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-29 |
| 0092 | «Hacer factura por este pago» en efectivo | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-42 |
| 0093 | Cambiar precios de un grupo sin mandar etiquetas | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-31 |
| 0094 | Pagar de más deja saldo a favor | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-44 |
| 0095 | días de la semana y ritmo de venta en las ofertas | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | rediseño desde cero |
| 0096 | guardar ofertas que se pisan | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | rediseño desde cero |
| 0097 | ideas de combos con período elegible, como combo y con título de la IA | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | rediseño desde cero |
| 0098 | IVA, percepciones y autor de la compra | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | rediseño desde cero |
| 0099 | total leído, bonificaciones y lectura repetida de la boleta | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | rediseño desde cero |
| 0100 | Nombre de quien pagó y motivo «monto distinto» en Cobros recibidos | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-54 |
| 0101 | Con el fiado apagado solo se bloquea fiar | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-46 |
| 0102 | IVA de las listas de corredores y listas cargadas | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | rediseño desde cero |
| 0103 | lo que queda al enviar un pedido y su texto | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | rediseño desde cero |
| 0104 | Detectar la transferencia en el cobro de cuenta | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-45 |
| 0105 | Más avisos de salud y arqueo declarado | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-22 |
| 0106 | rubro del proveedor y reposición en packs | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | rediseño desde cero |
| 0107 | Impuestos de las compras: sacar un IVA y un impuesto «a mano» (RF-92) | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | T-NUE-70 |
| 0108 | el Cajero registra mermas sin ver costos | aprobada por delegación (2026-12-23) y aplicada al maestro v3.24 | rediseño desde cero |
| 0109 | La factura del cobro de cuenta sale a nombre del cliente (RN-09) | aprobada por delegación (2026-12-23); y aplicada al maestro v3.25 v3.25 (`aplicar_propuestas_2.py`) | T-NUE-84 |
| 0110 | Deshacer el descarte de un ticket en espera (RF-02, 7.4, RN-21) | aprobada por delegación (2026-12-23); y aplicada al maestro v3.25 v3.25 (`aplicar_propuestas_2.py`) | T-NUE-87 |
| 0111 | Acciones nuevas en la auditoría (RN-21) | aprobada por delegación (2026-12-23); y aplicada al maestro v3.25 v3.25 (`aplicar_propuestas_2.py`) | T-NUE-91 |
| 0112 | El PIN no se repite entre usuarios activos (RF-26) | aprobada por delegación (2026-12-23); y aplicada al maestro v3.25 v3.25 (`aplicar_propuestas_2.py`) | T-NUE-95 |
| 0113 | Seguimiento de la etapa: factura a pedido del cobro de cuenta en efectivo, 7.2 y 7.4 con las migraciones 0079 a 0102, conciliación, códigos de auditoría y ajustes de RF-07, RF-12, RF-22, RF-26, RF-53, RF-87, RF-89, RF-93 y 10.5 (RN-01, RN-04, RN-21) | aprobada por delegación (2026-12-23); y aplicada al maestro v3.25 v3.25 (`aplicar_propuestas_2.py`) | T-NUE-14 a T-NUE-95 |
| 0114 | Qué vuelve a ser facturable tras una Nota de Crédito (RF-38, RN-04) | aprobada por delegación (2026-12-23); y aplicada al maestro v3.26 | T-NUE-97 |
| 0115 | El precio calculado se redondea al múltiplo más cercano (RF-40, CP-43, HU-06) | aprobada por el Dueño (2026-12-24); aplicada al maestro (v3.27) | T-NUE-100 |
| 0116 | «Facturar» un cobro recibido pide PIN y avisa de los pagos anotados a mano (RF-81, RN-21, RN-23) | aprobada por el Dueño (2026-12-24); aplicada al maestro (v3.27) | T-NUE-101 |
| 0117 | Lo facturado fuera del sistema cuenta para el tope del Monotributo (RF-11, RN-02) | aprobada por el Dueño (2026-12-24); aplicada al maestro (v3.27) | T-NUE-102 |
| 0118 | Transferencia que llega mientras el ticket está en espera (RF-08, RF-80, RN-03, RN-23) | aprobada por delegación del Dueño (2026-12-24); aplicada al maestro (v3.27) | T-NUE-103 |
| 0119 | La factura automática de los cobros recibidos sale al Cierre Z (RF-20, RF-81, RN-23) | aprobada por el Dueño (2026-12-24); aplicada al maestro (v3.27) | T-NUE-104 |
| 0120 | No facturar dos veces al anotar el pago después, y avisos de «Facturar» (RF-20, RF-81, RN-23) | aprobada por delegación del Dueño (2026-12-24); aplicada al maestro (v3.27) | T-NUE-104 |
| 0121 | Aclaraciones de las facturas de cobros recibidos: una sola definición de las dudas, 5 días, pausa, auditoría y escenario del Cierre Z (RN-23, 7.4, HU-08, CP-48) | aprobada por delegación del Dueño (2026-12-24); aplicada al maestro (v3.27) | T-NUE-104 |
| 0122 | Anular un cobro de cuenta mal cargado (RF-21, RF-89, RN-01, RN-12, RN-21, RN-22, RN-23) | aprobada (2026-12-25); aplicada al maestro (v3.28) | auditoría 2026-12-25, I13 |
| 0123 | Corregir la deuda inicial de un cliente (RF-21, RF-86, RN-01, RN-21) | aprobada (2026-12-25); aplicada al maestro (v3.28) | auditoría 2026-12-25, I14 |
| 0124 | Un cobro que puede ser el pago de un fiado ya facturado queda A revisar (RF-81, RN-23) | aprobada (2026-12-25); aplicada al maestro (v3.28) | auditoría 2026-12-25, I24 |
| 0125 | Volver a facturar un pago digital cuya factura se anuló (RF-38, RF-89, RN-04, RN-21) | aprobada (2026-12-25); aplicada al maestro (v3.28) | auditoría 2026-12-25, I32 |
| 0126 | Poner un PIN nuevo con la frase cuando el Dueño lo olvidó (RF-26, RNF-04, RN-21) | aprobada (2026-12-25); aplicada al maestro (v3.28) | auditoría 2026-12-25, I39 |
| 0127 | Cuotas con el Point: que se cobren las que se eligieron en la caja (RF-53, RN-08, RN-14, RN-21, RN-26) | aprobada (2026-12-25); aplicada al maestro (v3.28) | auditoría 2026-12-25, I58 |
| 0128 | Atender a otro mientras llega la transferencia (RF-08, RF-80) | aprobada (2026-12-25); aplicada al maestro (v3.28) | auditoría 2026-12-25, D1 |
| 0129 | Botón «Se acabó» para armar el pedido durante el día (RF-18, RF-30) | aprobada (2026-12-25); aplicada al maestro (v3.28) | auditoría 2026-12-25, D21 |
| 0130 | Ofertas por kilo para fruta, verdura y fiambre (RF-14, RF-30, RF-63, RN-06, RN-18, RN-25) | aprobada (2026-12-25); aplicada al maestro (v3.28) | auditoría 2026-12-25, D26 |
| 0131 | Cobrar una deuda con QR o con el Point sin anotarlo a mano (RF-08, RF-20, RF-21, RF-53, RN-03, RN-12, RN-14, RN-21) | aprobada (2026-12-25); aplicada al maestro (v3.28) | auditoría 2026-12-25, D29 |
| 0132 | Controlar las comisiones y los lotes de tarjeta (RF-22, RF-75, RN-21, RN-22, RN-26) | aprobada (2026-12-25); aplicada al maestro (v3.28) | auditoría 2026-12-25, D33 |
| 0133 | Ver los movimientos de stock de un producto (RF-19, RN-21) | aprobada (2026-12-25); aplicada al maestro (v3.28) | auditoría 2026-12-25, D37 |
| 0134 | Avisar «Sacá el cartel» cuando termina una oferta, y tira de estante para almacén (RF-16) | aprobada (2026-12-25); aplicada al maestro (v3.28) | auditoría 2026-12-25, D38 |
| 0135 | Aviso de mucho efectivo en el cajón (RF-20) | aprobada (2026-12-25); aplicada al maestro (v3.28) | auditoría 2026-12-25, D40 |
| 0136 | Cambiar el pedido al que quedó unida una compra (RF-90, RN-21) | aprobada (2026-12-25); aplicada al maestro (v3.28) | auditoría 2026-12-25, D41 |
| 0137 | Clave por envío en los movimientos de caja (7.2) | aprobada (2026-12-25); aplicada al maestro (v3.28) | T-NUE-111 |
| 0138 | Mandar y retomar tickets en espera con Q y Enter, con seña (RF-02, sección 5, RN-15, 7.2, HU-03) | aprobada (2026-12-25); aplicada al maestro (v3.28) | pedido del Dueño (AUD-Q-ENTER) |
| 0139 | Un pago QR que llega tarde y ya se le anotó a otro cliente (RN-03, RN-21, HU-07, CP-91) | aprobada por el Dueño (2026-12-26); aplicada al maestro (v3.29) | T-NUE-141 |
| 0140 | Lote y cupón opcionales en la tarjeta a mano (RF-53, RF-75, RN-12, RN-22, CU-05, CP-99, 10.5) | aprobada por el Dueño (2026-12-26); aplicada al maestro (v3.30) | T-NUE-142 |
| 0141 | Enter cobra justo en efectivo (sección 5, RF-06, CP-31) | aprobada por el Dueño (2026-12-26); aplicada al maestro (v3.30) | T-NUE-143 |
| 0142 | Cobro de una sola pasada y PIN del Dueño una vez | aprobada por el Dueño (2026-12-26); aplicada al maestro (v3.31) | T-NUE-145 |
| 0143 | El vencimiento del producto es una fecha: compra, Hoy y caja (RF-36) | aprobada por el Dueño (2026-12-26); aplicada al maestro (v3.31) | T-NUE-146 |
| 0144 | Ofertas para todo un grupo de precio, mezclando sus productos (RF-14, RF-93, RN-18) | aprobada por el Dueño (2026-12-26); aplicada al maestro (v3.32) | T-NUE-147 |
| 0145 | La caja avisa cuando falta una para una oferta por cantidad (RF-84) | aprobada por el Dueño (2026-12-26); aplicada al maestro (v3.33) | T-NUE-148 |
| 0146 | La oferta por cantidad se ve al buscar, repetir una terminada, armar la de un grupo y aviso de las que terminan (RF-14, RF-63, RF-93) | aprobada por el Dueño (2026-12-26); aplicada al maestro (v3.34) | T-NUE-149 |
| 0147 | «Se acabó» sale de la caja y se anota en Reposición (RF-18, RF-30, HU-14) | pedida por el Dueño (2026-12-26); aplicada al maestro (v3.35) | T-NUE-150 |
| 0148 | Fotos de internet: Carrefour, Jumbo y «Buscar fotos que faltan» (RF-12, RF-56) | aprobada por el Dueño (2026-12-26); aplicada al maestro (v3.36) | T-NUE-151 |
| 0149 | Stock en un renglón, un solo «Guardar» por sección y sin carteles de más (RF-02, RF-18, RF-19, RF-36) | pedida por el Dueño (2026-12-26); aplicada al maestro (v3.37) | T-NUE-152 |
| 0150 | En un producto ya guardado, el costo propone el precio en vez de cambiarlo (RF-40) | aprobada por el Dueño (2026-12-26), opción A; aplicada al maestro (v3.38) | auditoría 2026-12-26, U-125 y U-126 |
| 0151 | Facturas: no decir «Todas las facturas salieron» si hay ventas esperando su factura (lámina I-Facturas) | decidida por el Dueño delegado (2026-12-27); programada (Tanda 8.6) | auditoría 2026-12-26, F-007 |
| 0152 | Android: entrar desde el celular (varios dispositivos sin desconectar la caja), imprimir etiquetas y carteles, secciones de la app (RF-15, RF-16, RF-23, RF-24, RF-79) | aprobada por el Dueño (2026-12-27); aplicada (v3.39) | diseño Android, 2026-12-27 |
| 0153 | Android: la compra en el mayorista hecha por un empleado (RF-78 pasa a «compra encargada»; permiso, motivo, tope y rendición) | aprobada por el Dueño (2026-12-27); aplicada (v3.39) | diseño Android, 2026-12-27 |
| 0154 | Android: vender sin sistema y pasar las ventas a la caja (ventas de contingencia; una sola factura por pago digital) | aprobada por el Dueño (2026-12-27); aplicada (v3.39) | pedido del Dueño, 2026-12-27 |
| 0155 | Android: costo visto, anotar sin conexión, control de góndola, conteo de stock y recepción por renglón | aprobada por el Dueño (2026-12-27); aplicada (v3.39) | diseño Android, 2026-12-27 |
| 0156 | Cobro: pedir la factura de un fiado desde el cobro, sin salir (N-05) | decidida por el Dueño delegado (2026-12-27); programada (Tanda 8.6) | auditoría 2026-12-26, N-05 |
| 0157 | Cobro: corregir el documento del cliente mientras no se cobró nada (N-30) | decidida por el Dueño delegado (2026-12-27); programada (Tanda 8.6) | auditoría 2026-12-26, N-30 |
| 0158 | RN-21: elegir a qué cobro corresponde un pago es solo del Dueño (B-024, F-018) | decidida por el Dueño delegado (2026-12-27); aplicada al maestro (v3.40) | auditoría 2026-12-26, B-024 y F-018 |
| 0159 | Cambios de uso que tocan láminas aprobadas (tanda A) | decidida por el Dueño delegado (2026-12-27); programada (Tanda 8.6); **punto 3 deshecho por el Dueño (2026-12-28)**: Mermas vuelve a «Dar de baja» | auditoría de uso 2026-12-26, Tanda 8.1 |
| 0160 | Cambios de uso que tocan láminas aprobadas (tandas B y C) | decidida por el Dueño delegado (2026-12-27); programada (Tanda 8.6) | auditoría de uso 2026-12-26, Tandas 8.2 y 8.3 |
| 0161 | Cambios de uso que tocan láminas aprobadas (tandas D y E) | decidida por el Dueño delegado (2026-12-27); programada (Tanda 8.6) | auditoría de uso 2026-12-26, Tandas 8.4 y 8.5 |
| 0162 | RN-10: la cola de ARCA es por CUIT, punto de venta y tipo de comprobante (texto, sin cambio de código) | aprobada y aplicada (2026-12-27, v3.41; auditoría B-067) | T-NUE-153 |
| 0163 | Redondeo de precios por defecto: $50 en la instalación, no «sin redondeo» (10.5) | aprobada y aplicada (2026-12-27, v3.41; auditoría B-068) | T-NUE-153 |
| 0164 | RN-21: «No es venta» sobre un candidato de un pago que espera elección pide el PIN del Dueño (N-37) | aprobada y aplicada (2026-12-27, v3.42) | auditoría 2026-12-26, N-37; T-NUE-153 |
| 0165 | RN-15: el aviso sin turno abierto dice «Primero abrí el turno.» | aprobada y aplicada (2026-12-28, v3.43) | FIX-20261228-visual-completa |
| 0166 | Sección 5: la tabla de teclas dice «renglón» y «ventana» | aprobada y aplicada (2026-12-28, v3.44) | FIX-20261228-visual-completa |
| 0167 | RF-12: el alta por código completa los campos sin aviso | aprobada por delegación y aplicada (2026-12-28, v3.45) | FIX-20261228-visual-completa |
| 0168 | El Cajero ve solo sus cierres y no entra a Configuración; el visor muestra el vuelto | aprobada y aplicada (2026-12-28, v3.46) | FIX-20261228-visual-completa |
| 0169 | RN-22: el lote de tarjeta resta también la devolución de una parte | aprobada por delegación y aplicada (2026-12-31, v3.63) | FIX-20261230-decisiones |
| 0170 | Vender sin sistema: lo que faltaba para un corte de luz real (RF-24, RF-95, RN-28, sección 13) | aprobada y aplicada (2026-12-29, v3.47) | revisión previa a T-AND1-01 |
| 0171 | Cómo entra el celular: entrada aparte con menos permisos, PIN de 15 minutos y restaurar desvincula (RNF-04, RF-23, RN-21, 7.2, 13) | aprobada y aplicada (2026-12-29, v3.47) | T-AND1-01 |
| 0172 | Usuario «Encargado» y vista simple del celular (RF-23, RF-26, RF-99, RN-21, RN-30, 7.2) | aprobada y aplicada (2026-12-29, v3.48) | pedido del Dueño antes de T-AND1-02 |
| 0173 | Precio del cajero y cancelar desde la PC la venta de un celular (RF-23, RN-21, 7.2) | aprobada y aplicada (2026-12-29, v3.49) | T-AND1-02 |
| 0174 | «Cancelar igual» desde la PC, espera de transferencia con dispositivo y `PAGO_CELULAR` (RN-21, 7.2) | aprobada y aplicada (2026-12-29, v3.50) | T-AND1-02 |
| 0175 | Una transferencia no paga dos ventas sin que alguien lo decida (RN-03, RN-21, RN-23) | aprobada por delegación y aplicada (2026-12-30, v3.51) | T-NUE-154 |
| 0176 | Una transferencia no paga una venta y una deuda (RN-03, RN-21, RN-23) | aprobada por delegación y aplicada (2026-12-30, v3.52) | T-NUE-155 |
| 0177 | Autor y clave de los borradores del celular (7.2) | aprobada por delegación y aplicada (2026-12-30, v3.53) | T-AND1-04 |
| 0178 | Tablas de las ventas sin sistema (7.2) | aprobada por delegación y aplicada (2026-12-30, v3.54) | T-AND2-04 |
| 0179 | Dos tablas más de las ventas sin sistema (7.2) | aprobada por delegación y aplicada (2026-12-30, v3.55) | T-AND2-04 |
| 0180 | La ganancia habitual en la copia del celular y la marca de un costo visto (RF-24, 7.2) | aprobada por delegación y aplicada (2026-12-30, v3.56) | T-AND2-02 |
| 0181 | La tabla de lo anotado sin conexión (7.2) | aprobada por delegación y aplicada (2026-12-30, v3.57) | T-AND2-05 |
| 0182 | Las tablas de la compra encargada (7.2) y el peso real (RF-78) | aprobada por delegación y aplicada (2026-12-30, v3.58) | T-AND2-03 |
| 0183 | La foto rápida entre lo anotado en el celular (7.2) | aprobada por delegación y aplicada (2026-12-30, v3.59) | T-AND3-01 |
| 0184 | Dónde se guarda el control de góndola (RN-29, 7.2) | aprobada por delegación y aplicada (2026-12-30, v3.60) | T-AND3-04 |
| 0185 | Dónde se guarda el conteo de stock (RF-97, 7.2) | aprobada por delegación y aplicada (2026-12-31, v3.61) | T-AND3-05 |
| 0186 | Dónde se guarda lo que se recibe y quién abre la compra (RF-98, 7.2) | aprobada por delegación y aplicada (2026-12-31, v3.62) | T-AND3-06 |
| 0187 | El vencimiento al dar de alta un producto desde el celular (RF-36) | aprobada por el Dueño y aplicada (2026-12-31, v3.63) | FIX-20261230-decisiones |
| 0188 | `Enter` con el ticket vacío (CP-98) y `por_importe` (7.2) | aprobada por delegación y aplicada (2026-12-31, v3.63) | FIX-20261230-decisiones |
| 0189 | Papel único: la Factura C con los renglones cuando un solo medio digital paga toda la venta (RF-04, RF-55, 11.1) | aprobada y aplicada (2026-12-31, v3.64) | FIX-20261231-prueba-real |
| 0190 | El asistente ve más datos de solo lectura y el Dueño elige el modelo de IA (RF-82, RN-24) | aprobada y aplicada (2026-12-31, v3.64) | T-NUE-156 |
| 0191 | Flechas ← → en el cobro y las filas de botones; `P` reimprime el último ticket en Escaneo (RF-47, sección 5; revierte en parte la 0059) | aprobada y aplicada (2026-12-31, v3.64) | FIX-20261231-prueba-real |
| 0192 | Sorteo con cupones, escalera, oferta por categoría y descuento por monto, con piso de margen; la oferta bajo el costo se apaga sola (RF-14, RF-84, RF-95, RF-100, RN-18, RN-25, RN-30, RN-31, RN-32) | aprobada y aplicada (2026-12-31, v3.65); se programa después de la puesta en marcha | T-NUE-157 a T-NUE-161 |
| 0193 | Oferta apagada bajo el costo: tabla `OFERTA_APAGADA` y aclaraciones (RN-25, 7.2) | en parte: aprobada (2027-01-01, por delegación del Dueño) y aplicada en v3.67; queda si se apaga la que se guardó con PIN | T-NUE-157 |
| 0194 | Oferta por escalera: un escalón bajo el costo apaga toda la escalera, piso en un grupo y copia del celular (RN-25, RN-31, RF-95, 7.2) | aprobada (2027-01-01, por delegación del Dueño) y aplicada en v3.67 | T-NUE-158 |
| 0195 | Oferta por categoría: comisión más alta, quién participa, redondeo por unidad y columnas (RN-18, RN-31, 7.2) | en parte: aprobada (2027-01-01, por delegación del Dueño) y aplicada en v3.67; queda la lámina del cartel A4 de a 2 | T-NUE-159 |
| 0196 | Oferta por monto: texto del renglón con el importe mínimo, aviso con el ahorro neto desde el 90 %, qué renglones reciben, descuento a mano en pausa, devolución que no se descuenta dos veces y tope de PIN con lo mayor (RN-18, RN-21, RN-31, RF-84, 7.2, 10.5) | en parte: aprobada (2027-01-01, por delegación del Dueño) y aplicada en v3.67; quedan las láminas y el aviso «Le faltan…» en el celular | T-NUE-160 |
| 0197 | Sorteo con cupones: columna `estado` del sorteo y sus transiciones, tablas `sorteo_cupon` y `sorteo_impresion` fuera de 7.2, columnas de la 7.2 que no coinciden, auditoría de RN-21, PIN de la reimpresión, edición con números entregados, confirmación al retirar, suspensión, topes y textos (RF-100, RN-21, RN-32, 7.2, 7.4, 10.5) | en parte: aprobada (2027-01-01, por delegación del Dueño) y aplicada en v3.67; quedan las láminas, el texto para un canal y el sorteo suspendido que ya terminó | T-NUE-161 |
| 0198 | Clave de solicitud en la baja de mercadería y el alta de producto desde la PC: `MERMA_CONSUMO.clave_solicitud` y uso ampliado de `SOLICITUD_CELULAR` (7.2) | aprobada y aplicada (2027-01-01, v3.66) | FIX-20270101 |
| 0199 | Clave de solicitud en el alta de oferta desde la PC: uso ampliado de `OFERTA.clave_solicitud` (7.2) | aprobada (2027-01-01, por delegación del Dueño) y aplicada en v3.67 | FIX-20270101-clave-oferta |

**Dibujos aprobados (Dueño, 2026-12-25):** las 24 láminas de 0127 a 0131, 0135 y 0138 en `../pos-rediseno/desde-cero/propuestas-2026-12-25/`, con estas decisiones: seña de hasta 30 letras y `Tab` para escribirla; en la lista de espera el más viejo va arriba con el número 1; el botón azul de esa ventana dice lo que hace `Enter`; toda oferta de precio lleva la palabra «Oferta» en la caja; el cartel por kilo muestra grande el kilo en verdulería y los 100 g en fiambrería; el aviso de cuotas distintas suma «Ver la venta»; el aviso de un pago que llegó tarde queda fijo hasta resolverlo. Lo que no tiene lámina (partes de Configuración, Reposición, Hoy y la lista de ofertas) copia pantallas ya aprobadas. Pedido del Dueño: que todo sea consistente y respete lo anterior.

**Aplicadas en v3.28 (2026-12-25):** 0122 a 0138, con los CP-80 a CP-98. La 0132 entera, lotes incluidos (el Dueño va a cobrar con varias terminales). Ver los hallazgos de combinación en el mensaje del commit del maestro y en el cierre de la tarea: solapamientos de la 0129 y 0131 con «solo agregado», y el riesgo de número de lote repetido entre terminales de una misma cuenta (CONCILIACION_LOTE y UNIQUE(cuenta, lote, cupón)).
