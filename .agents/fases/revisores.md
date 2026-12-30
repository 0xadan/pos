# §6 y §7 — Revisores

Parte de `.agents/ORQUESTADOR.md`; los § son los de su índice. Se usa en F2 (revisores previstos y riesgo) y en F4.

## 6. Matriz de revisores

`revisor-alcance` y `verificador` participan **siempre**. `disenador` (trabajo C, comparación lado a lado) participa siempre que el diff cambie algo visible en `frontend/src/`. Los demás, si el diff toca:

| Revisor | Rutas | O el contenido menciona |
| :--- | :--- | :--- |
| `revisor-dinero` | `internal/shared/dinero`, `internal/pos`, `internal/contabilidad`, `internal/pagos`, cálculos en `frontend/src/**` | importes, `Centavos`, `Milesimas`, redondeo, prorrateo, pesable, vuelto, recargo, descuento |
| `revisor-datos` | `backend/migrations/`, `**/sqlite*`, `**/repositorio*`, outbox, auditoría | `CREATE TABLE`, `INSERT`, `UPDATE`, transacciones, índices |
| `revisor-pagos` | `internal/pagos`, `internal/pos` (cobro), outbox | `INTENTO_COBRO`, `IntentoCobro`, `external_reference`, idempotencia, `PAGO`, terminal |
| `revisor-fiscal` | `internal/fiscal` | ARCA, CAE, comprobante, CUIT, NC, `CondicionIVAReceptorId` |
| `revisor-seguridad` | `internal/shared` (cripto, usuarios, logs, config), `cmd/server`, `scripts/` | secreto, token, clave, PIN, Argon2, AES, `slog`, `Listen`, auditoría |
| `revisor-caja` | `frontend/src/teclado`, vistas de caja, `config/atajos.json`, **cualquier `.svelte` o `app.css`** (diseño «POS desde cero») | atajos, modo, lector, modal, sonido, mensajes al usuario, clases, colores |
| `revisor-pruebas` | `internal/shared/dinero`, `internal/pagos`, `internal/fiscal`, cobro y estados en `internal/pos`, outbox, `backend/migrations/` | tarea de **riesgo alto** (ver abajo) |
| `revisor-rendimiento` | búsqueda del catálogo, consultas de informes, vista principal de caja | `SELECT` nuevo sobre tablas de registro, búsqueda, listados |

**Riesgo alto:** una tarea es de riesgo alto si toca dinero (`shared/dinero`, cálculos de cobro), cobros o pagos, fiscal, máquinas de estados, outbox, migraciones, cripto o secretos. En esas tareas `revisor-pruebas` participa siempre. Se anota `Riesgo: alto` en `ESTADO.md` al terminar F2.

`auditor-etapa`, `cajero-simulado` y `revisor-rendimiento` corren juntos **una vez por etapa**, en el flujo `cierre-etapa`: no frenan cada tarea. Para revisar una parte suelta, flujo `auditar`.

Ante la duda, se incluye el revisor: una revisión de más es barata; un error de dinero o fiscal no.

## 7. Formato de hallazgos

En `.agents/plantillas/hallazgos.md` (archivo corto aparte: los revisores leen solo eso, no este protocolo).
