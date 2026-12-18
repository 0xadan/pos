# Plan de pantalla — T-PC6-14 (modo frontend, carril c2)

Diseño aprobado: `docs/tareas/T-PC6-14/diseno.md` (14 artboards en `../pos-rediseno/bocetos/T-PC6-14/render/`). Contrato: `02-plan.md` → «Contrato de la API». Sin cambios de backend salvo el punto 5.

## Tanda 1 — Configuración → «Frase del backup» (zona `pantalla-configuracion`)
1. `lib/backupsApi.ts`: `estadoFrase()` (`GET /api/backups/frase` → `{cargada, cargadaEn}`) y `cargarFrase({pin, frase, confirmacion})` (`POST`, 204). Errores con los códigos del contrato.
2. `components/configuracion/FraseBackup.svelte` (segunda tarjeta de «Backup», debajo de `BackupDrive`, misma forma): «✕ Sin cargar» + aviso rojo fijo + «Cargar frase»; «✓ Cargada el dd/mm/aaaa» + «Cambiar». Modal único (cargar/cambiar, 640 px): dos campos, casilla «Ver la frase», notas fijas («Anotala fuera de la PC. Sin ella no se puede restaurar.»; al cambiar, además «Los backups de antes se abren con la frase anterior.»), primaria «… · PIN». Validación local: vacía → «Escribí la frase.»; distintas → «Las dos frases no coinciden.» (antes de abrir el PIN); `frase_invalida` → «Sin espacios al principio o al final y hasta 200 caracteres.». Luego modal PIN (siempre, aunque el Dueño esté verificado) con «Cargar la frase del backup» / «Cambiar la frase del backup». Errores de PIN con los componentes de T-PC4-02. La frase y el PIN nunca van a logs, `console`, localStorage ni al DOM fuera de los inputs; se limpian al cerrar.
3. Solo Dueño. Operable con mouse/táctil; sin teclas nuevas.

## Tanda 2 — Cierre Z (zona `caja`)
4. `lib/cajaApi.ts`: `cerrarZ` deja de mandar `frase_backup`; el resultado suma `backup: {estado, texto}` (`LOCAL, PENDIENTE, SUBIDO, NO_SUBIDO, NO_CREADO, SIN_FRASE, SIN_DATO`); `frase_ignorada` no se muestra.
5. `ModalDeclaracion.svelte`: sacar el campo, su estado, validación y captura RN-15; Enter ya no cierra, solo el botón. Turno cerrado: tercer renglón «Backup · <texto>» (`NO_SUBIDO` en ámbar); `SIN_FRASE` → aviso grave «No se hizo el backup. Falta cargar la frase.» (+ botón «Cargar frase» solo Dueño, lleva a Configuración); `NO_CREADO` → «No se pudo crear el backup.». El Z cierra igual en todos los casos.
6. Retirar `frase_backup` del backend (nota del pendiente): **fuera de alcance de esta pantalla** si exige cambiar Go; se anota en `docs/ideas.md` / FRONTEND-PENDIENTE para una corrección aparte. Backend sin tocar.

## Pruebas
Vitest de `backupsApi`/`cajaApi` (mapeo, sin `frase_backup` en el cuerpo) y de la validación; e2e: `configuracion-backup-drive.spec.ts` (o `configuracion-frase-backup.spec.ts`) con cargar+PIN, cambiar, distintas, inválida, PIN malo; `caja-cierre.spec.ts` y `modales-diseno-*.spec.ts` actualizadas (CP-44 caja). Comparación lado a lado contra los PNG (rol disenador). `make test-frontend`, lint, e2e de `specs_afectadas.py`.
Revisores: alcance, caja, seguridad, disenador. Riesgo: normal (solo pantalla; maneja una frase secreta).
