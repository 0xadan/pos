# T-PC6-01 — Revisión (F4)

Revisores: alcance, datos, dinero, seguridad, pruebas, rendimiento. Dos rondas (riesgo alto: `revisor-pruebas` con mutaciones a mano en las dos).

## Ronda 1 (sobre `c659092..0b0ff23`)
| Revisor | Hallazgo | Nivel | Estado |
| :--- | :--- | :--- | :--- |
| pruebas | 3 mutaciones sobreviven: sacar `VigenciaDesde`, `ConfianzaPB` o `CodigoProveedor` de `hashPedidoLista` (la misma clave con otros datos devolvería la carga vieja) | BLOQUEANTE | corregido (`abb00b9`): el código ya incluía los campos; `TestCatalogoListas_HashCubreCadaCampo` cambia un campo por vez (10 casos) y exige `clave_repetida`; las 3 mutaciones mueren (ronda 2) |
| rendimiento | `ListarUltimasCotizaciones` barría toda `lista_proveedor_item` (solo agregado, crece con cada carga) | IMPORTANTE | corregido: grupos desde el índice `lista_proveedor_item_ultima`; `TestPlanComparacionListas_SinScanDeCotizaciones` (sin `SCAN` de cotizaciones en 4 casos) |
| rendimiento | Tope de 500 productos aplicado en memoria | IMPORTANTE | corregido: `LIMIT 501` en SQL y `hay_mas` en la respuesta (Parada 1, punto 11) |
| rendimiento | `mejorOtra` hacía una consulta por producto (hasta 500) | IMPORTANTE | corregido: `mejoresOtras`, una consulta por tanda de 400 |
| alcance | Faltan `FRONTEND-PENDIENTE.md`, ADR 0067, propuesta 0042 y `CHANGELOG` | IMPORTANTE | se hacen en F6 (documentación), antes del cierre |
| alcance | Texto de arriba de `02-plan.md` desactualizado respecto de «Cambios de la Parada 1» | MENOR | sin cambio: el plan dice que la sección final manda |
| dinero | Reintento con la misma clave pasadas 24 h devolvía `lista_vencida` | MENOR | corregido: devuelve la carga original (prueba a las 25 h) |
| dinero | Comparación cortada en 500 sin aviso | MENOR | corregido con `hay_mas` |
| seguridad | ¿El 500 por error de disco filtra la ruta? | MENOR | ya estaba bien; prueba agregada (el detalle va al log, no a la respuesta) |
| seguridad | `Warn` con el error crudo del adaptador; proveedor validado antes que `ia_module_enabled` | MENOR | sin cambio: el adaptador devuelve solo errores de dominio; solo Dueño |
| pruebas | Tope diario cubierto solo de forma indirecta | MENOR | corregido: prueba directa `429 tope_lecturas` |
| datos | `vigencia_desde` duplicada en ítem; resultado de lectura solo logueado si falla | MENOR | sin cambio: lo explica el ADR 0067; igual que boletas |

Inestabilidad: con `-race -count=3` las pruebas nuevas pasan 3/3; los FAIL intermitentes vistos en F3 son pruebas viejas lentas bajo carga (timeout en `db.Abrir`), no de esta tarea.

## Ronda 2 (sobre `abb00b9`)
| Revisor | Resultado |
| :--- | :--- |
| pruebas | 6 mutaciones (hash ×3, `hay_mas`, orden de vigencia, `mejoresOtras`): 0 sobreviven. MENOR: `mejoresOtras` solo cubierta por la prueba HTTP de `cmd/server` |
| rendimiento | Los 3 IMPORTANTES resueltos. MENOR: sin filtro hace `SCAN producto` (≈4.000) + orden temporal; medir en la validación final (T-PC6-08) |

Sin bloqueantes ni importantes abiertos.

## Pantalla (modo frontend, rama `tarea/T-PC6-01-pantalla`)
Revisores: alcance, caja, seguridad, pruebas, rendimiento. Sin bloqueantes ni importantes (el tilde del plan y la baja de `FRONTEND-PENDIENTE.md` se hacen en el cierre). Pruebas: 5 mutaciones a mano, ninguna sobrevive. Menores aceptados: `Volver` extra en el modal de guardar y título «Revisar lista» (anotados en `03-implementacion.md`), `waitForTimeout` en el e2e, búsqueda sin `AbortController`.
