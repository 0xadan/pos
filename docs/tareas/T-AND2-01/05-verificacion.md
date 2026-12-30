# Verificación — T-AND2-01 (2026-12-30)

| Comando | Resultado |
| :--- | :--- |
| `make test-e2e` (entera, pedida por `specs_afectadas.py`) | OK, 896 s: 369 + 138 + 421 + 241 pasadas |
| `make test` | OK, 224 s: 138 paquetes de Go, 8042 pruebas de Vitest |
| `make lint` | Falló una vez por una ruta abreviada en `catalogo-productos.md`; corregida, OK, 89 s |

| Criterio | Evidencia |
| :--- | :--- |
| En modo avión se consulta un producto | `e2e/celular-copia.spec.ts` (sin red, recargando la app) |
| Un producto borrado en la PC desaparece en la próxima | La misma spec; `TestCopia_EnteraYPorDiferencias_RF24`; `copia.svelte.test.ts` |
| CP-105, RF-95: costos | `TestCopia_CostosSoloAlDueno_CP105`; `copia.svelte.test.ts`; la spec mira IndexedDB |
| RN-28: la baja borra la copia | La segunda prueba de la spec |
| La pantalla dice de cuándo es | `textoCopia.test.ts` y la spec |

- Después de las suites solo cambió documentación.
- **No probado:** un celular real, la cámara sin conexión en un teléfono y el tiempo de la primera copia con el catálogo entero del local.
- Lo corregido después de la comparación con las láminas («¿Quién sos?», escáner, vista simple, «La PC no contestó») no se volvió a comparar lado a lado; lo cubren solo en parte las e2e.
