# Estado — FIX-20261230-pruebas-rapidas: que las suites tarden menos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | ninguno |
| Plan aprobado | sí (delegado, 2026-12-30) |
| Commit base | 35dddbe8 |
| Marcas | ninguna |
| Diseño | no aplica |
| Revisores | revisor-pruebas, revisor-alcance |

## Resultado
Medidas en `MEDIDAS.md`: `make test` de unos 17 min a 210 s; la e2e, de 1.256 a 876 s. Sin pruebas menos y sin tocar código de producción.

## Revisión
Una ronda, sin bloqueantes en el código. Corregido:
- las pruebas del primer uso y de `llm-clave` volvieron a arrancar sin base;
- `pruebas-go.sh` arma la lista con las mismas opciones con que corre;
- `partes_e2e.py` frena si una spec quedaría sin correr por su nombre;
- el CI corta si falla el reparto, en vez de correr la suite entera;
- adaptadores del plugin regenerados.

Después de esa ronda, y sin otra revisión, `make test` pasó a correr la prueba de instalación a la vez que Go, y esa prueba elige sus
puertos fuera del rango que usa Go.

## Verificación (2026-12-30)
- `make test`: verde, 210 s. `make lint`: verde. `make test-e2e` entera: verde, 1.154 pruebas, 876 s.
- `make test GO_PARTES=x` sale con error: una falla de Go no queda tapada.
- Guardarraíles: 0 errores.
- Sin medir: el CI (no hubo push).
