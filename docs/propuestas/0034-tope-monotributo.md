# Propuesta 0034 — Tope de monotributo: criterio del sugerido, CP-09 y reglas de medición

- Estado: **aprobada con cambio en (a) y aplicada (2026-12-12)**, maestro v3.7. Decisión delegada por el Dueño.
- **Decisión (a):** gana el criterio de 10.6 #4, que el Dueño confirmó el 2026-12-11 y que coincide con CP-09 («al 80% … sugiere otro»): un CUIT se usa hasta el 80 % y después se pasa al otro. Entre los CUIT debajo del 80 % se sugiere el más usado (en % de su tope); si ninguno está debajo del 80 %, el de más margen en centavos entre los amarillos; los rojos solo si no hay otro; fuera los ≥ 100 %, sin tope o con certificado vencido. Se cambió `ElegirSugerido` y `TestElegirSugerido`. (a bis) a (e): aprobados tal como están.
- Detectada en: T-PC3-09 (análisis, F2 y revisión F4). Implementada en ADR 0046.
- Sección del documento maestro: RF-11, RN-02, RN-16, RN-21, RF-70 (HU-21), CP-09, punto 10.6 #4

## Motivo
El maestro tiene tres contradicciones o huecos al definir el tope anual:

- **(a)** El punto 10.6 #4 dice «un CUIT se usa hasta acercarse a su tope y después se pasa al otro». RF-11 y RN-16 dicen «sugerir el CUIT con más margen». El plan implementó «más margen» (lo que se parece a RF-11 y RN-16) y no el criterio de 10.6 #4. Además, el criterio elegido se aparta del literal de «más margen» en dos puntos: el CUIT al 100 % o más queda excluido, y los CUIT en rojo (95 % o más) se postergan aunque tengan más margen en centavos que otro no rojo.
- **(b)** CP-09 se llama «Alerta 80 %» pero el dato de prueba es «CUIT al 79 %», que está debajo del umbral. Es un error de redacción.
- **(c)** RN-02 no dice si una factura en trámite (`PendienteCAE`) cuenta para la alerta, ni si una NC resta cuando su factura quedó fuera de la ventana.
- **(d)** RN-21 no nombra el alta y la edición de topes entre las acciones auditadas.
- **(e)** RF-70 / HU-21 no dicen cómo se mide el ritmo de la proyección ni cómo se cuentan los meses.

Lo que se implementó está en ADR 0046. Esta propuesta pide que el Dueño real confirme o corrija cada punto. Hasta entonces el CP-09 literal no se cierra.

## Texto actual
> **RF-11:** Calcular el **facturado** de cada CUIT en ventana móvil de 12 meses y alertar al 80% y 95% del tope anual; sugerir el CUIT con más margen. …
>
> **RN-02:** El facturado de cada CUIT se calcula sumando sus comprobantes (Facturas − NC) de los últimos 12 meses. Umbrales: 80% alerta amarilla, 95% alerta roja. Los topes se cargan con fecha de vigencia (ARCA los actualiza dos veces al año). El sistema sugiere pero nunca cambia de CUIT por sí solo.
>
> **10.6 #4:** … Un CUIT se usa hasta acercarse a su tope y después se pasa al otro (RN-02, T-PC3-09).
>
> **CP-09:** Alerta 80% de tope anual | CUIT al 79% en 12 meses | Alerta amarilla; no cambia de CUIT solo; sugiere otro. | Positivo |
>
> **RN-21:** (lista de acciones auditadas; no menciona alta ni edición de topes).
>
> **RF-70 / HU-21:** (proyección y recordatorio de recategorización; no define cómo se mide el ritmo).

## Texto propuesto
> **(a) Criterio del CUIT sugerido (RF-11, RN-16, 10.6 #4).** Propuesta: el sugerido es el CUIT apto con **más margen hasta su tope**, medido en centavos entre topes distintos. Quedan fuera los CUIT al 100 % o más. Los CUIT en rojo (95 % o más) solo se sugieren si no hay otro. Se elimina «se usa hasta acercarse al tope y después se pasa al otro» de 10.6 #4. **Lo que se implementó se aparta del literal «más margen» en esos dos puntos (excluir al ≥ 100 %; postergar los rojos aunque tengan más margen en centavos).** El Dueño real decide si lo acepta o si el sugerido sigue el margen literal.
>
> **(a bis) Preselección en el cobro (RN-16).** El CUIT sugerido gana a una cuenta integrada de otro CUIT: se preselecciona una cuenta apta de ese CUIT antes que la integrada de otro. Nunca se preselecciona una cuenta no apta, y el CUIT sugerido no se preselecciona si ninguna de sus cuentas es apta.
>
> **(b) CP-09.** Cambiar «CUIT al 79%» por «CUIT al 80%». El CP-09 literal no se cierra hasta que el Dueño real apruebe esta propuesta.
>
> **(c) RN-02.** Agregar: «El facturado oficial suma facturas con CAE (y las NC con CAE, solo si su factura está en la ventana). La alerta y el sugerido cuentan además las facturas en trámite (`PendienteCAE`), para avisar antes; el número de facturado que se muestra no las incluye. Una NC pendiente no resta hasta tener CAE.»
>
> **(d) RN-21.** Agregar a las acciones auditadas: «Alta y edición de un tope de monotributo (`CONFIGURACION_CAMBIADA`, con PIN del Dueño).»
>
> **(e) RF-70 / HU-21.** Agregar: «El ritmo es el facturado de la ventana dividido por los días desde la primera factura de la ventana hasta hoy (como mucho, los días de la ventana); el mes son 30 días. Se rotula como estimación; si el operador alterna CUIT, el ritmo de cada uno no predice el futuro.»

## Impacto
- Requisitos / CP: RF-11, RN-02, RN-16, RN-21, RF-70 (HU-21), CP-09, 10.6 #4. CP-28 no cambia.
- Tareas del plan: T-PC3-09 (cerrada con esta propuesta pendiente). T-PC4-02 (limitar `GET /api/fiscal/tope` por rol) y T-PC5-08 (reutiliza `ResumenTopes`) no cambian.
- Código ya hecho: ADR 0046; `fiscal/dominio/tope.go` (`ElegirSugerido`, `EstadoTope`, `ProyeccionTope`, `Recordatorio`); `fiscal/servicio/tope.go`; `frontend/src/lib/cobro.ts` (`preseleccionarCuenta`); `TopeAnual.svelte`, `AvisoTope.svelte`. Si el Dueño elige el margen literal o cambia el 95 %, hay que tocar `ElegirSugerido` y las pruebas `TestElegirSugerido`.

## Alternativas
- Mantener el criterio de 10.6 #4 («usar el CUIT hasta el 80 %»): descartado en la tarea porque contradice RF-11 («más margen») y RN-16; el Dueño puede reabrirlo.
- Sugerido con margen literal (sin excluir ≥ 100 % ni postergar rojos): más simple, pero puede sugerir un CUIT ya pasado del tope o uno en rojo cuando hay otro con más margen en centavos.
- No medir en trámite en la alerta (solo CAE): la alerta llega tarde; se descarta por lado seguro.
