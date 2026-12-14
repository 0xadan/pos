# Verificación — T-DIS-06

Commit base: `25ab04e` (corregido en ESTADO.md; el registro se abrió en `8757fb4`, sobre `573a1cc`) · Verificado sobre: HEAD `dde1cf6` + working tree (`scripts/agentes/pc4-completa.sh` sin trackear, no es de esta tarea) · Fecha: 2026-12-14

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ exit 0 (Go + Vitest + instalación) |
| `make lint` | ✅ exit 0; svelte-check 920 archivos, 0 errores, 0 avisos |
| `make test-e2e` (suite completa) | ❌ partes 1/3 OK 178, 2/3 OK 132, 3/3 144 OK, **1 falla**, 6 no corrieron |
| `make test-e2e SPEC=e2e/modales-diseno-a.spec.ts` (×2) | ✅ 7/7 y 7/7 |
| `make build` | ✅ exit 0 · JS 247.316 B gzip (base 225.495, +21.821) · CSS 13.222 B gzip (base 11.748, +1.474) |
| `make capturas-diseno` | ✅ 76 passed (1366×768 y 1920×1080) |
| `guardarrailes.py --base 25ab04e` | ✅ 160 archivos, 0 errores, 2 avisos (`diseno/capturas.spec.ts`, `ExportarPLU.test.ts` sin IDs) |
| `trazabilidad.py --tarea T-DIS-06` | ✅ 0/0 (tarea de diseño, sin RF/CP propios) |

Falla e2e: `modales-diseno-a.spec.ts:73` «Pesable» (`getByRole('dialog', 'Salame milán carril A')` no visible, timeout 5 s). Pasó sola 2 de 2 veces. Es **intermitente bajo carga**: también falló en la corrida de integración y en esta suite completa. Los 6 que no corrieron (`modales-diseno-a` líneas 134–317) pasaron en las dos corridas solas. CP-13 de `productos-etiquetas` pasó en esta corrida.

## Intermitente
- **Causa** (hipótesis c): `gestion-diseno-a.spec.ts` creaba «Queso DisA» con **PLU 377**, el mismo que «Salame milán carril A» de `modales-diseno-a.spec.ts`. `asegurarProducto` busca un pesable existente por PLU, así que cuando las dos specs caen en la misma parte (gestion corre antes por orden alfabético), modales reutiliza el queso y el modal se titula «Queso DisA». No era carga ni lector: depende del reparto `--shard`, que cambia al sumar specs. Reproducido siempre con `make test-e2e SPEC="e2e/gestion-diseno-a.spec.ts e2e/modales-diseno-a.spec.ts"`. Descartadas (a), (b) y (d): sin cambios en la app.
- **Arreglo**: «Queso DisA» pasa al PLU 379 (libre en `e2e/`) y la fila compara contra `QUESO.plu`.
- **Verificación**: las dos specs juntas 15/15; `modales-diseno-a` sola ×3, 7/7 cada vez; suite completa: `make test-e2e` en verde (partes 1/3 178, 2/3 132, 3/3 151; 0 fallas).

## Definición de terminado
- [ ] Cumple el *Acepta*: no verificado contra el texto del Acepta de `01-relevamiento.md`; queda para la prueba manual.
- [x] Escenarios Gherkin: N/A (rediseño, sin etiqueta `@PC-`).
- [x] Trazabilidad: N/A (0/0).
- [ ] `make test` ✅, `make lint` ✅, `make test-e2e` ❌ (falla intermitente, ver arriba).
- [x] Sin ARCA producción, MP real ni impresora real: `POS_*=falso` en e2e (no revisé el código de cada spec).
- [x] Centavos: 0 `float` en el diff de `backend/`.
- [x] Secretos: el diff solo tiene `type="password"`; ningún token ni clave.
- [~] Revisores: `04-revision.md` lista seguridad, fiscal y caja corregidos. No corrí `revisor-pruebas` en esta verificación.
- [x] Guardarraíles sin errores.
- [x] Atajos: sin teclas nuevas (`Alt+V` ya estaba en `config/atajos.json:41`). Ayuda `H` no revisada.
- [x] CHANGELOG con la entrada de T-DIS-06.
- [x] `docs/analisis-funcional.md` sin cambios desde `25ab04e`.
- [~] Registro: `01` a `04` y `ESTADO.md`. ESTADO tiene el commit base equivocado y la fase sin actualizar.
- [ ] Pendiente del Dueño: punto 12 de `04-revision.md` (alcance, la frase «pausar desde Cobros recibidos (pide PIN)» en el CHANGELOG).

## Criterio *Acepta* — prueba manual para el Dueño
1. `make dev`, abrir `http://127.0.0.1:5173/` y entrar a la caja.
2. Menú Gestión: Productos, Clientes, Compras, Cobros recibidos, Facturación pendiente y Configuración. Ver barra lateral con contadores; `Esc` vuelve un paso.
3. Productos: buscar, filtrar, abrir una ficha y probar «Aumento masivo» (vista previa, luego confirmar).
4. Clientes: tarjetas con deuda; «Con deuda»; abrir la cuenta y ver saldo corrido y número de ticket; «Cobrar».
5. Configuración: recorrer las 12 secciones; cambiar una y guardar con PIN.
6. Cobros recibidos: pausar una cuenta (pide PIN) y ver el aviso.
Debería ver: el diseño «Mostrador» en cada pantalla, aviso y PIN donde corresponde, y lector ignorado con sonido en los modales de gestión.

## [Persona] pendiente
- Confirmar el punto 12 de `04-revision.md` (texto del CHANGELOG sobre pausar la facturación).

## Veredicto
**NO LISTO**: (1) `make test-e2e` no está en verde: falla intermitente en `modales-diseno-a.spec.ts:73` (Pesable), que pasa sola y falla bajo carga; hay que endurecer la espera de esa spec y repetir la suite completa. (2) Corregir el commit base de `ESTADO.md`. (3) Confirmación del Dueño del punto 12. Los demás puntos están verificados.

## Veredicto tras dd404d1 (orquestador, 2026-12-14)
**LISTO, salvo la confirmación del Dueño.** La causa del intermitente era una colisión de PLU 377 entre specs (ver «Intermitente»), sin cambio en la app. `make test-e2e` completo en verde: 178 + 132 + 151 = 461, 0 fallas. El commit base de `ESTADO.md` está corregido. Queda para el Dueño: (1) «Pausar / Reanudar la facturación · PIN» en Cobros recibidos (CHANGELOG); (2) tamaño JS 247.316 B (+9,7 %) y CSS 13.222 B (+12,5 %) gzip.
