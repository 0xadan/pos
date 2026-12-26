# 0121 — PIN nuevo del Dueño con la frase de las copias, solo por terminal

- Estado: aceptada (2026-12-25, Dueño)
- Tarea: T-NUE-139 (propuesta 0126)
- Requisitos: RF-26, RNF-04, RN-21, HU-03, CP-84. Completa el ADR 0006 («Un PIN olvidado no tiene recuperación») y el ADR 0063 (la frase ya no sirve solo para las copias).

## Contexto
Si el Dueño olvidaba el PIN no había forma de poner otro: la pantalla pide el actual y `dueno-pin` corta si ya hay uno. En una PC nueva, la copia recuperada trae el PIN de antes. Lo único que el Dueño guarda fuera de la PC es la frase, y la base ya tiene su clave derivada (`backup.clave_frase`).

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Por terminal, con la frase | Pide la contraseña de administrador y la frase; deja rastro; sin migración | Hay que abrir una terminal |
| B. Desde la pantalla, con la frase | Más cómodo | Una ruta sin sesión dejaría probar frases desde el mostrador |
| C. Solo con la contraseña de administrador | Sirve sin frase | Alcanza con esa contraseña para quedar como Dueño |

## Decisión
Opción A.
1. `pos-server dueno-pin restablecer`, que corre `scripts/restablecer-pin.sh`. Usa el lector sin eco: ni la frase ni el PIN entran por un pipe o como argumento. Puede correr con el servidor prendido.
2. La frase se deriva con la sal y los parámetros guardados y se compara en tiempo constante (`ClaveFrase.Coincide`). Vale solo la cargada en ese momento. Sin frase, o si no se puede leer, el comando lo dice y no pide nada.
3. Son 3 intentos de frase por corrida y otros 3 para escribir el PIN. Cada frase equivocada queda como `PIN_RECHAZADO` con motivo `frase_incorrecta`; no suma al bloqueo por 5 PIN fallidos. Si no se puede auditar, corta.
4. `RestablecerPINDueno` cambia el PIN, borra intentos y bloqueo y audita `PIN_DUENO_RESTABLECIDO` en una transacción, con la condición sobre el PIN anterior para no pisar un cambio simultáneo. `autorizado_por` queda vacío: no hubo PIN. Rige el PIN único (ADR 0107).
5. **Sin ruta en la API, a propósito.** Es una excepción a «toda función de la PC va por API», igual que recuperar una copia en una PC nueva. La pantalla solo muestra el comando.
6. En una PC sin `pos.db` no crea nada: una base vacía no tiene que aparecer antes de recuperar la copia.

## Consecuencias
- La frase vale más que antes, pero hace falta también ser administrador de la PC, y quien lo es ya puede tocar la base.
- Sin PIN y sin frase sigue sin haber salida.
- Una pantalla donde el Dueño ya había entrado sigue abierta, igual que al cambiar el PIN. Para cortarla hay que reiniciar.
- Sin migración ni dependencias nuevas. Cambios en `CLAUDE.md`: Terminal y «Secretos».

## Cómo se revierte
Revertir el commit quita el comando y el script. Los PIN ya puestos siguen valiendo; las filas de auditoría quedan.
