# Cierre de etapa PC-3 (2026-12-12)

Aprobado por el **Dueño delegado** (modo autónomo). Falta el OK del Dueño real.

## Criterio de la sección 9 (PC-3 ARCA)
> 100 comprobantes en homologación con cortes de red simulados y cero duplicados; luego una semana en producción.

- ✅ Lo automatizable: `TestCien_CortesOutboxCeroDuplicados` (`backend/internal/fiscal/servicio`) emite 100 comprobantes con cortes de red simulados contra un WSFE falso con las mismas reglas de idempotencia (RN-10), sin duplicados de número ni de CAE (T-PC3-10).
- ⏳ [Persona], no bloquea (decisión del Dueño real del 2026-12-12): la corrida real contra homologación (`docs/tareas/T-PC3-10/persona.md`) y la semana en producción (`docs/runbooks/produccion-arca.md`).

## Resultado
- Tareas: 11/12 tildadas; T-PC3-10 `cerrada salvo [Persona]` (checkbox sin tildar).
- Trazabilidad PC-3 (`trazabilidad.py --etapa PC-3`): 35/35 RF/RN cubiertos.
- En `main` (`a72a7cc`): `make test` ✅ (Go 81 paquetes ok, Vitest 1992/1992); `make lint` ✅ (vet, staticcheck, eslint, svelte-check 706 archivos, 0 errores, 0 avisos); `make test-e2e` ✅ 216/216 en 3 partes (89 + 59 + 68; 6 min 7 s de reloj).
- Auditoría (`AUDITORIA-PC-3.md`): 0 bloqueantes. H2 y H3 corregidos; H1 y H11 diferidos con condición a `docs/ideas.md` (H1, compuerta `-race`, antes del tag `etapa-pc-4`; H11, primer paso del rediseño). Menores a la tarea «menores PC-3» (`docs/ideas.md`, la tiene que sumar el Dueño al plan).
- Cajero simulado (`CAJERO-PC-3.md`): C1 (fiado con `C` perdía el cliente) y C2 (botones de `Alt+T`, `Alt+W` y `W`) corregidos. Menores en `docs/ideas.md`.
- Rendimiento (`RENDIMIENTO-PC-3.md`): 0 bloqueantes; I1 (`FacturadoPorCuit` 109 ms con 20.000 comprobantes) diferido: se mide en la PC del local y, si pasa de 150 ms, migración con índice cubridor antes de instalar.
- Correcciones (una por iteración, `merge --no-ff` a `main`): C1 `fe76d17`, C2 `412385d`, H3 `8ab7bbd`, H2 `27b47a0`.
- Maestro sin tocar por el agente. Desde `etapa-pc-2` el maestro solo cambió por propuestas aprobadas (0029–0031) y la decisión 10.6 #4 del Dueño; queda en v3.6. Propuestas 0032, 0033 y 0034 sin aprobar (no bloquean: el código ya hace lo que proponen).

## Para la validación final (en la PC del local)
- Corrida real de `pos-server homologacion` con certificado y PV de prueba exclusivos (T-PC3-10, `persona.md`).
- Certificado de producción, PV exclusivo del POS, `POS_ARCA=produccion`, base limpia sin comprobantes de homologación y una semana con 0 incidentes (`docs/runbooks/produccion-arca.md`).
- Factura impresa en la TM-T20II con el QR escaneado con el celular (T-PC3-06).
- `FacturadoPorCuit` con 20.000 comprobantes en el HDD (I1) y COMMIT con `synchronous=FULL` (M3).
- Supuestos «sin verificar» de ADR 0037, 0038 y 0039 (firma CMS sin `signingTime`, Id de condición IVA, código 10245, CUIL como tipo 80): se confirman en la corrida real.
- Decisiones del Dueño pendientes: imprimir o enviar la factura del cobro de cuenta `Alt+W` (CP-47: la emisión ya está; falta la entrega, sin tarea); sumar al plan la tarea «menores PC-3» (H1 condiciona el tag `etapa-pc-4`) y concepto «Según ticket Nº N» a ver con el contador.

## Confirmación del Dueño delegado
**VEREDICTO: APROBADO** (Dueño delegado, 2026-12-12). Verificó por su cuenta los cuatro merges de las correcciones, la tabla de la auditoría, `TestCien_CortesOutboxCeroDuplicados` (`homologacion_cien_test.go:256`) y el historial del maestro. Únicos IMPORTANTES abiertos: H1, H11 e I1, diferidos por él con condición (`docs/ideas.md`). Tag `etapa-pc-3` sobre el commit de este cierre. Tras el tag, el autónomo se frena: no se empieza PC-4 (decisión del Dueño real del 2026-12-12).
