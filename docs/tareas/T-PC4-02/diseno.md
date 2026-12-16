# Diseño — T-PC4-02 Cambiar operador, indicador y Usuarios

Bocetos en `../pos-rediseno/bocetos/T-PC4-02/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC4-02/render/<Nombre>.png`. Generador: `gen/gen.py` (las cajas salen de `Main` y `Caja1920` expandidos con `gen/expandir.mjs`). Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC4-02 PANTALLAS="…"` (el worktree no tiene `node_modules`). **Aprobado por el Dueño con cambios (2026-12-15); los cambios ya están aplicados.**

| Artboard | Estado | Base | Guía |
| :--- | :--- | :--- | :--- |
| `CajaOperadorCajero`, `CajaOperadorCajero1920` | Caja con «Ana · Cajero» | `Main`, `Caja1920` | 2.2 cabecera |
| `CajaOperadorDueno` | Dueño sin verificar («Dueño · pide PIN») | `Main` | 2.2, 3.7 |
| `CajaOperadorDuenoVerificado`, `…1920` | «Dueño ✓ Verificado» + «Salir» | `Main`, `Caja1920` | 2.2, 3.8 |
| `CajaSinPermiso` | 403 `sin_permiso`: «Solo el Dueño puede hacer esto.» | `Main` + `CajaError` | 3.9 aviso de una línea |
| `OperadorLista` | Lista de usuarios (uno «Operando ahora», uno «! Bloqueado hasta 15:05») | `Cliente` (filas) + `Cancelar` (640×460) | 2.3, 3.8 |
| `OperadorPin`, `OperadorPinMalo`, `OperadorBloqueado` | «PIN de Lucas», 403 y 429 | `PIN` | 3.7, 3.9 |
| `PinDuenoCajero`, `PinDuenoCobroManual` | PIN del Dueño con Cajero operando («Descuento al ticket», «Cobro a mano de $1.250,50») | `PIN` | 3.7 |
| `PinDuenoMalo`, `PinDuenoBloqueado` | 403 y 429 en ese modal | `PIN` | 3.7, 3.9 |
| `Usuarios` | Lista con datos (solo Dueño verificado) | `Configuracion` | 2.1, 3.3, 3.8 |
| `ConfigCajero` | Configuración con un Cajero: sin «Usuarios», «Facturación» ni «Tope anual» | `Configuracion` + `t-dis-06/ConfigComercio` | 2.1 |
| `UsuariosVacia`, `UsuariosError` | «Todavía no hay cajeros.»; «No se pudieron cargar los usuarios.» + «Reintentar» | `Configuracion` | 3.10, 3.9 |
| `UsuariosAlta`, `UsuariosAltaError` | Alta 760×520; «Ya hay un cajero con ese nombre.» | `Cliente` (marco) + `ConfigPin` | 2.3, 3.5 |
| `UsuariosCambioPin`, `UsuariosBaja` | Cambio de PIN y baja, 640×460 | `Cancelar` | 2.3, peligro irreversible |

## Decisiones del Dueño (2026-12-15)
1. **Menos texto** (guía §4): sin descripción bajo el `h2`, sin subtítulo en la fila del Dueño, sin notas que explican el rol o el bloqueo. Toda línea con mayúscula al inicio.
2. **Modal PIN** (guía §3.7): la acción en una línea, sin «Para…»; en el de operador, «PIN de <nombre>». Sin la línea «Opera Ana (Cajero)…».
3. **Bloqueo (429):** aviso ámbar de una línea «Demasiados intentos.», teclado deshabilitado y botón «Bloqueado hasta 15:05» (ahora + `Retry-After`). **PIN malo:** puntos vacíos y «✕ PIN incorrecto.».
4. **Indicador** a la izquierda, junto al modo; es la entrada táctil a «Cambiar operador» (`U` con Alt). «Dueño · pide PIN» sin verificar; «Salir» solo con el Dueño verificado.
5. **Cambiar operador en dos pasos:** lista (sin pie; tocar la fila pasa al PIN) y el modal `PIN` con «Elegir otro».
6. **El Cajero no ve «Usuarios»**: solo el Dueño verificado, así que ahí nada pide PIN. Tampoco ve «Compras», «Facturación» ni «Tope anual»; Importar, Aumento e historial se ocultan igual.
7. **Baja:** «Lucas no va a poder entrar más. Lo que vendió queda guardado.» y botón rojo lleno.
8. **Ticket de las cajas:** «Cant.» ya no se pisa con «N artículos» (columnas de la cabecera alineadas con las filas) y no queda una fila cortada bajo la cabecera.

## Decisiones del diseñador (para avisar)
1. Para sacar la fila cortada, el ticket se dibuja de arriba hacia abajo y solo con las líneas que entran; por coherencia cambian el contador y el total respecto de `Main`: 6 artículos y $13.200 en 1366; 7 y $17.200 en 1920. El defecto también está en `Main` del lienzo (no lo toqué).
2. PIN de 4 a 8 números: 4 puntos como el lienzo; del quinto en adelante se suma un punto lleno. Confirma «Aceptar».
3. Un usuario bloqueado se puede tocar en la lista: abre `OperadorBloqueado`. Las filas de Cajero conservan «Cajero» (es el dato del rol).
4. `UsuariosVacia` quedó sin el botón punteado: el alta es la primaria de la cabecera. `ConfigCajero` reusa la sección Comercio de T-DIS-06 sin su descripción.
5. «Repetí el PIN» lo valida la pantalla (la API recibe un solo PIN). «Bloqueado» va en masculino para cualquiera.

## Preguntas abiertas
1. El Dueño **sin verificar**, ¿ve «Usuarios»? Lo tomé como no (entra con `U` y su PIN). Confirmar.
2. ¿«Facturación pendiente» se le oculta al Cajero? El contrato no la veda; quedó visible.
