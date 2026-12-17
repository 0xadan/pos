# Revisión — T-PC5-02 Diseñador de imagen

Ronda 1 (diff `91ca488..94c8752`). Revisores: revisor-alcance, revisor-datos, revisor-dinero, revisor-seguridad.

| Revisor | Bloqueantes | Importantes | Menores |
| :--- | :--- | :--- | :--- |
| alcance | 0 | 0 | 5 |
| datos | 0 | 0 | 4 |
| dinero | 0 | 0 | 4 |
| seguridad | 0 | 0 | 3 |

## Menores y qué se hizo
| # | Revisor | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- |
| 1 | alcance | CHANGELOG y FRONTEND-PENDIENTE sin cambios | Se hacen en F6/F7 (FRONTEND-PENDIENTE ya agregada). |
| 2 | datos | `MarcarPublicada` devolvía `ahora` con más precisión que lo guardado | Corregido: se trunca a milisegundos en UTC antes de guardar y devolver. |
| 3 | datos, seguridad | El UPDATE no verificaba filas afectadas | Corregido: exige `RowsAffected == 1`. |
| 4 | datos, seguridad | `FotosDe` hace una consulta por ítem (N+1) | Se acepta: pocos ítems por oferta, pool de lectura. |
| 5 | alcance, datos | `Publicacion` ignora el `ok` de `LeerPublicada` | Se acepta: la oferta ya se leyó en la misma lectura. |
| 6 | dinero | Texto de PRECIO/CANTIDAD sin «/kg» para pesables | Se acepta: el texto es una propuesta editable por el Dueño (CU-04 p.3); no se agrega regla que el maestro no define. |
| 7 | dinero | `nulable` convierte 0 en `null` | Se acepta: igual que `GET /api/ofertas/{id}`; la validación de la oferta exige precio > 0 (CHECK de 0039). |
| 8 | dinero | CRUZADA con descuento 0 o cantidades ≤ 0 | Imposible: los CHECK de 0039 lo impiden. |
| 9 | alcance | Primer ítem en CANTIDAD sin mirar el rol | Se acepta: CANTIDAD tiene un solo ítem con rol ITEM (dominio de T-PC5-01). |
| 10 | seguridad | `errSinPublicacion` → 500 genérico; validar ruta de foto | `m.fallo` responde 500 genérico; la ruta de foto no cambió en esta tarea. |

Sin pendientes abiertos. No hace falta ronda 2.

---

# Revisión de la pantalla (modo frontend, 2026-12-17)

Ronda 1 (diff `git diff main HEAD` tras la tanda B, 2ed4a1eb). Revisores: revisor-alcance, revisor-caja, revisor-dinero, revisor-seguridad, disenador (trabajo C, `comparacion.md`).

| Revisor | Bloqueantes | Importantes | Menores |
| :--- | :--- | :--- | :--- |
| alcance | 0 | 0 | 2 |
| caja | 1 | 2 | 3 |
| dinero | 0 | 1 | 2 |
| seguridad | 0 | 0 | 2 (más 3 constataciones) |
| disenador | 0 | 3 | 5 |

| # | Revisor | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- |
| 1 | caja (BLOQUEANTE) | RN-15: con el modal abierto desde la lista, la lectura del lector no sonaba error | Corregido (3a49c1ed): `ListaOfertas.leer()` y llamada desde `Ofertas.svelte`; e2e en lista y ficha. |
| 2 | dinero (IMPORTANTE) | Pesable con oferta PRECIO: título «250 g de …» con el precio por kg | Corregido: título solo con el nombre y «por kg» bajo el precio; pruebas Vitest. |
| 3 | caja (IMPORTANTE) | Hex sueltos en `IconoPlantilla.svelte` | Corregido: `currentColor` con tokens. |
| 4 | caja (IMPORTANTE) | Cargando sin indicador | Corregido: «Cargando…» con `role="status"`. |
| 5 | disenador (IMPORTANTE) | Con aviso, la vista previa se salía del panel | Corregido; ronda 2: 304×380 igual al dibujo. |
| 6 | disenador (IMPORTANTE) | Botones de plantilla 59,5 px (dibujo 56) | Corregido; ronda 2 OK. |
| 7 | disenador (IMPORTANTE) | PiezaSinFotoPosteo: 3 renglones y sin título | Corregido; ronda 2 OK. |
| 8 | disenador (menores) | «+» del combo, tachado de «Antes», tabular-nums en la insignia | Corregidos; ronda 2: «+» a 64 px y escalado con el círculo, píldora «Ahorrás» vuelta al ancho del dibujo (corregido a mano tras la ronda 2). |
| 9 | caja, seguridad (menores) | `role="img"` en el canvas, `role="link"` en el enlace deshabilitado, `foto_url` solo relativa (canvas contaminado) | Corregidos. |
| 10 | alcance (menor) | Sin e2e del «Publicar» de la ficha | Corregido: caso nuevo en `publicar.spec.ts`. |
| 11 | disenador | «Copiar imagen» en finalizada a veces no pasaba a «✓ Imagen copiada» | Copiar espera el dibujo vigente (`dibujoTerminado`); e2e lo comprueba. |
| 12 | seguridad (menor) | «Abrir WhatsApp Web» marca publicada aunque no se haya copiado | Se acepta: es lo que pide el plan (al copiar **o** abrir WhatsApp Web). |
| 13 | alcance (menor) | Ejemplo viejo de `texto_propuesto` en 02-plan.md l.62 | Se acepta: la l.130 ya dice que lo reemplaza. |
| 14 | disenador (menor) | `pr` de «Reintentar» en `AvisoGestion` (compartido) | Se acepta: componente compartido, 4 px. |
| 15 | disenador (pregunta) | El dibujo de Combo dice «… a $6.900» en el texto | No se toca: corrección pedida por el Dueño (texto sin repetir la oferta). |

Ronda 2 (disenador sobre 3a49c1ed): APROBADO con 2 menores, corregidos a mano (ver fila 8).

Revisores: alcance, caja, dinero, seguridad, disenador
