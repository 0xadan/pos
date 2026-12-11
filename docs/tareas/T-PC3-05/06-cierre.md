# Cierre — T-PC3-05 Validaciones al abrir el cobro

## Qué se hizo
- **Rubros por CUIT** (RF-54): tabla `cuit_rubro` y pantalla de rubros en Configuración → CUITs, con PIN del Dueño. Un CUIT sin filas factura todos los rubros y Configuración lo avisa. No se puede guardar un CUIT sin rubros (`rubros_vacios`). Los rubros dados de baja no cuentan (D1).
- **Preselección y aviso de cuenta** (RF-54, RN-16, CP-28): el modal de cobro elige la primera cuenta cuyo CUIT factura todos los rubros de la venta. Si el operador elige otra, aviso con «Cobrar igual» y «Elegir otra cuenta». Confirmar deja rastro `RUBRO_CONFIRMADO` en la auditoría, sin PIN.
- **Confirmación por cuenta o CUIT, no global** (F2/C5/P2): la confirmación vale solo para las cuentas de los tramos y para el CUIT de la `C`, nunca para todos los comprobantes.
- **`C` con aviso de CUIT**: efectivo o fiado con `C` avisa si el CUIT no factura algún rubro (`rubro_no_habilitado_c`). Sin preselección por rubro (M2, desvío aceptado en ADR 0041).
- **DNI, CUIT o CUIL desde el tope** (RN-09, CP-08): el tope se compara por comprobante con `>=`. Al llegar, el modal pide documento y condición IVA antes de cobrar. Tope 0 = sin tope. El tope se congela en la venta la primera vez que se abre un cobro con comprobante (dec. 12), así el worker verifica contra el mismo valor que validó la caja.
- **Receptor en la venta** (RN-11): el receptor se guarda en la venta al abrir el cobro y se copia al comprobante al crearlo. Reabrir el cobro lo pisa en `EnCurso`; en `EsperandoPago` solo se acepta un valor nuevo o el mismo (`receptor_fijado`).
- **Condiciones IVA sin ARCA al abrir**: caché persistida (`arca_condicion_iva`) con respaldo fijo {1, 4, 5, 6}. Se refresca con `FEParamGetCondicionIvaReceptor` como máximo una vez por día, después de emitir, en gorutina propia con timeout de 10 s. Si falla, queda lo guardado.
- **Migración 0021** (solo hacia adelante): `cuit_rubro`, `arca_condicion_iva` y las columnas del receptor y del tope en `venta`, con triggers.
- **Pantalla**: `ModalCobro` (aviso, bloque de documento) y `RubrosCuit.svelte`. Sin teclas nuevas: el lector se ignora en esos campos con sonido de error (RN-15).
- **Documentación**: ADR 0041, propuesta 0030, línea de Reglas y de Red en `CLAUDE.md`, entrada de CHANGELOG.
- **Fuera de alcance de la tarea**: `Alt+W` (cobro de cuenta) sigue facturando a 99/"0"/5 sin validar rubros ni DNI. Ver «Riesgos».

## Resultados de la verificación (05-verificacion.md)
| Comando | Resultado |
| :--- | :--- |
| `make test` | Go: 79 paquetes ok · Vitest: 55 archivos, 1756/1756 · exit 0 |
| `make lint` | go vet, staticcheck, eslint 0 · svelte-check 0 errores · exit 0 |
| `make test-e2e` | 191 passed (13.0 min) · `validacion-cobro.spec.ts` 8/8 · exit 0 |
| `guardarrailes.py` | 73 archivos, 0 errores |
| `trazabilidad.py --tarea T-PC3-05` | 6/6 cubiertos: RN-09, RF-54, RN-11, RN-16, CP-08, CP-28 |

Revisión: ronda 1 (8 revisores) con correcciones; ronda 2 sin bloqueantes ni importantes abiertos. Mutación en sitio: los mutantes de tope congelado, receptor fijado y bordes del DNI mueren.

## Qué quedó fuera
- `Alt+W` (cobro de cuenta): no valida rubros ni pide DNI desde el tope (ADR 0041, decisión del Dueño).
- CUIT sugerido por margen del tope anual: T-PC3-09.
- Impresión del receptor en la factura: T-PC3-06.
- Notas de crédito: T-PC3-07.
- «A revisar» y alerta por falta de DNI: T-PC3-08.
- Cobros recibidos sin venta y su `rubro_id`: T-PC3-11.
- Carga de las actividades reales de cada CUIT: el Dueño, con el contador.
- Confirmación de la regla de condiciones 1, 4 y 6 (exigen CUIT) en homologación: T-PC3-10.

## Entrada de CHANGELOG
Ya está en `CHANGELOG.md` (sección «Agregado», encabezada «T-PC3-05: validaciones al abrir el cobro»).

## Riesgos para revisar
1. **`Alt+W` sin DNI desde el tope** (ADR 0041 punto 21): un cobro de cuenta igual o superior a $10.000.000 por transferencia, QR o tarjeta sale como Factura C a Consumidor Final sin identificar al cliente. Decisión del Dueño: tarea nueva o aceptar el riesgo. Está en `AUTONOMO.md` → «Para revisar».
2. **Regla de condiciones 1, 4 y 6 exigen CUIT**: está en el ADR 0041 como «a confirmar en homologación» (T-PC3-10). Si ARCA dice otra cosa, cambia el ADR.
3. **Rubros vacíos = factura todos** (hueco 2, provisorio): hasta que el Dueño cargue los rubros de cada CUIT, el filtro no filtra nada. Cargar los datos antes de usar varios CUIT.
4. **Comprobante no creado solo deja `Warn`** (F3, ADR 0041 punto 22): en el caso de defecto (comprobante sobre el tope sin receptor) no queda estado ni alerta en «A revisar». Lo cubre T-PC3-08.
5. **Precarga de CUIL como tipo 80** (F4, revisión fiscal, menor): un CUIL de 11 dígitos se precarga como CUIT (80), no como CUIL (86). Los datos de la revisión no registran corrección. Revisar antes de homologación.
6. **`C` sin preselección por rubro** (M2, desvío de RN-16): el aviso aparece recién cuando el backend contesta `rubro_no_habilitado_c`.
7. **`RUBRO_CONFIRMADO` se repite al reabrir** (M1): es rastro de más, aceptado.
8. **Refresco de condiciones tras emitir sin prueba propia** (03-implementacion): `Disparar` tiene pruebas, el cableado `facturar` → `Disparar` no. Es una línea.
9. **Menores de datos sin confirmar en la revisión**: sin índice `cuit_rubro(rubro_id)`, trigger `venta_receptor_forma` que no cubre `INSERT`, y `RubrosHabilitados` lee `ObtenerFiscal` fuera de la transacción. No constan correcciones en `04-revision.md`.
10. **Códigos de PIN**: el plan decía 401/403; la implementación usa 409 `pin_requerido` y 403 `pin_incorrecto` (como las rutas fiscales existentes). El ADR 0041 registra los códigos reales.
11. **Documento del cliente en claro en la base** (`venta.receptor_doc_nro`): necesario para facturar, y no va a logs ni auditoría (seguridad, BAJO).

## Pasos [Persona]
- Opcional, sin marca en el plan: con `make dev` en http://127.0.0.1:5173/, probar los tres puntos de «Criterio *Acepta*» de `05-verificacion.md` (aviso de rubro, tope de documento, lector en el campo de documento). Lo cubre el e2e; no es obligatorio.

## Mensaje de commit propuesto
```text
T-PC3-05: validaciones al abrir el cobro

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente (el orquestador lo hace con la aprobación del Dueño)
