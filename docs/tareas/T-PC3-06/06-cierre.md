# Cierre — T-PC3-06 Factura impresa y entrega digital

## Qué se hizo
- **Factura impresa** (RF-55, 11.1): después del ticket, una Factura C por cada pago digital con CAE, cada una con su corte. Un solo trabajo en la impresora, sin pulso de cajón. Si el CAE no llega, el ticket sale con la leyenda «Comprobante en trámite».
- **Espera del CAE: 10 s** (`EsperaCAE`) desde la confirmación. Solo espera si la facturación no está resuelta y no hay un error previo (`ConError`). Incluye la serie ocupada por un incierto o un incidente.
- **Plazos de ARCA** (decisión del Dueño, 2026-12-11): `FECAESolicitar` corta a los 8 s; `Emitir` completo a los 9 s, incluido el TA de WSAA, que si tarda se guarda en segundo plano. Vencido con número guardado = incierto, y se consulta `FECompConsultar` antes de reintentar. Detalle en ADR 0043 y ADR 0038/0039 (sin cambiarlos).
- **Orden de publicación** cajón → facturación → ticket (repartidor). El cajón ya no queda detrás de ARCA.
- **Reimpresión** (`P` y `Alt+T`): el ticket con «REIMPRESIÓN» incluye las facturas con CAE, sin espera. `Alt+T` imprime una factura sola. Audita `TICKET_REIMPRESO` sin PIN (RN-21).
- **Entrega** (`entrega`: `IMPRESO`, `DIGITAL`, `RECHAZADO`): sin tabla nueva. La impresión automática y `P` marcan `IMPRESO` solo si está vacía; los botones de `Alt+T` y la API sobrescriben. Migraciones 0023 (trigger de entrega) y 0024 (índice por venta, trigger de alta); 0019 intacta.
- **QR nativo** `GS ( k` (modelo 2, módulo 5, corrección M) con la URL de ARCA y el JSON v1 en base64. Si falta un dato, no hay QR. `GS v 0` no se implementa.
- **WhatsApp** (`wa.me`): texto con tipo, PV-número, fecha, monto, CAE, vencimiento, razón social y el enlace del QR. Solo con teléfono; sin teléfono el botón queda deshabilitado. Nunca se envía solo. Al abrir el enlace queda `DIGITAL`.
- **Pantalla** `Alt+T`: lista de facturas con estado de entrega y tres botones (Imprimir factura, Enviar por WhatsApp, No la quiere). Campo Teléfono. Etiqueta «Abierta en WhatsApp». Sin teclas nuevas.
- **API**: `GET /api/fiscal/comprobantes?venta_id=`, `PUT /api/fiscal/comprobantes/{id}/entrega`, `POST /api/ventas/{id}/comprobantes/{cid}/imprimir`.
- **Documentación**: ADR 0043, entrada de CHANGELOG, sección Hardware y plazos en Stack de `CLAUDE.md`, notas en `AUTONOMO.md`, y dos skills (`arca-wsfev1`, `escpos-tm-t20`) alineadas con la decisión. `AGENTS.md` y los plugins regenerados con `generar.py`.

## Archivos principales
- Backend: `backend/migrations/0023_entrega_comprobante.sql`, `0024_comprobante_fiscal_venta.sql`; `backend/internal/fiscal/` (dominio `entrega.go`, `qr.go`; servicio `entrega.go`, `emision.go`, `ta.go`, `wsfe.go`; adaptadores `sqlite/comprobantes.go`, `http/comprobantes.go`, `wsfe/cliente.go`); `backend/internal/hardware/` (dominio `factura.go`, `escpos.go`, `ticket.go`; servicio `manejadores.go`, `puertos.go`; adaptadores `fiscal/fuente.go`); `backend/internal/pos/` (servicio `eventos.go`, `repartidor.go`, `reimpresion.go`; adaptadores `fiscal/`, `http/`); `backend/internal/shared/outbox/outbox.go`; `backend/cmd/server/main.go`.
- Golden: `testdata/escpos/factura-c-*`, `ticket-en-tramite.*`, `venta-ticket-y-facturas-42.*`, `venta-reimpresion-y-factura-42.*`.
- Frontend: `frontend/src/lib/whatsapp.ts`, `vigencia.ts`, `comprobantesApi.ts`; `frontend/src/components/ComprobantesVenta.svelte`, `ModalConsultarVentas.svelte`; e2e `frontend/e2e/consultar-ventas-factura.spec.ts`.
- Docs: `docs/decisiones/0043-factura-impresa-entrega.md`, `CHANGELOG.md`, `CLAUDE.md`, `docs/tareas/AUTONOMO.md`.

## Pruebas
| Comando | Resultado |
| :--- | :--- |
| `make test` | Go: 80 paquetes ok, 0 FAIL · Vitest: 59 archivos, 1809 pruebas ok |
| `make lint` | go vet, staticcheck, eslint, svelte-check: 0 errores |
| `make test-e2e` | 200 passed, 0 failed, 0 flaky (12 min) |
| `trazabilidad.py --tarea T-PC3-06` | RF-55 (20 archivos) y RN-13 (35 archivos): 2/2 |
| `guardarrailes.py --base 023d059` | 1 error de falso positivo: la propuesta 0031 aprobada (commit `2968c1a`). Con `POS_DOC_APROBADO=1`, 0 errores |

- Revisión F4: tres rondas. Ronda 1 (8 revisores) y ronda 2 con las correcciones; ronda 3 cerró el TA en plazo, la serie ocupada y el snapshot único. Mutación en sitio: en la ronda 2 sobrevivieron 15 de 45; la ronda 3 agregó pruebas para esos casos, pero no se volvió a correr la mutación completa. Ver `04-revision*.md`.
- Sin ARCA producción, sin Mercado Pago real, sin impresora real (grep de `servicios1.afip`, `api.mercadopago.com`, `/dev/epson`, `/dev/usb` en las pruebas nuevas: sin coincidencias).

## Desvíos respecto del plan
1. **Timeout de `FECAESolicitar` 8 s** (decisión del Dueño), no los 10 s del plan: ARCA e impresión comparten worker.
2. **TA de WSAA en segundo plano** (ronda 3): el pedido y el guardado corren con contexto desligado; el llamador espera hasta su plazo. No estaba en el plan.
3. **Tope propio de la espera** en `hardware/servicio` (`maxEsperaCAE` = 10 s): hardware no importa `pos`. Se pierde al reiniciar; manda `espera_cae_hasta`.
4. **Reimpresión**: el manejador pasa `facturacion_evento_id = 0` y consulta la fuente siempre que esté configurada.
5. **`ConError`**: además de las fallas del evento, cuenta la serie ocupada (otro comprobante con número, sin CAE, `intentos > 0`).
6. **`Factura(ctx, id)`** falla si el comprobante es de un cobro de cuenta: fuera de alcance (ver Pendientes).
7. **Prueba punta a punta en `cmd/server`** no escrita: la cubre el e2e `consultar-ventas-factura.spec.ts`.
8. **`ConGancho`** (solo pruebas) en la fuente: cierra la facturación entre las dos lecturas para probar el snapshot único de forma determinista.
9. **Correcciones de pruebas existentes**: `VenceLaEspera` sin el `\n` (el codificador PC858 lo saca como `?`); `fuente_test` agrega `procesado_en` (el CHECK de `outbox` lo exige). Texto «Enviada» pasa a «Abierta en WhatsApp» en las pruebas que lo citaban.
10. **Vitest no prueba el clic de «Reintentar»**: Vitest corre en `node` sin DOM. Lo cubre el e2e.

## Qué quedó fuera
- **Notas de crédito** (`TipoCbte` 11 fijo hasta T-PC3-07).
- **Factura del cobro de cuenta `Alt+W` (CP-47)**: no sale ni se envía; no tiene tarea. Necesita propuesta del Dueño.
- **Factura tardía**: si el CAE llega después de la espera, no sale sola; se imprime desde `Alt+T`.
- **Visor del cliente** (PC-5) y avisos nuevos en caja al obtener el CAE (decisión 9).
- **Reintentos, contingencia y destrabar series** (T-PC3-08).
- **Botón de cobros recibidos** (T-PC3-11).
- **`GS v 0`** (QR como imagen).
- **Envío automático por WhatsApp** (S9).

## Riesgos y pendientes
- **Doble impresión** si el proceso se reinicia entre imprimir y cerrar el evento (al menos una vez, ADR 0018).
- **Plazo por `Emitir`**: con dos pagos digitales, el ticket puede salir unos 17 s después (dentro de RN-13).
- **Candado de la serie** mientras el TA de WSAA no llega: hasta 15 s con WSAA caído.
- **`url_qr` con el documento del receptor** viaja en el texto de WhatsApp (decisión 1 del Dueño; alternativa: sacar el enlace).
- **Concepto «Según ticket Nº N»**: a confirmar con el contador.
- **11.1 pide domicilio, Ingresos Brutos e inicio de actividades**: si faltan, la línea se omite.
- **QR sin escanear en papel real** ([Persona] recomendado antes de producción).
- **Menores abiertos** (no bloquean, en `AUTONOMO.md` "Para revisar"): «Entregada: —»; índice de `outbox` por `evento`; prueba de cola sin política; `ConError` con `intentos = 0` y `ultimo_error`; `continue` equivalente; red que vence antes de salir = incierto con un `FECompConsultar` de más.
- **Guardarraíles**: el falso positivo de la propuesta 0031 lo confirma el Dueño.
- **Validación en homologación** (T-PC3-10): CP-23 real contra `wswhomo`, formato del QR vigente de ARCA y los supuestos de `FECompConsultar` (ADR 0039).

## Entrada de CHANGELOG
```markdown
- T-PC3-06: **factura impresa y entrega digital**. Cuando una venta se cobra con transferencia, QR o tarjeta, la impresora saca primero el ticket de siempre y después una Factura C por cada pago digital, cada una con su corte. ...
```
(Entrada completa en `CHANGELOG.md`, sección Agregado de «Sin publicar».)

## Mensaje de commit propuesto
```text
T-PC3-06: factura impresa y entrega digital
```

## Pasos [Persona]
1. `make dev` (adaptadores falsos): vender con transferencia y cliente identificado (DNI o CUIT). Revisar en `<POS_DIR_DATOS>/impresora-falsa.bin` (en dev, `./.dev-data`) que salen ticket y Factura C, con su corte y sin pulso de cajón.
2. En la venta, abrir `Alt+T` y elegir «Enviar por WhatsApp». Se abre `wa.me` con texto que trae el enlace del QR, tipo, PV-número, fecha, monto, CAE y vencimiento. No se envía solo. La entrega queda «Abierta en WhatsApp» (`digital`). Con impresión, queda «Impresa».
3. **Recomendado antes de producción:** con la TM-T20II real, escanear con el celular la factura impresa. Si el símbolo no entra, se omite sin error.
4. **Pendiente del Dueño:** propuesta para la factura del cobro de cuenta `Alt+W` (CP-47) y confirmación del concepto «Según ticket Nº N» con el contador.

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente (no se commitea en F6; lo hace el orquestador tras la aprobación de la Parada de cierre)
