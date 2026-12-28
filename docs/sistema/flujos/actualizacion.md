# Actualización

Cómo pasa la PC del local a una versión nueva: se arma un paquete, se firma, se instala con una copia previa y, si algo
sale mal, se vuelve atrás. Leelo si vas a tocar los guiones de `scripts/`, o si una actualización falló. No es la guía
para hacerlo: esa es `docs/runbooks/actualizaciones-firmadas.md`. La copia que se usa para volver es una como las demás,
y está en [Copia y restauración](backup-y-restauracion.md).

## Qué hace

Todo es por terminal, con el turno cerrado. `actualizar.sh` no lo controla: apaga la caja aunque haya un cobro en curso.
En la PC de armado se genera un paquete con el programa, los guiones y su firma. En el local, `actualizar.sh` lo
controla, pide el PIN y la contraseña de las copias, hace una copia, cambia de versión y espera un minuto a que la nueva
conteste. Si no contesta, deja todo como estaba, solo.

Dos ideas ordenan el flujo:

- **El paquete no es de confianza hasta que se comprueba**, y se comprueba con el programa que ya está instalado. Nada
  de lo que trae se ejecuta antes del PIN.
- **Volver atrás es cambiar dos cosas juntas**, el programa y los datos. Una versión nueva puede cambiar la forma de la
  base, y el programa viejo no la entendería.

### Cómo queda la PC

| Lugar | Qué hay |
| :--- | :--- |
| `/opt/pos/releases/<versión>/` | Cada versión instalada, completa. No se borran solas |
| `/opt/pos/current` | Un enlace a la que se usa. Cambiar de versión es cambiar el enlace |
| `/opt/pos/scripts/` | Los guiones que se corren siempre, copiados de la versión vigente |
| `/var/lib/pos/` | Los datos, la configuración, la clave de datos y las copias |
| `/etc/pos/firma-actualizaciones.pub` | La clave que comprueba firmas |

## Diagrama

```mermaid
flowchart TD
  A[Controlar suma, firma, contenido y fecha] -->|algo no da| X[No se tocó nada]
  A --> B[PIN y contraseña de las copias]
  B -->|no coinciden| X
  B --> C[Copiar la versión nueva y parar la caja]
  C --> D[Copia previa]
  D -->|falla| Y[Prender la versión de siempre]
  D --> E[Cambiar el enlace y prender]
  E --> F{¿Contesta la versión nueva en 60 s?}
  F -->|sí| G[Confirmada: se copian los guiones nuevos]
  F -->|no| H[Volver al enlace anterior y recuperar la copia previa]
  H -->|bien| Y
  H -->|falla| Z[Caja apagada: correr volver-atras.sh]
```

La conversación entre el guion y el programa durante estos pasos está en
[Subcomandos](../arquitectura/subcomandos.md#la-actualización).

## Paso a paso

**1. Armar el paquete.** `make paquete-release` compila y llama a `scripts/empaquetar-release.sh`. Salen tres archivos
que van siempre juntos: el paquete, su suma (`.sha256`, para saber que llegó entero) y su firma (`.firma`, para saber
quién lo armó). Adentro van el programa, la versión, la fecha de armado, los valores de fábrica de la configuración, los
guiones y la clave pública.

La firma necesita una clave que se crea una sola vez con `pos-server firma-clave nueva` y queda en la PC de armado, con
contraseña. Sin ella el paquete sale igual, sin firmar y con un aviso.

**2. Controlar, antes de tocar nada** (`scripts/actualizar.sh`). En orden:

- la suma. Si el paquete se baja de internet, la suma se escribe a mano: nunca se baja del mismo lugar;
- la firma, si la PC tiene la clave pública. Sin clave, solo avisa;
- que el paquete no traiga archivos raros;
- que no sea más viejo que el de hoy, por la fecha de armado (solo con clave pública);
- que no sea la versión que ya está en uso.

Después muestra la versión y la suma, para compararlas con las de la PC de armado.

**3. Autorizar.** `pos-server actualizar-guardia` (`backend/cmd/server/actualizacion.go`), **de la versión instalada**
(de acá en más, «el guardia»), pide el PIN del Dueño, una sola vez, y la contraseña de las copias. Si hay una cargada,
tiene que ser esa: si no, la copia previa quedaría cifrada con un error de tipeo. Son 3 intentos y cada error queda en
la auditoría. Si no hay ninguna cargada, la pide dos veces.

**4. Copiar y parar.** Recién acá se copia la versión nueva a su carpeta y se para la caja.

**5. Copia previa.** El guardia la hace con la caja parada, así no queda nada afuera. Es una de las copias que nunca se
borran. El guion guarda qué versión había y cuál es esa copia, en `.ultima-actualizacion`.

**6. Cambiar.** Mueve el enlace y prende. Al arrancar, la versión nueva pone la base al día.

**7. Esperar.** Pregunta en `/salud` hasta 60 segundos y mira que conteste **la versión nueva**, no cualquiera.

**8. Terminar.** Si anduvo, copia los guiones nuevos a `/opt/pos/scripts/`. Si no, vuelve: para, repone el enlace,
recupera la copia previa sin preguntar de nuevo y prende la de siempre.

### Volver atrás a mano

Si la versión nueva prendió pero algo anda mal, `sudo /opt/pos/scripts/volver-atras.sh`. Usa lo que quedó anotado en
`.ultima-actualizacion`, y pide el PIN y la contraseña de las copias. **Se pierde lo que se vendió después de
actualizar**, porque los datos vuelven a la copia previa. Muestra cuántas ventas, facturas y movimientos de cuentas se
pierden, y pide escribir `RECUPERAR`; si esas tres cuentas dan cero, sigue sin preguntar. Como cualquier recuperación, deja
en pausa la facturación automática, salvo que la versión a la que se vuelve sea anterior a ese freno. La vuelta
automática no la pausa: la copia es de un momento antes y la versión que no arrancó no llegó a facturar (ADR 0083).

Se usa enseguida o no se usa. `.ultima-actualizacion` queda guardado también después de una vuelta automática: correrlo
semanas más tarde lleva los datos a los de aquel día.

### Instalar

`scripts/instalar.sh` prepara una PC: usuarios, carpetas, impresora, servicio, reloj y la caja que se abre sola. Se puede
repetir sin romper nada, y de eso salen tres cuidados:

- **No pisa la configuración** que ya está, ni la clave pública.
- **No cambia de versión.** Si ya hay una en uso, copia la del paquete al lado, pero el enlace queda donde estaba. Para
  actualizar está `actualizar.sh`.
- **El modo de ARCA** (facturas de prueba o de verdad) se elige acá. Lo pregunta la primera vez, después lo conserva, y
  nunca elige producción solo. Antes de cambiarlo le pregunta a la base si lo acepta.

Hace falta volver a correrlo cuando cambia `pos.service` (la definición del servicio de Linux): `actualizar.sh` no lo
toca, pero avisa y da el comando exacto.

En una PC sin datos sigue `scripts/primer-arranque.sh`: primer PIN, datos del local y primera copia, que deja cargada la
contraseña. Para reemplazar una PC rota no se usa: sigue [recuperar una copia](backup-y-restauracion.md).

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué ve quien corre el guion |
| :--- | :--- | :--- |
| **Sin internet** | Con el paquete en un pendrive no hace falta | Nada |
| **Suma, firma o fecha que no dan** | No se instaló nada y la caja sigue prendida | Qué falló |
| **PIN equivocado** | Lo mismo | Nada: el guion termina sin decir por qué. Hay que correrlo de nuevo |
| **Contraseña equivocada** | Lo mismo | «No se actualizó nada.», al tercer error |
| **Falla la copia previa** | La caja vuelve a prender con la versión de siempre | Nada claro: el guion termina con error y sin explicar |
| **La versión nueva no contesta** | Vuelve sola a la anterior, con los datos de la copia previa | Que se restauró la versión anterior |
| **Falla también la vuelta** | La caja queda **apagada**, para no usar una base a medio recuperar | Que hay que correr `volver-atras.sh` |
| **Se corta el guion antes de cambiar** | Prende la caja que había parado | El corte |
| **Se corta la luz después de la copia previa** | Al volver arranca la versión a la que apunta el enlace; ya nadie espera los 60 segundos | Si no anda, `volver-atras.sh` tiene los datos anotados |
| **Se repite con la misma versión** | Se niega | Que esa versión ya es la activa |

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Qué lleva el paquete | `scripts/empaquetar-release.sh` y, si se copia a la PC, `scripts/instalar.sh` **y** `scripts/actualizar.sh` |
| Un control más antes de instalar | `scripts/mint/comun.sh` y los dos guiones que instalan |
| Cuánto se espera a la versión nueva | `POS_ROLLBACK_TIMEOUT_SEG`, en `scripts/mint/comun.sh` |
| Una variable del servicio | `scripts/mint/pos.service`, `instalar.sh` y `comun.sh`. En las PC ya instaladas hay que reinstalar |
| Un archivo de configuración nuevo | `config/`, con valores de fábrica también en el código: `actualizar.sh` no copia la configuración |
| Los mensajes entre guion y guardia | `actualizar.sh` y `actualizacion.go`. El guardia que corre es siempre el de la versión **anterior** |
| La firma | `backend/internal/shared/firma/` y `backend/cmd/server/firma.go` |

El motivo de cada decisión está en `docs/decisiones/0027-instalacion-actualizacion-rollback.md` y
`0138-firma-de-las-actualizaciones.md`; las reglas, en `.claude/rules/instalacion.md`.

## Pruebas que lo cuidan

- `scripts/mint/instalacion_test.sh`: corre los guiones de verdad en carpetas temporales, con comandos del sistema
  falsos. Cubre repetir la instalación, firmas, paquetes alterados, la vuelta automática y la manual. Entra en `make
  test`.
- `backend/cmd/server/actualizacion_test.go`: el guardia, los intentos de la contraseña y una versión que rompe la base.
- `backend/cmd/server/firma_test.go` y `backend/internal/shared/firma/firma_test.go`.
