# Requisito → pantalla (rediseño desde cero)

2026-12-22 · Base: maestro v3.19 (sección 2) y las 160 pantallas de `project/canvas.json`.

Cómo se armó: se leyó el texto de cada pantalla del lienzo (los `.dc.html`) y se comparó con lo que pide cada RF. Es una revisión por textos, no visual: lo que depende de tamaño o posición (por ejemplo «destacado en grande») no está verificado.

Los nombres son los archivos del lienzo sin `.dc.html`. Cuando una pantalla existe en varias resoluciones se nombra una sola (`C-Venta-1920` vale también por `-1366` y `-1024`). Las `A-*` (dirección) y `S*` (sistema de diseño) no se citan.

**Resumen:** 92 RF (RF-01 a RF-93; el RF-88 no existe).

| Estado | Cantidad |
|---|---|
| Cubierto | 57 |
| A medias (hay pantalla, falta algo que el RF pide) | 27 |
| Sin dibujar | 1 |
| Sin pantalla (no es de interfaz) | 2 |
| Fuera de alcance: Android | 5 |

## 1. Tabla completa

| RF | Qué pide (corto) | Pantallas del lienzo | Nota |
|---|---|---|---|
| RF-01 | Vender por lector, búsqueda y botones rápidos | C-Venta-1920, C-Busqueda-1024, C-Errores-1366 | Cubierto. |
| RF-02 | Tickets en espera que sobreviven a un corte | C-En-espera-1024, C-Venta-1920 | Cubierto. «Descartar» es NUEVO (N1). |
| RF-03 | Leer etiquetas EAN-13 de balanza | C-Venta-1920, H-Local-y-equipos-1920, P-Balanza-e-importar-1920 | Cubierto: el renglón pesable en el ticket y el formato en Configuración («Empiezan con 20 · llevan el peso»). |
| RF-04 | Imprimir ticket y factura en la Epson | H-Local-y-equipos-1920, C-Ventas-1366, C-Despues-de-cobrar-1366 | Cubierto lo de pantalla (vista previa del ticket, imprimir, reimprimir). La factura y la nota de crédito impresas son papel: no están dibujadas. |
| RF-05 | Operar sin internet | K-Sin-internet-1920, C-Errores-1366 | Cubierto. |
| RF-06 | Medios de pago y pagos mixtos | K-Efectivo-1920, K-Transferencia-1920, K-QR-1920, K-Tarjeta-Point-1920, K-Tarjeta-a-mano-1920, K-Fiado-1920, K-Mixto-1920, K-Mixto-falta-1920, K-Efectivo-falta-1920 | Cubierto. |
| RF-07 | Varias cuentas de cobro, cada una con su CUIT | H-Cuentas-de-cobro-1920, H-Cuenta-para-revisar-1920, H-Conectar-Mercado-Pago-1920 | Cubierto. |
| RF-08 | QR estático con orden por intento; transferencias por consulta | K-QR-1920, K-Espera-QR-1920, K-Espera-transferencia-1920, K-Espera-fallas-1920 | Cubierto. |
| RF-09 | Administrar CUITs: certificado, punto de venta, categoría, tope con vigencia | H-Facturacion-y-tope-1920, H-Certificado-estados-1920 | A medias: no se ve la vigencia del tope. |
| RF-10 | Factura C por cada pago digital; `C` para efectivo o fiado | K-Transferencia-1920, K-QR-1920, K-Mixto-1920, K-Efectivo-1920, K-Negocio-1920, C-Menus-1366, C-Ventas-1366 | Cubierto. |
| RF-11 | Facturado de 12 meses, alertas al 80 % y 95 %, sugerir CUIT | H-Facturacion-y-tope-1920, K-Registrando-1920, K-Negocio-1920, Z-Salud-1920, I-Hoy-1920 | A medias: falta la aclaración «facturado, no ingresos brutos» y hay un solo umbral de aviso. |
| RF-12 | Datos del código al dar de alta, con fuente y foto sugerida | P-Producto-nuevo-1920, C-Producto-nuevo-1024, P-Foto-1920, H-Fiado-precios-y-stock-1920 | Cubierto. |
| RF-13 | Aumento masivo con etiquetas a la cola | P-Aumento-1920, P-Aumento-confirmar-1920, P-Etiquetas-1920 | Cubierto. |
| RF-14 | Ofertas: precio, cantidad, combo, venta cruzada, margen mínimo | P-Ofertas-1920, P-Oferta-1920, P-Oferta-bajo-margen-1920, P-Oferta-con-ventas-1920 | Cubierto. Escalera, por categoría y por monto están en `propuestas-2026-12-31-sorteo-ofertas/`: P-Ofertas-tipos-nuevos-1920, P-Oferta-escalera-1920, P-Oferta-escalera-bajo-margen-1920, P-Oferta-categoria-1920 y P-Oferta-monto-1920. Aprobadas por el Dueño el 2026-12-31 (propuesta 0192) y sin programar: se programan después de la puesta en marcha. |
| RF-15 | Etiquetas de góndola y modelos propios | P-Etiquetas-1920, P-Etiquetas-falla-1920, P-Modelos-1920, P-Modelo-subir-1920 | Cubierto en la PC. La parte del celular es Android. |
| RF-16 | Carteles de oferta en 80 mm y A4, modelos propios, lista de ofertas | P-Carteles-1920, P-Modelos-1920, P-Modelo-subir-1920, P-Ofertas-1920 | A medias: faltan A4 de a 2 y de a 4 y el precio por kilo o litro en el cartel. El cartel de oferta por categoría («en productos participantes») está en `propuestas-2026-12-31-sorteo-ofertas/`: P-Cartel-categoria-80mm. Aprobado por el Dueño el 2026-12-31 (propuesta 0192) y sin programar. |
| RF-17 | Listas de corredores con IA y comparación | Q-Listas-de-precios-1920, Q-Lista-revisar-1920 | Cubierto. |
| RF-18 | Reposición por ventas + sugerencias IA | Q-Reposicion-1920, H-Asistente-1920 | A medias: la pantalla no muestra sugerencias de IA; solo llegan por el Asistente. |
| RF-19 | Stock opcional (global, categoría, producto) | H-Fiado-precios-y-stock-1920, P-Categorias-1920, P-Stock-y-baja-1920 | A medias: no se ve cómo prenderlo o apagarlo por producto. |
| RF-20 | Apertura, movimientos, arqueo ciego y cierres | Z-Abrir-turno-1920, Z-Cierre-X-1920, Z-Contar-1920, Z-Cierre-Z-1920, Z-Cierre-bloqueado-1920, Z-Turno-cerrado-1920, Z-Cierres-anteriores-1920, C-Sin-turno-1366 | A medias: el Cierre Z dice que los tickets en espera «se cancelan»; el RF dice que pasan al turno siguiente. |
| RF-21 | Cuenta corriente: saldo, pagos parciales, `W`, `Alt+W` | L-Clientes-1920, L-Cobrar-efectivo-1920, L-Cobrar-transferencia-1920, L-Cobro-registrado-1920, L-Sin-turno-1920, C-Cliente-1024, K-Fiado-1920 | Cubierto. |
| RF-22 | Ranking, rentabilidad neta y mapa de productos | I-Ganancia-1920, I-Mapa-de-productos-1920 | A medias: «A revisar» está explicado distinto que la regla del maestro. |
| RF-23 | PWA en red local | — | Fuera de alcance: Android. |
| RF-24 | Modo Mayorista offline | — | Fuera de alcance: Android. |
| RF-25 | Backup al cierre, local y Drive; aviso mensual de restauración de prueba | H-Copias-de-seguridad-1920, H-Conectar-Drive-1920, Z-Turno-cerrado-1920 | A medias: falta el aviso mensual de la restauración de prueba. |
| RF-26 | Usuarios, roles, PIN y bloqueo | H-Usuarios-y-PIN-1920, H-Usuario-nuevo-y-PIN-1920, H-Primer-PIN-1920 | Cubierto. El rol Encargado (AND-1) está en `propuestas-2026-12-30-encargado/`, aprobada por delegación del Dueño el 2026-12-30: H-Usuarios-encargado-1920 y H-Usuario-nuevo-encargado-1920. |
| RF-27 | Atajos y tres modos de teclado | C-Teclas-1024, H-Caja-y-teclas-1920, C-Venta-1920, C-Busqueda-1024 | Cubierto (indicador de modo en la caja y editor de teclas). |
| RF-28 | Genéricos por código y como botones | C-Venta-1920, C-Importe-libre-1024 | Cubierto. |
| RF-29 | Venta por importe en genéricos y pesables | C-Importe-libre-1024, C-Pesable-1024 | Cubierto. |
| RF-30 | Consultor de precios | C-Consultor-1024 | Cubierto. Oferta y grupo van como NUEVO (N4). |
| RF-31 | Sonidos de error y de pago aprobado | — | Sin pantalla: es audio. |
| RF-32 | Cambio de operador con PIN | C-Usuario-1024 | Cubierto. |
| RF-33 | Devoluciones y anulaciones con motivo y PIN | C-Devolucion-1024, C-Ventas-1366, C-Cancelar-1024 | A medias: no está dibujada la devolución de un fiado (ajuste a favor) ni la confirmación de «Anular la venta». |
| RF-34 | Varios códigos por producto y precio de pack | P-Productos-1920, P-Producto-nuevo-1920 | Cubierto. |
| RF-35 | Señas y envases | C-Sena-o-envase-1024, C-Menus-1366 | Cubierto. |
| RF-36 | Nota de vencimiento | P-Productos-1920, P-Vista-del-cajero-1920 | Cubierto. |
| RF-37 | Historial de precio y de costo | P-Productos-1920 | A medias: el historial muestra solo el precio. |
| RF-38 | Nota de Crédito C total o parcial, eligiendo el comprobante | C-Ventas-1366, C-Devolucion-1024, I-Nota-de-credito-y-pausa-1920 | A medias: para una venta hay solo el botón; la ventana (total o parcial, cuál comprobante) no está. |
| RF-39 | Pulso al cajón y aviso si no abre | K-Efectivo-1920, Z-Retiro-1920, Z-Ingreso-1920, Z-Pago-a-proveedor-1920, C-Menus-1366 | A medias: no está dibujado el aviso «No se pudo abrir el cajón. Revisá la impresora.». |
| RF-40 | Redondeo hacia arriba del precio calculado | P-Producto-nuevo-1920, P-Productos-1920, P-Aumento-1920, H-Fiado-precios-y-stock-1920 | Cubierto. |
| RF-41 | Boletas con IA: costos, margen bajo, precio sugerido | Q-Boleta-subir-1920, Q-Boleta-leyendo-1920, Q-Boleta-revisar-1920, Q-Detalle-1920 | Cubierto. |
| RF-42 | Calculadora pack o bulto en Mayorista | — | Fuera de alcance: Android. |
| RF-43 | Agenda de proveedores y pagos pendientes | Q-Pagos-1920, Q-Pago-marcar-y-anotar-1920, Q-Proveedores-1920 | Cubierto. «Se repite» es NUEVO (N9). |
| RF-44 | Ticket o saldo por WhatsApp | C-Ventas-1366, L-Enviar-saldo-1920, L-Cobro-registrado-1920 | A medias: el saldo está; «Mandar por WhatsApp» figura solo en la factura, no para el ticket de una venta sin factura. |
| RF-45 | Alerta de precio desactualizado | I-Precios-sin-cambiar-1920, H-Fiado-precios-y-stock-1920 | Cubierto. |
| RF-46 | Auditoría y tablero de consulta | I-Auditoria-1920 | Cubierto. |
| RF-47 | Impresión Siempre / Nunca / Preguntar; reimprimir último | H-Local-y-equipos-1920, K-Efectivo-1920, C-Despues-de-cobrar-1366, C-Menus-1366 | Cubierto («Imprimir el ticket» en el cobro). |
| RF-48 | Exportación mensual de comprobantes por CUIT | I-Conciliacion-1920 | Cubierto por «Planilla» y «Descargar el paquete para el contador». |
| RF-49 | Importador StarPOS | P-Balanza-e-importar-1920, H-Primeros-pasos-productos-1920 | A medias: solo está el paso «Revisar». Pantalla NUEVA (N8). |
| RF-50 | Retiro con ticket interno | Z-Retiro-1920 | Cubierto. |
| RF-51 | Mermas y consumo interno | I-Mermas-1920 | Cubierto. |
| RF-52 | Visor del cliente | C-Visor-1024 | Cubierto. |
| RF-53 | Terminal de tarjeta: Manual y Point | K-Tarjeta-Point-1920, K-Tarjeta-a-mano-1920, K-Espera-Point-1920, H-Cuentas-de-cobro-1920 | Cubierto. |
| RF-54 | Rubros por CUIT y aviso al cobrar | H-Facturacion-y-tope-1920, K-Rubro-1920, P-Categorias-1920 | Cubierto. |
| RF-55 | Registrar la entrega de la factura; entrega digital | C-Ventas-1366 | A medias: están Imprimir, WhatsApp y «No la quiere»; falta el QR de la factura en el visor. |
| RF-56 | Fotos: subir, webcam, quitar fondo | P-Foto-1920, P-Producto-nuevo-1920 | Cubierto en la PC. La foto rápida es Android. |
| RF-57 | Publicar una oferta en WhatsApp | P-WhatsApp-1920 | Cubierto en la PC. |
| RF-58 | Resumen diario al Dueño | Z-Resumen-del-dia-1920, Z-Cierres-anteriores-1920, Z-Turno-cerrado-1920 | Cubierto. |
| RF-59 | Tabla de genéricos con rubro y margen | P-Genericos-1920 | Cubierto (el rubro sale de la categoría). |
| RF-60 | Juntar escaneos del mismo producto | C-Venta-1920, H-Caja-y-teclas-1920 | Cubierto. |
| RF-61 | Migración desde la base PostgreSQL de StarPOS | — | Sin dibujar. Ver sección 2. |
| RF-62 | Categorización con IA en la migración | P-Balanza-e-importar-1920 | A medias: sugiere solo la categoría; faltan rubro y marca. |
| RF-63 | Panel con Más usados y pestañas por categoría | C-Venta-1920, C-Pesable-1024, H-Caja-y-teclas-1920 | A medias: Configuración dice 12 productos y 30 días (el RF, 16 y 7); el botón de fiambre no muestra el precio cada 100 g. |
| RF-64 | Informe de ventas con exportación | I-Ventas-1920, I-Ventas-sin-datos-1920 | Cubierto. |
| RF-65 | Carga manual de compras | Q-Cargar-compra-1920, Q-Factura-repetida-1920, Q-Detalle-1920, Q-Compras-1920 | Cubierto. |
| RF-66 | Alta, baja y edición de proveedores | Q-Proveedores-1920, Z-Pago-a-proveedor-1920 | Cubierto. |
| RF-67 | Billetes rápidos y «Justo» | K-Efectivo-1920 | Cubierto. |
| RF-68 | Contador de unidades y último ítem destacado | C-Venta-1920 | Cubierto: «11 artículos · 0,925 kg» y el último renglón resaltado. No verifiqué que se vea «en grande». |
| RF-69 | Ingreso de valores con concepto | Z-Ingreso-1920 | Cubierto. |
| RF-70 | Proyección del tope y recordatorio de recategorización | H-Facturacion-y-tope-1920 | A medias: falta el recordatorio de enero y julio, y la proyección no dice que es una estimación. |
| RF-71 | Límite de fiado, aviso al asignar, lista de deudores | L-Alta-edicion-y-baja-1920, C-Cliente-1024, K-Fiado-1920, L-Deudores-1920 | Cubierto. |
| RF-72 | Alerta de costo que sube, con precio sugerido | Q-Cargar-compra-1920, Q-Detalle-1920 | Cubierto. |
| RF-73 | Plantilla formato Estado de WhatsApp | P-WhatsApp-1920 | Cubierto. |
| RF-74 | Actualizar el sistema con un comando y volver atrás | — | Sin pantalla: se hace por terminal. Ver la duda en la sección 2. |
| RF-75 | Avisos de salud en pantalla y en el Cierre Z | Z-Salud-1920, I-Hoy-1920, Z-Cierre-Z-1920 | A medias: el Cierre Z muestra solo espera, lote y facturas. |
| RF-76 | Cajón sin venta, anulaciones y descuentos por usuario | I-Movimientos-de-caja-1920 | Cubierto. |
| RF-77 | Transferencia y QR en modo Manual | K-Transferencia-1920, K-QR-1920, K-Espera-fallas-1920, K-Sin-internet-1920 | Cubierto. |
| RF-78 | Lista de compras con tildes en la PWA | — | Fuera de alcance: Android. |
| RF-79 | Tablero del Dueño en el celular | — | Fuera de alcance: Android. |
| RF-80 | Cobros recibidos: pantalla y panel en la caja | I-Cobros-recibidos-1920, I-Sin-conexion-MP-1920, C-Cobros-recibidos-1024, H-Cuentas-de-cobro-1920 | A medias: falta el número de operación y la opción por cuenta de sonar o solo resaltar. |
| RF-81 | Facturación automática de cobros recibidos | I-Cobros-recibidos-1920, I-Facturar-o-no-es-venta-1920, I-Nota-de-credito-y-pausa-1920, H-Cuentas-de-cobro-1920 | Cubierto. |
| RF-82 | Asistente IA de consultas | H-Asistente-1920, H-Asistente-estados-1920, H-Asistente-e-IA-1920 | Cubierto en la PC. |
| RF-83 | Asistente con borradores | H-Asistente-1920, H-Boleta-y-respondiendo-1920 | Cubierto en la PC (pedido, etiquetas y compra a revisar). |
| RF-84 | Aviso de venta cruzada en la caja | C-Venta-1920, C-Menus-1366 | Cubierto. El aviso «Le faltan $2.400 para el 5 % de descuento» y el descuento por monto aplicado están en `propuestas-2026-12-31-sorteo-ofertas/`: C-Venta-falta-para-descuento-1920 y C-Venta-descuento-por-monto-1920. Aprobadas por el Dueño el 2026-12-31 (propuesta 0192) y sin programar: se programan después de la puesta en marcha. |
| RF-85 | Combos sugeridos y simulador | P-Ideas-1920, P-Oferta-1920, P-Oferta-bajo-margen-1920 | A medias: período de 30 días (el RF, 90); falta costo real o estimado y avisos mostrados y aceptados. |
| RF-86 | Antigüedad del fiado y saldo vencido | L-Deudores-1920, L-Clientes-1920, C-Cliente-1024, L-Enviar-saldo-1920, L-Alta-edicion-y-baja-1920 | A medias: el mensaje de WhatsApp no menciona el monto vencido. |
| RF-87 | Búsqueda tolerante y sinónimos | C-Busqueda-1024, P-Sinonimos-1920, H-Caja-y-teclas-1920 | A medias: el sinónimo no deja elegir uno o dos sentidos. |
| RF-89 | Conciliación del mes para el contador | I-Conciliacion-1920 | A medias: ver sección 2. |
| RF-90 | Pedido al proveedor por WhatsApp | Q-Pedido-borrador-1920, Q-Pedido-enviado-1920, Q-Reposicion-1920, Q-Proveedores-1920, Q-Detalle-1920, Q-Cargar-compra-1920 | A medias: falta la casilla «Incluir último costo». |
| RF-91 | Notas para el turno siguiente | C-Notas-1024, Z-Abrir-turno-1920, C-Sin-turno-1366 | Cubierto. |
| RF-92 | Costo con impuestos | P-Productos-1920, P-Producto-nuevo-1920, Q-Cargar-compra-1920, Q-Proveedores-1920, H-Fiado-precios-y-stock-1920 | A medias: ver sección 2. |
| RF-93 | Grupos de precio | P-Grupos-1920, P-Grupo-precio-distinto-1920, P-Cambiar-precio-del-grupo-1920, P-Producto-nuevo-1920, P-Aumento-1920, P-Vista-del-cajero-1920 | A medias: la vista del cajero muestra costo y margen. |
| RF-99 | Vista simple del celular, por persona | `propuestas-2026-12-30-encargado/`: H-Usuarios-encargado-1920 (una llave por persona), H-Usuarios-vista-simple-PIN-1920 | Aprobada por delegación del Dueño el 2026-12-30 (T-AND1-04). Las pantallas del celular están en `docs/diseno/android/04f-pantallas.html`. |
| RF-100 | Sorteo con cupones | `propuestas-2026-12-31-sorteo-ofertas/`: P-Sorteos-1920, P-Sorteos-vacio-1920, P-Sorteo-nuevo-1920, P-Sorteo-en-marcha-1920, P-Sorteo-suspender-1920, P-Sorteo-elegir-ganador-1920, P-Sorteo-ganador-1920, P-Cupon-sorteo-80mm, P-Cupon-sorteo-reimpresion-80mm, P-Cupon-sorteo-gratis-80mm | Aprobadas por el Dueño el 2026-12-31 (propuesta 0192) y sin programar: se programan después de la puesta en marcha. |

## 2. RF sin cubrir o cubiertos a medias

### Sin dibujar

- **RF-61 · Migración desde la base PostgreSQL de StarPOS.** No hay ninguna pantalla. El importador dibujado es el de archivo CSV (RF-49). Es «Could» y opcional: falta decidir si se dibuja o queda por terminal.

### Contradicen al maestro

- **RF-20 · Cierre Z.** `Z-Cierre-Z-1920` dice «Hay 2 tickets en espera. Al cerrar se cancelan.». El RF dice que sobreviven al cierre y pasan al turno siguiente, con aviso.
- **RF-93 · Vista del cajero.** `P-Vista-del-cajero-1920` muestra Costo, Impuestos, Margen y «Ganás $949,20 (31,6 %)». El cajero ve el grupo pero no costo ni margen (RN-21). El generador (`src/productos.py`, `ficha(cajero=True)`) solo cambia los botones del encabezado.
- **RF-63 · Más usados.** `H-Caja-y-teclas-1920` dice «12 productos» y «por lo vendido en 30 días». El RF pide 16 productos y 7 días. Además, el botón de un fiambre en el panel muestra el precio por kilo y el PLU, sin el precio cada 100 g.
- **RF-85 · Ideas.** `P-Ideas-1920` trabaja con «Últimos 30 días»; el RF pide 90.
- **RF-89 · Conciliación.** La última pestaña de `I-Conciliacion-1920` es «Última consulta a ARCA». El RF pide la hora de la última consulta de cada cuenta de Mercado Pago, y dice que la conciliación no consulta a ARCA.
- **RF-22 · Mapa de productos.** `I-Mapa-de-productos-1920` explica «A revisar» como «se venden poco y dejan poco, o les falta el costo». La regla del maestro es rentabilidad neta menor que cero.

### Falta algo que el RF exige

- **RF-09.** No se ve la vigencia del tope anual (desde cuándo rige) en `H-Facturacion-y-tope-1920`.
- **RF-11.** Falta la aclaración de que se mide lo facturado y no los ingresos brutos que usa ARCA. Hay un solo campo «Avisar al llegar al %»; el RF pide dos avisos, al 80 % y al 95 %.
- **RF-16.** «Dónde va» ofrece Góndola, Mostrador, Estante y Vidriera A4: faltan A4 de a 2 y de a 4. La vista previa del cartel no muestra el precio por kilo o litro.
- **RF-18.** `Q-Reposicion-1920` sugiere solo por ventas. Las sugerencias de IA aparecen únicamente como borrador del Asistente.
- **RF-19.** El control de stock se prende en general y por categoría; no se ve la opción por producto en la ficha.
- **RF-25.** No hay aviso mensual para hacer la restauración de prueba. `H-Copias-de-seguridad-1920` solo dice que recuperar una copia se hace por terminal.
- **RF-33.** No está dibujada la devolución de una venta fiada (ajuste a favor en la cuenta) ni la confirmación de «Anular la venta» (solo el botón en `C-Ventas-1366`).
- **RF-37.** El historial de la ficha es solo de precio (fecha, precio, cambio, quién). Falta el del costo.
- **RF-38.** La nota de crédito de una venta es solo un botón en `C-Ventas-1366` y una frase en `C-Devolucion-1024`. Falta la ventana: total o parcial, tope del comprobante y elección cuando la venta tiene varios. La única ventana dibujada es la de un cobro recibido, por el total.
- **RF-39.** Falta el aviso «No se pudo abrir el cajón. Revisá la impresora.». `C-Errores-1366` muestra solo el del ticket que no se imprimió.
- **RF-44.** «Mandar por WhatsApp» está dentro del bloque de la factura. No hay cómo enviar el ticket de una venta sin factura.
- **RF-49.** El importador muestra solo el paso 3 («Revisar»). Faltan: Archivo (separador y codificación detectados), Columnas (mapeo) y el resumen final. La fila «ABC-123 · Código con letras» figura como problema que no entra; el RF pide renumerarla o cubrirla con un genérico, e informarlo.
- **RF-55.** Falta la entrega digital con el QR de la factura en el visor: `C-Visor-1024` solo contempla el QR de cobro.
- **RF-62.** La IA sugiere solo la categoría. El RF pide rubro, categoría y marca, para revisión del Dueño.
- **RF-70.** No hay recordatorio de recategorización (enero y julio) en ninguna pantalla. La proyección («A este ritmo pasás el tope a mediados de enero») no está rotulada como estimación.
- **RF-75.** En `Z-Cierre-Z-1920`, «Para revisar antes de cerrar» trae tickets en espera, lote y facturas. No trae copia fallida, disco casi lleno ni certificado por vencer. `Z-Salud-1920` sí los tiene, salvo el disco.
- **RF-80.** Ni la pantalla ni el panel muestran el número de operación. En `H-Cuentas-de-cobro-1920` falta elegir, por cuenta, si el aviso suena o solo se resalta.
- **RF-85.** El simulador no dice si el costo es real o estimado. «Cómo le fue» no muestra avisos mostrados y aceptados. No se ve el título y texto que redacta la IA en las ideas.
- **RF-86.** El mensaje de `L-Enviar-saldo-1920` dice el saldo y «lo más viejo es del 10/10», pero no el monto vencido.
- **RF-87.** `P-Sinonimos-1920` no deja elegir si el sinónimo vale en un sentido o en los dos.
- **RF-89.** Además de la pestaña de ARCA: no hay un lugar para los comprobantes cuyo monto no coincide con el pago (punto c), ni selector de CUIT (un CUIT o todos).
- **RF-90.** El borrador dice «No lleva precios.» pero no tiene la casilla «Incluir último costo».
- **RF-92.** En la ficha y el alta hay un selector «Impuestos: IVA 21 %»: no se ven las opciones «Falta sumar impuestos» / «Ya es el precio final» ni el porcentaje de otros impuestos. En `Q-Cargar-compra-1920` las percepciones van en pesos y no se ve cómo cambiar el IVA de un producto.

### Para confirmar

- **RF-74 · Actualización.** El RF es un comando, por eso va sin pantalla. Pero la sección 11 del maestro lista «actualización» dentro de Configuración › Seguridad y sistema, y el lienzo solo muestra «Versión del sistema 1.6.0» en `H-Diagnostico-1920`.

## 4. Tanda de faltantes (2026-12-22): cómo quedó cada hueco de la sección 2

Con esta tanda, los 27 «a medias» y el «sin dibujar» (RF-61) quedan dibujados. Siguen sin pantalla, a propósito: RF-31, RF-74 (comando; el diagnóstico solo muestra la versión y lo aclara) y los 5 de Android.

| RF | Dónde quedó |
|---|---|
| RF-09 | H-Facturacion-y-tope: columna «Vale desde» en los topes |
| RF-11 | H-Facturacion-y-tope: «Mide lo facturado, no los ingresos brutos…» y avisos al 80 % y 95 % |
| RF-16 | P-Carteles: «En la hoja A4» (entera, de a 2, de a 4) y precio por litro o kilo |
| RF-18 | Q-Reposicion: botón «Sugerencias de la IA» |
| RF-19 | P-Productos («Se controla: Sí · Cambiar») y F-Impuestos-historial-y-stock (ventana de stock por producto) |
| RF-25 | H-Copias-de-seguridad: «Hace 34 días que no se prueba recuperar una copia» |
| RF-33 | F-Devolver-fiado-y-anular |
| RF-37 | P-Productos (Historial: Precio · Costo) y F-Impuestos-historial-y-stock |
| RF-38 | F-Nota-de-credito-de-una-venta |
| RF-39 | C-Errores: «No se pudo abrir el cajón. Revisá la impresora.» |
| RF-44 | C-Ventas: «Mandar el ticket por WhatsApp» |
| RF-49 | F-Importar-archivo, F-Importar-columnas, P-Balanza-e-importar (Revisar), F-Importar-resumen |
| RF-55 | C-Visor-factura y botón «Mostrar el QR» en C-Ventas |
| RF-61 | Sin pantalla, a propósito: queda como paso de instalación por terminal (N16 descartada) |
| RF-62 | F-Importar-columnas (interruptor) y F-Importar-resumen (sugerencias para revisar) |
| RF-63 | Panel de la caja: fiambres con precio cada 100 g |
| RF-70 | H-Facturacion-y-tope: «Estimación…» y recordatorio de recategorización |
| RF-75 | Z-Cierre-Z (copia y certificado) y Z-Salud (disco) |
| RF-80 | I-Cobros-recibidos: columna «Operación»; H-Cuentas-de-cobro: «Sonar cuando entra un cobro» |
| RF-85 | P-Oferta-con-ventas: ofrecida y aceptada; P-Ideas: texto redactado por la IA |
| RF-86 | L-Enviar-saldo: el mensaje dice el monto vencido |
| RF-87 | P-Sinonimos: columna «Vale» (uno o dos sentidos, o categoría) |
| RF-89 | I-Conciliacion: selector de CUIT y pestaña «Monto distinto» |
| RF-90 | Q-Pedido-borrador: casilla «Incluir el último costo» |
| RF-92 | F-Impuestos-historial-y-stock (ficha y alta) y Q-Cargar-compra (boleta, IVA por producto, recordar para el proveedor) |
