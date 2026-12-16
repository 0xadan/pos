# Análisis — T-PC6-14 Backup sin frase en el Cierre Z

## Tarea (del plan)
> La frase del Dueño se carga y se confirma una sola vez, con PIN y auditoría; desde ahí cada Cierre Z crea su backup sin pedirla. Se pide solo para restaurar. Necesita ADR (qué se guarda —nunca la frase—, cifrado con la clave de datos, y qué pasa al cambiarla).
>
> *Acepta:* con la frase cargada, un Z sin `frase_backup` crea un backup que se restaura con esa frase en una carpeta nueva y no abre con otra (CP-44); sin frase cargada el Z cierra igual y avisa; dos frases distintas se rechazan; los backups ya creados se siguen restaurando; la frase y su clave no aparecen en logs, API ni auditoría.

Marcas: ninguna.

## En alcance
| ID | Qué pide | Parte de esta tarea |
| :--- | :--- | :--- |
| RNF-04 | Frase → Argon2id → clave que cifra backups; «se pide solo para restaurar»; secretos con la clave de datos; nada en logs | cargar, guardar cifrado y usar la clave derivada |
| RN-07 | Backup cifrado al confirmar el Z | que no dependa de escribir la frase |
| RF-25 | Backup al cierre con config y clave de datos envuelta | igual formato (`POS-BKP1`, ADR 0026) |
| RN-21 | Configuración sensible con PIN y auditoría | cargar o cambiar la frase |
| RNF-11 / CP-44 | Restaurar en otra PC con el último backup y la frase | sin cambios al restaurar; se prueba |
| RF-75 | Avisos de salud | el aviso «faltó la frase» ya existe; el Z devuelve el estado de **su** backup |
| Sección 13, paso 4 | En el primer arranque se pide el PIN y la frase para backups | `crear-backup` deja la frase cargada |

### Escenarios de la etapa
- El maestro no tiene escenarios `@PC-6` para esto. Se apoya en `@PC-1` (backup al cierre) y `@PC-4` HU-06 «Backup del Cierre Z en Drive», que tienen que seguir en verde.

### Reglas de CLAUDE.md que aplican
Secretos (AES-256-GCM con la clave de datos, nunca en repo, logs, API ni auditoría), auditoría y PIN (RN-21), offline (todo es local), el backup va después del commit del Z y nunca lo frena.

## Backend / Pantalla diferida
- Backend: guardar la clave derivada, dos rutas, uso en el Z, `crear-backup`, ADR.
- Pantalla diferida: sección para cargar o cambiar la frase (Configuración), quitar el campo «frase» del Cierre Z y mostrar el estado del backup del Z.

## Fuera de alcance
- Reglas de complejidad de la frase (el maestro no las pide). Recifrar backups viejos al cambiarla.
- `actualizar-guardia`, `volver-atras` y `restaurar-backup` siguen pidiendo la frase: restauran (o pueden tener que restaurar).
- Pruebas de corte y restauración automática → T-PC6-11. Diagnóstico → T-PC6-12.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Con la frase cargada, ¿qué pasa si el Z trae `frase_backup`? | a) se ignora; b) gana la del pedido | a: la cargada está confirmada; una mal tipeada dejaría un backup que no abre | no |
| 2 | Sin frase cargada y con `frase_backup` (pantalla actual) | a) sigue como hoy, sin guardarla; b) se rechaza | a: la pantalla actual no se rompe hasta rediseñarla | no |
| 3 | `crear-backup` (primer arranque) | a) no cambia; b) deja cargada la frase, y con frase ya cargada no la vuelve a pedir | b: «una sola vez» y «solo para restaurar»; si no, el Dueño la cargaría dos veces | no |
| 4 | Qué frases se aceptan | a) cualquiera no vacía; b) además, sin espacios en las puntas, sin caracteres de control y hasta 200 caracteres | b: una frase que no se puede volver a tipear en la terminal es un backup perdido | no |
