# Propuesta 0017 — Cobros recibidos sin ticket: verlos y facturarlos

- Estado: aprobada y aplicada (2026-12-08)
- Detectada en: T-PC2-02 (pedido del Dueño, 2026-12-08)
- Sección del documento maestro: 2.2, 2.3, 4 (RN-01, RN-21), 7.2, 7.4, 8.1, 9, 11

## Motivo
La verdulería casi no usa el POS, tiene otro CUIT y cobra por transferencia. El Dueño necesita ver si llegó un pago y facturarlo al instante, con pausa y Nota de Crédito. El documento maestro solo factura pagos de una venta.

## Texto actual
> **RN-01:** Por defecto, **cada pago** con Transferencia, QR o Tarjeta genera una Factura C por su monto. […]
> **7.2, `COMPROBANTE_FISCAL`:** `int venta_id FK` · `int pago_id FK "null si factura efectivo con C"`

No hay requisito para pagos que entran sin venta.

## Texto propuesto

### Requisitos (2.2 y 2.3)
> **RF-80** (Should, PC-2): Pantalla **Cobros recibidos**: transferencias que entran a las cuentas MP que el Dueño marque, con fecha, hora, monto, número de operación y estado. No muestra quién pagó cuando MP no lo informa. Sin internet muestra lo ya traído y la hora de la última consulta.
>
> **RF-81** (Should, PC-3): **Facturación automática** de cobros recibidos, activable por cuenta (apagada por defecto), con botón **Pausar**. Cada cobro que cumple RN-23 genera una Factura C a Consumidor Final por su monto. Desde la pantalla se puede facturar a mano, marcar "No es venta" o hacer una Nota de Crédito (RF-38).

### Regla nueva (4)
> **RN-23 (Cobros recibidos):**
> 1. Cuenta como transferencia recibida un pago aprobado que entra a la cuenta y es: transferencia al CVU, o envío desde otra cuenta de Mercado Pago. Los demás ingresos se muestran como **A revisar** y no se facturan solos. Las salidas no se muestran.
> 2. Se factura solo lo que entra **desde que se activa**; nunca hacia atrás. Lo que entra en pausa queda sin facturar y no se factura solo al reanudar.
> 3. **Nunca dos veces:** un cobro (`mp:<id>`) tiene como máximo una factura vigente. Si en la caja se cobra una venta por Transferencia con esa cuenta, se elige el cobro recibido: si ya tenía factura, queda vinculada a la venta y no se emite otra. Si todavía no apareció y se confirma a mano, el cobro que llegue después con ese monto en la ventana de RN-03 queda **A revisar**.
> 4. Quedan **A revisar** los montos desde el tope de RN-09 (no hay a quién pedirle el DNI) y los cobros de más de 5 días (RN-19).
> 5. El emisor es el CUIT de la cuenta (RN-16). Nunca se cambia de CUIT. Cada cuenta tiene un rubro, que el CUIT debe tener habilitado (`CUIT_RUBRO`).
> 6. Las alertas de tope (RN-02) cuentan estas facturas.

### RN-01 (agregar al final)
> Los cobros recibidos sin venta siguen RN-23.

### RN-21 (filas nuevas)
| Acción | PIN del Dueño | Auditoría |
| :--- | :--- | :--- |
| Activar, pausar o reanudar la facturación automática | Sí | Sí |
| Marcar un cobro "No es venta" o facturarlo a mano | No | Sí |
| Nota de Crédito de un cobro recibido | Sí | Sí |

### Modelo (7.2)
> Entidad nueva `COBRO_RECIBIDO` (solo agregado): `id`, `cuenta_cobro_id`, `id_externo` (único), `monto_centavos`, `fecha_pago`, `tipo`, `estado`, `pago_id` (si se vinculó a una venta).
> `COMPROBANTE_FISCAL`: `venta_id` pasa a admitir vacío y se agrega `cobro_recibido_id`. Cada comprobante tiene una venta o un cobro recibido.
> `CUENTA_COBRO`: `ver_cobros`, `facturar_automatico`, `facturar_desde`, `rubro_id`.

### Ciclo de vida (7.4, diagrama nuevo)
> `Recibido` → `AFacturar` (automático o a mano) · `ARevisar` · `NoEsVenta`. `ARevisar` → `AFacturar` o `NoEsVenta`. `NoEsVenta` → `ARevisar`. El estado fiscal sigue en el comprobante.

### Casos de prueba (8.1)
| CP | Caso | Resultado esperado |
| :--- | :--- | :--- |
| CP-48 | Llega una transferencia a una cuenta automática | Una sola factura, aunque se consulte varias veces o se reinicie. |
| CP-49 | Venta en caja por un cobro ya facturado | Queda vinculada; no se emite otra. |
| CP-50 | Cuenta en pausa, ingreso propio y monto desde el tope | Nada se factura solo. |

### Hoja de ruta (9) y pantallas (11)
> PC-2 suma RF-80; PC-3 suma RF-81. Pantalla **Cobros recibidos** (PC-2/PC-3).

## Impacto
- Requisitos / CP: RF-80, RF-81, RN-23, CP-48 a CP-50; toca RF-38, RN-01, RN-02, RN-21.
- Tareas del plan: nueva **T-PC2-09** (pantalla, después de T-PC2-05) y **T-PC3-11** (facturación automática, antes de T-PC3-10). T-PC2-04 prevé consultar solo con un cobro abierto: acá hace falta además una consulta periódica (por ejemplo, cada minuto) mientras la PC está prendida.
- Código ya hecho: sirve la conexión de cuentas de T-PC2-02. Hace falta una migración nueva.

## Límites conocidos
- El Dueño confirma (2026-12-08) que la cuenta se usa solo para trabajar y no se transfiere entre cuentas propias. Si alguna vez lo hiciera, desde un banco se vería igual que un cliente: pausar antes o corregir con Nota de Crédito.
- Con la PC apagada no se factura; se pone al día al prenderla (hasta 5 días).
- Los envíos con tarjeta de crédito desde Mercado Pago no se probaron.
- Conviene que el contador confirme la fecha de la factura y el tratamiento de las Notas de Crédito.

## Alternativas
- **Esperar al día siguiente antes de facturar:** menos errores; el Dueño prefirió al instante.
- **Confirmar cada cobro con un clic:** ningún error automático, pero hay que estar atento.
- **Solo ver los cobros** y seguir facturando en la web de ARCA.
