# Guía del kit de agentes del POS

Este kit hace que Claude Code trabaje el proyecto siempre igual: una tarea por vez, con un orquestador que delega en especialistas, pruebas primero, revisión independiente, verificación con evidencia y dos paradas para que vos apruebes. Otra herramienta puede seguirlo leyendo `AGENTS.md`.

---

## 1. Cómo está armado

| Fuente (se edita a mano) | Generado (no se edita) |
| :--- | :--- |
| `CLAUDE.md` (reglas), `.agents/ORQUESTADOR.md` y `.agents/fases/` (protocolo), `.agents/roles/`, `.agents/flujos/`, `.agents/skills/`, `.agents/adaptadores/claude/hooks/`, `.agents/config/agentes.json` | `plugins/pos/` y `.claude-plugin/` (plugin de Claude Code), `AGENTS.md` (otras herramientas) |

Además: `scripts/agentes/` (generador, guardarraíles, trazabilidad, estado, hooks de git) y `docs/tareas/<ID>/` (registro de cada tarea).

**Regla de mantenimiento:** se edita la fuente, se corre `python3 scripts/agentes/generar.py` y después `make plugin`, que deja el plugin instalado igual al del repositorio. El pre-commit avisa si te olvidaste de generar, y un hook bloquea editar los archivos generados.

---

## 2. Instalación (una vez)

```bash
sh scripts/agentes/instalar.sh
```
Genera los adaptadores y activa los hooks de git. Después, en Claude Code:
```bash
/plugin marketplace add ./
/plugin install pos@pos-local
```
Requisito: `python3`.

---

## 3. Uso

- **Claude Code:** comandos `/pos:…` (sección 5). Las skills se cargan solas cuando el tema aparece. Los hooks muestran el estado del plan al iniciar y bloquean editar el documento maestro, migraciones commiteadas, secretos y archivos generados.
- **Otra herramienta:** pedile «Leé `AGENTS.md` y `.agents/ORQUESTADOR.md` y seguí `.agents/flujos/tarea.md` con <ID>, en modo secuencial».

---

## 4. El ciclo de una tarea (ejemplo: T-PC1-02 Dinero y cantidades)

| Paso | Qué hace el orquestador | Qué hacés vos |
| :--- | :--- | :--- |
| F0 Contexto | Lee CLAUDE.md, la tarea, RF/RN/CP citados; crea `docs/tareas/T-PC1-02/ESTADO.md`. | — |
| F1 Análisis | `analista-requisitos` arma `01-analisis.md`: en alcance, fuera de alcance, huecos (ej.: "¿mostramos `,00`?"). | Respondés las preguntas si las hay. |
| F2 Plan | `arquitecto` + `qa-pruebas` arman `02-plan.md`. **🛑 Te muestra el resumen.** | "Aprobado" o pedís cambios. |
| F3 Pruebas e implementación | `qa-pruebas` escribe pruebas que fallan (−2,5 → −3, $4.980 → $4.950…); `dev-backend` las pone en verde. | — |
| F4 Revisión | `revisor-dinero`, `revisor-alcance` (y los que toquen) en paralelo; corrige lo bloqueante. | — |
| F5 Verificación | `verificador` corre `make test`, `make lint`, guardarraíles y trazabilidad; deja evidencia. | — |
| F6 Documentación | `documentador`: CHANGELOG, ADR (formato de moneda), mensaje de commit. | — |
| F7 Cierre | **🛑 Te muestra qué se hizo, evidencia, cómo probarlo a mano y el commit.** | "Sí" → tilda la tarea y commitea. |

Además para y te pregunta cuando falta información en el documento, una tarea está `[Bloquea]`, el plan tiene que cambiar, hay algo destructivo o hace falta cambiar el documento maestro (sección 8 del protocolo).

Si cortás a la mitad, abrí otro chat y pedí `/pos:retomar T-PC1-02`: sigue desde `ESTADO.md`.

---

## 5. Comandos

| Comando | Cuándo usarlo | Ejemplo |
| :--- | :--- | :--- |
| `tarea <ID>` | **El de todos los días.** Una tarea completa con las dos paradas. | `/pos:tarea T-AND1-01` |
| `estado` | No sabés por cuál seguir: próxima tarea, avance, bloqueos y lo que te espera. | `/pos:estado` |
| `retomar <ID>` | Una tarea quedó a medias. | `/pos:retomar T-AND1-01` |
| `corregir <descripción>` | Un error: primero una prueba que lo reproduce, después el arreglo. | `/pos:corregir el vuelto da $1 de más con F5+F6` |
| `auditar <parte>` | Revisar una parte suelta (un módulo, un flujo, una pantalla o lo visual) sin tocar código. Te da la lista y vos elegís qué corregir. | `/pos:auditar pantalla Productos` |
| `migracion <descripción>` | Una migración SQL nueva y segura. | `/pos:migracion tablas de turno de caja` |
| `disenar <pantalla>` | Dibujar una pantalla que no tiene lámina y aprobarla antes de programarla. | `/pos:disenar ficha del proveedor` |
| `decision <tema>` | Registrar una decisión técnica (ADR). | `/pos:decision formato de fechas en SQLite` |
| `proponer-cambio <qué>` | Algo del documento maestro está mal o falta. Nunca lo edita solo. | `/pos:proponer-cambio falta la tecla para gastos` |
| `persona <ID>` | Guía paso a paso para lo que tenés que hacer vos (imprimir, instalar). | `/pos:persona T-PC1-17` |
| `cierre-etapa <etapa>` | Antes de pasar a la etapa siguiente (regla de oro). | `/pos:cierre-etapa AND-1` |

---

## 6. Subagentes (roles)

| Rol | Edita | Fase | Lo vas a ver cuando… |
| :--- | :---: | :---: | :--- |
| `orquestador` | registro | todas | siempre (es la sesión principal) |
| `analista-requisitos` | — | F1 | arranca una tarea |
| `investigador-apis` | — | F1–F2 | la tarea toca ARCA, MP, Epson o una librería (busca en la web) |
| `arquitecto` | — | F2 | se arma el plan |
| `qa-pruebas` | pruebas | F2–F3 | plan de pruebas y pruebas en rojo |
| `dev-backend` | Go | F3 | implementación del backend |
| `dev-frontend` | web | F3 | implementación de la caja (desde T-PC1-08) |
| `revisor-dinero` | — | F4 | hay importes, redondeos, pesables |
| `revisor-datos` | — | F4 | hay migraciones, SQL, outbox |
| `revisor-pagos` | — | F4 | hay cobros, intentos, cuenta corriente |
| `revisor-fiscal` | — | F4 | hay ARCA o facturación (PC-3) |
| `revisor-seguridad` | — | F4 | hay secretos, PIN, logs, config, instalación |
| `revisor-caja` | — | F4 | hay teclado, lector, atajos, mensajes |
| `revisor-alcance` | — | F4 | siempre |
| `revisor-pruebas` | — | F4 | la tarea es de riesgo alto (dinero, cobros, fiscal, estados, outbox, migraciones) |
| `revisor-rendimiento` | — | F4 / cierre de etapa | hay búsqueda, informes o cambios en la pantalla de caja |
| `auditor-etapa` | — | cierre de etapa | se cierra una etapa (mira el código entero) |
| `cajero-simulado` | — | cierre de etapa | se cierra una etapa o antes de instalar |
| `verificador` | — | F5 | siempre |
| `disenador` | láminas | F2, F4 | cambia algo visible |
| `documentador` | docs | F6 | siempre |

Podés llamarlos sueltos: "usá el `revisor-dinero` sobre `git diff`".

Modelos: en `.agents/config/agentes.json`. Por defecto en Claude Code: `opus` para analista, arquitecto, pruebas, desarrollo y revisores críticos; `sonnet` para revisor de caja, alcance, investigador y verificador; `haiku` para el documentador. Cambialo ahí y regenerá.

---

## 7. Skills de dominio

Se cargan solas cuando el tema aparece (o las nombrás). Todas en `.agents/skills/<nombre>/SKILL.md`:

| Skill | Tema |
| :--- | :--- |
| `dinero-centavos` | Centavos, redondeo mitad lejos de cero, precios calculados al múltiplo más cercano, pesables, prorrateo, formato |
| `sqlite-migraciones` | WAL, PRAGMAs, escritura única, migraciones con checksum, solo agregado, índices únicos |
| `outbox-idempotente` | Outbox, worker, al menos una vez, manejadores idempotentes |
| `maquinas-estados` | Venta, intento de cobro y comprobante (7.4) como tablas |
| `hexagonal-puertos` | Módulos, puertos, adaptadores real/falso, inyección |
| `teclado-lector` | Modos, detección del lector, RN-15, RN-20, atajos.json, RNF-16 |
| `escpos-tm-t20` | Bytes ESC/POS, PC858, cajón, contenido 11.1, golden files |
| `arca-wsfev1` | WSAA, WSFEv1, Factura C / NC C, cola, idempotencia, QR |
| `mercadopago-orders` | Modo Manual, Orders, intentos, poller, transferencias |
| `seguridad-secretos` | Clave de datos, AES-GCM, Argon2id, PIN, RN-21, logs |
| `trazabilidad-gherkin` | IDs en pruebas, escenarios por etapa, terminado |
| `importador-starpos` | CSV, codificación, reglas de códigos de RF-49 |
| `frontend-svelte` | Svelte 5, Tailwind 4, API/WS, Vitest/Playwright |
| `backend-go` | net/http, configuración, slog, errores, pruebas |
| `diseno-pantallas` | Lienzo «POS desde cero», piezas base y comparación lado a lado |
| `documentacion-cambios` | CHANGELOG, ADR, propuestas, commits |

---

## 8. Guardarraíles (tres capas)

1. **Hooks de Claude Code** (plugin): bloquean al momento de editar y revisan cada archivo escrito. También frenan las esperas con `pgrep -f`. Los comandos destructivos (subir a GitHub, borrar o pisar cambios) los prohíbe `.claude/settings.json`.
2. **Hooks de git** (para todas las herramientas y para vos):
   - `pre-commit`: adaptadores al día + `guardarrailes.py --staged`.
   - `commit-msg`: el mensaje empieza con el ID (`T-PC1-10: …`), o `Agentes:` / `Docs:`.
3. **Verificación** (F5): `guardarrailes.py --base <commit-base>`.

Qué detecta: `float` en el backend, redondeo fuera de `shared/dinero`, servidor fuera de `127.0.0.1`, dominio que importa infraestructura, `DELETE` en tablas de registro, migraciones editadas, documento maestro editado, archivos o tokens secretos, pruebas con ARCA producción / impresora real / `/var/lib/pos`; y avisa por `external_reference` sin intento, logs con secretos, `parseFloat`/`toFixed`, pruebas sin IDs y commits de código sin CHANGELOG.

- **Excepción justificada:** comentario `guardarrailes:permitir <motivo>` en la línea.
- **Cambio aprobado del documento maestro:** `POS_DOC_APROBADO=1 git commit -m "Docs: aplica propuesta 0003"`.
- **Saltear todo (emergencia):** `git commit --no-verify` (no lo uses con agentes).

---

## 9. Scripts

```bash
python3 scripts/agentes/estado.py                     # próxima tarea y avance
python3 scripts/agentes/estado.py --tarea T-PC1-16    # IDs de la tarea con su texto del documento, bloqueos, registro
python3 scripts/agentes/estado.py --completo          # tablero: lo incompleto, lo abierto y lo que está sin resolver
python3 scripts/agentes/estado.py --todas             # todas las etapas, con lo ya hecho
python3 scripts/agentes/suite.py make test            # corre la suite: resumen y fallas; salida entera a un archivo
python3 scripts/agentes/trazabilidad.py --tarea T-PC1-16
python3 scripts/agentes/trazabilidad.py --etapa PC-1 --md
python3 scripts/agentes/trazabilidad.py --id CP-40
python3 scripts/agentes/guardarrailes.py --base <commit>   # o --staged / --todo / --archivos a.go
python3 scripts/agentes/generar.py                    # regenerar adaptadores
python3 scripts/agentes/generar.py --check            # ¿están al día?
make plugin                                           # plugin instalado = el del repositorio
make test-agentes                                     # pruebas del kit (frenos, trazabilidad, plugin)
```

---

## 10. Registro de tareas (`docs/tareas/<ID>/`)

`ESTADO.md` (fase, próximo paso, preguntas, bitácora) + un archivo por fase (`01-analisis.md` … `06-cierre.md`). Se versiona: queda como historia de por qué se hizo cada cosa y permite seguir una tarea en otro chat. Nunca lleva secretos.

---

## 11. Personalizar

| Quiero… | Hago… |
| :--- | :--- |
| Cambiar cómo trabaja un especialista | Edito `.agents/roles/<rol>.md` → `generar.py` |
| Agregar un especialista | Copio un rol, cambio `name` (= nombre de archivo), `description`, `modo` (`edita`/`solo_lectura`), `nivel` (`alto`/`medio`/`rapido`), `skills` → `generar.py`. Si es revisor, lo sumo a la matriz de `.agents/fases/revisores.md` |
| Agregar un comando | Nuevo `.agents/flujos/<nombre>.md` con `name`, `description`, `argumento`; uso `{{ARGUMENTOS}}` en el cuerpo → `generar.py` |
| Agregar conocimiento | Nueva carpeta `.agents/skills/<nombre>/SKILL.md` (`name` = carpeta, `description` ≤ 1024 caracteres que diga cuándo usarla) → `generar.py` |
| Cambiar modelos o herramientas | `.agents/config/agentes.json` → `generar.py` |
| Cambiar las reglas del proyecto | `CLAUDE.md` (corto: se carga en cada sesión y en cada subagente; el detalle va en un ADR o una guía) |

---

## 12. Problemas frecuentes

| Problema | Solución |
| :--- | :--- |
| El commit falla con "Adaptadores desactualizados" | `python3 scripts/agentes/generar.py` y volvé a agregar los archivos |
| Claude Code no muestra `/pos:…` | `/plugin` → ver que `pos` esté habilitado; reiniciar. Probar `claude --plugin-dir ./plugins/pos` |
| El hook bloquea un archivo que sí tengo que editar | Si es generado, editá la fuente; si es una migración commiteada, creá otra; si es el documento maestro, `proponer-cambio` |
| Un falso positivo de guardarraíles | `guardarrailes:permitir <motivo>` en esa línea (queda en el código y se revisa) |
| La herramienta no tiene subagentes | Usa el modo secuencial del protocolo (anuncia `▶ Rol: …`) |
