# Revisión — T-PC5-09 (riesgo alto, 1 ronda)

| Revisor | Resultado |
| :--- | :--- |
| revisor-alcance | sin bloqueantes ni importantes |
| revisor-dinero | 2 importantes (unidad de la boleta contra el tipo del producto; «1.250 kg» ambiguo) → corregidos: motivo `unidad_distinta` y cantidad con peso `.ddd` sin coma = sin cantidad (`dominio/boleta.go`) |
| revisor-datos | 1 importante (la purga borraba la foto si fallaba la consulta de la compra) → corregido: `Purgar` conserva la foto y devuelve el error; 1 importante aceptado (carrera confirmar/purgar a las ~24 h: la compra queda guardada y sale `aviso_foto`) |
| revisor-seguridad | sin bloqueantes ni importantes |
| revisor-pruebas | 9 mutaciones, 1 sobrevivió (ceros a la izquierda en miles) → corregido con casos «01.150», «0.150», «00.500.000» |

Abiertos (menores, aceptados): `fsync` del temporal de la foto, temporales huérfanos, comparar proveedor de la lectura con el de la confirmación, `normalizarPack` redondea (coherente con RF-65; el plan decía «división entera»).

## Pantalla (modo frontend, 2026-12-17) — 1 ronda

Revisores: alcance, dinero, seguridad, pruebas (12 mutaciones, 9 muertas, 3 vivas → cubiertas), caja, disenador (comparación contra almacen/, 4 tandas).

Bloqueantes: ninguno. Importantes: 3, corregidos.
- IMPORTANTE (pruebas): sobrevivía sacar el 5xx de la confirmación incierta → prueba «500 y luego 200 con alertas_costo vacío» en `boleta.svelte.test.ts`.
- IMPORTANTE (pruebas): sobrevivía sacar `unidadesPorPack` de `esLaMismaConfirmacion` → caso con otro pack que da false.
- IMPORTANTE (alcance): `components/gestion/Buscador.svelte` (zona compartida) sumó la prop opcional `grande` (por defecto `false`, las demás pantallas no cambian) para el buscador de 64 px de `BoletaElegirProducto` → aceptado y anotado como desvío en `ESTADO.md`.
- MENOR (pruebas): tope `MAX_IMPORTE_CENTAVOS` en el borde (igual pasa, +1 da «El total es demasiado grande.») → agregado.
- MENOR (seguridad): 403 `sin_permiso` en leer → prueba agregada. `afterAll` que falla si no borra la clave falsa: aceptado (backend temporal).
- MENOR (dinero): revisar-costos con el unitario redondeado y confirmar con el costo del pack pueden diferir en un centavo de porcentaje; mismo redondeo que el backend (`MultiplicarDividir`), aceptado. «Bajó 22%» ya cubierto (`boletaVista.test.ts:100`).
- MENOR (caja): «Cambiar» de 49 px sin `.boton-fila`, clase repetida en tres botones de «Elegir producto», error de búsqueda con frase: aceptados (cumplen 44 px y texto).
- MENOR (alcance): CHANGELOG y FRONTEND-PENDIENTE se completan en F6.
- Diseño (disenador): correcciones de las tandas 1 a 5 aplicadas (círculo de espera, nota de Google, columnas y casillas de la revisión, modales, ✕ y chips de la compra a mano). Diferencias aceptadas en `ESTADO.md` → «Diferencias con el lienzo».
- Lector (RN-15): llena el buscador de «Elegir producto» y el alta; en las demás vistas se ignora con sonido de error (e2e).
