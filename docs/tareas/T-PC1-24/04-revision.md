# Revisión — T-PC1-24

## Ronda 1
Veredictos: datos y dinero APROBADO; alcance, seguridad, pagos y caja con cambios. Sin bloqueantes.

| # | Sev. | Quién | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- | :--- |
| 1 | IMP | seguridad, datos | Genéricos editables sin PIN desde Productos | No se cambia: decisión del Dueño. ADR 0025 |
| 2 | IMP | pagos | Se puede cambiar el CUIT de una cuenta con cobros (RN-16) | Corregir (back y pantalla) |
| 3 | IMP | alcance, pagos | Cuenta: Guardar sin cambios pide PIN y audita | Corregir |
| 4 | IMP | caja | Espacio/Supr/flechas en atajos globales o de búsqueda | Corregir |
| 5 | IMP | caja | Umbral del lector 1–500 | Dueño: acotar a 20–100 ms |
| 6 | IMP | dinero | Flags deshabilitados en unidades internas / JSON | Corregir |
| 7 | IMP | dinero | Sin prueba del redondeo desde pantalla | Corregir |
| 8 | IMP | alcance | Falta ADR 0025 y nota en 0013 | F6 |
| 9 | MEN | seguridad | Falla de `Aplicar` tras commit responde 500 | Corregir |
| 10 | MEN | datos | Genérico: verificar el código dentro de la tx | Corregir |
| 11 | MEN | dinero | Tope backend al redondeo; `redondeoDe` sobra | Corregir |
| 12 | MEN | caja | `Alt+0`; Esc en ModalPIN; borradores tras 409 y en genéricos; reimprimir con Alt; nombres internos en error de atajos | Corregir |
| 13 | MEN | alcance | Aviso de lector en modal; etapa en teclas futuras | Corregir |
| 14 | MEN | datos | Corte entre rename y commit; restauración sin prueba | Anotado (ADR 0025) |
| 15 | MEN | alcance | `ModificarCuenta` audita sin valor anterior | Anotado (ADR 0025) |

## Ronda 2
Caja y pagos: APROBADO. Corregidos 3 menores nuevos (aviso tapaba "PIN incorrecto", umbral sin tocar bloqueaba guardar, ayuda del CUIT).
Queda anotado: el error de atajos todavía muestra el id interno entre corchetes (`[retiro]`).
