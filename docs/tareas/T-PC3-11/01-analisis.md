# Análisis — T-PC3-11 Facturación automática de cobros recibidos

## Tarea (del plan)
> Activación y pausa por cuenta, estados de 7.4, vínculo con la venta sin facturar dos veces, "No es venta" y NC (RF-81, RN-23, RN-21). *Acepta:* CP-48, CP-49, CP-50.

Marcas: ninguna. Estado: T-PC2-08 con [Persona] pendiente, no bloquea.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-81 | Facturación automática por cuenta (apagada por defecto), botón Pausar; cada cobro RN-23 genera Factura C a Consumidor Final por su monto; desde la pantalla: facturar a mano, "No es venta", NC | total |
| RN-23.1 | Solo transferencia CVU / envío MP se factura; otros ingresos `ARevisar` | ya clasificado (ADR 0033); falta solo consumirlo |
| RN-23.2 | Se factura lo que entra desde que se activa; lo de la pausa no se factura al reanudar | total (`facturar_desde`) |
| RN-23.3 | Un `mp:<id>` tiene a lo sumo una factura vigente; venta en caja vinculada a un cobro ya facturado no emite otra | total (lado facturación; el vínculo ya existe, ADR 0035) |
| RN-23.4 | `ARevisar` si monto >= tope RN-09 (no hay DNI) o cobro de más de 5 días (RN-19) | total |
| RN-23.5 | Emisor = CUIT de la cuenta (RN-16); la cuenta tiene un rubro que el CUIT debe tener en `CUIT_RUBRO` | total (`rubro_id`) |
| RN-23.6 | Alertas de tope (RN-02) cuentan estas facturas | verificar que la suma por CUIT las incluya (T-PC3-09 ya cerrada) |
| RN-21 | Activar/pausar/reanudar: PIN + auditoría. "No es venta" / facturar a mano: sin PIN, auditoría. NC de un cobro recibido: PIN + auditoría | total |
| 7.4 | Recibido→AFacturar/ARevisar/NoEsVenta; ARevisar→AFacturar/NoEsVenta; NoEsVenta→ARevisar. El estado fiscal vive en el comprobante | total; transiciones ya están en dominio y trigger (0016) |
| 7.2 | `CUENTA_COBRO`: `facturar_automatico`, `facturar_desde`, `rubro_id`; `COMPROBANTE_FISCAL.cobro_recibido_id` | columnas de cuenta: **no existen** (0016 las dejó para esta tarea); `cobro_recibido_id` en comprobante ya existe (0019) |

### Escenarios de la etapa en curso
- No hay escenario Gherkin `@PC-3` de cobros recibidos en el maestro (los `@PC-3` de 678-720 son de CUIT/receptor). El criterio son CP-48/49/50. Hueco 1.

### Casos de prueba del criterio *Acepta*
- CP-48 — transferencia a cuenta automática: una sola factura aunque se consulte varias veces o se reinicie (`UNIQUE id_externo` + índice de una factura vigente por cobro + idempotencia del outbox).
- CP-49 — venta en caja por un cobro ya facturado: queda vinculada, sin otra factura (ya hay `CobroRecibidoFacturado` en `fiscal/dominio/politica.go` y `facturacion.go:162`; verificar el camino completo).
- CP-50 — cuenta en pausa, ingreso propio (`OTRO_INGRESO`) y monto desde el tope: nada se factura solo.

### Reglas de CLAUDE.md que aplican
- Centavos int64; el tope se compara con `>=`. Idempotencia ARCA (número guardado antes de `FECAESolicitar`, `FECompConsultar`). Cola por CUIT + PV.
- Eventos de facturación (ADR 0040): hoy `VentaFacturacionPedida` y `CobroCCFacturacionPedida`; un cobro recibido necesita su propio camino (hueco 3).
- Auditoría RN-21 y PIN. Tablas de registro solo agregado (`cobro_recibido`: nada se borra, cambios de estado por trigger).
- Receptor Consumidor Final 99/0/5; validaciones al abrir (acá: al clasificar/encolar), el worker solo verifica; nunca consultar ARCA fuera del worker.
- Offline: sin internet el cobro queda `PendienteCAE`, la caja sigue. Interfaz gráfica ADR 0028: botones visibles, sin atajo nuevo (como ADR 0033). Pruebas sin ARCA producción ni MP real.

## Qué ya existe (no duplicar)
- T-PC2-09 (ADR 0033): migración 0016 `cobro_recibido` (estados, `pago_id`, `e2e_fin`, triggers de transición), clasificación `ClasificarPagoRecibido`, poller con `ver_cobros`, `GET /api/cobros-recibidos`, `POST .../actualizar`, `PUT /api/cuentas-cobro/{id}/cobros`, vista `CobrosRecibidos.svelte`, `PanelCobrosRecibidos`. Máquina `Aplicar` en `pagos/dominio/cobro_recibido.go` (sin llamadores de facturación ni de "No es venta").
- T-PC2-07 (ADR 0035): vínculo 1:1 `cobro_recibido.pago_id` y `pago.id_externo`; el cobro vinculado pasa a `ARevisar` («A revisar · vinculado a la venta N»). Nota obligatoria: facturación automática y manual **excluyen todo cobro con `pago_id` no nulo**; `NoEsVenta` sí se permite.
- T-PC3-04/07/08: `comprobante_fiscal.cobro_recibido_id` (CHECK: venta o cobro, no ambos), `CobroRecibidoFacturado` en la política (la venta no refactura el pago vinculado), NC (ADR 0044, `fiscal/servicio/nota_credito.go`) sin camino para cobro sin venta, contingencia (ADR 0045: descartar una factura de cobro recibido no se refactura; `LeerNC` excluye `Descartado`).
- Faltan: columnas de cuenta, camino de emisión para cobro recibido, endpoints de facturar/NoEsVenta/pausa/NC, auditoría, pantalla (botones), tope/rubro, límite de 5 días.

## Fuera de alcance (y quién lo hace)
- Conciliación del mes y exportación (RF-89, CP-68) → T-PC5-08. Prueba real en homologación → T-PC3-10. Usuarios Cajero y PIN condicionado → PC-4. Conciliación avanzada de ARevisar → PC-5.

## Dependencias
- Usa T-PC2-09, T-PC2-07, T-PC3-03 (cola por CUIT+PV), T-PC3-04 (política), T-PC3-07 (NC), T-PC3-08 (contingencia), T-PC3-09 (tope).
- Deja preparado: T-PC5-08 (cobros recibidos sin factura ni marca).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Sin escenarios Gherkin @PC-3 de cobros recibidos | a) usar solo CP-48/49/50 b) proponer escenarios al Dueño | a) y anotar en el cierre | no |
| 2 | Fecha del comprobante y receptor: fecha de pago o de emisión; con PC apagada se factura hasta 5 días tarde (propuesta 0017: el contador debe confirmar) | a) fecha de emisión (hoy) b) fecha del pago | a) | no |
| 3 | Cómo viaja la factura: evento nuevo `CobroRecibidoFacturacionPedida` vs reutilizar uno existente. ADR 0040 solo prevé dos eventos | a) evento nuevo en el outbox, idempotente por `cobro_recibido_id` b) job aparte | a) con ADR nuevo | no |
| 4 | Estado `AFacturar` y su salida: 7.4 no tiene transición `AFacturar → ...`; el estado fiscal queda en el comprobante. Rechazo, descarte o NC: ¿el cobro se queda en `AFacturar` para siempre? Un descartado no se refactura (AUTONOMO) | a) `AFacturar` es final (el comprobante dice el resto) b) volver a `ARevisar` en descarte (requiere tocar 7.4) | a) | no |
| 5 | Qué es "desde que se activa": `facturar_desde` = momento de activar/reanudar; ¿cobros con `fecha_pago` anterior pero traídos después? Comparar con `fecha_pago` o con `creado_en` | a) `fecha_pago >= facturar_desde` b) fecha de alta | a) | no |
| 6 | Rubro de la cuenta: ¿obligatorio para activar? ¿qué pasa si el CUIT no tiene ese rubro (RF-54: sin filas factura todo) | a) exigir `rubro_id` al activar y bloquear si el CUIT lo tiene deshabilitado b) solo avisar | a) | no |
| 7 | Tope de RN-09 para cobros: valor vigente al clasificar (no hay venta que lo congele) | a) leer el vigente al encolar y congelarlo en el cobro/evento b) leerlo en el worker | a) como ADR 0042 | no |
| 8 | Más de 5 días (RN-19): ¿se vuelve `ARevisar` al detectar o al reanudar la PC? ¿cuenta desde `fecha_pago`? | a) `fecha_pago` + 5 días corridos, evaluado al encolar y en el worker b) solo al encolar | a) | no |
| 9 | Facturar a mano (estado `ARevisar`, sin PIN): ¿un `OTRO_INGRESO` o el vinculado a una venta puede facturarse? El vinculado, no (ADR 0035); el resto sí con auditoría | a) vinculado nunca, resto sí b) solo `Recibido`/`ARevisar` por tope no | a) | no |
| 10 | NC de un cobro recibido (PIN): total y parcial como RF-38 con CbtesAsoc; el tope de Σ NC <= monto y el receptor 99/0/5 de ADR 0044. Un cobro vinculado cuya venta se devuelve: ADR 0044 deja un pago vinculado sin NC (decisión previa) | a) NC solo desde la pantalla de cobros, y un cobro vinculado también por esa vía b) bloquear NC en vinculados | a) | no |
| 11 | "Pausar": ¿el PIN lo pide también "Pausar" desde la caja? ¿se audita qué pasa con lo que ya estaba `AFacturar` y no emitido (lo emite igual o espera)? | a) emisión de lo ya encolado continúa b) pausa frena también lo encolado | b) (pausa = nada sale) | sí, si el Dueño la ve así |
| 12 | Reanudar: crea nuevo `facturar_desde = ahora` (RN-23.2) | a) sí b) conserva el original | a) | no |
| 13 | Frontera con `Recibido` de cuenta con facturación apagada: ¿pasa a `AFacturar` solo al facturar a mano? | a) sí, a mano | a) | no |
| 14 | Sin punto de venta o certificado: hoy el evento reintenta cada 10 min sin tope (T-PC3-03); ¿cómo se avisa en la pantalla de cobros? | a) etiqueta «sin certificado/PV» b) esperar T-PC3-10 | a) | no |

## Riesgos
- Doble factura entre la venta y el cobro: carrera cuando el poller factura mientras la caja vincula (ADR 0035 vincula en la transacción de la venta; hace falta lock/estado atómico en `cobro_recibido`).
- ENVIO_MP sin validar contra la API real (ADR 0033): si el Dueño transfiere entre cuentas propias, se factura de más (límite aceptado en la propuesta 0017).
- Un cobro vinculado que ya estaba facturado y cuya venta se devuelve queda sin NC automática (ADR 0044).
- Riesgo alto: revisión fiscal, pagos, datos, dinero y seguridad. Abogado del diablo en la Parada 1.
