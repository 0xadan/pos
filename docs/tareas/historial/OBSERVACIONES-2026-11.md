# Observaciones del análisis de los documentos (27/11/2026)

Revisión de `CLAUDE.md`, `docs/PLAN_IMPLEMENTACION.md` y el documento maestro v3.3 hecha al armar el kit. **No se cambió ningún documento.** Cada punto se puede convertir en propuesta con el comando `proponer-cambio`, o resolver en la tarea indicada (el `analista-requisitos` los va a volver a marcar como huecos).

## Urgente (fuera del sistema)
1. **Pendiente 8 / RN-11:** ARCA rechaza los `FECAESolicitar` sin `CondicionIVAReceptorId` desde el **01/12/2026** (en 4 días). Verificar que el sistema que factura hoy ya lo envía.

## Huecos en el plan
2. **Pantallas del importador y de la revisión de IA sin tarea.** T-PC1-06 y T-PC1-07 son anteriores al frontend (T-PC1-08), pero el inventario (11) tiene la pantalla "Importador" en PC-1 y RF-62 pide revisar las sugerencias antes de guardar. Opciones: (a) en T-PC1-06/07 solo API + un comando de consola para la revisión, y sumar la pantalla a T-PC1-20; (b) agregar una tarea "Pantalla de importación" después de T-PC1-08.
3. **Pantalla de proveedores sin tarea explícita.** T-PC1-05 hace el ABM por API; la pantalla "Proveedores y compras" podría ir en T-PC1-21. Conviene escribirlo.
4. **Impresora antes de tenerla.** T-PC1-16 (CP-04: "se abre el cajón") va antes de T-PC1-17 (puerto `Impresora`). Propuesta: definir el puerto `Impresora` con su adaptador falso en T-PC1-16 y dejar el adaptador ESC/POS real para T-PC1-17.
5. **`make test-e2e`** figura en `CLAUDE.md` pero no en la lista de objetivos de T-PC1-01; solo puede existir desde T-PC1-08. Aclararlo en T-PC1-08 (el verificador lo marca "no aplica aún" hasta entonces).

## Definiciones que faltan en el documento maestro
6. **Gastos:** RN-22 resta "gastos" y `MOVIMIENTO_CAJA` tiene tipo `GASTO`, pero no hay tecla, RF ni tarea para registrarlos en PC-1.
7. **Devolución de seña o envase (RF-35):** es un egreso, pero no está definido cómo se registra (¿línea negativa en una venta? ¿`MOVIMIENTO_CAJA`?).
8. **Bloqueo del PIN en PC-1:** RNF-04 dice "bloqueo tras 5 PIN fallidos", RF-26 lo ubica en PC-4. En PC-1 hay un solo usuario (el Dueño): si se bloquea, nadie puede autorizar. Recomendación: en PC-1 solo auditar los fallos, sin bloquear.
9. **Redondeo de efectivo en pago mixto (RF-40):** resuelto por la propuesta 0002 (aprobada 2026-11-29). El redondeo es del precio de venta calculado, hacia arriba; los cobros no se redondean, así que el pago mixto no tiene redondeo.
10. **Formato de importes:** el documento usa "$3.000" y "$1.250,50": definir si se muestran los `,00`. El signo "−" (U+2212) de "Redondeo −$30" no existe en PC858: en el ticket va "-".
11. **Formato de fechas en SQLite:** no está fijado (propuesta: texto RFC 3339 UTC). Decidir en T-PC1-03 con ADR.

## Dependencias que van a necesitar ADR (no están en el stack de `CLAUDE.md`)
12. Firma CMS/PKCS#7 del TRA de WSAA (PC-3): la biblioteca estándar de Go no la trae.
13. Codificación PC858 (impresora) y Windows-1252 (importador): `golang.org/x/text` o tablas propias.
14. Driver PostgreSQL para la migración opcional de T-PC1-27.

## Menores
15. El archivo subido se llama "v3.2" pero el contenido es la v3.3: al copiarlo a `docs/analisis-funcional.md` el nombre deja de importar.
16. Outbox: 7.2 no tiene columna de "tomado en" para el estado `EN_PROCESO`. Con un único proceso alcanza con devolver a `PENDIENTE` todo lo `EN_PROCESO` al arrancar (así lo explica la skill `outbox-idempotente`); si algún día hay más de un proceso, hará falta.
17. Las URLs de ARCA siguen bajo `afip.gov.ar`: verificarlas con `investigador-apis` al empezar PC-3.
