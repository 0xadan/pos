# Propuesta 0030 — Receptor de la venta, rubros por CUIT y confirmación de rubro en el modelo y las reglas

- Estado: **aprobada por el Dueño y aplicada al documento maestro (2026-12-11, v3.5)**
- Detectada en: T-PC3-05 (plan aprobado por el Dueño delegado, 3.ª consulta, 2026-12-11; decisión en ADR 0041)
- Sección del documento maestro: 7.2 (`erDiagram`: `VENTA`, `CUIT_RUBRO`, entidad nueva de la caché de condiciones IVA, `COMPROBANTE_FISCAL`) y aclaraciones en RF-54, RN-09, RN-11, RN-16 y RN-21. Sin cambios en 7.4.

## Motivo
El maestro dice que la validación de rubros, DNI y condición IVA se hace **al abrir el cobro** (RN-16, RN-09, CLAUDE.md), pero el modelo 7.2 no tiene dónde guardar lo que el operador identificó:

- `CUIT_RUBRO` aparece en el diagrama (`CUIT_MONOTRIBUTO ||--o{ CUIT_RUBRO`) sin atributos ni clave, y RF-54 no dice qué pasa con un CUIT que no tiene filas.
- El receptor de la factura (DNI, CUIT o CUIL, y condición IVA) no está en `VENTA`. Sin eso, la factura del tope de RN-09 no puede salir identificada, y el worker no puede verificarla.
- La condición IVA del receptor (RN-11) tiene que elegirse entre los valores vigentes de ARCA, pero el maestro no dice dónde se guardan esos valores para poder trabajar sin internet.
- RN-21 no lista la confirmación de un rubro no habilitado. La implementación deja un rastro (`RUBRO_CONFIRMADO`) sin PIN, y el maestro no lo conoce.

La implementación de T-PC3-05 (migración 0021) ya crea estas columnas y tablas. Esta propuesta las lleva al maestro, para que el diagrama siga siendo la fuente de verdad (CLAUDE.md, «Documentos que mandan»).

## Texto actual
> `CUIT_RUBRO` aparece solo en la relación `CUIT_MONOTRIBUTO ||--o{ CUIT_RUBRO : habilita` y `RUBRO ||--o{ CUIT_RUBRO : habilitado_en`, sin atributos.

> ```
>     VENTA {
>         int id PK
>         …
>         boolean facturar_manual "tecla C"
>         string motivo_cancelacion
>     }
> ```

> RF-54: «… y tabla `CUIT_RUBRO` con los rubros que cada CUIT puede facturar. **Al abrir el cobro** el modal solo preselecciona cuentas cuyo CUIT tenga habilitados todos los rubros del ticket y avisa si se elige otra (RN-16).»

> RN-09: «… se exige DNI/CUIT/CUIL **al abrir el cobro**, con el cliente presente; el worker fiscal solo verifica que el dato esté. Un valor 0 en la configuración significa "sin tope", no "pedir siempre".»

> RN-21: «Quedan en `LOG_AUDITORIA` con usuario, autorizante, dispositivo y detalle. Las marcadas con PIN piden el PIN del Dueño …»

## Texto propuesto

**Entidad `CUIT_RUBRO`** (reemplaza la relación sin atributos; la relación se mantiene):
> ```
>     CUIT_RUBRO {
>         string cuit PK "FK a CUIT_MONOTRIBUTO"
>         int rubro_id PK "FK a RUBRO"
>         datetime created_at
>     }
> ```
> Configuración (no de registro): se reemplaza entera con el PIN del Dueño y queda auditada. Un rubro dado de baja no se puede habilitar. Un CUIT **sin filas** factura todos los rubros (aclaración de RF-54, abajo).

**Entidad nueva `ARCA_CONDICION_IVA`** (caché de las condiciones de `FEParamGetCondicionIvaReceptor`; después de `CUIT_RUBRO`):
> ```
>     ARCA_CONDICION_IVA {
>         int id PK "valor de CondicionIVAReceptorId"
>         string descripcion
>         datetime actualizado_at
>     }
> ```
> Caché: se reemplaza entera al refrescarse. Si está vacía, se usa el respaldo fijo {1, 4, 5, 6}. No es de solo agregado.

**`VENTA`** (cuatro atributos nuevos, después de `motivo_cancelacion`):
> ```
>         int receptor_doc_tipo "80 CUIT, 86 CUIL, 96 DNI; null = Consumidor Final"
>         string receptor_doc_nro "null junto con receptor_doc_tipo"
>         int receptor_condicion_iva "null = 5 Consumidor Final"
>         int receptor_tope_centavos "tope de RN-09 congelado la primera vez que se abre un cobro con comprobante; null = sin congelar"
> ```
> El receptor se guarda en la venta en la misma transacción que abre el cobro. El tope congelado no cambia después.

**`COMPROBANTE_FISCAL`:** sin cambio de atributos. Los atributos `doc_tipo`, `doc_nro` y `condicion_iva_receptor` ya existen; se aclara en el comentario que se copian desde `VENTA` al crear el comprobante y que no cambian después.

**Registros de solo agregado:** agregar `LOG_AUDITORIA` con la acción `RUBRO_CONFIRMADO` (ver RN-21).

**RF-54 (aclaración, después de «… avisa si se elige otra (RN-16).»):**
> Un CUIT sin filas en `CUIT_RUBRO` factura todos los rubros; Configuración lo avisa («Sin rubros cargados: factura todos»). Una vez cargado, no se puede guardar sin ningún rubro. Los ítems sin rubro (genéricos, seña, envase, ajuste) no cuentan para la validación. El aviso al elegir una cuenta no apta **no bloquea**: el operador puede cobrar igual, y el rastro queda en `LOG_AUDITORIA`.

**RN-09 (aclaración, después de «… pedir siempre».»):**
> El monto se compara por comprobante (el tramo digital con su recargo, o la parte en efectivo neto de vuelto y fiado de la venta para la `C`), no por el total de la venta. El tope vigente se congela la primera vez que se abre un cobro con comprobante; el worker verifica contra ese valor. Un comprobante que llega al tope sin receptor no se crea y queda un aviso en el log (sin documento).

**RN-11 (aclaración):**
> La condición IVA del receptor de un cobro se elige entre la caché de `ARCA_CONDICION_IVA` o, si está vacía, el respaldo {1, 4, 5, 6}. Abrir el cobro no consulta ARCA. La caché se refresca con `FEParamGetCondicionIvaReceptor` como máximo una vez por día, después de emitir.

**RN-16 (aclaración, al final del párrafo):**
> En la `C` (efectivo o fiado a pedido), el CUIT se elige a mano, o es el único facturable; no hay preselección por rubro. El aviso aparece cuando el CUIT elegido no factura algún rubro de la venta. La cuenta preseleccionada es la primera apta en el orden actual, hasta que T-PC3-09 agregue el margen del tope.

**RN-21 (agregar a la lista de acciones):**
> `RUBRO_CONFIRMADO` (sin PIN): se registra cuando el operador cobra con un rubro no habilitado tras aceptar el aviso. Detalle: venta, cuentas y CUIT emisores de la `C`. Nunca el documento del cliente.

## Impacto
- Requisitos / CP: RF-54, RN-09, RN-11, RN-16, RN-21 (aclaraciones arriba). CP-08 y CP-28 sin cambio de texto; ambos pasan con esta implementación (`validacion-cobro.spec.ts`).
- Tareas del plan:
  - T-PC3-05: cubre todo lo anterior; la migración 0021 ya existe en la rama.
  - T-PC3-06: el receptor de la venta pasa a la factura impresa (QR y datos del receptor).
  - T-PC3-08: el comprobante que no se crea por defecto del tope queda sin estado propio; «A revisar» debe cubrirlo.
  - T-PC3-09: el «CUIT sugerido» con margen del tope reemplaza la primera cuenta apta.
  - T-PC3-10: confirmar en homologación la regla de condiciones 1, 4 y 6 (exigen CUIT).
  - T-PC3-11: `cuenta_cobro.rubro_id` queda para los cobros recibidos, no para la cuenta de cobro de venta.
- Código ya hecho: `backend/migrations/0021_cuit_rubro_receptor.sql`, `backend/internal/pos/servicio/validacion_fiscal.go`, `backend/internal/fiscal/servicio/{rubros,condiciones}.go`. Si el Dueño pide otro nombre o una restricción distinta, se cambia la migración (aún no aplicada en producción).

## Alternativas
- **Guardar el receptor solo en el payload del evento del outbox.** Descartada: los pagos QR y Point son asíncronos y el payload no llega a tiempo para los pagos que se confirman después.
- **Consultar las condiciones IVA de ARCA al abrir el cobro.** Descartada: rompe el cobro offline y la regla de red de CLAUDE.md.
- **Bloquear el cobro cuando el CUIT no tiene el rubro.** Descartada: RF-54 y RN-16 piden aviso, no bloqueo. El operador decide con el aviso.
- **Agregar un estado «bloqueado sin receptor» al comprobante.** Descartada: agrega un estado a 7.4 sin pedido del Dueño. Se resuelve con «A revisar» (T-PC3-08).
- **No llevar las aclaraciones al maestro** (dejar el diagrama por detrás del código): contradice la regla de CLAUDE.md de que el maestro manda.
