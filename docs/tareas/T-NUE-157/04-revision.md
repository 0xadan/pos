# Revisión — T-NUE-157

Revisores: alcance, dinero, datos, caja, pruebas, disenador (comparación con las láminas).

## Ronda 1
| # | Revisor | Nivel | Dónde | Hallazgo | Qué se hizo |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | (qa, antes de la ronda) | IMPORTANTE | `ofertas/servicio/publicacion.go` `MarcarPublicada` | Una apagada se podía marcar publicada | Corregido: 409 `oferta_no_publicable`; prueba `TestOfertaBajoCosto_NoSePublica` |
| 2 | alcance | IMPORTANTE | `catalogo/servicio/cambios_precio_test.go` | Faltan pruebas del aviso en aumento, importador, celular, `compras_precios`, genéricos, pendientes de grupo y reactivar | qa las suma |
| 3 | dinero | IMPORTANTE | `pos/dominio/ofertas_competencia.go:128` | Con ofertas que se pisan y una apagada, Supr de 1 unidad les saca la oferta a las que quedan ($4.000 en vez de $3.600): cobra de más | prueba roja + corrección |
| 4 | datos | IMPORTANTE | `migrations/0147_oferta_apagada.sql:12` | Cruzada vieja con `OFERTA_BAJO_PISO` y corregida después queda como forzada y no se apaga nunca | prueba roja + corrección (la auditoría no puede ser anterior a `updated_at`) |
| 5 | disenador | IMPORTANTE | `ListaOfertas.svelte:99` | Columna Estado de 150: «Apagada sola: bajo el c» cortado | Corregido: 200, como la lámina |
| 6 | datos | MENOR | `0147_oferta_apagada.sql:38` | `resuelta_en`/`sacado_*` se pueden pisar; `INSERT OR REPLACE` borraría la fila abierta | se corrige ahora (la migración no se edita después) |
| 7 | datos | MENOR | `ofertas/adaptadores/sqlite/repositorio.go:260` | Una consulta más por oferta al listar para la caja | se corrige si es simple (LEFT JOIN) |
| 8 | alcance | MENOR | `ofertas/servicio/ofertas.go:252` | Grupo con piso cumplido y un producto bajo el costo: el pedido de PIN dice «bajo el margen mínimo» | se corrige el texto |
| 9 | caja, disenador | MENOR | `FichaOferta.svelte:586` | El PIN no toma el foco al aparecer (apagada con ventas) | Corregido |
| 10 | disenador | MENOR | `FichaOferta.svelte:885` | «Solo lectura» con tamaño y separación distintos de la lámina | Corregido |
| 11 | dinero | MENOR | `hoyVista.ts:13` | Dos `import` del mismo módulo | Corregido |
| 12 | dinero | MENOR | `ofertas/servicio/caja.go:150` | Una apagada que además termina con el ticket abierto se porta como cualquier terminada (la unidad nueva se junta) | Anotado: ya pasaba con las terminadas; fuera de alcance |
| 13 | alcance | MENOR | `ofertasApi.ts:42` | `bajo_costo` del simulador se mapea y no se usa en pantalla | Anotado: queda para T-NUE-158 (escalón bajo el costo) |
| 14 | caja, disenador | MENOR | `ListaOfertas.svelte:160` | Si falla la lectura de avisos, Ofertas no muestra error (Hoy sí) | Aceptado; anotado como pendiente |
| 15 | disenador | MENOR | láminas `P-Oferta-apagada*` | Textos del simulador y «Margen que queda» negativo distintos de la app | Gana la app (no se tocó el simulador); corregir la lámina |
| 16 | disenador | MENOR | ficha y lista | Título «Oferta» y apagadas sin ir arriba | Aceptado: así está en la lámina aprobada y en el diseño anterior |

## Ronda 2 (solo las correcciones)
- **dinero — resuelto (#3).** Supr con apagada da $3.600 / $3.700 / $3.800, igual que con la vigente. Secuencias Supr y «+» y un fuzz con precio, cantidad y cruzada: la apagada nunca quedó por debajo de la vigente. `bajadas` no se filtra a vigentes ni terminadas. El fuzz no cubrió combos, pesables ni deshacer.
- **datos — resueltos (#4, #6, #7).** `updated_at` se escribe antes de auditar en la misma transacción y las dos fechas se comparan bien como texto. Una forzada legítima solo quedaría en 0 por un salto del reloj, por un borrador forzado que se activó sin volver a auditar o por una forzada que se pausó o extendió: lado seguro (se apaga). Triggers nuevos sin choque con `Apagar`, prender ni «Ya lo saqué».
- **alcance (#2).** Ocho pruebas nuevas del aviso por camino de catálogo, todas verdes. El alta suelta desde el celular no avisa (inocuo: un producto nuevo no tiene ofertas).
- **Después de la ronda:** `make test` marcó un cruce de módulos (`ofertas` leía la tabla `producto`). Corregido: el nombre lo completa el servicio con los ítems ya resueltos; `oferta_apagada` anotada como tabla de `ofertas`.
- **pruebas — CAMBIOS REQUERIDOS, resuelto.** 13 mutaciones, 5 sobrevivían; el código estaba bien y faltaban pruebas. Sumadas y comprobadas contra cada mutación:
  - M10 `TestPrender_ConVentas_LaForzadaSigueAutorizada`, M11 `TestPrender_ActivarBorradorBajoCosto`, M8 `TestAvisoApagada_PorCantidadCostoDeUnaUnidad`, M9 `TestAvisoApagada_DeGrupo` y `TestOfertaBajoCosto_GrupoEnLaAPI`.
  - M13 `TestOfertaApagada_EnDisputaNoTomaLineasLibres`: la guarda no sobra; sin ella una apagada por cantidad o combo que disputa con una cruzada toma líneas libres ($3.500 en vez de $4.000).
  - Migración: forzadas viejas CANTIDAD y COMBO quedan bien marcadas.
