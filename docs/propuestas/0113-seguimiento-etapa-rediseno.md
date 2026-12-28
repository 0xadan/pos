# Propuesta 0113 — seguimiento de la etapa del rediseño: facturas a pedido, modelo de datos, estados, conciliación y auditoría

- Estado: aprobada por delegación (2026-12-23); y aplicada al maestro v3.25 v3.25 con `aplicar_propuestas_2.py` (junto con 0109 a 0112).
- Detectada en: revisión de T-NUE-14 a T-NUE-95 contra el maestro v3.24 (commits desde `0e558880`).
- Secciones del documento maestro: RN-01, RN-04, RN-09 (no toca), RF-02 (no toca), RF-07, RF-12, RF-22, RF-26, RF-53, RF-87, RF-89, RF-93, RN-21, 7.2, 7.4, 10.5, encabezado.

## Motivo
Lo que la etapa hizo y el maestro no dice:

1. El efectivo de un cobro de cuenta se puede facturar a pedido («Hacer factura por este pago», ADR 0096). RN-01 y RN-04 todavía dicen que el efectivo no se factura salvo con `C`.
2. Las migraciones 0079 a 0102 agregaron tablas y columnas que la sección 7.2 no tiene (o tiene con otro nombre o sin el valor nuevo).
3. Dos cambios de estado nuevos (la parte devuelta de un cobro mixto y la espera de transferencia del cobro de cuenta) y una nota de crédito que sigue las transiciones de la factura, sin que 7.4 lo diga.
4. La conciliación (RF-89) ya cuenta la NC sin devolución y muestra quién pagó, la hora, la cuenta y el medio.
5. Hay códigos de auditoría nuevos que la tabla de RN-21 no tiene, y el destrabe de una serie (ADR 0099) ya cubre el conflicto de número.
6. Otros cambios del CHANGELOG de la etapa que el maestro no refleja: cuenta de Mercado Pago con clave de otro CUIT rechazada y estado de conexión, foto sugerida de un producto guardado, mapa de productos con stock y ventas, reactivación de cajeros, recargos por cuotas en archivo propio, buscar con la caja cerrada, quitar sinónimos, costo sin impuestos en grupos, `mas_usados_activo` y `balanza_ean` editable.

Lo que ya cubren las propuestas 0109 a 0112 no se repite acá: la factura a nombre del cliente (RN-09), deshacer el descarte (RF-02, 7.4 venta, RN-21), las acciones de auditoría de compra, producto, cuenta conectada y copia subida (RN-21), y el PIN único (RF-26).

## Cambios

### a) RN-01 y RN-04: cobro de cuenta en efectivo facturado a pedido (ADR 0096)

**RN-01.** Texto actual (final del párrafo):

> … En la devolución de un fiado, el ajuste se imputa primero al cargo de su propia venta (con `facturable = 0`); el resto, si lo hay, sigue FIFO.

Texto propuesto:

> … En la devolución de un fiado, el ajuste se imputa primero al cargo de su propia venta (con `facturable = 0`); el resto, si lo hay, sigue FIFO. Un cobro de cuenta corriente en efectivo se factura solo si se pide «Hacer factura por este pago» (ADR 0096): lo que se factura es lo imputado a cargos no facturados, igual que un cobro digital.

**RN-04.** Texto actual:

> El efectivo y el fiado siguen RN-01.

Texto propuesto:

> El efectivo y el fiado siguen RN-01; un cobro de cuenta corriente en efectivo se factura solo si se pide «Hacer factura por este pago» (ADR 0096).

### b) Sección 7.2 (modelo de datos)

Cada cambio sigue el formato que 7.2 ya usa: `tipo nombre PK/FK/UK "comentario"`. Las migraciones que lo originan van entre paréntesis en el comentario.

**Entidades existentes:**

| Entidad | Texto actual | Texto propuesto |
| :--- | :--- | :--- |
| `CAJA_TURNO` | termina en `datetime cierre` | agrega `string nota_cierre "hasta 200 letras; se imprime en el Cierre Z (RF-20, migración 0080)"` |
| `COBRO_RECIBIDO` | `int pago_id FK "si se vinculó a una venta"` | agrega `string nombre_pagador "nombre corto de quien pagó, si Mercado Pago lo informa; nunca documento ni correo (migración 0081)"` y `string medio "qr \| point; NULL si no lo informa (migración 0081)"` |
| `COMPRA` | `string pago_estado …` | agrega `int iva_centavos "IVA de la boleta, si se anotó (migración 0090)"`, `int percepciones_centavos "percepciones de la boleta, si se anotaron (migración 0090)"` y `int descuento_centavos "bonificaciones que restan del total, sin cambiar costos (migración 0091)"` |
| `HISTORIAL_PRECIO` | `string origen …` | agrega `int compra_id FK "de qué compra salió el cambio, si fue una compra (migración 0090)"` |
| `PROVEEDOR` | `int pedido_minimo_centavos "opcional"` | agrega `string rubro "texto libre, opcional (migración 0094)"` |
| `LISTA_PROVEEDOR_CARGA` | `int cantidad_items` | agrega `boolean precios_con_iva "NULL = la lista no lo aclara (migración 0092)"` |
| `PEDIDO_PROVEEDOR` | `datetime enviado_en` y `datetime cerrado_en` | agrega después de `cerrado_en`: `int total_estimado_centavos "al enviar (migración 0093)"`, `string contacto_envio "al enviar; el texto saluda a este contacto"`, `string medio_envio "WHATSAPP \| COPIADO"` y `date llega "fecha en que llega: la indicada o el próximo día de visita"` |
| `PEDIDO_PROVEEDOR_ITEM` | `int cantidad_sugerida_milesimas …` | agrega `int ultimo_costo_centavos "último costo al enviar (migración 0093)"` e `int piezas "pedido por piezas de un pesable, 1 a 9999 (migración 0093)"` |
| `USUARIO` | `boolean puede_devoluciones "ídem"` | agrega `datetime ultimo_ingreso "se muestra al dar de baja y al reactivar (migración 0099)"` |
| `CUENTA_COBRO` | `boolean admite_tarjeta` (una sola) | queda `admite_tarjeta "legado; NULL en las dos siguientes = lo mismo"`, y agrega `boolean admite_tarjeta_manual "tarjeta a mano (migración 0100)"` y `boolean admite_point "tarjeta con Point (migración 0100)"`; y después de `string token_cifrado` agrega `string mp_estado "ok \| rechazada; NULL si no se probó (migración 0098)"`, `datetime mp_probada_en`, `datetime mp_ultima_ok_en` y `string mp_cuit "CUIT que informó Mercado Pago (migración 0098)"` |
| `CUIT_MONOTRIBUTO` | `date cert_vence` | agrega `datetime cert_cargado_en "cuándo se cargó el certificado (migración 0101)"` y `datetime probado_en "última prueba de la conexión con ARCA (migración 0101)"` |
| `BACKUP` | `string origen "CIERRE_Z \| MANUAL"` y `int turno_id FK "NULL en una copia a mano; UNIQUE: un backup por Cierre Z"` | `string origen "CIERRE_Z \| MANUAL \| ACTUALIZACION (copia previa a actualizar, migración 0102)"` y `int turno_id FK "NULL en una copia a mano o de actualización; UNIQUE: un backup por Cierre Z"` |
| `ASISTENTE_ADJUNTO` | `string sha256 "64 caracteres hex"` | agrega `string nombre "nombre del archivo, para mostrar (migración 0095)"` |
| `PRODUCTO` | `boolean controla_stock` | agrega `boolean stock_excluido "«No controlar»: ni descuenta ni avisa faltantes (migración 0087)"` (después de `stock_milesimas`); y después de `boolean costo_real` agrega `int costo_iva_pb "IVA del costo: 0, 1050 o 2100 puntos básicos (migración 0086)"` y `int costo_otros_pb "otro impuesto del costo, en puntos básicos (migración 0086)"` |
| `OFERTA` | `string origen "MANUAL \| SUGERIDA \| ASISTENTE"` | agrega `int dias_semana "días en que rige (bits de lunes a domingo; 0 = todos; migración 0089)"` |
| `SINONIMO` | `boolean ambos_sentidos "solo PALABRA"` | agrega `datetime deleted_at "baja lógica (migración 0088)"` |

**Entidades nuevas.** Se agregan después de `TRANSFERENCIA_A_ELEGIR`:

```text
DEVOLUCION_TRAMO {
    int id PK
    int venta_id FK
    int intento_id FK UK "un cobro se devuelve una vez; solo agregado (migración 0079)"
    int turno_id FK
    int dispositivo_id FK
    int usuario_id FK
    int autorizado_por FK
    int cuenta_cobro_id FK
    string medio "QR | TRANSFERENCIA | TARJETA"
    int monto_centavos
    string modo "API | MANUAL"
    string estado "PENDIENTE | DEVUELTA | A_MANO | HECHA_A_MANO; ver 7.4"
    string clave_idempotencia UK "refund por API, con X-Idempotency-Key propia"
    datetime created_at
    datetime resuelta_at
}
NOTA_CREDITO_VENTA {
    int id PK
    int venta_id FK
    int comprobante_id FK "factura que se corrige"
    int nota_credito_id FK UK "comprobante de la NC"
    int monto_centavos
    boolean total
    string motivo "1 a 500 letras (RF-38)"
    string clave_solicitud UK
    int usuario_id FK
    int autorizado_por FK
    datetime created_at
}
ARQUEO_DETALLE {
    int turno_id PK, FK
    string detalle_json "conteo declarado del arqueo (RF-20); solo agregado"
    datetime created_at
}
COBRO_CC_FACTURA {
    int pago_id PK, FK
    string cuit_factura "CUIT con el que se factura el cobro en efectivo (ADR 0096)"
    datetime created_at
}
COBRO_CC_EXCEDENTE {
    int pago_id PK, FK
    int excedente_centavos "lo pagado de más, a favor (ADR 0097)"
    boolean facturado
    datetime created_at
}
ESPERA_TRANSFERENCIA_CC {
    int id PK
    int cliente_id FK
    int cuenta_cobro_id FK
    int monto_centavos
    string estado "EsperandoPago | Aprobado | Cancelado; ver 7.4"
    string clave_solicitud UK "después es la del pago"
    datetime desde
    datetime vence_en
    string nota
    int receptor_doc_tipo
    string receptor_doc_nro
    int receptor_condicion_iva
    boolean a_favor
    boolean imprimir
    int usuario_id FK
    string candidatas_json "transferencias candidatas, JSON"
    int pago_id FK "NULL hasta aprobar"
    datetime created_at
}
LLM_CLAVE_RECHAZO {
    int id PK "siempre 1"
    datetime clave_cargada_en
    datetime rechazada_en
}
PRIMER_USO_DATO {
    string clave PK "starpos | saltados"
    string valor "JSON"
    datetime updated_at
}
```

**Relaciones.** Se agregan después de `USUARIO ||--o{ LOG_AUDITORIA : genera`:

```text
VENTA ||--o{ DEVOLUCION_TRAMO : devuelve
INTENTO_COBRO ||--o| DEVOLUCION_TRAMO : devuelve
VENTA ||--o{ NOTA_CREDITO_VENTA : corrige
COMPROBANTE_FISCAL ||--o{ NOTA_CREDITO_VENTA : corrige
PAGO ||--o| COBRO_CC_FACTURA : factura
PAGO ||--o| COBRO_CC_EXCEDENTE : a_favor
CLIENTE ||--o{ ESPERA_TRANSFERENCIA_CC : espera
CUENTA_COBRO ||--o{ ESPERA_TRANSFERENCIA_CC : cobra
CAJA_TURNO ||--o| ARQUEO_DETALLE : conteo
```

El `LLM_CLAVE_RECHAZO` y el `PRIMER_USO_DATO` no tienen relaciones: son datos sueltos del sistema.

### c) Sección 7.4 (máquinas de estados)

No se agrega ningún estado nuevo. Tres aclaraciones:

1. **Parte devuelta de un cobro mixto (ADR 0094).** Se agrega antes del diagrama del intento de cobro:

> La parte devuelta de un cobro mixto (RF-06) no es un intento nuevo ni cambia el intento: queda en `devolucion_tramo`, de solo agregado, con `PENDIENTE` → `DEVUELTA` o `A_MANO`, y `A_MANO` → `HECHA_A_MANO`. El intento queda `Aprobado` y la venta vuelve a `EnCurso` (diagrama de la venta). Es la tabla de estados de cada parte, no una máquina nueva.

2. **Espera de transferencia del cobro de cuenta (ADR 0102).** Se agrega antes del diagrama del comprobante fiscal:

> La espera de transferencia del cobro de cuenta (`Alt+W`, RF-21) no pasa por este diagrama: un intento de cobro exige una venta y la espera no. Tiene su tabla propia, `espera_transferencia_cc`, con los estados `EsperandoPago` → `Aprobado` o `Cancelado`.

3. **Nota de crédito sin devolución (RF-38, ADR 0093).** Se agrega antes de la sección del cobro recibido:

> Una Nota de Crédito sin devolución (RF-38) mueve la factura por las mismas transiciones de arriba (`ConNCParcial`, `AnuladaConNC`), pero no cambia la venta ni mueve plata ni mercadería.

Lo de «recuperar un ticket descartado crea un ticket nuevo» (ADR 0106) ya está en la propuesta 0110; no se repite acá.

### d) RF-89: conciliación

Texto actual (ítem b):

> (b) cobros recibidos sin venta vinculada, sin factura vigente y sin marca "No es venta" (RN-23); (c)

Texto propuesto:

> (b) cobros recibidos sin venta vinculada, sin factura vigente y sin marca "No es venta" (RN-23), con quién pagó si Mercado Pago lo informó (RF-80); (c)

Texto actual (ítem d):

> (d) Notas de Crédito y devoluciones del mes, marcando la devolución de un pago facturado sin NC;

Texto propuesto:

> (d) Notas de Crédito y devoluciones del mes, marcando la devolución de un pago facturado sin NC (una Nota de Crédito sin devolución de la venta cuenta como «con nota de crédito», ADR 0093);

Texto actual:

> Muestra la hora de la última consulta de cada cuenta (RF-80).

Texto propuesto:

> Muestra la hora de la última consulta de cada cuenta (RF-80). Cada cobro muestra su hora, su cuenta y su medio.

### e) RN-21: auditoría

**Destrabar una serie (ADR 0099).** Texto actual de la fila:

> Destrabar una serie fiscal bloqueada por un incidente o un comprobante vencido, con motivo (`SERIE_DESTRABADA`; …

Texto propuesto (solo cambia el comienzo):

> Destrabar una serie fiscal bloqueada por un incidente o un comprobante vencido, o un número que ARCA le dio a otro comprobante (conflicto de número, ADR 0099), con motivo (`SERIE_DESTRABADA`; …

El resto de la fila no cambia.

**Códigos nuevos sin fila en la tabla.** Se revisó `git diff 0e558880 HEAD -- backend` buscando las constantes de acción nuevas. Estas son las que faltaban (las de compra, producto, cuenta conectada y copia subida van en la propuesta 0111, y el ticket recuperado en la 0110):

| Código | Texto que se agrega a la tabla | PIN | Auditoría |
| :--- | :--- | :--- | :--- |
| `ARQUEO_DECLARADO` | Declarar el efectivo contado sin cerrar el turno (`ARQUEO_DECLARADO`) | No | Sí |
| `COBRO_CC_TRANSFERENCIA` | Confirmar el cobro de una cuenta corriente con la transferencia que esperaba la caja (`COBRO_CC_TRANSFERENCIA`; Mercado Pago ya la aprobó) | No | Sí |
| `USUARIO_REACTIVADO` | Reactivar un cajero dado de baja (`USUARIO_REACTIVADO`) | Sí | Sí |
| `PARTE_COBRO_DEVUELTA_A_MANO` | Marcar como devuelta a mano una parte de un cobro mixto (`PARTE_COBRO_DEVUELTA_A_MANO`) | No | Sí |

Códigos que ya tienen fila y ahora se nombran en ella: `NOTA_CREDITO_VENTA` (fila de la NC sin devolución), `EFECTIVO_ESPERADO_VISTO` (fila de ver el efectivo fuera del cierre) y `PARTES_COBRO_DEVUELTAS` (fila de salir de un cobro mixto). Y dos filas ganan «con motivo»: la NC de un cobro recibido (T-NUE-55) y el reenvío de un comprobante rechazado (T-NUE-50).

Notas de la revisión:

- `PARTE_COBRO_DEVUELTA_A_MANO` no pide PIN porque `MarcarParteDevueltaAMano` no lo recibe. Ver dudas.
- `ARQUEO_DECLARADO` no pide PIN: `DeclararArqueo` no recibe PIN. Lo que sí pide PIN es ver el efectivo esperado fuera del cierre (fila ya existente).
- `LIMITE_FIADO_CAMBIADO`, `VINCULO_COBRO_FALLIDO` y `CIERRE_REIMPRESO` existían antes de la etapa y no se tocan.

### f) Otros RF y 10.5 (cambios del CHANGELOG de la etapa)

- **RF-07 (Mercado Pago).** Texto actual (final del requisito):

> … en la PC-2 se completan con token y, para QR/Point, con la sucursal y la caja creadas en MP (`external_pos_id`).

Texto propuesto:

> … en la PC-2 se completan con token y, para QR/Point, con la sucursal y la caja creadas en MP (`external_pos_id`). Si Mercado Pago informa un CUIT distinto del de la cuenta, la clave no se guarda (ADR 0105). La cuenta guarda el estado de su última conexión (ok o rechazada, y cuándo) y se avisa cuando hay que revisarla.

- **RF-12 (foto sugerida).** Texto actual: «el alta la ofrece como sugerencia y el Dueño decide usarla;». Texto propuesto: «el alta, o un producto ya guardado con «Usar la foto sugerida», la ofrece como sugerencia y el Dueño decide usarla;».

- **RF-22 (mapa de productos).** Texto actual: «o **A revisar** con reglas fijas, sin IA.». Texto propuesto: «o **A revisar** con reglas fijas, sin IA. Cada producto del mapa muestra también la cantidad vendida en el período y su stock.»

- **RF-26 (cajeros dados de baja).** Texto actual: «(apagados por defecto). El primer PIN». Texto propuesto: «(apagados por defecto). Un cajero dado de baja se lista con su último ingreso y se reactiva con PIN del Dueño (auditado, `USUARIO_REACTIVADO`). El primer PIN». (El texto del PIN único es la propuesta 0112, que va al final del mismo requisito.)

- **RF-53 (recargos).** Texto actual: «(tabla cuotas → recargo, con PIN y auditado)». Texto propuesto: «(tabla cuotas → recargo, guardada en `recargos_cuotas.json`, con PIN y auditado)».

- **RF-87 (búsqueda).** Texto actual: «No cambia la búsqueda por código (`B`, RN-20) ni el lector.». Texto propuesto: «No cambia la búsqueda por código (`B`, RN-20) ni el lector. Se puede buscar también con la caja cerrada, solo para consultar. El Dueño puede quitar un sinónimo (baja lógica, sin borrarlo).»

- **RF-93 (grupos de precio).** Texto actual: «Un grupo solo se borra vacío.». Texto propuesto: «Un grupo solo se borra vacío. Su costo se puede cargar sin impuestos y sumarle el IVA y los otros impuestos, como en un producto.»

- **10.5 (feature flags).** En el JSON de `config/features.json`, texto actual: `"mas_usados": { "cantidad": 16, "dias": 7 },` — texto propuesto, una línea después: `"mas_usados_activo": true,` (la llave está en `flags.go`; prende y apaga el panel «Más usados»).

  Y después de «Todos los valores son configurables desde la pantalla Configuración (cambio auditado, RN-21).» se agrega: «`balanza_ean` se cambia también desde la pantalla, con PIN del Dueño, y rige al instante. La tabla de recargos por cuotas (RF-53) no va acá: está en `recargos_cuotas.json`, con el mismo criterio.»

## Impacto
- Requisitos / CP: RN-01, RN-04, RF-07, RF-12, RF-22, RF-26, RF-53, RF-87, RF-89, RF-93, RN-21. No se tocan CP; falta revisar si los CP de cobro de cuenta cubren la factura a pedido en efectivo (ver dudas).
- Tareas del plan: no hay tareas nuevas. La implementación ya está en el código de T-NUE-14 a T-NUE-95.
- Código ya hecho: todo lo de esta propuesta existe en el código (migraciones 0079 a 0102, ADR 0093 a 0108, constantes de auditoría de la lista).
- Documentos derivados: `CLAUDE.md` y `AGENTS.md` (ver `/home/arod/.claude/jobs/7dc0f175/tmp/CLAUDE-cambios-2.md`), la lista de ADR de `docs/decisiones/README.md` (se agrega el 0108).

## Alternativas
- **7.2 sin las entidades nuevas**, con un anexo aparte de migraciones. Se descarta: 7.2 es la fuente de los campos y tiene que tenerlos.
- **Recargo por cuotas en 7.2 como tabla.** Se descarta: es un archivo de configuración (`recargos_cuotas.json`), como dice el texto propuesto.

## Dudas abiertas
- `PARTE_COBRO_DEVUELTA_A_MANO` queda sin PIN. Si el Dueño quiere que marcar «a mano» también pida PIN, el código cambia y la fila también.
- Las migraciones 0063 a 0078 (costo neto e impuestos del producto, grupos de precio, impuestos de compra, modelos de cartel, etc.) no están en esta propuesta: el pedido fue 0079 a 0102. Si 7.2 tiene huecos ahí, es otra propuesta.
- No se revisaron los CP de cobro de cuenta (8.1): puede faltar un CP para la factura a pedido en efectivo (ADR 0096). Lo decide el Dueño al aprobar, o se agrega en otra propuesta.
- ADR 0093 a 0098 no figuran en `docs/decisiones/README.md`. No se tocó el índice fuera del 0108.
