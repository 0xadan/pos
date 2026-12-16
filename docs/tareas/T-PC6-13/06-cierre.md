# Cierre — T-PC6-13 Pendientes menores de PC-3, PC-4 y PC-5

Mensaje de commit:
```text
T-PC6-13: pendientes menores de PC-3, PC-4 y PC-5 (cierre)

Quitar fondo solo para el Dueño, con tope diario en config/ia.json.
Conciliación con doble_comprobante y cuit_distinto; costo estimado de
RN-17 redondeado hacia arriba (ADR 0055 Precisión); Drive sin sha256
no se da por bueno; más vendidos cada hora; cartel y publicación con
el mismo último día. Documentación y auditorías PC-2 a PC-5 al día.
```

## Qué se hizo (F6, solo documentación)
- **CHANGELOG:** entrada T-PC6-13 en «Sin publicar / Cambiado», en rioplatense y para el Dueño.
- **ADR 0055:** sección «Precisión»: `dinero.CostoEstimado` redondea hacia arriba (excepción a «mitad lejos de cero»). Decisión del Dueño delegado.
- **ADR 0034:** `Point.Devolver` anotado como reservado (PC-2 H5). **ADR 0039:** encabezado de pendiente resuelto por ADR 0045. **ADR 0047:** D5 cubierta (PC-3 H10).
- **CLAUDE.md:** línea de Dinero (costo estimado hacia arriba, ADR 0055); cola de ARCA por CUIT + PV + tipo (ADR 0039); «Red» con la espera de 429 acotada a 2–120 s (ADR 0031, sin cambiar la regla). `AGENTS.md` y la copia del plugin regenerados con `generar.py`.
- **Propuesta 0041** (`docs/propuestas/0041-modelo-quitar-fondo-y-operador.md`, estado propuesta, delegable): `foto_quitar_fondo_uso` y `dispositivo.operador_usuario_id` para 7.2. El maestro no se tocó.
- **Skill `arca-wsfev1`** y `docs/tareas/T-PC4-04/02-plan.md`: ya estaban al día en el contrato; la skill se corrigió por la cola.
- **T-PC5-10/02-plan.md:** sacado `envia_costos` de la fila de `GET /estado`. **T-PC5-05/02-plan.md:** creado a partir del código (visor).
- **Scripts de persona:** `docs/tareas/T-PC2-02/*.py` movidos a `scripts/persona/` (PC-2 H6), con sus citas actualizadas.
- **FRONTEND-PENDIENTE:** T-PC5-04 (Quitar fondo solo Dueño, 403 y 429) y T-PC5-08 (etiquetas `doble_comprobante` y `cuit_distinto`).
- **docs/ideas.md:** «Quitar fondo» marcada como hecha; nueva idea del pool de lectura de `ofertas.Activar`.
- **Auditorías** PC-2, PC-3, PC-4 y PC-5: cada hallazgo de la tarea marcado como corregido, descartado o diferido, con su motivo (ver tabla abajo).

### Estado de los hallazgos
| Auditoría | Corregidos | Descartados | Diferidos o parciales |
| :--- | :--- | :--- | :--- |
| PC-2 | H4, H5, H6, H8, H11 | H3 | H16 |
| PC-3 | H4 a H10 (H12 descartado) y H13 casi todo | H12 | arrastres H16 de PC-2 |
| PC-4 | H6, H7, H8, H10, H11 | H13 (partición) | H12 parcial (b al Dueño); H9 ya estaba marcado |
| PC-5 | H4, H5, H6, H7, H8, H10, H18, H19 a–d, H20 | H12, H19 e–f | H9 parcial (ver «Fuera»), H13 parcial, H22 a e2e |

## Qué quedó fuera
- **Pantallas** (sin modo `diseno`/`frontend`): «Quitar fondo» oculto al Cajero, etiquetas de conciliación, `/visor-cliente` y las pantallas de PC-4/PC-5. Quedan en `FRONTEND-PENDIENTE.md`.
- **e2e y frontend:** PC-3 H15 (esperas fijas) y PC-5 H22 (intermitente); partición de `CajaPC.svelte` (PC-4 H13).
- **Particiones descartadas:** `contingencia.go`, `rentabilidad.go`, `boleta.go` (menos de 800 líneas); `importador.go`, `clientes.go`, `ticket.go` (después de la corrida; ver auditorías).
- **Datos sin propuesta:** `cobro_recibido.comision_real_centavos` (ADR 0055) y `merma_consumo` (T-PC5-07) no están en 7.2. Quedan anotados en la propuesta 0041 como pendientes aparte.
- **Dueño:** PC-4 H12b, PC-5 H13 (b y c) y PC-5 H17 (índices de conciliación, `ideas.md` R2).
- **Diferidos técnicos:** PC-2 H16 (`configQR` en dos sitios de `main.go`); `backups.Servicio.Sondear` se conserva (12 pruebas).

## Lo que no pude verificar
- **No corrí `make test`, `make lint` ni `make test-e2e` en esta fase.** Es solo documentación; el código lo cerraron F3 a F5. Antes del cierre hay que correrlos, incluidas las condiciones de la Parada 1: CP-66, CP-67, CP-58 y CP-61 no pueden cambiar más de 1 centavo en el borde.
- **Guardarraíles:** dan 2 errores, `0047_pedidos_proveedor.sql` y `0048_entorno_arca.sql`. Son de la base, no de esta tarea: la rama está 57 commits atrás de `main` (merge-base `8d94901`, no `605c659` como dice ESTADO). Un aviso en `gemini/enviar_test.go:80` menciona un secreto en un log de prueba; hay que revisarlo.
- **Trazabilidad:** `trazabilidad.py --tarea T-PC6-13` reporta «0/0». No lo investigué; la tarea no tiene escenarios propios en este cierre, pero conviene confirmarlo antes del commit.

## Hallazgos para el orquestador (no resueltos acá)
1. **Colisión de migraciones:** `main` ya tiene `0047_pedidos_proveedor.sql` y `0048_entorno_arca.sql`. Al rebasar, la migración de esta tarea toma el siguiente número libre (con `scripts/agentes/reservar.py`) y hay que actualizar `esquema_test.go`, `pendientes_menores_test.go` y la propuesta 0041. Esto no lo toqué (es código).
2. **El plan decía que lo demás ya estaba en 7.2** (propuesta 0036/0038). Verifiqué: `comision_real_centavos` aparece solo en `PAGO` y `merma_consumo` no existe en el maestro. Por eso PC-5 H9 quedó parcial, no corregido.

## Entrada de CHANGELOG
```markdown
- T-PC6-13: pendientes menores de PC-3, PC-4 y PC-5 (por dentro). «Quitar fondo» es solo del Dueño y tiene tope diario (`foto_quitar_fondo_por_dia` en `config/ia.json`, 30 por defecto). La conciliación marca pagos con dos comprobantes y comprobantes de otro CUIT. El costo estimado redondea hacia arriba: la rentabilidad puede mostrar hasta 1 centavo más en el borde. Más vendidos se recalcula cada hora. Cartel y publicación muestran el mismo último día.
```

## Resumen para el Dueño
- Lo que cambia para vos: «Quitar fondo» lo puede pedir solo el Dueño y tiene tope diario (30 por defecto, ajustable en `config/ia.json`). La conciliación del contador te avisa también de los pagos con dos facturas y de las facturas de otro CUIT. Los costos estimados redondean hacia arriba, igual que los pisos de las ofertas.
- Lo que no cambia: la caja, los cobros y la impresión.
- Te pido decidir: la propuesta 0041 (delegable) y si los dos datos fuera de 7.2 (comisión real de cobros recibidos y mermas) se proponen aparte.

## Pasos [Persona]
- Ninguno nuevo en esta tarea. Las pantallas de «Quitar fondo» para el Cajero y de conciliación quedan en `FRONTEND-PENDIENTE.md` hasta `modo: diseno`.

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente (no se hizo commit en F6; lo hace el orquestador).
