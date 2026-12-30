# Estado — FIX-20261230-contexto: herramientas que gastan menos contexto

Fase actual: cerrada · rama `main` · motor claude · commit base `22813bbe`.
- Próximo paso: ninguno.

Riesgo: normal (no toca el sistema: solo guiones y documentos del kit). Plan y cierre aprobados por delegación.

## Qué se hizo
| Parte | Resultado | Prueba |
| :--- | :--- | :--- |
| 1. `estado.py --completo` | Muestra etapas incompletas, tareas abiertas, próxima tareas sueltas (`T-NUE`, `T-CERO`) y propuestas o decisiones sin resolver (de 6,6 KB a 1,4 KB). `--todas` da la lista entera | `estado_test.py` |
| 2. `suite.py <comando>` | Guarda la salida en `<temporal>/pos-suites-<usuario>/` (permisos 0600), muestra resumen y fallas, sale con el mismo código | `suite_test.py` |
| 3. `ORQUESTADOR.md` | De 24 KB a unos 8 KB: principios, registro, cuándo parar e índice. Cada fase, en `.agents/fases/`. Los § conservan su número | `kit_test.py` (`ProtocoloPorFases`) |

Las pruebas se escribieron antes y fallaron (9 fallas y 1 error); después, en verde.
El reparto se comparó renglón por renglón con el original: solo cambiaron títulos, el enlace a la matriz y la indicación de cómo leerlo.

## Revisión y verificación
- Revisores: alcance, dos rondas; aprobado. Corregido: `make: ***` tapaba fallas no reconocidas, faltaba el archivo en los errores de eslint, el tablero no mostraba `T-NUE-155` y F4 no nombraba `pantallas.md`.
- `make test`: 134 paquetes de Go, 7890 pruebas de Vitest, 33 del kit y 24 de documentación. `make lint` en verde, adaptadores al día, guardarraíles sin errores.
- e2e: no se corrió; no cambia nada de la caja. Sin entrada en el `CHANGELOG`: no cambia el sistema.

## Pendiente
- `make plugin` no se corrió: instala el plugin en la configuración de Claude Code, fuera del repo. Mientras tanto los comandos viejos sirven igual.
