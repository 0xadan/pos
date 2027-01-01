# Permisos y PIN

Quién puede hacer qué en la caja, cuándo se pide el PIN del Dueño y qué pasa si se escribe mal o se olvida. Leelo si vas
a agregar una acción delicada, cambiar un permiso o tocar una ventana que pide PIN. Las piezas del servidor están en
[shared: seguridad](../modulos/shared-seguridad.md) y cómo se controla cada ruta, en [Un pedido
HTTP](../arquitectura/pedido-http.md). La lista de acciones que piden PIN es la regla RN-21 de
`docs/analisis-funcional.md`.

## Qué hace

Hay un Dueño y cajeros, cada uno con su PIN de 4 a 8 números. La PC se empareja una sola vez y queda conectada; con la
tecla `U` se cambia quién la está usando. El Cajero no ve costos ni entra a algunas secciones, como Configuración. Para una acción delicada
hace falta el PIN del Dueño.

La idea que lo ordena todo: **la pantalla solo junta el PIN; el que decide es el servidor, en el mismo pedido que hace la
acción**. No existe un «PIN aceptado» que la pantalla pueda guardar o inventar.

### Quién necesita el PIN

| Quién opera | Qué necesita | Qué queda en la auditoría |
| :--- | :--- | :--- |
| **El Dueño, ya verificado** | Nada: puso el PIN antes | Que lo hizo y lo autorizó él |
| **El Dueño, sin verificar** | Su PIN, una vez. Con ese queda verificado | Lo mismo |
| **Un Cajero** | El PIN del Dueño, **cada vez** | Que lo hizo el Cajero y lo autorizó el Dueño |
| **Un Cajero con permiso** | Nada, en las tres acciones que se le pueden habilitar | Que lo hizo el Cajero, por permiso |

Con sorteos, **elegir el ganador** pide el PIN del Dueño aunque esté verificado, y **reimprimir un cupón que ya salió** también (T-NUE-161, ADR 0157). Ese PIN vale solo para esa acción y no deja verificado al Dueño. El cupón gratis pide PIN solo pasado el tope diario. Detalle en [ofertas: sorteo](../modulos/ofertas-sorteos.md).

**Dueño verificado** vale hasta que toca «Salir», pasa la caja a un Cajero o se reinicia el programa. Emparejar también
lo deja verificado. Vive en la memoria del servidor: un reinicio lo borra a propósito.

**Tres acciones piden el PIN siempre**, también verificado (`SiemprePIN`): emparejar la pantalla, cambiar el PIN del
Dueño y pedir el código para vincular un celular (ADR 0143). Dar de baja un celular no lo pide si el Dueño ya lo puso.

**En un celular vinculado**, nadie opera hasta que alguien se elige (403 `sin_operador`). El Dueño pone su PIN y su
llave vence a los 15 minutos sin pedidos o al cerrar la app. Un Cajero pone su propio PIN. Detalle en
[Vincular un celular](vincular-celular.md).

**Los permisos por cajero son tres**: descuentos, abrir el cajón y devoluciones. Vienen apagados. El de devoluciones
llega hasta la mitad de la venta, contando lo ya devuelto; anularla entera, o devolver una seña o un envase sin ticket,
sigue pidiendo el PIN.

**Qué ve el Cajero con permiso.** En descuentos y cajón la pantalla no muestra el PIN. En devoluciones el campo aparece
igual, porque pasada la mitad de la venta hace falta; se puede dejar vacío y el servidor decide.

## Diagrama

```mermaid
sequenceDiagram
    actor Persona
    participant P as Pantalla
    participant S as Servidor (módulo)
    participant U as usuarios
    participant B as Base

    Persona->>P: pide un descuento
    alt Dueño verificado
        P->>S: el pedido, con el PIN vacío
    else falta el PIN
        P-->>Persona: abre la ventana del PIN
        Persona->>P: escribe y toca Aceptar
        P->>S: el pedido, con el PIN adentro
    end
    S->>U: RequierePIN
    U->>B: lee bloqueo e intentos
    alt autorizado
        U-->>S: quién autorizó
        S->>B: en una transacción, la acción y su auditoría
        S-->>P: hecho
    else PIN mal
        U->>B: suma un intento y lo audita
        S-->>P: pin_incorrecto o pin_bloqueado
        P-->>Persona: el aviso, con la ventana abierta
    end
```

## Paso a paso

**1. La pantalla decide si muestra la ventana.** `pinDirecto` (`frontend/src/lib/ventanaPin.ts`) mira si el operador es
el Dueño verificado. En descuentos y cajón lo decide `sinPinPara`, que suma el permiso del Cajero. Los dos datos los tiene
`frontend/src/stores/operador.svelte.ts`, que los relee al cambiar de operador y cuando vuelve la conexión. Si todavía no
sabe los permisos, pide el PIN.

**2. Si no hace falta, manda el pedido con el PIN vacío.** Si el servidor contesta `pin_requerido` (porque se reinició, o
porque el Dueño le sacó el permiso al Cajero), la pantalla relee el operador o sus permisos y recién ahí muestra la ventana (`arrancarPin`).

**3. Si no, junta el PIN.** En la caja es una sola ventana, `VentanaPin.svelte` (`frontend/src/components/base/`), que
se pide con `frontend/src/stores/ventanaPin.svelte.ts`. En las pantallas de gestión la envuelve
`frontend/src/components/configuracion/ModalPIN.svelte`. Las ventanas que ya tienen otros campos lo piden adentro, con
`PinEnVentana.svelte` o directamente con `CampoPin.svelte`, como descuentos y devoluciones. Nunca se envía solo al
completar los números: hay que confirmar. Una lectura del lector se deshace.

**4. El servicio pide la autorización.** Llama a `RequierePIN` (`backend/internal/shared/usuarios/servicio.go`) antes de
abrir su transacción. En las tres acciones con permiso, `pos` mira primero si el Cajero lo tiene (`autorizarConPermiso`,
`backend/internal/pos/servicio/pin.go`). Con un PIN escrito no usa el permiso: lo comprueba como siempre.

**5. Se comprueba** (`verificarPIN`, `backend/internal/shared/usuarios/bloqueo.go`): primero el bloqueo, después el
formato y al final el PIN. Uno mal formado queda en la auditoría pero no suma intentos. Uno incorrecto suma y se audita,
aunque la acción no siga.

**6. La acción y su auditoría se guardan juntas.** Si la hizo un Cajero con permiso, el permiso se vuelve a mirar ahí
adentro: sacarlo rige en el momento.

**7. La pantalla se entera.** Si operaba el Dueño y el pedido llevaba PIN, ya figura verificado y no se le pide de
nuevo. Con un Cajero, la próxima acción lo vuelve a pedir.

### El bloqueo por intentos

A los 5 errores se bloquea **a quien estaba operando**. Si un Cajero prueba el PIN del Dueño, el bloqueado es el Cajero.
El Dueño puede seguir, pero primero tiene que pasar la caja a su nombre con `U`: mientras opere el Cajero bloqueado se
rechaza cualquier PIN, también el correcto. Dura 5 minutos la primera vez, 15 la segunda y 1 hora desde la tercera,
contando los bloqueos de las últimas 24 horas. Está guardado en la base: reiniciar no lo saca.

Que un Cajero entre con su propio PIN no borra los intentos que hizo contra el del Dueño. Si no, podría probar sin fin.

Queda una puerta aceptada (ADR 0052): en la ventana de cambiar de usuario y en la de emparejar, cualquiera puede elegir
al Dueño y errar su PIN hasta bloquearlo. Sale solo con el tiempo, o con el guion de abajo.

**En los celulares la cuenta es otra**: 5 errores por persona, sumando todos los celulares, con la misma escala. Bloquean
los celulares y nunca la caja; un bloqueo de la caja sí vale en el celular. Ver
[Vincular un celular](vincular-celular.md#si-se-pone-mal-el-pin).

El Dueño puede desbloquear a un Cajero desde Configuración › Usuarios y PIN, y en «Hoy» le aparece un aviso.

### Si el Dueño olvida su PIN

La pantalla no lo cambia: muestra qué correr en la terminal de la PC (`PinOlvidado.svelte`,
`frontend/src/components/configuracion/`). El guion es `scripts/restablecer-pin.sh`, que pide la contraseña de las
copias y después el PIN nuevo, que se escribe dos veces (`runRestablecerPIN`, `backend/cmd/server/restablecerpin.go`).
También levanta el bloqueo. Puede correr con la caja prendida.

No hay forma de hacerlo por la red, a propósito (ADR 0121). Sin contraseña de copias cargada, o si tampoco se la
recuerda, no hay recuperación.

### La primera vez

Sin PIN del Dueño el sistema arranca igual, pero rechaza todo lo que lo pide. El primero se crea en la pantalla
(`frontend/src/views/Emparejar.svelte`) o por terminal con `scripts/primer-arranque.sh`, que llama a `pos-server
dueno-pin`. Después se empareja.

## Qué pasa si falla acá

| Dónde | Qué pasa | Qué ve la persona |
| :--- | :--- | :--- |
| **Sin internet** | Nada: todo es local | Todo normal |
| **PIN incorrecto** | Suma un intento y queda en la auditoría | «PIN incorrecto», con la ventana abierta |
| **Quinto error** | Queda bloqueado | Todavía «PIN incorrecto». Desde el intento siguiente, cuánto falta |
| **PIN bueno durante un bloqueo** | Se rechaza igual | Cuánto falta |
| **Se reinicia el programa** | Se olvida que el Dueño estaba verificado | El PIN se pide otra vez |
| **No llega la respuesta** | La acción pudo quedar hecha | Depende de cada acción, no del PIN: ver su flujo |
| **Se repite el pedido** | El PIN se comprueba de nuevo; no evita repetir la acción | Eso lo cuida la clave de cada operación |
| **Se corta la luz en el medio** | La acción y su auditoría quedaron las dos o ninguna | Nada: hay que fijarse si quedó hecha antes de repetirla |
| **PIN nuevo igual al de otro usuario** | Se rechaza. A las 5 veces en una hora no deja poner ninguno | «Ese PIN ya lo usa otra persona.» |
| **Se perdió el archivo `clave-datos`** | Ningún PIN sirve y el servidor no arranca | El motivo en la pantalla; hay que recuperar una copia |

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Una acción nueva que pide PIN | El servicio (`RequierePIN` antes de la transacción), la auditoría con quien autorizó, y la pantalla con `ventanaPin` o `ModalPIN`. Antes, confirmar que esté en RN-21 |
| Que una ruta sea solo del Dueño | `Vedadas`, en `backend/internal/shared/permisos/rutas.go` |
| Un permiso por cajero | La receta [Permiso por cajero](../recetas/permiso-por-cajero.md) |
| Los intentos o los tiempos del bloqueo | `backend/internal/shared/usuarios/bloqueo.go`; los del celular, `pin_celular.go` |
| El aspecto de la ventana | `frontend/src/components/base/VentanaPin.svelte` y `CampoPin.svelte` |
| Cambiar de usuario | `frontend/src/components/caja/ModalOperador.svelte` |

## Pruebas que lo cuidan

- `backend/internal/shared/usuarios/`: `operador_test.go` (cuándo vale la verificación), `bloqueo_test.go` y
  `bloqueo_dueno_test.go`.
- `backend/cmd/server/`: `restablecerpin_test.go`, `pin_modulos_test.go` y `permisos_test.go`.
- `frontend/src/lib/ventanaPin.test.ts` y `pinGestion.test.ts`.
- `frontend/e2e/`: `operador.spec.ts`, `operador-cajero.spec.ts`, `usuarios.spec.ts`, `lector-pin.spec.ts`,
  `emparejar.spec.ts` y `pin-olvidado.spec.ts`.

## Encargado y vista simple (AND-1, ADR 0147)

- **Rol `ENCARGADO`**: usa solo el celular (RF-99, RN-30). Lo da de alta el Dueño en la PC, con su PIN (`POST /api/usuarios`, `rol: "ENCARGADO"`, PIN propio de 4 a 8 números). No aparece en la caja.
- **Lista propia y cerrada**: `backend/internal/shared/permisos/encargado.go`, mapa `Encargado`. Para ese rol manda solo el mapa, sea cual sea el nivel de la ruta; lo que no está ahí da 403 `sin_permiso` «Un encargado no puede hacer esto.». Nunca se deriva de lo del Cajero.
- **La caja falla cerrada**: `Aplicar` deja pasar al Dueño y al Cajero; cualquier otro rol, también en `/ws`, recibe 403. Un PIN de encargado en la caja se rechaza antes de verificar (sin intento ni auditoría).
- **Vista simple**: `usuario.vista_simple`, fijada por el Dueño con su PIN (`PUT /api/usuarios/{id}/vista-simple`), auditada como `USUARIO_VISTA_SIMPLE`. Al encargado viene prendida. Rige en el próximo `GET /api/celular/sesion`.
- **Permisos de cajero**: `GET` y `PUT /api/usuarios/{id}/permisos` solo para cajeros; a un encargado responden 409 `solo_cajero`.
- **Código de vinculación**: el PIN del Dueño se pide siempre, aunque esté verificado (`SiemprePIN`).

Detalle de qué no ve el Encargado: `.claude/rules/seguridad.md`, sección Auditoría y PIN.
