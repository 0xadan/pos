# Cierre — T-PC1-13 Búsqueda y consultor

Commit base `40f7ed8` · 2026-12-04 · Etapa PC-1

## Qué se hizo
- **Backend:** búsqueda por texto (`GET /api/caja/busqueda`, exige turno) y consultor de precios (`GET /api/caja/consultor/{codigo}`, sin turno). Sin migración. Una consulta de candidatos con prefiltro `LIKE` y filtro exacto sin acentos en Go (`ñ`→`n`). Código exacto de pack con `codigo_exacto` y total de pack. `codigo` solo de unidad sin coincidencia exacta. `BuscarCodigosPorPrefijo` borrado.
- **Frontend:** `A`, `M` y `B` muestran resultados mientras se escribe, con `↑`/`↓`, `Enter` o toque; la búsqueda se cierra al elegir. Pesable y genérico abren su modal. `V` abre el consultor (con `Enter` o con lectura) sin tocar el ticket y funciona sin turno. Ayuda `H` con `V` habilitada.
- **Documentos:** ADR `docs/decisiones/0015-busqueda-consultor.md` (con la excepción de RNF-01 aceptada por el Dueño el 2026-12-04), fila en `docs/decisiones/README.md`, entrada en `CHANGELOG.md`.
- **Sin cambios:** `CLAUDE.md` (no lo toca ninguna decisión), `config/atajos.json` (`consultar_precio` ya era `V`), `docs/analisis-funcional.md` y `docs/PLAN_IMPLEMENTACION.md` (la tarea no se tilda acá).

## Evidencia (verificador, 2026-12-04)
- `make test`: Go 619 pruebas, Vitest 958/958, `medir-ram_test.sh` 9/9.
- `make lint`: verde (vet, staticcheck también con `-tags e2e`, gofmt, eslint, svelte-check 0/0).
- `make test-e2e`: 66/66.
- `guardarrailes.py --base 40f7ed8`: 48 archivos, 0 errores, 0 avisos.
- `trazabilidad.py --tarea T-PC1-13`: RF-30 cubierto; también RF-01, RF-27, RF-34, RF-63, RN-15, RN-20, CP-25 y RNF-01.

## Qué quedó fuera
- Stock `Alt+S` (PC-6), precio de oferta (PC-5), precio desactualizado (PC-6), fotos (PC-5 / AND-3).
- Editar producto (T-PC1-20), clientes `W` (T-PC1-15), ventas `Alt+T` (T-PC1-22), cobro abierto y rechazo (T-PC1-16).
- Búsqueda por nombre en `V`, alta rápida desde la búsqueda o desde `V`, etiquetas de balanza en `V` (PC-4), consultor en celular (AND).
- Columna normalizada para búsqueda (plan B de RNF-01, solo si la medición del local lo pide; necesita ADR propio).
- Tecla `V` seguida de lectura: el límite de la primera letra y el código que empieza con `V` quedan como en ADR 0013.

## Riesgos y excepciones
- **RNF-01 (excepción aceptada por el Dueño, 2026-12-04):** `articulo` "779" y "7" dan 13–14 ms en Ryzen 5 5500U (objetivo 10 ms). Probado sin éxito: `CROSS JOIN` e índice cubriente `codigo_barra(codigo, producto_id)`. Queda anotado en ADR 0015.
- La PC del local (HDD, CPU de entrada) puede tardar más que la medición de desarrollo. Hay que volver a medir.

## Entrada de CHANGELOG
```markdown
- T-PC1-13: ya tenés la búsqueda de productos con `A`, `M` y `B`, y el consultor de precios con `V`. Los resultados de búsqueda ya están (corrige lo que decía T-PC1-11).
```

## Mensaje de commit propuesto
```text
T-PC1-13: búsqueda por texto y consultor de precios con V
```

## Pasos [Persona]
El plan no marca ninguno con [Persona]. Pasos pendientes del Dueño, según la verificación (`05-verificacion.md`):
- Prueba manual del criterio Acepta en la PC de desarrollo (`make dev-pin` si falta; `make dev`; abrir `http://127.0.0.1:5173/`, emparejar y abrir turno con `F`):
  1. Si no hay yerbas, cargar «Yerba Mate Playadito 1 kg» (`7793704000928`, $4.500) con «Crear producto ahora», y después sacarla con `Supr`.
  2. `A`, `yerba`: aparecen resultados. `Enter` agrega el resaltado y vuelve a ESCANEO. Repetir con `M`, con `↓` + `Enter` y con un clic.
  3. `A`, `zzzz`, `Enter`: suena error y aparece «No hay resultados».
  4. Anotar el total; `V`, `7793704000928` + `Enter`: nombre y precio. Escanear otro: cambia la ficha. `999999`: «No encontramos ese código.». `Esc`: el total sigue igual.
  5. `H`: `V` figura habilitada.
- Volver a medir RNF-01 en la PC del local: `articulo` "779" y "7" (la excepción aceptada tiene como seguimiento esta medición).

## Aprobación
- Dueño aprobó: sí (2026-12-04) · Commit: `T-PC1-13: búsqueda por texto y consultor de precios con V`
