# Guía del kit multiagente del POS

Este kit hace que **cualquier agente de código** (Claude Code, Antigravity, Cursor…) trabaje el proyecto igual: una tarea del plan por vez, con un orquestador que delega en especialistas, pruebas primero, revisión independiente, verificación con evidencia y dos paradas para que vos apruebes.

---

## 1. Cómo está armado

```text
            FUENTE (se edita a mano)                         GENERADO (no se edita)
┌──────────────────────────────────────────┐     ┌───────────────────────────────────────────┐
│ CLAUDE.md                reglas          │     │ AGENTS.md            Antigravity, Cursor  │
│ .agents/ORQUESTADOR.md   protocolo       │     │                      y otras              │
│ .agents/roles/*.md       21 roles        │ ──▶ │ plugins/pos/         plugin Claude Code   │
│ .agents/flujos/*.md      21 comandos     │     │ .agents/agents/      subagentes Antigravity│
│ .agents/skills/*/        16 skills       │ generar.py │ .agents/skills/pos-*  comandos como skills│
│ .agents/rules/*.md       reglas por glob │     │                                           │
│ .agents/plantillas/      registro        │     │                                           │
│ .agents/config/agentes.json  modelos     │     └───────────────────────────────────────────┘
└──────────────────────────────────────────┘
        + scripts/agentes/  (generador, guardarraíles, trazabilidad, estado, hooks de git)
        + docs/tareas/<ID>/ (registro de cada tarea: el traspaso entre agentes)
```

**Regla de mantenimiento:** se edita solo la columna de la izquierda y después se corre `python3 scripts/agentes/generar.py`. El pre-commit avisa si te olvidaste, y el hook de Claude Code bloquea editar los archivos generados.

---

## 2. Instalación (una vez)

1. Descomprimí el kit en la **raíz del repositorio** (donde están `CLAUDE.md` y `docs/`).
2. Asegurate de que el documento maestro esté en `docs/analisis-funcional.md` y el plan en `docs/PLAN_IMPLEMENTACION.md`.
3. Corré:
   ```bash
   sh scripts/agentes/instalar.sh
   ```
   Genera todos los adaptadores y activa los hooks de git (`core.hooksPath`).
4. Cuando exista el `Makefile` (T-PC1-01), agregale al final:
   ```make
   include scripts/agentes/Makefile.agentes
   ```
   Te deja `make agentes`, `make estado`, `make guardarrailes BASE=<commit>`, `make trazabilidad TAREA=T-PC1-05`.
5. Commit: `git add -A && git commit -m "Agentes: agrega kit multiagente"`.

Requisito: `python3` (viene con Linux Mint). Nada más.

---

## 3. Uso según la herramienta

### Claude Code (plugin `pos`)
```bash
claude
/plugin marketplace add ./
/plugin install pos@pos-local
```
(Para probar sin instalar: `claude --plugin-dir ./plugins/pos`.)
- Comandos: `/pos:tarea T-PC1-02`, `/pos:siguiente`, `/pos:retomar T-PC1-02`, `/pos:revisar`… (lista completa en la sección 5).
- Subagentes: los 15 especialistas quedan disponibles (`/agents` para verlos). El orquestador sos vos en la sesión principal, guiado por el comando.
- Skills: las 15 de dominio se cargan solas cuando el tema aparece.
- Hooks: al iniciar sesión te muestra el estado del plan; bloquea editar el documento maestro, migraciones commiteadas, secretos y archivos generados; corre los guardarraíles después de cada edición.
- Después de regenerar el kit: `/plugin` → actualizar el plugin `pos` (o reiniciá Claude Code).

### Antigravity
No hay que instalar nada: al abrir la carpeta toma
- `AGENTS.md` (reglas, siempre activas),
- `.agents/rules/*.md` (reglas por tipo de archivo: Go, migraciones, frontend, pruebas, config, documento maestro),
- `.agents/skills/` (skills de dominio + comandos `pos-*`),
- `.agents/agents/` (subagentes; `orquestador` como agente principal).
- Comandos: `/pos-tarea T-PC1-02`, `/pos-siguiente`, `/pos-retomar T-PC1-02`… En el CLI cada skill es un comando; en la App escribí `/pos-tarea` en el cuadro de mensaje.
- Elegí `orquestador` como agente principal en `/agents` para que delegue en los demás.
- Si tu versión de Antigravity tiene más herramientas para subagentes (por ejemplo `write_to_file`), agregalas en `.agents/config/agentes.json` → `antigravity.herramientas` y regenerá. Un nombre mal escrito puede colgar al subagente: usá solo nombres que figuren en la documentación.

### Cualquier otra herramienta (Cursor, Copilot, OpenCode, Aider…)
Casi todas leen `AGENTS.md`. Si no tienen comandos ni subagentes, pedí:
> Leé `AGENTS.md` y `.agents/ORQUESTADOR.md` y seguí `.agents/flujos/tarea.md` con T-PC1-02, en modo secuencial.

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

Si cortás a la mitad (o se te acaban los créditos de una herramienta), abrí otra y pedí `retomar T-PC1-02`: sigue desde `ESTADO.md`.

---

## 5. Comandos (flujos)

Invocación: Claude Code `/pos:<nombre>` · Antigravity `/pos-<nombre>`.

| Comando | Cuándo usarlo | Ejemplo |
| :--- | :--- | :--- |
| `tarea <ID>` | **El de todos los días.** Una tarea completa con las dos paradas. | `/pos:tarea T-PC1-03` |
| `siguiente` | No sabés por cuál seguir: muestra la próxima, bloqueos y avance. | `/pos:siguiente` |
| `retomar <ID>` | Una tarea quedó a medias (en esta u otra herramienta). | `/pos-retomar T-PC1-03` |
| `analizar <ID>` | Ver alcance y preguntas de una tarea antes de decidir encararla. | `/pos:analizar T-PC1-17` |
| `planificar <ID>` | Solo hasta el plan aprobado (para implementar otro día u otra herramienta). | `/pos:planificar T-PC1-10` |
| `implementar <ID>` | Con el plan ya aprobado: pruebas, código, revisión, verificación, cierre. | `/pos:implementar T-PC1-10` |
| `revisar [ID o rango]` | Revisión multiagente de cambios (de una tarea, de `main..HEAD` o sin commitear). | `/pos:revisar main..HEAD` |
| `verificar <ID>` | Definición de terminado con evidencia. | `/pos:verificar T-PC1-10` |
| `cerrar <ID>` | Documentación, parada de cierre, tilde y commit. | `/pos:cerrar T-PC1-10` |
| `corregir <descripción>` | Un error: primero una prueba que lo reproduce, después el arreglo. | `/pos:corregir el vuelto da $1 de más con F5+F6` |
| `migracion <descripción>` | Una migración SQL nueva y segura. | `/pos:migracion tablas de turno de caja` |
| `decision <tema>` | Registrar una decisión técnica (ADR). | `/pos:decision formato de fechas en SQLite` |
| `proponer-cambio <qué>` | Algo del documento maestro está mal o falta. Nunca lo edita solo. | `/pos:proponer-cambio falta la tecla para gastos` |
| `persona <ID>` | Guía paso a paso para lo que tenés que hacer vos (medir RAM, imprimir, instalar). | `/pos:persona T-PC1-08` |
| `trazabilidad [ID/etapa]` | Qué requisitos tienen pruebas y cuáles no. | `/pos:trazabilidad PC-1` |
| `estado` | Tablero del proyecto: avance, tareas abiertas, propuestas pendientes. | `/pos:estado` |
| `cierre-etapa <etapa>` | Antes de pasar de PC-1 a PC-2 (regla de oro). | `/pos:cierre-etapa PC-1` |
| `autonomia [cambio]` | **Hasta dónde trabajan sin vos**: nivel 1 a 4, límite, modo y carriles. | `/pos:autonomia nivel 4 hasta PC-6` |
| `disenar [ID]` | **Ver y aprobar el diseño de las pantallas** antes de que se programen. | `/pos:disenar` |
| `aprobar [ID]` | Los planes y preguntas que la corrida dejó esperándote, todos juntos. | `/pos:aprobar` |
| `autonomo` | Lo usa la corrida (`make autonomo`); no se llama a mano. | — |

### Trabajar sin estar presente

1. Elegí el nivel y el límite: `/pos:autonomia` (o `make autonomia` para verlo).

   | Nivel | Decide solo | Frena y te espera |
   | :--- | :--- | :--- |
   | 1 · Con vos | Nada | Plan y cierre de cada tarea |
   | 2 · Planes tuyos | Implementa, revisa, cierra e integra lo que aprobaste; prepara los planes siguientes | Cada plan (`/pos:aprobar`) y el cierre de etapa |
   | 3 · Etapa sola | Además aprueba planes y cierres y corrige la auditoría | Al terminar cada etapa, hasta que pongas el tag |
   | 4 · Hasta el límite | Además pone el tag, encadena etapas y adelanta la siguiente | Solo el límite o la hora de corte |

   Nunca decide solo: el diseño de caja, cobro, ofertas y cierre, el documento maestro, credenciales y servicios reales, pasos `[Persona]`, dependencias nuevas, borrar datos, sumar alcance.
2. Lanzá: `make autonomo` (o `make autonomo FONDO=1`). Ver cómo va: `make autonomo-estado`. Frenar: `make autonomo-parar`.
   Después de cada integración la corrida sube `main` a GitHub sola, y ninguna etapa se cierra sin el CI en verde.
   **Con Claude y Antigravity a la vez:** `python3 scripts/agentes/autonomia.py poner motores claude,agy,agy` (c1, c2, c3) y `make autonomo`. Lo de riesgo alto y los cierres van solo a Claude. Si uno se queda sin cupo, espera y sigue solo con la misma tarea; `make autonomo-estado` muestra el motor de cada carril y hasta qué hora espera. Detalle en `.agents/ORQUESTADOR.md` §12.1.
3. Al volver: `make autonomo-estado` muestra «Para el Dueño»; `/pos:aprobar` resuelve lo que espera.

**Backend primero.** Con `modo: backend` cada tarea cierra su parte de Go y API, queda `cerrada salvo [Frontend]` y anota su pantalla en `docs/tareas/FRONTEND-PENDIENTE.md`. Cuando quieras empezar las pantallas: `/pos:autonomia modo diseno` y `make autonomo` (el diseñador las dibuja en estilo Mostrador), después `/pos:disenar` para verlas en Claude Design y aprobarlas o pedir cambios, y recién ahí `/pos:autonomia modo frontend`, que solo programa lo aprobado (caja, cobro, ofertas y cierre, solo por vos; las secundarias, también por el Dueño delegado). Detalle en `.agents/ORQUESTADOR.md` §12.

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
| `documentador` | docs | F6 | siempre |

Podés llamarlos sueltos: "usá el `revisor-dinero` sobre `git diff`" (Claude Code), `@revisor-dinero` (Antigravity).

Modelos: en `.agents/config/agentes.json`. Por defecto en Claude Code: `opus` para analista, arquitecto, pruebas, desarrollo y revisores críticos; `sonnet` para revisor de caja, alcance, investigador y verificador; `haiku` para el documentador. Cambialo ahí y regenerá.

---

## 7. Skills de dominio

Se cargan solas cuando el tema aparece (o las nombrás). Todas en `.agents/skills/<nombre>/SKILL.md`:

| Skill | Tema |
| :--- | :--- |
| `dinero-centavos` | Centavos, redondeo mitad lejos de cero, precios calculados hacia arriba, pesables, prorrateo, formato |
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
| `documentacion-cambios` | CHANGELOG, ADR, propuestas, commits |

---

## 8. Guardarraíles (tres capas)

1. **Hooks de Claude Code** (plugin): bloquean al momento de editar y revisan cada archivo escrito. En los carriles de la corrida autónoma frenan además `git push`, `reset --hard`, `rm -rf`, `sudo` y las ediciones de `frontend/` en modo backend; en toda sesión, las esperas con `pgrep -f`. La lista de prohibidos de `.claude/settings.json` está versionada para que la tenga cada worktree.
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
python3 scripts/agentes/estado.py --completo          # todas las etapas
python3 scripts/agentes/trazabilidad.py --tarea T-PC1-16
python3 scripts/agentes/trazabilidad.py --etapa PC-1 --md
python3 scripts/agentes/trazabilidad.py --id CP-40
python3 scripts/agentes/guardarrailes.py --base <commit>   # o --staged / --todo / --archivos a.go
python3 scripts/agentes/generar.py                    # regenerar adaptadores
python3 scripts/agentes/generar.py --check            # ¿están al día?
python3 scripts/agentes/generar.py --destinos claude              # solo algunos
python3 scripts/agentes/autonomia.py ver              # nivel, límite, modo (poner <campo> <valor> para cambiar)
python3 scripts/agentes/cola.py estado                # tareas en curso, bloqueadas y cierres de la corrida
scripts/agentes/paralelo.sh · carril.sh · autonomo.sh # corrida autónoma (make autonomo / autonomo-estado / autonomo-parar)
make test-agentes                                     # pruebas del kit (cola, autonomía, hooks)
```

---

## 10. Registro de tareas (`docs/tareas/<ID>/`)

`ESTADO.md` (fase, próximo paso, preguntas, bitácora) + un archivo por fase (`01-analisis.md` … `06-cierre.md`). Se versiona: queda como historia de por qué se hizo cada cosa y permite pasar una tarea de una herramienta a otra. Nunca lleva secretos.

---

## 11. Personalizar

| Quiero… | Hago… |
| :--- | :--- |
| Cambiar cómo trabaja un especialista | Edito `.agents/roles/<rol>.md` → `generar.py` |
| Agregar un especialista | Copio un rol, cambio `name` (= nombre de archivo), `description`, `modo` (`edita`/`solo_lectura`), `nivel` (`alto`/`medio`/`rapido`), `skills` → `generar.py`. Si es revisor, lo sumo a la matriz de `.agents/ORQUESTADOR.md` §6 |
| Agregar un comando | Nuevo `.agents/flujos/<nombre>.md` con `name`, `description`, `argumento`; uso `{{ARGUMENTOS}}` en el cuerpo → `generar.py` |
| Agregar conocimiento | Nueva carpeta `.agents/skills/<nombre>/SKILL.md` (`name` = carpeta, `description` ≤ 1024 caracteres que diga cuándo usarla) → `generar.py` |
| Cambiar modelos o herramientas | `.agents/config/agentes.json` → `generar.py` |
| Generar solo para algunas herramientas | `destinos` en `agentes.json` (o `--destinos`) |
| Cambiar las reglas del proyecto | `CLAUDE.md` → `generar.py` (actualiza `AGENTS.md`) |

Opcional: si querés que Claude Code también vea el protocolo sin el plugin, agregá al final de `CLAUDE.md`:
```markdown
## Trabajo con agentes
Protocolo multiagente en `.agents/ORQUESTADOR.md`; comandos `/pos:…` del plugin `pos`; registro en `docs/tareas/<ID>/`.
```

---

## 12. Problemas frecuentes

| Problema | Solución |
| :--- | :--- |
| El commit falla con "Adaptadores desactualizados" | `python3 scripts/agentes/generar.py` y volvé a agregar los archivos |
| Claude Code no muestra `/pos:…` | `/plugin` → ver que `pos` esté habilitado; reiniciar. Probar `claude --plugin-dir ./plugins/pos` |
| Antigravity no ve los comandos | `/skills reload` (CLI) o nueva conversación; revisar Customizations |
| Un subagente de Antigravity se cuelga | Revisar `antigravity.herramientas` en `agentes.json` (nombres exactos) |
| El hook bloquea un archivo que sí tengo que editar | Si es generado, editá la fuente; si es una migración commiteada, creá otra; si es el documento maestro, `proponer-cambio` |
| Un falso positivo de guardarraíles | `guardarrailes:permitir <motivo>` en esa línea (queda en el código y se revisa) |
| La herramienta no tiene subagentes | Usa el modo secuencial del protocolo (anuncia `▶ Rol: …`) |
