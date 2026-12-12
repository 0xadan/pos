# Verificación — T-PC3-06 Factura impresa y entrega digital

Commit base: `023d059` · Verificado sobre: `1d07fa0` (árbol limpio, rama `tarea/T-PC3-06`) · Fecha: 2026-12-11

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 80 paquetes ok, 0 FAIL · Vitest: 59 archivos, 1809 pruebas ok · medir-ram y instalacion_test ok · EXIT 0 |
| `make lint` | ✅ go vet (con y sin `e2e`), staticcheck, build sin CGO, eslint, svelte-check 679 archivos, 0 errores, 0 avisos · EXIT 0 |
| `make test-e2e` (completo) | ✅ 200 passed, 0 failed, 0 skipped, 0 flaky · 12m17s · EXIT 0 |
| `guardarrailes.py --base 023d059` | ❌ 1 error, sin aprobación: `docs/analisis-funcional.md` (commit `2968c1a`). Es la propuesta 0031 aprobada y aplicada (v3.6). Con `POS_DOC_APROBADO=1`: ✅ 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-PC3-06` | ✅ RF-55 (20 archivos), RN-13 (35 archivos). Cubiertos 2/2 |

Trazabilidad de CP (pedido puntual, el script solo lista RF/RN del plan):
- CP-23: citado en `backend/internal/fiscal/dominio/qr_test.go` (`TestURLQR`, tabla de receptores). La prueba real de `CondicionIVAReceptorId` contra homologación queda en T-PC3-10.
- CP-47: sin prueba de esta tarea. No está en el *Acepta* de T-PC3-06. Lo citan otros tests (`contabilidad/*`, `fiscal/servicio/facturacion_cobro_cc_receptor_test.go`). AUTONOMO marca la factura del cobro de cuenta como hueco sin tarea: no lo verifiqué.

## Definición de terminado (`checklist/terminado.md` + maestro §12)
Requisitos
- [x] Descripción y *Acepta*: golden Factura C en `testdata/escpos/factura-c-*.bin|.txt` (cubiertos por `make test`); envío `wa.me` en `frontend/src/lib/whatsapp.test.ts`.
- [ ] Escenarios Gherkin de la etapa: no re-verificados en F5 (la revisión F4 está en `04-revision*.md`).
- [x] Cada RF/CP de la tarea con prueba que cita su ID: RF-55 y RN-13 (trazabilidad 2/2).

Pruebas
- [x] Dominio de tabla: `backend/internal/fiscal/dominio/qr_test.go`, `backend/migrations/entrega_comprobante_test.go`.
- [x] Adaptador falso de impresora: `impresora-falsa.bin` y golden (sin impresora real).
- [x] Revisor de pruebas en riesgo alto: `04-revision-pruebas-r2.md`.
- [x] `make test`, `make lint`, `make test-e2e` en verde (tabla de arriba).
- [x] Sin ARCA producción, MP real ni impresora real: grep sin coincidencias (`servicios1.afip`, `api.mercadopago.com`, `/dev/epson`, `/dev/usb`) en los tests nuevos.

Reglas
- [x] Centavos, redondeo y cobros: revisión F4 `04-revision-dinero.md` (ronda 3). Sin re-prueba en F5.
- [x] Idempotencia y outbox: revisiones F4 `04-revision-pagos*.md` y `04-revision-fiscal-r2.md`.
- [ ] Funciona sin internet: N/A. La entrega depende de ARCA e impresora; el ticket PC-1 no cambió.
- [x] RN-21: `TICKET_REIMPRESO` en `backend/cmd/server/rn21_test.go`.
- [x] Tablas de registro de solo agregado: `entrega` se sobrescribe (migración `0023`, trigger que no deja volver a NULL). `0019` intacta.
- [x] Backend solo en loopback: `backend/internal/shared/config/config.go` (`127.0.0.1:7070`).
- [x] Sin secretos en diff ni en tests (grep de claves/tokens sin coincidencias).
- [x] `guardarrailes.py` sin errores con la aprobación de la 0031 (ver arriba).

Documentación
- [x] Atajos y `H`: sin teclas nuevas (`config/atajos.json` sin cambios en el diff).
- [ ] `CHANGELOG.md`: sin entrada de T-PC3-06 (**falta F6**).
- [ ] ADR 0043: no existe `docs/decisiones/0043-*` (**falta F6**).
- [ ] `CLAUDE.md` sección Hardware: sin cambios (**falta F6**).
- [ ] Notas de `docs/tareas/AUTONOMO.md`: T-PC3-06 solo figura en "Para revisar" de la Parada 1. Faltan la enmienda 8, el desvío 5 y el [Persona] del QR en "Para el Dueño" (**falta F6**).
- [ ] Roles y skills de `.agents/` consistentes con ADR 0043: no revisado (depende del ADR).
- [x] Maestro: único cambio es `2968c1a` (propuesta 0031 aprobada, commit aparte).
- [ ] Registro `docs/tareas/T-PC3-06/` completo: falta `06-cierre.md` (F7). Este `05-verificacion.md` cierra F5.

## Criterio *Acepta* — prueba manual para el Dueño
1. En la PC de desarrollo: `make dev` y abrir `http://127.0.0.1:5173/`.
2. Vender un ítem, cobrar con transferencia con cliente identificado (DNI o CUIT).
   Debería ver: ticket primero, luego la Factura C con su corte; sin pulso de cajón. Todo en `<POS_DIR_DATOS>/impresora-falsa.bin` (en dev, `./.dev-data`).
3. En la venta, abrir `Alt+T` y elegir "Enviar por WhatsApp".
   Debería ver: se abre `wa.me` con texto que trae el enlace del QR de ARCA, tipo, PV-número, fecha, monto, CAE y vencimiento. No se envía solo.
4. Confirmar que el estado de entrega cambió: `impreso` al imprimir bien, `digital` al abrir `wa.me`.

## [Persona] pendiente (no bloquea F5)
- Escanear con celular el QR impreso en la TM-T20II (recomendado antes de producción; si el símbolo no entra, se omite sin error).
- Confirmar el tamaño y nivel de corrección del QR nativo (`GS ( k`) en el modelo real.

## Veredicto
**NO LISTO** (solo faltan entregables de F6; las pruebas y el lint están en verde).
Falta para F6: ADR 0043, entrada en `CHANGELOG.md`, sección Hardware de `CLAUDE.md`, notas de `AUTONOMO.md`. Después de F6: `06-cierre.md` (F7).
Pendiente del Dueño: confirmar el falso positivo de guardarraíles (propuesta 0031 en el rango de la rama) y decidir si CP-47 (factura del cobro de cuenta) queda fuera de alcance.
