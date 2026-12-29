# 0063 — Frase del backup: se guarda la clave derivada, nunca la frase

- Estado: aceptada (2026-12-15, Dueño delegado)
- Tarea: T-PC6-14
- Requisitos: RNF-04, RN-07, RN-21, RF-25, RNF-11, CP-44 (complementa el ADR 0026)

## Contexto
El Cierre Z pedía la frase del Dueño cada vez para cifrar su backup. El maestro dice que la frase se pide solo para restaurar (RNF-04) y el Dueño lo confirmó el 2026-12-15. Hay que guardar algo que permita cifrar sin tener la frase.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Guardar la clave derivada (Argon2id) con su sal, cifrada con la clave de datos | Mismo formato `POS-BKP1`; restaurar no cambia; la frase no queda en la PC | Quien tenga la base y la clave de datos puede abrir los backups hechos con esa clave |
| B. Guardar la frase cifrada | Igual de simple | La frase se podría recuperar; el plan lo prohíbe |
| C. Par de claves: la PC guarda solo la pública | Ni con la PC se abren los backups | Formato nuevo y más cripto propia; quien tiene la PC ya tiene la base entera |

## Decisión
Opción A.
1. En `secreto` (`backup.clave_frase`) va Argon2id(frase, sal de 16 bytes, `ParametrosFrase`) con la sal y los parámetros, en AES-256-GCM con la clave de datos y AAD propio.
2. Cada backup lleva esa sal y esos parámetros en la cabecera; los dos nonces son aleatorios y nuevos en cada paquete. `Restaurar` no cambió.
3. Cargar y cambiar son la misma acción: dos veces la frase, PIN del Dueño **siempre** (`SiemprePIN`, aunque esté verificado: es más estricto que la exención de RN-21 porque quien cambia la frase decide quién abre los backups) y auditoría `CONFIGURACION_CAMBIADA` sobre `backup_frase`, con «cargada» o «cambiada».
4. No se aceptan frases con espacios en las puntas, caracteres de control o más de 200 caracteres: hay que poder volver a escribirlas en la terminal para restaurar. Restaurar no valida el formato.
5. En el Z manda la frase cargada. Si además llega `frase_backup`, se ignora y la respuesta lo dice (`frase_ignorada`). No se comparan: el Cajero puede cerrar turnos y no tiene que poder probar frases. Sin frase cargada, `frase_backup` sirve como antes y no se guarda. Sin ninguna, `SIN_FRASE`: el Z cierra y avisa.
6. Una clave guardada que no se puede leer deja el backup en `FALLIDO` (aviso grave) y se arregla cargando la frase otra vez. Una falla de la base no cuenta como clave ilegible.
7. `pos-server crear-backup` (primer arranque) deja cargada la frase y, con frase cargada, no la pide. `restaurar-backup`, `volver-atras` y `actualizar-guardia` la siguen pidiendo: restauran.

## Consecuencias
- **Al cambiar la frase**, los backups ya hechos se abren con la frase que tenían. Hay que conservar la anterior mientras esos backups importen.
- **Al restaurar un backup viejo** vuelve la clave de esa época: los Z siguientes se cifran con esa frase hasta cargarla de nuevo. `restaurar-backup` lo avisa.
- Si el Dueño olvida la frase, los Z siguen haciendo backups que nadie puede abrir. La pantalla tiene que decirlo al cargarla; la restauración de prueba mensual (RF-25) es el control.
- Sin migración ni dependencias nuevas.
- Cambios en `CLAUDE.md`: «Secretos».

## Cómo se revierte
Borrar la fila `backup.clave_frase`: el Z vuelve a necesitar `frase_backup`. Los backups hechos con la clave guardada se siguen abriendo con su frase.

## Enmienda del 2026-12-29: restaurar desvincula los celulares (ADR 0143)
El punto 7 sigue igual. Además, restaurar una copia (terminal, pantalla y `--volver-atras`) desvincula todos los celulares en la misma transacción de la instalación. La cantidad va en el detalle de la auditoría. La vuelta automática de una actualización fallida no lo hace.
