# Propuesta 0126 — Poner un PIN nuevo con la frase cuando el Dueño lo olvidó

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28)
- Detectada en: auditoría del 2026-12-25, punto I39
- Sección del documento maestro: RF-26, RNF-04, RN-21, HU-03, sección 13 (puntos 4 y 9) y un CP nuevo
- Decisión técnica: necesita un ADR nuevo, que completa el ADR 0006 («Un PIN olvidado no tiene recuperación hasta T-PC1-24/26») y el ADR 0063

## Motivo
Si el Dueño olvida su PIN, hoy no hay forma de poner otro:

- **Desde la pantalla**, cambiarlo pide el PIN actual.
- **Desde la terminal**, el comando que crea el PIN contesta «El PIN ya está configurado. Para cambiarlo, usá Configuración.» y corta.

El caso más duro es el de la PC rota. El Dueño instala en una PC nueva, recupera su copia con la frase y los datos vuelven bien. Pero también vuelve el PIN que tenía la copia, y la pantalla lo pide para dejarla entrar. Si no lo recuerda, tiene todos sus datos y no puede usarlos. En la PC de siempre se sigue vendiendo, pero queda cerrado todo lo que pide el PIN: anular ventas, cambiar la configuración, los usuarios o la frase, y recuperar una copia.

La única salida es que un técnico toque la base a mano, sin que quede registrado.

La propuesta usa algo que el Dueño ya tiene guardado fuera de la PC: **la frase de las copias**. Con la frase se puede poner un PIN nuevo, y queda anotado. No borra ni cambia ningún otro dato.

Es poco frecuente, porque el PIN se usa todos los días y la instalación pide anotarlo en papel. Mientras tanto, conviene anotar el PIN y la frase juntos, fuera de la PC.

Comprobado en el código (4ef0dce7): el PIN del Dueño se escribe solo en `FijarPINDueno` (exige que no haya uno) y en `CambiarPINDueno` (exige el actual), en `shared/usuarios/servicio.go`; `runDuenoPIN` (`cmd/server/duenopin.go`) corta si ya hay PIN, antes de preguntar nada.

## Cómo funciona
1. En la PC del local, con la contraseña de administrador de Linux, se corre `sudo /opt/pos/scripts/restablecer-pin.sh`. No hace falta cerrar el sistema ni tener internet.
2. Pide la frase del Dueño, sin mostrarla. Hay 3 intentos y después corta.
3. Si la frase es la que está cargada, pide el PIN nuevo dos veces y lo guarda. Las equivocaciones al escribirlo tienen sus propios 3 intentos, como al crear el primero.
4. Desde ese momento vale el PIN nuevo y el viejo deja de servir. Si el PIN del Dueño estaba bloqueado por intentos fallidos, se desbloquea.
5. Queda en la auditoría, con fecha y hora. Cada frase equivocada también.

**Qué frase vale:** la que está cargada en ese momento. Después de recuperar una copia, es la que tenía esa copia; en una copia hecha con la frase cargada (así las hace la instalación), es la misma que se acaba de escribir para abrirla. Si la frase se cambió, la anterior no sirve.

**Sin frase cargada, o si la guardada no se puede leer, no se puede restablecer.** El comando lo dice y no toca nada: nunca pone un PIN sin comprobar la frase.

## Cambio en RF-26
**Texto actual:** «El primer PIN del Dueño se crea por terminal o desde la pantalla, solo mientras no haya ninguno.»

**Texto nuevo:** «El primer PIN del Dueño se crea por terminal o desde la pantalla, solo mientras no haya ninguno. **Si el Dueño lo olvidó, se pone uno nuevo por terminal, en la PC del local, con la frase de las copias (RNF-04): 3 intentos por vez, sin internet y auditado (`PIN_DUENO_RESTABLECIDO`; cada frase equivocada queda como `PIN_RECHAZADO`). Vale solo la frase cargada en ese momento; sin frase cargada, o si no se puede leer, no se puede. Restablecerlo levanta el bloqueo del Dueño y no cambia ningún otro dato.**»

La regla que sigue («Dos usuarios activos no pueden tener el mismo PIN…») no cambia y vale también acá.

## Cambio en RNF-04
**Texto actual:** «con Argon2id deriva la clave que cifra los backups y envuelve la clave de datos dentro de cada backup; se pide solo para cargarla y para restaurar (por terminal o desde la pantalla), y nunca se guarda.»

**Texto nuevo:** «con Argon2id deriva la clave que cifra los backups y envuelve la clave de datos dentro de cada backup; se pide solo para cargarla, para restaurar (por terminal o desde la pantalla) **y para poner un PIN nuevo si el Dueño lo olvidó (solo por terminal; se compara con la clave derivada ya guardada)**, y nunca se guarda.»

## Cambio en RN-21
**Texto actual:**

> | Crear el primer PIN del Dueño desde la pantalla | No (todavía no hay) | Sí |

**Texto nuevo:** esa fila queda igual y se agrega debajo:

> | Poner un PIN nuevo del Dueño porque lo olvidó (`PIN_DUENO_RESTABLECIDO`; solo por terminal) | No (se pide la frase del Dueño) | Sí |

## Cambio en la sección 13
### Punto 4 (primer arranque)
**Texto actual:** «se pide al Dueño su PIN y la frase para backups (se le recuerda anotarla fuera de la PC) y se cargan los datos del comercio.»

**Texto nuevo:** «se pide al Dueño su PIN y la frase para backups (se le recuerda anotar **los dos** fuera de la PC**, y que con la frase se puede poner un PIN nuevo**) y se cargan los datos del comercio.»

### Punto 9 (restauración)
**Texto actual:** «instalar en PC nueva, copiar el último backup, ingresar la frase del Dueño y ejecutar la restauración; se recupera también la clave de datos envuelta en el backup.»

**Texto nuevo:** «instalar en PC nueva, copiar el último backup, ingresar la frase del Dueño y ejecutar la restauración; se recupera también la clave de datos envuelta en el backup. **El PIN del Dueño vuelve a ser el que tenía la copia; si no lo recuerda, se pone uno nuevo con la frase (RF-26).**»

## Cambio en HU-03
**Texto actual:** no hay ningún escenario sobre el PIN olvidado. Se agrega al final:
```gherkin
  @PC-1
  Escenario: Poner un PIN nuevo con la frase
    Dado que el Dueño olvidó su PIN y la frase de las copias está cargada
    Cuando corre el comando para restablecer el PIN, escribe la frase y dos veces un PIN nuevo
    Entonces el PIN nuevo autoriza las acciones del Dueño y el anterior ya no
    Y la acción queda en LOG_AUDITORIA

  @PC-1
  Escenario: Sin la frase correcta el PIN no cambia
    Dado que el Dueño olvidó su PIN
    Cuando escribe tres veces una frase que no es la cargada
    Entonces el PIN sigue siendo el de antes
    Y los tres intentos quedan en LOG_AUDITORIA
```

## Prueba nueva en la sección de casos de prueba
**Texto actual:** no existe. **Se agrega** con el siguiente número libre (otras propuestas pendientes también suman casos) y se suma a la fila OBJ-01 de 8.2:

> | **CP-NN** | PIN olvidado (RF-26, RNF-04) | Copia recuperada en una PC nueva; el Dueño recuerda la frase y no el PIN | Con la frase de la copia pone un PIN nuevo y vincula la pantalla; el anterior no sirve. Con otra frase, o sin frase cargada, no cambia nada. Cada frase equivocada queda auditada. Ventas, facturas y configuración, iguales. | Positivo / Negativo |

## Qué se ve y dónde
El cambio del PIN no se hace en la pantalla: la pantalla solo dice cómo se hace. El dibujo va después de la aprobación.

- **«Emparejar esta pantalla»** (la que pide el PIN en una PC nueva): debajo del campo, un botón de texto **«¿Olvidaste el PIN?»**.
- **Configuración › PIN del Dueño**: el mismo botón, debajo de los tres campos.
- Los dos abren una ventana corta: «Con la frase de las copias podés poner un PIN nuevo. Se hace en esta PC, desde la terminal, con la contraseña de administrador:», el comando para copiar y un «Cerrar». No pide ni recibe ningún dato.
- **Informes › auditoría («Todo lo que se hizo»):** el renglón nuevo dice «PIN del Dueño restablecido con la frase».

**En la terminal:**

| Cuándo | Texto |
| :--- | :--- |
| Al empezar | «Frase del Dueño (no se muestra):» |
| Frase equivocada | «Esa no es la frase cargada.» |
| Tercera equivocada | «Demasiados intentos: el PIN no cambió.» |
| No hay frase | «No hay una frase cargada: el PIN no se puede restablecer.» |
| La frase guardada no se puede leer | «La frase guardada no se puede leer: el PIN no se puede restablecer.» |
| Todavía no hay PIN | «Todavía no hay un PIN: usá dueno-pin para crearlo.» |
| Terminó bien | «Listo: el PIN nuevo ya funciona. Anotalo fuera de la PC.» |

El mensaje de hoy, «El PIN ya está configurado…», suma: «Si lo olvidaste, usá restablecer-pin.sh.»

## Impacto
- **Requisitos / CP:** RF-26, RNF-04, RN-21, HU-03, sección 13 y un CP nuevo. CP-44 no cambia.
- **Código:**
  - `cmd/server`: `dueno-pin restablecer`, con el lector sin eco que ya existe (no acepta la frase por un pipe ni como argumento).
  - `shared/cifrado`: comparar una frase con la clave guardada, usando su misma sal y sus parámetros, en tiempo constante.
  - `shared/usuarios`: `RestablecerPINDueno`, que en una sola transacción cambia el PIN, borra intentos y bloqueo y audita; controla que no se repita con el de otro usuario y que nadie lo haya cambiado mientras tanto.
  - `scripts/restablecer-pin.sh`, con el entorno de los demás scripts, y su alta en `instalar.sh` y `empaquetar-release.sh`. `primer-arranque.sh` ajusta su aviso final.
- **Migraciones:** ninguna.
- **API:** ninguna ruta nueva, a propósito: una ruta que acepte la frase sin sesión dejaría probar frases desde el mostrador. El ADR lo deja escrito como excepción a «toda función de la PC va por API», igual que la recuperación en una PC nueva.
- **Pantallas:** el botón y la ventana en `Emparejar.svelte` y `PinDueno.svelte`, y el nombre de la acción en `auditoriaVista.ts`.
- **Pruebas:** Go con base temporal y lector falso: frase buena; mala tres veces; sin frase; frase ilegible; frase cambiada (la anterior no sirve); sin PIN todavía; PIN repetido con un cajero; Dueño bloqueado; cancelar a la mitad; copia recuperada en carpeta nueva; ni la frase ni el PIN en registros o auditoría. El script, en `instalacion_test.sh`. Vitest para la ventana de ayuda.
- **Documentos:** ADR nuevo, `CLAUDE.md` («Secretos» y Terminal) y `CHANGELOG.md`.

## Riesgos
- **La frase pasa a valer más.** Hoy abre las copias; con este cambio, además permite cambiar el PIN en la PC del local. Hace falta también la contraseña de administrador de Linux, y quien la tiene ya puede tocar la base a mano: no se abre una puerta nueva, y la que se usa deja rastro. Los cajeros no tienen que conocer ninguna de las dos.
- **Probar frases sin fin.** Son 3 intentos por corrida, pero se puede volver a correr. Cada intento es lento a propósito y queda auditado. No cuenta para el bloqueo por 5 PIN fallidos. No se agrega un bloqueo largo: dejaría afuera al Dueño y no frena a quien ya administra la PC. Una frase corta o fácil es un riesgo, igual que hoy para las copias.
- **Olvidar las dos cosas.** Sin PIN y sin frase sigue sin haber salida. Es a propósito, y por eso se insiste en anotarlas.
- **Recuperar después una copia vieja** trae de vuelta el PIN de esa copia. Se resuelve igual: con su frase.
- **Una pantalla donde el Dueño ya había entrado** sigue abierta, como hoy al cambiar el PIN. Si se sospecha que alguien más lo usó, hay que reiniciar la PC.

## Alternativas
- **Hacerlo todo desde la pantalla, con la frase.** Más cómodo, sin terminal. En contra: cualquiera parado frente a la caja podría probar frases, y habría que sumar bloqueos y una ruta que funcione sin haber entrado. Se puede agregar más adelante sin deshacer nada de esto.
- **Que al recuperar una copia se pida siempre un PIN nuevo.** Resuelve la PC nueva, pero no el olvido en la PC de siempre, y molesta a quien sí lo recuerda.
- **Restablecer sin frase, solo con la contraseña de administrador.** Más simple y sirve aunque no haya frase, pero alcanza con esa contraseña para quedar como Dueño.
- **Un código de recuperación aparte.** Es otro papel para guardar, y la frase ya cumple esa función.
- **No hacer nada** y confiar en el papel con el PIN. No cuesta nada, pero si falla deja al Dueño afuera de sus propios datos.

## Preguntas para el Dueño
1. ¿Está bien que se haga por terminal, con la contraseña de administrador, y que la pantalla solo explique cómo? **Recomendado: sí.** La otra opción es hacerlo todo en la pantalla.
2. Si no hay una frase cargada, ¿está bien que no se pueda restablecer? **Recomendado: sí.** La otra opción es permitirlo solo con la contraseña de administrador, y entonces la frase dejaría de proteger el PIN.

## Recomendación
Aprobarla como está: por terminal y con la frase. Resuelve los dos casos (PC nueva y PC de siempre), no toca la base de datos ni la caja y deja rastro. Esfuerzo: medio; la mayor parte son pruebas.

## Queda afuera
- El PIN olvidado de un cajero: ya lo cambia el Dueño desde Configuración › Usuarios.
- Recuperar la frase olvidada: no se puede, porque nunca se guarda.

## Respuesta del Dueño (2026-12-25)

Se aprobaron las dos opciones recomendadas: por terminal con la frase, y sin frase no se restablece (2026-12-25).

**Texto cambiado después (T-NUE-140, 2026-12-25; falta que el Dueño lo confirme):** en la ventana, la terminal, Auditoría y Hoy dice «la contraseña de las copias» en lugar de «la frase», porque así la llama Configuración › Copias de seguridad.
