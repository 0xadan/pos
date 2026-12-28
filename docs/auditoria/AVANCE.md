# Avance de la corrección de la auditoría del 2026-12-26

**Próximo paso:** **`-race` de cuatro paquetes, de noche y una sola vez** (`fiscal/servicio`, `pos/servicio`, `pos/adaptadores/http`, `pagos/servicio`; la Tanda 11 tocó cobros y fiscal, así que las corridas anteriores no valen): `cd backend && bash ../scripts/agentes/tmp-rapido.sh go test -race -timeout 360m ./internal/fiscal/servicio ./internal/pos/servicio ./internal/pos/adaptadores/http ./internal/pagos/servicio > <archivo> 2>&1`. Tarda 3 a 4 horas con la PC libre; **no usar `make test-race`** (su tope de 45 min los corta) y Go no escribe nada hasta que terminan los cuatro. Con eso la auditoría queda cerrada. **Quedó para después, por decisión del Dueño (2026-12-27):** la Tanda 12 (ADR 0139, seguimiento de un QR o Point «sin confirmar», a hacer **antes de cobrar con QR o Point integrados**; y las láminas al lienzo). La guía de ARCA a producción está en `docs/tareas/T-NUE-153/persona.md` (la hace el Dueño).

Este archivo es la memoria del trabajo entre chats. Lo que dice acá es lo que vale. **Tiene solo lo vigente.** La bitácora de las Tandas 1 a 10, el detalle de cada tanda, las decisiones ya contestadas y el plan de la Tanda 9 están en `AVANCE-HISTORIAL.md`: **no se lee al arrancar**; se busca ahí con `grep` cuando hace falta un dato puntual. El detalle de la revisión está en `REVISION.md`. Los informes (`INFORME_BACKEND.md`, `INFORME_UX.md`, `INFORME_FRONTEND.md`) tampoco se leen enteros: se busca el ID del hallazgo.

**Forma de trabajo (pedido del Dueño, 2026-12-26):** cada tanda en un chat nuevo, para ahorrar contexto. Al cerrar un chat se actualiza este archivo (corto) y se agrega la entrada de bitácora al final de `AVANCE-HISTORIAL.md`, sin leerlo entero. Se le propuso al Dueño, y falta que confirme: `-race` una sola vez al final y solo; la e2e completa solo en el cierre final; un revisor por tanda; probar `E2E_PARTES=5` con la máquina libre.

---

## 1. Estado

- Paso 0 (revisión de la auditoría) y Tandas 1 a 11 **cerradas** el 2026-12-27. El documento maestro está en **v3.42** (0162, 0163 y 0164 aplicadas).
- Commits locales **sin subir** (el Dueño los pidió): Tanda 9 en `437797db`, `7f676e24`, `0b1c36d9`, `d547aea5`, `a6b06152` (sobre `2df9d70e`); Tanda 10 en `d2be25a6` (backend), `2f92239c` (pantalla) y `e74e3269` (documentos), sobre `5ef965f7`; después, `234bf0f9` (este registro). Rama `frontend/desde-cero`.
- **Tanda 11:** tres commits locales sin subir (backend y guiones, pantalla, documentos), sobre `234bf0f9`.
- Suites al cerrar la Tanda 11: `make lint` limpio; `make test` entero; e2e completa, 1.081 pasan y 1 falla (el botón de «No es venta», corregido después); repetidas en verde las 5 specs afectadas (55 pasan) y `make test-frontend` (7.370). **La e2e completa no se repitió después de esa corrección.**
- Falta pasar al lienzo «POS desde cero» las láminas que cambian (las nombra cada propuesta: 0151, 0156 a 0161) y la de P-Productos de la 0150.
- Pendientes de backend anotados en `docs/tareas/BACKEND-PENDIENTE.md`: sacar el documento bajo el tope (0157), la duda antes de confirmar (0161-12), la clave de solicitud en el alta de producto, la merma y la oferta, y `pago_id` en la factura de un cobro recibido unido a la venta.

---

## 2. Tandas

| Tanda | Estado |
| :-- | :-- |
| 0 — Revisión de la auditoría | cerrada 2026-12-26 |
| 1 a 8.6 — Suites, precios, facturas, caja, backend medios, rendimiento, seguridad, UX y propuestas decididas | cerradas 2026-12-26 y 27 |
| 9 — Estructura | cerrada 2026-12-27 |
| 10 — Bajos | cerrada 2026-12-27 |
| 11 — Decisiones contestadas el 2026-12-27 (noche) | cerrada 2026-12-27 |
| 12 — ADR 0139 y láminas al lienzo | **para después** (decisión del Dueño) |
| Final — suites completas y guía de ARCA a producción | **pendiente**: falta solo `-race` de cuatro paquetes (de noche); la guía está escrita |

Qué se corrigió, qué quedó y con qué suites, tanda por tanda: `AVANCE-HISTORIAL.md`, sección 2 y «Bitácora».

---

## 3. Decisiones del Dueño

D1 a D19 están contestadas (el 2026-12-26 tomó las recomendadas; D19, opción A). La tabla con opciones y respuestas está en `AVANCE-HISTORIAL.md`, sección 3.

### Tanda 11 (2026-12-27): qué se hizo con lo que el Dueño contestó

El Dueño tomó todas las recomendadas. El detalle de cada arreglo, en la bitácora de `AVANCE-HISTORIAL.md`.

- **Hecho, plata:** D20 / N-08 (la factura de un cobro con devolución parcial sale por lo que quedó; también en el worker, el tope, Facturación pendiente y la conciliación), N-37 («No es venta» pide PIN si el cobro hace esperar a un pago), **N-42** (nuevo, del revisor: un cobro candidato de un pago que espera no se une solo a otro pago, de ninguna cuenta), T10-10 (reconectar Mercado Pago con otro usuario se frena con un pago tardío sin anotar), N-22 (el botón de cobrar dice el total con recargo; el backend ya lo anotaba así).
- **Hecho, seguridad y copias:** ADR 0138 opción A (firma Ed25519 de las actualizaciones; «paquete más viejo» por fecha de armado, confirmado por el Dueño; los cinco hallazgos del revisor corregidos), D13 (`gzip.BestSpeed` y tope de **30** copias locales, confirmado), B-009 (frase dos veces al actualizar sin frase cargada), B-041 (trabajo semanal de dependencias; `serde_json` 1.0.157, aprobado).
- **Hecho, pantalla:** U-084 («Crear producto» en «No hay resultados», solo el Dueño; 4 dígitos o más van a Código), texto de Emparejar y de Usuarios y PIN (D14; el PIN no pasa a 6 dígitos).
- **Hecho, documentos:** propuestas 0162, 0163 y 0164 aplicadas (v3.42); 0069 descartada (el lienzo aprobado conserva las dos pantallas); enmiendas a los ADR 0027, 0084 y 0114; runbook `actualizaciones-firmadas.md`.
- **Cerradas sin trabajo:** U-078, U-145, T10-3, T10-5, T10-8, T10-11, la contraseña de las copias en Hoy. **Para cuando se toque esa pantalla:** T10-4 (llaves de `features.json`), T10-6 (formatos).
- **Falta:** **N-41 / ADR 0139** (aceptado, opción B, 24 horas; sin programar) y **T10-7** (propuesta de diseño de los enlaces en Diagnóstico, sin escribir).

### ADR 0139: lo que falta antes de programarlo

- Comprobado en el sandbox el 2026-12-27 (está en el ADR): `GET /v1/orders?external_reference=…` devuelve las órdenes de QR; es el camino para los cobros sin orden conocida, en vez de `payments/search`.
- **Sin comprobar:** la orden **pagada** (qué `reference_id` y `paid_amount` trae). El simulador del conector no aprueba órdenes de QR: hay que escanear con el comprador de prueba desde la app de Mercado Pago o hacer un pago real chico. En la cuenta de prueba quedó la caja «Caja prueba 0139» (`CAJAPRUEBA0139`). Point, sin probar.
- Hay que **dibujar el aviso y sus botones en el lienzo** antes de programar.

### Sin contestar

- ADR 0138, pregunta 2: se tomó que los paquetes se arman **en la PC de desarrollo** (recomendado; el Dueño dijo «aprobá lo recomendado»). Si no es así, la clave privada va en la otra PC.
- Los trabajos semanales de dependencias van a avisar de `chrono` sin mantenimiento y de 5 versiones retiradas en el `Cargo.lock` de Tauri (advertencias, no vulnerabilidades).

**Para mostrarle al Dueño (textos y estados que ninguna lámina dibuja, hechos en la Tanda 10):** (1) «Esa cuenta tiene un pago sin anotar. Resolvelo primero.» al quitar Mercado Pago o dar de baja la cuenta. (2) «Mercado Pago no confirma ese pago: revisalo antes de anotarlo.» (3) Se fue «Tamaño de las cosas»: Gestión va siempre a 15 px (una PC que tenía «normal» o «grande» la ve un poco más chica). (4) En «Facturado afuera» el punto son miles. (5) Con el redondeo apagado, el alta rápida da el precio con centavos, igual que la ficha (antes subía al peso). (6) «Deshacer» de un ticket en espera descartado vence. (7) La última venta dice «cobrada en parte» cuando falta plata.

**Vistos de paso en la Tanda 10, sin arreglar:** `conciliacion-diseno.spec.ts` usa el mes fijo `2026-07`; `components/primeruso` no controla tamaño ni tipo del CSV; una oferta vencida deja editar los campos; `ErrorApi.reintentarEnSeg` se llena con cualquier 429; una subida a Drive cortada por un pánico queda «subiendo»; `saldo_centavos` no resta una nota de crédito en trámite; `.claude/worktrees/` no está en `.gitignore`; B-044 con el IVA marcado después de leer la boleta muestra un +21 % falso; F-036 con el Dueño sin verificar muestra el código de Drive; el texto de `ticket_modificado` dice «mientras autorizabas» también en un QR; el alta rápida rechaza un margen de más de 1000 %; el atajo del pánico de `ean.go` y `buscarFotos` no tiene prueba; `refacturable.go` repite una lectura por cada pago digital; F-049 falta en Clientes; un Point o un QR pasado a mano con Mercado Pago caído deja la cuenta sin poder darse de baja hasta que una consulta contesta (es lo que pide B-025, pero el mensaje no dice cuándo se destraba).

Las listas «Para mostrarle al Dueño» de las Tandas 4, 5 y 8.1 a 8.5 (agregados y estados que el lienzo no dibuja) están en `AVANCE-HISTORIAL.md`, sección 6.

---

## 4. Propuestas abiertas

- Ninguna espera al Dueño. 0162, 0163 y 0164 aplicadas (v3.42); 0069 descartada.
- **ADR 0138:** aceptado y programado. **ADR 0139:** aceptado, sin programar.
- Ya programadas o aplicadas: 0150, 0151, 0156 a 0161 (falta solo pasar sus láminas al lienzo). El detalle, en `AVANCE-HISTORIAL.md`, sección 4.

---

## 5. Hallazgos descartados en la revisión

| ID | Motivo |
| :-- | :-- |
| U-083 (lo central) | Falso: el Cierre Z guarda conteo, nota y lotes al ir a ver los tickets (`frontend/src/stores/conteoCierre.ts`, CP-45). Queda solo «hay que apretar `Z` otra vez», gravedad 1–2 |
| B-038 | Riesgo aceptado en el ADR 0052 |
| U-038 | «Seña» en los tickets en espera: propuesta 0138, costumbre del Dueño |
| U-136 | RF-65 lo pide así (pendiente de confirmar: D16) |
| U-020, U-065 | Propuestas 0141 y 0142, aprobadas el 26/12 (pendiente de confirmar: D11) |
| U-077 (la evidencia) | «mar + Enter → Marta» fue por «deudores primero», decisión del Dueño. El orden por acentos existe y queda como bajo |
| U-064 | A propósito; se pierde lo tipeado, no plata. Baja a gravedad 2 |
| F-023, y «Volver / Cancelar / Cerrar» | Descartados por el informe de UX |
| Sospecha: `/ws` con costos a un Cajero | Revisados los 13 tipos de mensaje: ninguno los lleva |
| Sospecha: «0.25» con punto en la devolución | Esas líneas no dibujan pesables |

---

## 6. Cosas nuevas encontradas, sin arreglar

N-01 a N-41: la descripción de cada una está en `REVISION.md` (sección 6) y en `AVANCE-HISTORIAL.md` (sección 6). Casi todas se corrigieron en su tanda. Abiertas:

- **N-41:** ADR 0139 aceptado, sin programar (sección 3). N-08, N-22, N-37 y N-42 se corrigieron en la Tanda 11.
- **N-26, N-27, N-28** (ficha de producto a 1366 px: «Avisar en» angosto, el renglón del precio propuesto que salta, y el desplazamiento con varios códigos como Cajero): se anotaron para la Tanda 8 y el historial no registra que se hayan corregido. Siguen abiertas.
- Los «Vistos de paso en la Tanda 10, sin arreglar», al final de la sección 3.

**Vistos de paso en la Tanda 11, sin arreglar** (los de backend, en `docs/tareas/BACKEND-PENDIENTE.md`): la lista de copias muestra las que ya se borraron; las copias de `pos-server crear-backup` no entran en el tope; la primera ventana «¿Facturar este cobro?» muestra el total que entró aunque haya devolución; la vista previa del Cierre Z muestra el monto entero de un cobro devuelto en parte; correr a mano el `instalar.sh` de un paquete descomprimido no verifica la firma (hay que usar el instalado); el último recurso del runbook de firmas no se probó; «Crear producto» con números no tiene caso e2e propio (sí Vitest).
