# Revisión — T-PC1-12 Caja III: genéricos, panel lateral y pesables

## Ronda 1

| Revisor | Veredicto | Hallazgos |
| :--- | :--- | :--- |
| `revisor-alcance` | **APROBADO** | 1 MENOR (`git add` selectivo en F7, no incluir `backend/server` ni CSV ajenos) |
| `revisor-datos` | **APROBADO** | 0 hallazgos |
| `revisor-seguridad` | **APROBADO** | 1 MENOR (opcional: subtest HTTP `500 error_interno` en rutas nuevas) |
| `revisor-caja` | **CAMBIOS REQUERIDOS** | 1 IMPORTANTE (`precioKgCentavos === 0`), 2 MENOR (badges `<kbd>` desde `config/atajos.json`, snapshot ante ráfaga en `ModalPesable`) |
| `revisor-dinero` | **CAMBIOS REQUERIDOS** | 1 IMPORTANTE (mismo `precioKgCentavos === 0`), 1 MENOR (asimetría `MAX_GRAMOS_PESABLE` en `ModalPesable.svelte:143`) |

### Hallazgos a corregir (vuelta a F3)
1. **[IMPORTANTE] (`revisor-caja`, `revisor-dinero`):** `CajaPC.svelte:273,360`, `PanelGenericos.svelte:150`, `ModalPesable.svelte:63,110,138` — un pesable con `precio_kg_centavos = 0` se mostraba como `$0/kg` y abría `ModalPesable`, disparando `RangeError` en `gramosPorImporte(imp, 0)`. Corregir verificando `precioKgCentavos === null || precioKgCentavos <= 0` en los 3 componentes y sumar cobertura de prueba.
2. **[MENOR] (`revisor-dinero`):** `ModalPesable.svelte:143` — quitar el tope `g > MAX_GRAMOS_PESABLE` en confirmación por importe para mantener simetría con `AgregarPesablePorImporte` del backend (`MaxImporteCentavos`) y `testdata/dinero/pesables.json`.
3. **[MENOR] (`revisor-caja`):** `PanelGenericos.svelte:81,106` — mostrar en los `<kbd>` de las pestañas las teclas resueltas desde `config/atajos.json` vía `teclaDe(mapa, 'panel_pestana_1'..'panel_pestana_5')`.
4. **[MENOR] (`revisor-caja`):** `ModalPesable.svelte:85-111` — preservar `ultimoEditado` y `textoImporte`/`textoGramos` cuando `lectorDom` restaura el input tras una ráfaga ignorada (`RN-15`).

## Ronda 2 (revisión de correcciones)
- `dev-frontend` corrigió los 4 hallazgos y agregó pruebas de regresión en `frontend/e2e/caja-pesables.spec.ts` (`PLU 108` con `precio_kg_centavos = 0`, importe `> 1.000 kg`, `<kbd>` dinámicos desde `/api/caja/teclado` y preservación de `ultimoEditado = 'importe'` tras ráfaga ignorada).
- **`revisor-dinero` (Ronda 2): APROBADO** — sin hallazgos pendientes.
- **`revisor-caja` (Ronda 2): APROBADO** — sin hallazgos pendientes.

**Resultado F4:** todos los revisores (`revisor-alcance`, `revisor-dinero`, `revisor-datos`, `revisor-caja`, `revisor-seguridad`) **APROBADO**.
