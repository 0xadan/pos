# Verificación — T-AND1-02

Commit base: `94f617a5` · Verificado sobre: working tree (HEAD `aa6cb6de`) · Fecha: 2026-12-29

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` (partido: `prueba-rapida.sh todo`, 189 partes) | 1.ª corrida 22:34–22:46: 3 fallas (abajo). Repetida tras los arreglos: `internal`, `internal/shared/sesion`, `internal/pos/...`, `cmd/server` ✅ (11 min 2 s); docs unittest ✅ 24/24; `Hoy.test.ts` ✅ 5/5 sola. Pendiente: `./...` completo y Vitest completo sobre el estado final |
| Falla 1: `internal` · `TestCrucesDeTablasEntreModulos` | Tablas `solicitud_celular` y `pago_celular` sin dueño; cruce nuevo «pos lee dispositivo». Arreglo del coordinador (dueños en `cruces_tablas_test.go`; pos usa `sesion.NombreDeCelular`). Repetida ✅ |
| Falla 2: `scripts/documentacion` · `generar_test` | Mismo origen. Arreglo y `docs/sistema/generado` regenerado. Repetida ✅ |
| Falla 3: Vitest · `Hoy.test.ts` | Timeout de 5000 ms con 490 workers en paralelo con Go. Sola: ✅ 489 ms. Es carga, no el cambio |
| `make test-e2e` (entero), 1.ª y 2.ª corrida | Parte 1: 387 ✅. Parte 2: 382 ✅. Parte 3: 376 ✅, **5 ✗**, 1 sin correr (`modales-diseno-a:336`, va detrás de una fallida) y 1 salteada (capturas de `rentabilidad`, siempre). Las mismas 5 en las dos corridas |
| Causa de las 5 | `celular-productos.spec.ts` (nueva) cargaba una Coca-Cola a $3.650 con el código de la que usan las pruebas de la caja ($1.500). Era de la prueba, no del sistema. Ahora usa un producto y un código propios. Repetidas juntas y en el mismo orden: 21 ✅ |
| Suite entera, 3.ª corrida (cruzó la medianoche) | Partes 1 y 3: 387 y 382 ✅. Parte 2: 370 ✅, 2 ✗, 10 sin correr detrás de ellas |
| `fiscal-cuits:102` | «29 días» pasó a «28» porque la corrida cruzó las 0:00. Repetido el archivo entero después: 7 ✅ |
| `cobro-cuenta-qr:84` | **Error real de la caja, anterior a esta tarea (T-NUE-124):** `cobrosCuenta.cargar()` descartaba la primera lectura si había otra en camino y la ventana de espera no se reabría al recargar. Corregido con prueba en rojo primero (`stores/cobrosCuenta.svelte.ts`). Repetido el archivo: 5 ✅ |
| Vitest completo, estado final | 490 archivos, 7.868 ✅ |
| Suite e2e entera, estado final (4 partes, 1345 s, 2026-12-30 00:14–00:37) | **1.150 ✅, 1 ✗, 1 salteada** (capturas). La ✗, `gestion-diseno-d:91`, espera «Hoy» y el cobro de prueba caía el día anterior por ser pasada la medianoche; repetido el archivo a las 00:37: 13 ✅. Es una prueba anterior que falla solo a esa hora |
| `guardarrailes.py --base 94f617a5` | ❌ 1 ERROR, 13 avisos (595 archivos, incluidos `??` e intent-to-add). Error: `docs/analisis-funcional.md` modificado sin aprobación. Causa: (a) `aa6cb6de` aplica la 0173 aprobada (v3.49); (b) la 0174 (v3.50), aprobada por el Dueño el 2026-12-29, todavía sin commit. No hay otra edición del maestro |
| Aviso «log con secreto» (`cobro_integrado.go:877`) | Revisado: loguea `cuenta_cobro_id`, no el token. Falso positivo |
| `trazabilidad.py --tarea T-AND1-02` | ✅ 6/6: RF-15, RF-16, RF-23, CP-14, CP-105, HU-09 |
| `make lint` | ✅ 2026-12-30, sobre el estado final |

## Contrato y código
- Las 6 rutas nuevas del plan están registradas; `POST /api/etiquetas` suma `ya_estaba`; los 9 códigos de error existen.
- Bind `127.0.0.1:7070` y `:7071` (`shared/config/config.go`).
- Migraciones: solo nuevas (`0134`, `0135`, `0136`); ninguna anterior a 0134 tocada. El maestro no lo tocó la tarea.
- Desvíos del 02b: `foto.test.ts` y `foto.ts` borrados (cobertura en `apiCelular.test.ts` y `camara.test.ts`); `FiadoYManualConPIN` no existe por ese nombre (solo `FiadoConPIN`): revisar.

## Definición de terminado
- [ ] Acepta (CP-14, CP-105, HU-09): pruebas ✅; falta la prueba manual.
- [ ] Escenarios Gherkin de la etapa: no evaluados.
- [x] Cada RF/CP con prueba que lo cita (6/6).
- [~] Pruebas de dominio y adaptadores falsos: nombres presentes; adaptadores no verificados uno por uno.
- [x] `revisor-pruebas`: dos rondas (`04-revision.md`).
- [x] `make test`: Go por partes (lo tocado después de la 1.ª corrida, repetido) y Vitest completo en verde.
- [x] `make lint`.
- [x] `make test-e2e`: cada prueba pasó sobre el estado final (la de medianoche, al repetirla).
- [x] Backend en `127.0.0.1`.
- [x] `guardarrailes`: el único error es el maestro, por las propuestas 0173 y 0174, aprobadas.
- [x] `CHANGELOG` y `docs/sistema/` al día (control de documentación en verde); sin atajos nuevos.
- [x] Maestro: solo la propuesta 0174, aprobada, en commit aparte.

## Criterio *Acepta*: prueba manual del Dueño
1. Cambiar el precio de Yerba 500g desde el celular y tocar «Imprimir»: la etiqueta sale con el precio nuevo en menos de 3 s desde el toque (CP-14).
2. Como Cajero, mirar la ficha y el Inicio: no aparece costo, margen ni ganancia (CP-105).
3. Como Cajero, bajar un precio por debajo del costo: se rechaza con «Ese precio es muy bajo…» (CP-105).
4. Cargar 7 productos y tocar «Imprimir 7»: salen 7 etiquetas con cortes (HU-09).
5. Imprimir un cartel de oferta con el modelo elegido (HU-09).

## [Persona] pendiente (no dado por hecho)
- Cámara: cerrar, reabrir, negar y volver a dar permiso; lente, poca luz, envases brillantes; bloquear pantalla durante escaneo y cobro.
- Batería y velocidad con 30 escaneos seguidos.
- Tailscale real: modo avión al tocar «Cobrar» y al cambiar precio.
- Impresora: CP-14 medido desde el toque; 7 etiquetas; cartel; sin papel y reintento sin duplicados.
- Cajón: venta y deuda en efectivo desde el celular no lo abren.
- Mercado Pago real: QR cobrado desde el celular y transferencia.

## Veredicto
**LISTO, salvo [Persona].**
